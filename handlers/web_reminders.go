package handlers

import (
	"context"
	"crypto/ecdh"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"slices"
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

// What the reminders pane and reminders.js post as "action".
const (
	actionRemindAdd    = "add"
	actionRemindRemove = "remove"
	actionRemindDone   = "done"
	actionPushOn       = "on"
	actionPushOff      = "off"
)

const (
	msgPastTime  = "That time has passed. Pick a later one."
	msgNoTime    = "Pick a date and time."
	msgNoDevice  = "Turn on notifications first."
	msgBadRepeat = "Pick how often to repeat it from the list."
	msgBadZone   = "Scribble doesn't know this device's time zone, so it can't repeat a reminder."
)

// repeatChoice is a choice in the reminders pane of how often a reminder
// comes back (#363).
type repeatChoice struct {
	Repeat store.Repeat
	Label  string
}

var repeatChoices = []repeatChoice{
	{store.Never, "Never"},
	{store.EveryDay, "Every day"},
	{store.EveryWeek, "Every week"},
	{store.Every2Weeks, "Every 2 weeks"},
	{store.EveryMonth, "Every month"},
	{store.EveryYear, "Every year"},
}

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
	// Repeat is the choice to show, one of Repeats.
	Repeat  store.Repeat
	Repeats []repeatChoice
	Rows    []reminderRow
	// AnyDevice reports whether some device has notifications on.
	AnyDevice bool
}

// reminderRow is a reminder in the pane, or a repeating one at the top of
// its note's page.
type reminderRow struct {
	store.Reminder
	// For a repeating reminder: how often it comes, when it next does, and
	// whether its Done box is ticked.
	Label string
	Next  time.Time
	Done  bool
	// Action is where the Done box is posted, and OnNote whether it is on
	// the note's page.
	Action string
	OnNote bool
}

// reminderRows returns the rows of note id's reminders rs, as they are now.
// filter is the list's filter, for the links.
func reminderRows(id int64, rs []store.Reminder, filter string) []reminderRow {
	now := time.Now()
	rows := make([]reminderRow, 0, len(rs))
	for _, r := range rs {
		row := reminderRow{Reminder: r, Action: RemindPath(id) + filter}
		if r.Repeats() {
			row.Next, row.Done = r.Next(now), r.Done(now)
			for _, choice := range repeatChoices {
				if choice.Repeat == r.Repeat {
					row.Label = choice.Label
				}
			}
		}
		rows = append(rows, row)
	}
	return rows
}

// noteRepeating returns the repeating reminders of note id for its page, or
// none while reminders are off.
func (h *Handler) noteRepeating(ctx context.Context, id int64, filter string) ([]reminderRow, error) {
	if h.pushKey == "" {
		return nil, nil
	}
	rs, err := h.store.NoteReminders(ctx, id)
	if err != nil {
		return nil, noteError(err)
	}
	rs = slices.DeleteFunc(rs, func(r store.Reminder) bool { return !r.Repeats() })
	rows := reminderRows(id, rs, filter)
	for i := range rows {
		rows[i].OnNote = true
	}
	return rows, nil
}

// nextTag and doneTag show when a repeating reminder next comes and when it
// was last done. note.js shows them in the reader's time zone, as short.
func nextTag(t time.Time) template.HTML { return shortTime(t, "next", "Mon 2 Jan, 15:04 UTC") }
func doneTag(t time.Time) template.HTML { return shortTime(t, "done", "2 Jan, 15:04 UTC") }

func shortTime(t time.Time, kind, layout string) template.HTML {
	t = t.UTC()
	return template.HTML(`<time data-short="` + kind + `" datetime="` + t.Format(time.RFC3339) + `">` + t.Format(layout) + `</time>`)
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

// forgetDevice turns notifications off for the browser that made the request.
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
	if h.pushKey == "" {
		return httperror.ReturnWithHTTPStatus(errRemindersOff, http.StatusNotFound)
	}
	p, _, n, err := h.webNote(c)
	if err != nil || n == nil {
		return err
	}
	return h.renderRemind(c, http.StatusOK, p, n, "")
}

// AppRemind adds or removes a reminder, or ticks a repeating one as done, and
// goes back to the pane or the note. The time to add one at is an RFC 3339
// time, which reminders.js makes from the browser's local one, and a
// repeating one follows the browser's time zone.
func (h *Handler) AppRemind(c *gin.Context) error {
	if h.pushKey == "" {
		return httperror.ReturnWithHTTPStatus(errRemindersOff, http.StatusNotFound)
	}
	p, _, n, err := h.webNote(c)
	if err != nil || n == nil {
		return err
	}
	ctx := c.Request.Context()
	back := RemindPath(n.ID)
	switch c.PostForm("action") {
	case actionRemindAdd:
		due, err := time.Parse(time.RFC3339, c.PostForm("at"))
		if err != nil {
			return h.renderRemind(c, http.StatusBadRequest, p, n, msgNoTime)
		}
		if !due.After(time.Now()) {
			return h.renderRemind(c, http.StatusBadRequest, p, n, msgPastTime)
		}
		sched, err := store.NewSchedule(store.Repeat(c.PostForm("repeat")), c.PostForm("zone"), due)
		if errors.Is(err, store.ErrBadZone) {
			return h.renderRemind(c, http.StatusBadRequest, p, n, msgBadZone)
		}
		if err != nil {
			return h.renderRemind(c, http.StatusBadRequest, p, n, msgBadRepeat)
		}
		devices, err := h.store.Devices(ctx)
		if err != nil {
			return noteError(err)
		}
		if len(devices) == 0 {
			return h.renderRemind(c, http.StatusConflict, p, n, msgNoDevice)
		}
		if err := h.store.AddScheduled(ctx, n.ID, sched); err != nil {
			return noteError(err)
		}
	case actionRemindRemove:
		id, err := strconv.ParseInt(c.PostForm("id"), 10, 64)
		if err != nil {
			return httperror.ReturnWithHTTPStatus(err, http.StatusBadRequest)
		}
		if err := h.store.RemoveReminder(ctx, n.ID, id); err != nil {
			return noteError(err)
		}
	case actionRemindDone:
		id, err := strconv.ParseInt(c.PostForm("id"), 10, 64)
		if err != nil {
			return httperror.ReturnWithHTTPStatus(err, http.StatusBadRequest)
		}
		// A browser leaves out a box that isn't ticked.
		if err := h.store.SetReminderDone(ctx, n.ID, id, c.PostForm("done") != "", time.Now()); err != nil {
			return noteError(err)
		}
		if c.PostForm("from") == "note" {
			back = NotePath(n.ID)
		}
	default:
		return httperror.ReturnWithHTTPStatus(errUnknownAction, http.StatusBadRequest)
	}
	c.Redirect(http.StatusSeeOther, back+p.Filter())
	return nil
}

// renderRemind shows n's reminders pane, with msg when a reminder was
// refused.
func (h *Handler) renderRemind(c *gin.Context, status int, p webPage, n *notes.Note, msg string) error {
	ctx := c.Request.Context()
	rs, err := h.store.NoteReminders(ctx, n.ID)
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
		Error: msg, Rows: reminderRows(n.ID, rs, p.Filter()), AnyDevice: len(devices) > 0,
		Repeat: store.Repeat(c.PostForm("repeat")), Repeats: repeatChoices,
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
	case actionPushOn:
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
	case actionPushOff:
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
