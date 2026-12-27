package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/httperror"
	"github.com/johansundell/scribble/store"
)

// Ticking a task on the note page and on an edit link's page (#329). tasks.js
// posts which task, its wanted state and the page's revision. The answer is
// the page itself, from which tasks.js takes the new revision, or the whole
// note when it had changed.

const msgTaskStale = "This note was changed elsewhere, so the task wasn't saved. This is the latest version; try again."

// TickPath is where the page of note id posts a tick.
func TickPath(id int64) string {
	return NotePath(id) + "/task"
}

// tickForm is the posted tick: the task's index in notes.Tasks, whether it
// is to be done, and the revision of the page.
func tickForm(c *gin.Context) (task int, done bool, rev int64, err error) {
	task, taskErr := strconv.Atoi(c.PostForm("task"))
	done, doneErr := strconv.ParseBool(c.PostForm("done"))
	rev, revErr := strconv.ParseInt(c.PostForm("revision"), 10, 64)
	if err := errors.Join(taskErr, doneErr, revErr); err != nil {
		return 0, false, 0, httperror.ReturnWithHTTPStatus(err, http.StatusBadRequest)
	}
	return task, done, rev, nil
}

// AppTick ticks or unticks a task of note :id and shows the note. On another
// revision it saves nothing and shows the latest version, with 412.
func (h *Handler) AppTick(c *gin.Context) error {
	task, done, rev, err := tickForm(c)
	if err != nil {
		return err
	}
	p, ns, n, err := h.webNote(c)
	if err != nil || n == nil {
		return err
	}
	ctx := c.Request.Context()
	status := http.StatusOK
	ticked, err := ns.TickNote(ctx, n.ID, task, done, rev)
	if errors.Is(err, store.ErrStaleRevision) {
		status, p.TaskError = http.StatusPreconditionFailed, msgTaskStale
		ticked, err = ns.GetNote(ctx, n.ID)
	}
	if err != nil {
		return noteError(err)
	}
	return h.renderNote(c, status, p, ns, ticked)
}

// EditSharedTick is AppTick behind an edit link. A link that stopped working
// saves nothing and answers with the bare status.
func (h *Handler) EditSharedTick(c *gin.Context) error {
	ns, _, sh, err := h.editLinkNote(c)
	if err != nil {
		return err
	}
	task, done, rev, err := tickForm(c)
	if err != nil {
		return err
	}
	ctx := c.Request.Context()
	status, msg := http.StatusOK, ""
	ticked, err := ns.TickEditSharedNote(ctx, sh.Token, task, done, rev)
	if errors.Is(err, store.ErrStaleRevision) {
		status, msg = http.StatusPreconditionFailed, msgTaskStale
		ticked, sh, err = ns.GetEditSharedNote(ctx, sh.Token)
	}
	if err != nil {
		return noteError(err)
	}
	return h.renderEditShared(c, status, ticked, sh, msg)
}
