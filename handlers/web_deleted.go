package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/httperror"
	"github.com/johansundell/scribble/notes"
	"github.com/johansundell/scribble/store"
)

// DeletedPath is the Deleted notes page (#344): every deleted note, each
// with a button that brings it back. The buttons post here too.
const DeletedPath = "/deleted"

const msgNotDeleted = "That note is no longer deleted."

// deletedNotes is the Deleted notes page: its rows and where they post.
type deletedNotes struct {
	Action string
	Rows   []notes.DeletedNote
}

// AppDeleted shows the Deleted notes page. The filter only applies to the
// note list beside it.
func (h *Handler) AppDeleted(c *gin.Context) error {
	p, ns, err := h.notesPage(c)
	if err != nil {
		return err
	}
	return h.renderDeleted(c, http.StatusOK, p, ns)
}

// AppUndelete brings the posted deleted note back, by the same rules as the
// API, and shows it with ?undeleted=1. The page shows again when the note
// isn't deleted, such as after a second click.
func (h *Handler) AppUndelete(c *gin.Context) error {
	p, ns, err := h.notesPage(c)
	if err != nil {
		return err
	}
	id, err := strconv.ParseInt(c.PostForm("id"), 10, 64)
	if err != nil {
		return httperror.ReturnWithHTTPStatus(errBadNoteID, http.StatusBadRequest)
	}
	_, err = ns.UndeleteNote(c.Request.Context(), id)
	if errors.Is(err, store.ErrNoteNotFound) {
		p.Notice = &notice{Text: msgNotDeleted, Error: true}
		return h.renderDeleted(c, http.StatusNotFound, p, ns)
	}
	if err != nil {
		return noteError(err)
	}
	v := p.filterValues()
	v.Set("undeleted", "1")
	c.Redirect(http.StatusSeeOther, NotePath(id)+"?"+v.Encode())
	return nil
}

func (h *Handler) renderDeleted(c *gin.Context, status int, p webPage, ns store.NoteStore) error {
	rows, err := ns.DeletedNotes(c.Request.Context())
	if err != nil {
		return noteError(err)
	}
	p.Title = "Deleted notes"
	p.Deleted = &deletedNotes{Action: DeletedPath + p.Filter(), Rows: rows}
	return h.renderNotes(c, status, p)
}

// undeletedNotice is what note n's page says after an undelete, with the
// new title if its own was taken. It is nil once the note has changed again,
// so a reloaded page doesn't keep saying it.
func undeletedNotice(ctx context.Context, ns store.NoteStore, n *notes.Note) (*notice, error) {
	versions, err := ns.NoteVersions(ctx, n.ID)
	if err != nil {
		return nil, noteError(err)
	}
	if len(versions) < 2 || versions[0].Deleted || !versions[1].Deleted {
		return nil, nil
	}
	text := `Undeleted "` + versions[1].Title + `"`
	if n.Title != versions[1].Title {
		text += ` (now titled "` + n.Title + `")`
	}
	return &notice{Text: text + "."}, nil
}
