package handlers

import (
	"context"
	"crypto/ecdh"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/httperror"
	"github.com/johansundell/scribble/notes"
	"github.com/johansundell/scribble/store"
)

// Note reminders (#361, ADR 20). The reminders pane works like the share
// pane: a GET shows it and a POST changes it. Package reminders sends them.

// PushPath is where a browser turns its notifications on and off.
const PushPath = "/push"

// RemindPath is the reminders pane of the note with id.
func RemindPath(id int64) string {
	return NotePath(id) + "/remind"
}

// deviceCookie holds the ID of this browser's device while its notifications
// are on, so that Log out can turn them off without JavaScript.
const deviceCookie = "scribble_device"

// deviceCookieAge is the longest browsers keep a cookie. Every page renews it.
const deviceCookieAge = 400 * 24 * time.Hour

const (
	msgPastTime = "That time has passed. Pick a later one."
	msgNoTime   = "Pick a date and time."
	msgNoDevice = "Turn on notifications first."
)

var (
	errRemindersOff    = errors.New("reminders are off")
	errBadSubscription = errors.New("not a push subscription")
)

// pushPage is what the logged-in pages know about reminders.
type pushPage struct {
	// Key is what browsers subscribe with.
	Key string
	// Endpoint is this device's push address, "" while its notifications
	// are off.
	Endpoint string
	// Failed is how many reminders could not be sent, and FailedPath the
	// pane of the first one.
	Failed     int
	FailedPath string
}

// remindForm is the reminders pane of one note.
type remindForm struct {
	ID     int64
	Action string
	Cancel string
	Error  string
	Rows   []store.Reminder
	// AnyDevice reports whether some device has notifications on.
	AnyDevice bool
}

// deviceID is the ID of the device with a push endpoint. An endpoint can't
// be guessed, so neither can its hash.
func deviceID(endpoint string) string {
	sum := sha256.Sum256([]byte(endpoint))
	return hex.EncodeToString(sum[:])
}

// setDevice sets the device cookie to id, or with "" clears it.
func (h *Handler) setDevice(c *gin.Context, id string) {
	age := int(deviceCookieAge / time.Second)
	if id == "" {
		age = -1
	}
	http.SetCookie(c.Writer, h.auth.Cookie(deviceCookie, id, age))
}

// forgetDevice turns notifications off for the browser that sent r.
func (h *Handler) forgetDevice(c *gin.Context) error {
	id, err := c.Cookie(deviceCookie)
	if err != nil || id == "" {
		return nil // they are not on
	}
	if err := h.store.RemoveDevice(c.Request.Context(), id); err != nil {
		return noteError(err)
	}
	h.setDevice(c, "")
	return nil
}

// pushData is the page's reminder data, or nil while reminders are off.
func (h *Handler) pushData(c *gin.Context) (*pushPage, error) {
	if h.pushKey == "" {
		return nil, nil
	}
	ctx := c.Request.Context()
	p := &pushPage{Key: h.pushKey}
	if id, err := c.Cookie(deviceCookie); err == nil && id != "" {
		devices, err := h.store.Devices(ctx)
		if err != nil {
			return nil, noteError(err)
		}
		for _, d := range devices {
			if d.ID == id {
				p.Endpoint = d.Endpoint
				h.setDevice(c, id)
			}
		}
	}
	n, noteID, err := h.store.FailedReminders(ctx)
	if err != nil {
		return nil, noteError(err)
	}
	p.Failed, p.FailedPath = n, RemindPath(noteID)
	return p, nil
}

// AppRemindForm shows the reminders pane: the note's reminders, and the ways
// to add one.
func (h *Handler) AppRemindForm(c *gin.Context) error {
	return h.remind(c, func(context.Context, *notes.Note) (int, string, error) { return http.StatusOK, "", nil })
}

// AppRemind adds or removes a reminder, and goes back to the pane.
func (h *Handler) AppRemind(c *gin.Context) error {
	return h.remind(c, func(ctx context.Context, n *notes.Note) (int, string, error) {
		switch c.PostForm("action") {
		case "add":
			return h.addReminder(ctx, n.ID, c.PostForm("at"))
		case "remove":
			id, err := strconv.ParseInt(c.PostForm("id"), 10, 64)
			if err != nil {
				return 0, "", httperror.ReturnWithHTTPStatus(err, http.StatusBadRequest)
			}
			if err := h.store.RemoveReminder(ctx, n.ID, id); err != nil {
				return 0, "", noteError(err)
			}
			return http.StatusSeeOther, "", nil
		}
		return 0, "", httperror.ReturnWithHTTPStatus(errUnknownAction, http.StatusBadRequest)
	})
}

// addReminder adds a reminder at at, an RFC 3339 time that reminders.js
// makes from the browser's local one. It returns the status to answer with
// and, when the reminder was refused, why.
func (h *Handler) addReminder(ctx context.Context, noteID int64, at string) (int, string, error) {
	due, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return http.StatusBadRequest, msgNoTime, nil
	}
	if !due.After(time.Now()) {
		return http.StatusBadRequest, msgPastTime, nil
	}
	devices, err := h.store.Devices(ctx)
	if err != nil {
		return 0, "", noteError(err)
	}
	if len(devices) == 0 {
		return http.StatusConflict, msgNoDevice, nil
	}
	if err := h.store.AddReminder(ctx, noteID, due); err != nil {
		return 0, "", noteError(err)
	}
	return http.StatusSeeOther, "", nil
}

// remind runs do on the note :id, then shows its reminders pane with the
// status and message do returned, or goes back to the pane on a 303.
func (h *Handler) remind(c *gin.Context, do func(context.Context, *notes.Note) (int, string, error)) error {
	if h.pushKey == "" {
		return httperror.ReturnWithHTTPStatus(errRemindersOff, http.StatusNotFound)
	}
	p, _, n, err := h.webNote(c)
	if err != nil || n == nil {
		return err
	}
	ctx := c.Request.Context()
	status, msg, err := do(ctx, n)
	if err != nil {
		return err
	}
	if status == http.StatusSeeOther {
		c.Redirect(status, RemindPath(n.ID)+p.Filter())
		return nil
	}
	rows, err := h.store.NoteReminders(ctx, n.ID)
	if err != nil {
		return noteError(err)
	}
	devices, err := h.store.Devices(ctx)
	if err != nil {
		return noteError(err)
	}
	p.Title = "Remind me of " + n.Title
	p.Remind = &remindForm{
		ID: n.ID, Action: RemindPath(n.ID) + p.Filter(), Cancel: NotePath(n.ID) + p.Filter(),
		Error: msg, Rows: rows, AnyDevice: len(devices) > 0,
	}
	return h.renderNotes(c, status, p)
}

// AppPush turns this browser's notifications on, with the push subscription
// posted by reminders.js, or off. It answers 204.
func (h *Handler) AppPush(c *gin.Context) error {
	if h.pushKey == "" {
		return httperror.ReturnWithHTTPStatus(errRemindersOff, http.StatusNotFound)
	}
	switch c.PostForm("action") {
	case "on":
		d := store.Device{Endpoint: c.PostForm("endpoint"), P256dh: c.PostForm("p256dh"), Auth: c.PostForm("auth")}
		if !validSubscription(d) {
			return httperror.ReturnWithHTTPStatus(errBadSubscription, http.StatusBadRequest)
		}
		d.ID = deviceID(d.Endpoint)
		// A new subscription replaces the browser's old one.
		if old, err := c.Cookie(deviceCookie); err == nil && old != d.ID {
			if err := h.store.RemoveDevice(c.Request.Context(), old); err != nil {
				return noteError(err)
			}
		}
		if err := h.store.SaveDevice(c.Request.Context(), d); err != nil {
			return noteError(err)
		}
		h.setDevice(c, d.ID)
	case "off":
		if err := h.forgetDevice(c); err != nil {
			return err
		}
	default:
		return httperror.ReturnWithHTTPStatus(errUnknownAction, http.StatusBadRequest)
	}
	c.Status(http.StatusNoContent)
	return nil
}

// validSubscription reports whether messages can be encrypted for d and sent
// to it over HTTPS.
func validSubscription(d store.Device) bool {
	u, err := url.Parse(d.Endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return false
	}
	key, err := base64.RawURLEncoding.DecodeString(d.P256dh)
	if err != nil {
		return false
	}
	if _, err := ecdh.P256().NewPublicKey(key); err != nil {
		return false
	}
	secret, err := base64.RawURLEncoding.DecodeString(d.Auth)
	return err == nil && len(secret) == 16
}
