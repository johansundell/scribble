package handlers

import (
	"errors"
	"html/template"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/httperror"
	"github.com/johansundell/scribble/logging"
	"github.com/johansundell/scribble/news"
)

// The news row under the logo (#347), shared by the instances on a server.

// msgNewsOff is the answer while NEWS_FILE is empty, and on a public demo. sn
// shows it as it is.
const msgNewsOff = "news is not set up on this server"

// WithNews turns on the news on b. A nil b leaves it off. l gets the errors
// of reading it for a page.
func WithNews(b *news.Board, l logging.Logger) Option {
	return func(h *Handler) { h.news, h.newsLog = b, logging.OrStd(l) }
}

// pageNews is the news for a web page, or nil. An error is only logged, so
// the news never breaks a page.
func (h *Handler) pageNews() *news.Item {
	if h.news == nil {
		return nil
	}
	it, err := h.news.Get()
	if err != nil {
		h.newsLog.Errorf("the page shows no news: %v", err)
		return nil
	}
	return it
}

// newsDate shows t's day in UTC, in a <time> that news.js shows in the
// reader's own time zone and language.
func newsDate(t time.Time) template.HTML {
	return timeElement(t, "2 Jan", "")
}

// newsOff answers 501 and reports true while there is no NEWS_FILE.
func (h *Handler) newsOff(c *gin.Context) bool {
	if h.news != nil {
		return false
	}
	c.String(http.StatusNotImplemented, msgNewsOff)
	return true
}

// GetNews handles GET /news: the news, or 204 when there is none.
func (h *Handler) GetNews(c *gin.Context) error {
	if h.newsOff(c) {
		return nil
	}
	it, err := h.news.Get()
	if err != nil {
		h.newsLog.Errorf("GET /news: %v", err)
		return httperror.ReturnWithHTTPStatus(err, http.StatusInternalServerError)
	}
	if it == nil {
		c.Status(http.StatusNoContent)
		return nil
	}
	c.JSON(http.StatusOK, it)
	return nil
}

// PutNews handles PUT /news, {"text": "…"}: it replaces the news and answers
// with it. The server sets the name and the time.
func (h *Handler) PutNews(c *gin.Context) error {
	if h.newsOff(c) {
		return nil
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	it, err := h.news.Post(req.Text)
	if errors.Is(err, news.ErrText) {
		c.String(http.StatusBadRequest, err.Error())
		return nil
	}
	if err != nil {
		h.newsLog.Errorf("PUT /news: %v", err)
		return httperror.ReturnWithHTTPStatus(err, http.StatusInternalServerError)
	}
	c.JSON(http.StatusOK, it)
	return nil
}

// DeleteNews handles DELETE /news: it removes the news, if there is any.
func (h *Handler) DeleteNews(c *gin.Context) error {
	if h.newsOff(c) {
		return nil
	}
	if err := h.news.Clear(); err != nil {
		h.newsLog.Errorf("DELETE /news: %v", err)
		return httperror.ReturnWithHTTPStatus(err, http.StatusInternalServerError)
	}
	c.Status(http.StatusNoContent)
	return nil
}
