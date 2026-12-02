package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/store"
)

const msgAutoLinkStale = "The note has changed since this page was loaded. Nothing was linked; try Auto-link again."

// AutoLinkPath is where the web app posts a note's Auto-link (#239).
func AutoLinkPath(id int64) string {
	return NotePath(id) + "/autolink"
}

// AppAutoLink links bare mentions of other notes' titles in the note and
// shows it with ?linked=N, keeping the list's filter. base_revision, when
// sent, must still be the note's revision, as with a save.
func (h *Handler) AppAutoLink(c *gin.Context) error {
	p, ns, n, err := h.webNote(c)
	if err != nil || n == nil {
		return err
	}
	base, _ := strconv.ParseInt(c.PostForm("base_revision"), 10, 64)
	_, linked, err := ns.AutoLinkNote(c.Request.Context(), n.ID, base)
	switch {
	case err == nil:
		v := p.filterValues()
		v.Set("linked", strconv.Itoa(linked))
		c.Redirect(http.StatusSeeOther, NotePath(n.ID)+"?"+v.Encode())
		return nil
	case errors.Is(err, store.ErrStaleRevision):
		p.Notice = &notice{Text: msgAutoLinkStale, Error: true}
		return h.renderNote(c, http.StatusConflict, p, ns, n)
	case errors.Is(err, store.ErrNoteNotFound):
		return h.notesMessage(c, p, msgNoteNotFound)
	}
	return noteError(err)
}

// linkedNotice is what the note page says after an Auto-link of linked
// mentions, from its ?linked= (#239), or nil without one.
func linkedNotice(c *gin.Context) *notice {
	linked, err := strconv.Atoi(c.Query("linked"))
	switch {
	case err != nil || linked < 0:
		return nil
	case linked == 0:
		return &notice{Text: "No mentions to link."}
	}
	return &notice{Text: "Linked " + strconv.Itoa(linked) + " mention(s)."}
}
