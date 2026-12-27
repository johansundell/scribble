package handlers

import (
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/httperror"
	"github.com/johansundell/scribble/notes"
	"github.com/johansundell/scribble/store"
)

// maxNoteRequestBytes caps a note upload (body of POST/PUT).
const maxNoteRequestBytes = 4 << 20

type noteRequest struct {
	Body string `json:"body"`
	// BaseRevision is the revision the client edited from. When > 0 and the
	// stored revision differs, the update is refused with 412.
	BaseRevision int64 `json:"base_revision"`
}

type renameRequest struct {
	Title string `json:"title"`
}

// changesResponse is the GET /changes body. LatestSeq is the cursor to pass
// as ?since= next time. DatabaseID names the database the notes and the
// cursor belong to: when it changes, the client's copy is of a database
// that was replaced (#167, ADR 2). Shared is every note with a working share
// link, whatever since is: sharing doesn't change seq, and an expiry changes
// no row (#282).
type changesResponse struct {
	Notes      []notes.Note       `json:"notes"`
	LatestSeq  int64              `json:"latest_seq"`
	DatabaseID string             `json:"database_id,omitempty"`
	Shared     []notes.ShareMarks `json:"shared"`
}

// noteError maps store errors onto HTTP statuses.
func noteError(err error) error {
	switch {
	case errors.Is(err, store.ErrShareExpired): // before ErrNoteNotFound, which it also is
		return httperror.ReturnWithHTTPStatus(err, http.StatusGone)
	case errors.Is(err, store.ErrNoteNotFound), errors.Is(err, store.ErrVersionNotFound):
		return httperror.ReturnWithHTTPStatus(err, http.StatusNotFound)
	case errors.Is(err, store.ErrStaleRevision):
		return httperror.ReturnWithHTTPStatus(err, http.StatusPreconditionFailed)
	case errors.Is(err, store.ErrTitleTaken), errors.Is(err, store.ErrNoteDeleted):
		return httperror.ReturnWithHTTPStatus(err, http.StatusConflict)
	case errors.Is(err, store.ErrNoTitle), errors.Is(err, store.ErrNoTask):
		return httperror.ReturnWithHTTPStatus(err, http.StatusBadRequest)
	}
	return httperror.ReturnWithHTTPStatus(err, http.StatusInternalServerError)
}

func noteID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, httperror.ReturnWithHTTPStatus(errors.New("invalid note id"), http.StatusBadRequest)
	}
	return id, nil
}

func bindJSON(c *gin.Context, v any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxNoteRequestBytes)
	if err := c.ShouldBindJSON(v); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return httperror.ReturnWithHTTPStatus(err, http.StatusRequestEntityTooLarge)
		}
		return httperror.ReturnWithHTTPStatus(err, http.StatusBadRequest)
	}
	return nil
}

// ListNotes handles GET /notes. ?title= is an exact (case-insensitive)
// lookup returning zero or one note; ?q= searches titles and bodies and
// ?project= keeps notes tagged #project.
func (h *Handler) ListNotes(c *gin.Context) error {
	ns := h.store
	ctx := c.Request.Context()
	if title := c.Query("title"); title != "" {
		n, err := ns.GetNoteByTitle(ctx, title)
		if errors.Is(err, store.ErrNoteNotFound) {
			c.JSON(http.StatusOK, []notes.Note{})
			return nil
		}
		if err != nil {
			return noteError(err)
		}
		c.JSON(http.StatusOK, []notes.Note{*n})
		return nil
	}
	list, err := ns.ListNotes(ctx, c.Query("q"), c.Query("project"))
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, list)
	return nil
}

// ListProjects handles GET /projects: the sorted #project names in use.
func (h *Handler) ListProjects(c *gin.Context) error {
	ns := h.store
	list, err := ns.Projects(c.Request.Context())
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, list)
	return nil
}

func (h *Handler) CreateNote(c *gin.Context) error {
	ns := h.store
	var req noteRequest
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	n, err := ns.CreateNote(c.Request.Context(), req.Body)
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusCreated, n)
	return nil
}

func (h *Handler) GetNote(c *gin.Context) error {
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	n, err := ns.GetNote(c.Request.Context(), id)
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, n)
	return nil
}

func (h *Handler) UpdateNote(c *gin.Context) error {
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	var req noteRequest
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	n, err := ns.UpdateNote(c.Request.Context(), id, req.Body, req.BaseRevision)
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, n)
	return nil
}

func (h *Handler) DeleteNote(c *gin.Context) error {
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	if err := ns.DeleteNote(c.Request.Context(), id); err != nil {
		return noteError(err)
	}
	c.Status(http.StatusNoContent)
	return nil
}

func (h *Handler) NoteBacklinks(c *gin.Context) error {
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	list, err := ns.NoteBacklinks(c.Request.Context(), id)
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, list)
	return nil
}

func (h *Handler) RenameNote(c *gin.Context) error {
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	var req renameRequest
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	n, err := ns.RenameNote(c.Request.Context(), id, req.Title)
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, n)
	return nil
}

// pinRequest is the POST /notes/:id/pin body, which may be left out:
// without Pinned the pin is toggled.
type pinRequest struct {
	Pinned *bool `json:"pinned"`
}

// PinNote handles POST /notes/:id/pin (#140): it pins or unpins the note,
// or toggles it without a body, and answers with the note.
func (h *Handler) PinNote(c *gin.Context) error {
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	var req pinRequest
	if err := bindJSON(c, &req); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	ctx := c.Request.Context()
	if req.Pinned == nil {
		cur, err := ns.GetNote(ctx, id)
		if err != nil {
			return noteError(err)
		}
		toggled := !cur.Pinned
		req.Pinned = &toggled
	}
	n, err := ns.PinNote(ctx, id, *req.Pinned)
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, n)
	return nil
}

type autoLinkRequest struct {
	// BaseRevision works as in noteRequest.
	BaseRevision int64 `json:"base_revision"`
}

// autoLinkResponse is the POST /notes/:id/autolink body: the note as it is
// now, and how many mentions were linked.
type autoLinkResponse struct {
	Note   *notes.Note `json:"note"`
	Linked int         `json:"linked"`
}

// AutoLinkNote handles POST /notes/:id/autolink (#240): it turns bare
// mentions of other notes' titles in the note into [[links]]. With none to
// link nothing is saved.
func (h *Handler) AutoLinkNote(c *gin.Context) error {
	id, err := noteID(c)
	if err != nil {
		return err
	}
	var req autoLinkRequest
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	n, linked, err := h.store.AutoLinkNote(c.Request.Context(), id, req.BaseRevision)
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, autoLinkResponse{Note: n, Linked: linked})
	return nil
}

// NoteChanges handles GET /changes?since=N for sync: every note (deleted
// ones flagged) that changed after sequence N, and which notes are shared.
func (h *Handler) NoteChanges(c *gin.Context) error {
	ns := h.store
	since, err := queryInt(c, "since", 0, 0, math.MaxInt)
	if err != nil {
		return httperror.ReturnWithHTTPStatus(err, http.StatusBadRequest)
	}
	list, err := ns.NoteChanges(c.Request.Context(), int64(since))
	if err != nil {
		return noteError(err)
	}
	shared, err := h.sharedNotes(c.Request.Context())
	if err != nil {
		return noteError(err)
	}
	dbID, _ := ns.DatabaseID()
	resp := changesResponse{Notes: list, LatestSeq: int64(since), DatabaseID: dbID, Shared: shared}
	for _, n := range list {
		resp.LatestSeq = max(resp.LatestSeq, n.Seq)
	}
	c.JSON(http.StatusOK, resp)
	return nil
}

// restoreRequest is the POST /notes/:id/versions/:rev/restore body, which
// may be left out.
type restoreRequest struct {
	// BaseRevision works as in noteRequest.
	BaseRevision int64 `json:"base_revision"`
}

func versionRev(c *gin.Context) (int64, error) {
	rev, err := strconv.ParseInt(c.Param("rev"), 10, 64)
	if err != nil || rev < 1 {
		return 0, httperror.ReturnWithHTTPStatus(errors.New("invalid revision"), http.StatusBadRequest)
	}
	return rev, nil
}

// NoteVersions handles GET /notes/:id/versions: the kept versions, newest
// first, without bodies.
func (h *Handler) NoteVersions(c *gin.Context) error {
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	list, err := ns.NoteVersions(c.Request.Context(), id)
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, list)
	return nil
}

// NoteVersion handles GET /notes/:id/versions/:rev: one version with its body.
func (h *Handler) NoteVersion(c *gin.Context) error {
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	rev, err := versionRev(c)
	if err != nil {
		return err
	}
	v, err := ns.NoteVersion(c.Request.Context(), id, rev)
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, v)
	return nil
}

// RestoreVersion handles POST /notes/:id/versions/:rev/restore: the
// version's text becomes the note's again, as a new revision.
func (h *Handler) RestoreVersion(c *gin.Context) error {
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	rev, err := versionRev(c)
	if err != nil {
		return err
	}
	var req restoreRequest
	if err := bindJSON(c, &req); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	n, err := ns.RestoreVersion(c.Request.Context(), id, rev, req.BaseRevision)
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, n)
	return nil
}

// DeletedNotes handles GET /notes/deleted, most recently deleted first.
func (h *Handler) DeletedNotes(c *gin.Context) error {
	ns := h.store
	list, err := ns.DeletedNotes(c.Request.Context())
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, list)
	return nil
}

// UndeleteNote handles POST /notes/:id/undelete.
func (h *Handler) UndeleteNote(c *gin.Context) error {
	ns := h.store
	id, err := noteID(c)
	if err != nil {
		return err
	}
	n, err := ns.UndeleteNote(c.Request.Context(), id)
	if err != nil {
		return noteError(err)
	}
	c.JSON(http.StatusOK, n)
	return nil
}
