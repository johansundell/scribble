package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/httperror"
	"github.com/johansundell/scribble/store"
)

// SharedLinksPath is the Shared links page (#324): every working view and
// edit link, each with a button that stops it. The buttons post here too.
const SharedLinksPath = "/shared"

var errBadNoteID = errors.New("bad note id")

// sharedLinks is the Shared links page: its rows and where they post.
type sharedLinks struct {
	Action string
	Rows   []sharedLinkRow
}

// sharedLinkRow is one link on the page. Key names it among the rows, and
// Stop is the action that stops it.
type sharedLinkRow struct {
	NoteID  int64
	Title   string
	Edit    bool
	URL     string
	Expires *time.Time
	Key     string
	Stop    string
}

// stopQuestion is what Stop sharing asks in the confirm() dialog.
func stopQuestion(title string) string {
	return "Stop sharing '" + title + "'? The link will stop working."
}

// AppSharedLinks shows the Shared links page. The filter only applies to
// the note list beside it.
func (h *Handler) AppSharedLinks(c *gin.Context) error {
	p, ns, err := h.notesPage(c)
	if err != nil {
		return err
	}
	ctx := c.Request.Context()
	links, err := ns.WorkingLinks(ctx)
	if err != nil {
		return noteError(err)
	}
	p.Title = "Shared links"
	p.SharedLinks = &sharedLinks{Action: SharedLinksPath + p.Filter()}
	for _, l := range links {
		row := sharedLinkRow{NoteID: l.NoteID, Title: l.Title, Edit: l.Edit, Expires: l.ExpiresAt}
		if l.Edit {
			row.URL, row.Stop = siteURL(c.Request)+EditSharedPath(l.Token), actionUnshareEdit
			row.Key = fmt.Sprintf("edit-%d", l.NoteID)
		} else {
			row.URL, row.Stop = siteURL(c.Request)+SharedPath(l.Token), actionUnshare
			row.Key = fmt.Sprintf("view-%d", l.NoteID)
		}
		p.SharedLinks.Rows = append(p.SharedLinks.Rows, row)
	}
	if p.Notice, err = stoppedNotice(ctx, ns, c.Query("stopped")); err != nil {
		return noteError(err)
	}
	return h.renderNotes(c, http.StatusOK, p)
}

// AppStopSharing stops the posted note's view or edit link and goes back to
// the page with ?stopped=<id>. A link that is gone already, even with its
// note, is no error: it no longer works, which is what was asked for.
func (h *Handler) AppStopSharing(c *gin.Context) error {
	p, ns, err := h.notesPage(c)
	if err != nil {
		return err
	}
	id, err := strconv.ParseInt(c.PostForm("id"), 10, 64)
	if err != nil {
		return httperror.ReturnWithHTTPStatus(errBadNoteID, http.StatusBadRequest)
	}
	switch c.PostForm("action") {
	case actionUnshare:
		err = ns.UnshareNote(c.Request.Context(), id)
	case actionUnshareEdit:
		err = ns.UnshareNoteEdit(c.Request.Context(), id)
	default:
		return httperror.ReturnWithHTTPStatus(errUnknownAction, http.StatusBadRequest)
	}
	if err != nil && !errors.Is(err, store.ErrNoteNotFound) {
		return noteError(err)
	}
	v := p.filterValues()
	v.Set("stopped", strconv.FormatInt(id, 10))
	c.Redirect(http.StatusSeeOther, SharedLinksPath+"?"+v.Encode())
	return nil
}

// stoppedNotice is what the page says after a link of the note with id
// stopped was stopped, or nil when there is no such note. The title comes
// from the note's history, which a deleted note has too.
func stoppedNotice(ctx context.Context, ns store.NoteStore, stopped string) (*notice, error) {
	id, err := strconv.ParseInt(stopped, 10, 64)
	if err != nil {
		return nil, nil
	}
	versions, err := ns.NoteVersions(ctx, id)
	if errors.Is(err, store.ErrNoteNotFound) || (err == nil && len(versions) == 0) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &notice{Text: "Stopped sharing '" + versions[0].Title + "'."}, nil
}
