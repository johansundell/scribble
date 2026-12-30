package handlers

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/httperror"
	"github.com/johansundell/scribble/notes"
	"github.com/johansundell/scribble/store"
)

// Share links over the API (#142, ADR 11), for the desktop app and sn. They are
// served by the web app, so while it is off (WEB_TOTP_SECRET unset) no note reads as
// shared and none can be.

// errShareOff is why the API won't share a note while the web app is off:
// the link would answer 404.
var errShareOff = errors.New("share links need the web app (WEB_TOTP_SECRET)")

// webOn reports whether the web app, which serves share links, is on.
func (h *Handler) webOn() bool { return h.auth != nil }

// shareJSON answers with note id's live links, with their URLs as the
// client reached us, or empty ones while the web app is off: a link made
// earlier answers 404 now.
func (h *Handler) shareJSON(c *gin.Context, ns store.NoteStore, id int64) error {
	ctx := c.Request.Context()
	view, err := ns.NoteShare(ctx, id)
	if err != nil {
		return noteError(err)
	}
	edit, err := ns.NoteEditShare(ctx, id)
	if err != nil {
		return noteError(err)
	}
	var resp notes.Share
	if h.webOn() {
		resp = notes.Share{Token: view.Token, ExpiresAt: view.ExpiresAt, EditExpiresAt: edit.ExpiresAt}
		if view.Token != "" {
			resp.URL = siteURL(c.Request) + SharedPath(view.Token)
		}
		if edit.Token != "" {
			resp.EditURL = siteURL(c.Request) + EditSharedPath(edit.Token)
		}
	}
	c.JSON(http.StatusOK, resp)
	return nil
}

// sharedNotes is every note with a working link, by ID: none while the web
// app is off, as in shareJSON.
func (h *Handler) sharedNotes(ctx context.Context) ([]notes.ShareMarks, error) {
	out := []notes.ShareMarks{} // [] in JSON, not null
	if !h.webOn() {
		return out, nil
	}
	shared, err := h.store.SharedNotes(ctx)
	if err != nil {
		return nil, err
	}
	out = slices.AppendSeq(out, maps.Values(shared))
	slices.SortFunc(out, func(a, b notes.ShareMarks) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

// GetShare handles GET /notes/:id/share: the note's live links, empty when
// it is private or the web app is off.
func (h *Handler) GetShare(c *gin.Context) error {
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	return h.shareJSON(c, ns, id)
}

// requestOptions are the expiry and style of the link a share request makes,
// from its optional JSON body {"ttl": ..., "style": ...} (#157, #323), which
// takes the web app's choices (shareTTLs, styles.All). No body, or no ttl,
// is a link that never expires; no style is the default one.
func requestOptions(c *gin.Context) (*time.Time, string, error) {
	var req struct {
		TTL   string `json:"ttl"`
		Style string `json:"style"`
	}
	if c.Request.Body != nil && c.Request.ContentLength != 0 {
		if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			return nil, "", httperror.ReturnWithHTTPStatus(err, http.StatusBadRequest)
		}
	}
	return shareOptions(req.TTL, req.Style)
}

// shareLink shares the note with the link share makes, for the ttl and in
// the style the request asks, keeping a live link's token and style, and
// answers with the note's links as GET does.
func (h *Handler) shareLink(c *gin.Context, share func(store.NoteStore, context.Context, int64, *time.Time, string) (string, error)) error {
	if !h.webOn() {
		return httperror.ReturnWithHTTPStatus(errShareOff, http.StatusNotImplemented)
	}
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	expires, style, err := requestOptions(c)
	if err != nil {
		return err
	}
	if _, err := share(ns, c.Request.Context(), id, expires, style); err != nil {
		return noteError(err)
	}
	return h.shareJSON(c, ns, id)
}

// unshareLink revokes the note's link that unshare clears.
func (h *Handler) unshareLink(c *gin.Context, unshare func(store.NoteStore, context.Context, int64) error) error {
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	if err := unshare(ns, c.Request.Context(), id); err != nil {
		return noteError(err)
	}
	c.Status(http.StatusNoContent)
	return nil
}

// ShareNote handles POST /notes/:id/share: it shares the note with a view
// link (see shareLink).
func (h *Handler) ShareNote(c *gin.Context) error {
	return h.shareLink(c, store.NoteStore.ShareNote)
}

// UnshareNote handles DELETE /notes/:id/share: it revokes the view link.
func (h *Handler) UnshareNote(c *gin.Context) error {
	return h.unshareLink(c, store.NoteStore.UnshareNote)
}

// ShareEditNote handles POST /notes/:id/share/edit: it shares the note with
// an edit link (#195, #157; see shareLink).
func (h *Handler) ShareEditNote(c *gin.Context) error {
	return h.shareLink(c, store.NoteStore.ShareNoteEdit)
}

// UnshareEditNote handles DELETE /notes/:id/share/edit: it revokes the edit
// link.
func (h *Handler) UnshareEditNote(c *gin.Context) error {
	return h.unshareLink(c, store.NoteStore.UnshareNoteEdit)
}
