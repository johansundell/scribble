package handlers

import (
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/auth"
	"github.com/johansundell/scribble/httperror"
	"github.com/johansundell/scribble/news"
	"github.com/johansundell/scribble/notes"
	"github.com/johansundell/scribble/store"
	"github.com/johansundell/scribble/styles"
)

// The web app at the root (ADR 4, ADR 5, ADR 13, #92). The router only
// registers these routes when WEB_TOTP_SECRET is set, and checks the
// session before App. Its note pages are under /note, as /notes is the JSON
// API.

// AppHome is where a login lands, LoginPath the login screen and LogoutPath
// where Log out posts.
const (
	AppHome    = "/"
	LoginPath  = "/login"
	LogoutPath = "/logout"
	// NotePrefix starts a note's pages and TitlePrefix the open-by-title
	// page.
	NotePrefix  = "/note/"
	TitlePrefix = "/title/"
)

// LoginTo is the login screen, going on to next after login. The slashes in
// next are left as they are, for readability.
func LoginTo(next string) string {
	return LoginPath + "?next=" + strings.ReplaceAll(url.QueryEscape(next), "%2F", "/")
}

// NotePath is the web app page of the note with id.
func NotePath(id int64) string {
	return NotePrefix + strconv.FormatInt(id, 10)
}

// TitlePath is the web app page that opens the note titled title. Dots are
// escaped too, so a browser never reads "." or ".." as a path step.
func TitlePath(title string) string {
	return TitlePrefix + strings.ReplaceAll(url.PathEscape(title), ".", "%2E")
}

// ProjectPath is the list of the notes tagged #project.
func ProjectPath(project string) string {
	return AppHome + "?project=" + url.QueryEscape(notes.NormalizeProject(project))
}

const (
	msgWrongCode    = "Wrong code"
	msgRateLimited  = "Too many wrong codes from this address. Try again later."
	msgLocked       = "Web login is locked after too many wrong codes. Restart the service (or wait 24 hours) to unlock it."
	msgNoteNotFound = "Note not found"
)

var errWebNotConfigured = errors.New("web login is not configured")

// webPage is the data every web app page gets.
type webPage struct {
	Title    string
	Version  string
	LoggedIn bool
	Alert    *auth.LoginAlert
	// News is the row under the logo (#347); renderWeb sets it.
	News *news.Item
	// Push is the page's reminder data (#361), nil when reminders are off;
	// renderWeb sets it.
	Push *pushPage
	// Login and setup pages only. Hint is WEB_LOGIN_HINT (#168) or
	// WEB_SETUP_HINT (#220).
	Error string
	Next  string
	Hint  string
	// Setup page only: the secret, once the token is right. The login
	// screen of a public demo (#175) shows it too.
	Setup *totpSetup
	// Notes pages only. Note is the open one, if any; Message replaces it
	// when there is nothing to show.
	Notes []notes.Note
	// Shared is which listed notes have a working view or edit link, for
	// the list's badges (#208).
	Shared map[int64]notes.ShareMarks
	// Reminded is which listed notes have an unsent reminder (#361).
	Reminded map[int64]bool
	// Repeating is the open note's repeating reminders (#363).
	Repeating []reminderRow
	Note      *notes.Note
	NoteHTML  template.HTML
	Backlinks []notes.Note
	Message   string
	// Notice is a line above the open note, such as what Auto-link did
	// (#239), or above the shared links or the deleted notes.
	Notice *notice
	// TaskError is why a tick on the open note wasn't saved (#329).
	TaskError string
	// Edit is the editor, Rename and Delete their forms, Share the share
	// pane and Remind the reminders pane, shown in place of the note.
	Edit   *noteEditor
	Rename *noteForm
	Delete *noteForm
	Share  *shareForm
	Remind *remindForm
	// SharedLinks is the Shared links page (#324).
	SharedLinks *sharedLinks
	// Deleted is the Deleted notes page (#344).
	Deleted *deletedNotes
	// History is the note's history pane (#110), and Meta the note view's
	// line about its revision.
	History *historyView
	Meta    *noteMeta
	// The list's filter: Query searches titles and bodies, and Project (a
	// name, without '#') keeps the notes tagged with it. Projects are the
	// ones to choose from.
	Query    string
	Project  string
	Projects []string
}

// Filter is the list's filter as a query string ("?project=…&q=…"), or ""
// with none. Links and redirects carry it, so the filter stays as the user
// moves around.
func (p webPage) Filter() string {
	v := p.filterValues()
	if len(v) == 0 {
		return ""
	}
	return "?" + v.Encode()
}

// filterValues is the list's filter as query values.
func (p webPage) filterValues() url.Values {
	v := url.Values{}
	if p.Query != "" {
		v.Set("q", p.Query)
	}
	if p.Project != "" {
		v.Set("project", p.Project)
	}
	return v
}

// NotePane reports whether the page is about a note (or says why there is
// none) or lists the shared links or the deleted notes, so that phones show
// it in place of the list (#65).
func (p webPage) NotePane() bool {
	return p.Note != nil || p.Edit != nil || p.Rename != nil || p.Delete != nil || p.Share != nil || p.Remind != nil || p.SharedLinks != nil || p.Deleted != nil || p.History != nil || p.Message != ""
}

// Filtered reports whether the list is filtered.
func (p webPage) Filtered() bool {
	return p.Query != "" || p.Project != ""
}

// LoginPage shows the login screen, for an authenticator code, or sends someone with a valid
// session on to next or the app.
func (h *Handler) LoginPage(c *gin.Context) error {
	if h.auth == nil {
		return httperror.ReturnWithHTTPStatus(errWebNotConfigured, http.StatusInternalServerError)
	}
	if h.auth.Session(c.Request) {
		c.Redirect(http.StatusSeeOther, SafeNext(c.Query("next")))
		return nil
	}
	msg := ""
	if h.auth.Locked() {
		msg = msgLocked
	}
	return h.renderLogin(c, http.StatusOK, msg)
}

// Login checks the posted authenticator code. The right one starts a session and goes to
// next (a web app page) or AppHome; a wrong one shows the screen again.
func (h *Handler) Login(c *gin.Context) error {
	if h.auth == nil {
		return httperror.ReturnWithHTTPStatus(errWebNotConfigured, http.StatusInternalServerError)
	}
	err := h.auth.Login(c.ClientIP(), postedCode(c))
	switch {
	case errors.Is(err, auth.ErrLocked):
		return h.renderLogin(c, http.StatusTooManyRequests, msgLocked)
	case errors.Is(err, auth.ErrRateLimited):
		return h.renderLogin(c, http.StatusTooManyRequests, msgRateLimited)
	case errors.Is(err, auth.ErrInvalidCode):
		return h.renderLogin(c, http.StatusUnauthorized, msgWrongCode)
	case err != nil:
		return httperror.ReturnWithHTTPStatus(err, http.StatusInternalServerError)
	}
	h.auth.StartSession(c.Writer)
	c.Redirect(http.StatusSeeOther, SafeNext(c.PostForm("next")))
	return nil
}

// postedCode is the posted authenticator code without its whitespace, so a
// code pasted as "123 456" works. It is laxer than the field's pattern, which
// allows one space in the middle: a request from outside the page may pad it.
func postedCode(c *gin.Context) string {
	return strings.Join(strings.Fields(c.PostForm("code")), "")
}

// Logout ends the session on this device, and turns off its notifications
// (#361). It needs no session: logging out twice, or after expiry, does no
// harm.
func (h *Handler) Logout(c *gin.Context) error {
	if h.auth == nil {
		return httperror.ReturnWithHTTPStatus(errWebNotConfigured, http.StatusInternalServerError)
	}
	h.auth.EndSession(c.Writer)
	if err := h.forgetDevice(c); err != nil {
		return err
	}
	c.Redirect(http.StatusSeeOther, LoginPath)
	return nil
}

// App lists the notes, with none open.
func (h *Handler) App(c *gin.Context) error {
	p, _, err := h.notesPage(c)
	if err != nil {
		return err
	}
	return h.renderNotes(c, http.StatusOK, p)
}

// AppNote shows the list and the note with id :id, rendered as Markdown,
// with the notes that link to it.
func (h *Handler) AppNote(c *gin.Context) error {
	p, ns, n, err := h.webNote(c)
	if err != nil || n == nil {
		return err
	}
	p.Notice = linkedNotice(c)
	if c.Query("undeleted") != "" {
		if p.Notice, err = undeletedNotice(c.Request.Context(), ns, n); err != nil {
			return err
		}
	}
	return h.renderNote(c, http.StatusOK, p, ns, n)
}

// notice is a line above the open note; Error marks one about a failure.
type notice struct {
	Text  string
	Error bool
}

// renderNote shows the list and note n, rendered as Markdown, with the
// notes that link to it.
func (h *Handler) renderNote(c *gin.Context, status int, p webPage, ns store.NoteStore, n *notes.Note) error {
	var err error
	ctx := c.Request.Context()
	if p.Backlinks, err = ns.NoteBacklinks(ctx, n.ID); err != nil {
		return noteError(err)
	}
	if p.NoteHTML, err = renderNoteBody(ctx, ns, n.Body); err != nil {
		return err
	}
	versions, err := ns.NoteVersions(ctx, n.ID)
	if err != nil {
		return noteError(err)
	}
	if p.Repeating, err = h.noteRepeating(ctx, n.ID, p.Filter()); err != nil {
		return err
	}
	p.Title, p.Note, p.Meta = n.Title, n, noteMetaOf(n, versions)
	return h.renderNotes(c, status, p)
}

// renderNoteBody renders body as the note view shows it, looking up in ns
// which [[links]] go to a note.
func renderNoteBody(ctx context.Context, ns store.NoteStore, body string) (template.HTML, error) {
	var lookupErr error
	exists := func(title string) bool {
		_, err := ns.GetNoteByTitle(ctx, title)
		if err != nil && !errors.Is(err, store.ErrNoteNotFound) {
			lookupErr = err
		}
		return err == nil
	}
	out, err := renderNote(body, exists)
	if err != nil {
		return "", httperror.ReturnWithHTTPStatus(err, http.StatusInternalServerError)
	}
	if lookupErr != nil {
		return "", noteError(lookupErr)
	}
	return out, nil
}

// AppTitle opens the note titled :title (ignoring case), which is where
// [[links]] go. When there is none it opens the new-note editor with that
// title; the note is only created when it is saved.
func (h *Handler) AppTitle(c *gin.Context) error {
	p, ns, err := h.notesPage(c)
	if err != nil {
		return err
	}
	title := strings.TrimPrefix(c.Param("title"), "/")
	n, err := ns.GetNoteByTitle(c.Request.Context(), title)
	if errors.Is(err, store.ErrNoteNotFound) {
		ed := newNoteEditor()
		ed.Body = "# " + title + "\n"
		return h.renderEditor(c, http.StatusOK, p, "New note", ed)
	}
	if err != nil {
		return noteError(err)
	}
	c.Redirect(http.StatusSeeOther, NotePath(n.ID))
	return nil
}

// notesPage is the data for a page with the note list, filtered by ?q= and
// ?project=, and the store. A project that isn't a #project name is
// ignored.
func (h *Handler) notesPage(c *gin.Context) (webPage, store.NoteStore, error) {
	if h.auth == nil {
		return webPage{}, nil, httperror.ReturnWithHTTPStatus(errWebNotConfigured, http.StatusInternalServerError)
	}
	ns := h.store
	ctx := c.Request.Context()
	p := h.appPage("Notes")
	var err error
	p.Query = strings.TrimSpace(c.Query("q"))
	if projectTag(c.Query("project")) != "" {
		p.Project = notes.NormalizeProject(c.Query("project"))
	}
	if p.Notes, err = ns.ListNotes(ctx, p.Query, p.Project); err != nil {
		return webPage{}, nil, noteError(err)
	}
	if p.Shared, err = ns.SharedNotes(ctx); err != nil {
		return webPage{}, nil, noteError(err)
	}
	if h.pushKey != "" {
		if p.Reminded, err = h.store.RemindedNotes(ctx); err != nil {
			return webPage{}, nil, noteError(err)
		}
	}
	if p.Projects, err = ns.Projects(ctx); err != nil {
		return webPage{}, nil, noteError(err)
	}
	if p.Project != "" && !slices.Contains(p.Projects, p.Project) {
		// No note has it any more; still show it as the one chosen.
		p.Projects = append(p.Projects, p.Project)
		slices.Sort(p.Projects)
	}
	return p, ns, nil
}

// notesMessage shows msg, with 404, where the note would be.
func (h *Handler) notesMessage(c *gin.Context, p webPage, msg string) error {
	p.Message = msg
	return h.renderNotes(c, http.StatusNotFound, p)
}

func (h *Handler) renderNotes(c *gin.Context, status int, p webPage) error {
	return h.renderWeb(c, status, "app_home.html", p)
}

// appPage is the data for a page behind the login, with the Login Alert when
// it has triggered.
func (h *Handler) appPage(title string) webPage {
	p := webPage{Title: title, Version: h.versionOfService, LoggedIn: true}
	if alert, ok := h.auth.LoginAlert(); ok {
		p.Alert = &alert
	}
	return p
}

func (h *Handler) renderLogin(c *gin.Context, status int, msg string) error {
	next := c.PostForm("next")
	if next == "" {
		next = c.Query("next")
	}
	p := webPage{
		Title:   "Log in",
		Version: h.versionOfService,
		Error:   msg,
		Next:    SafeNext(next),
		Hint:    h.loginHint,
	}
	if h.publicDemo {
		var err error
		if p.Setup, err = h.totpKey(c); err != nil {
			return err
		}
	}
	return h.renderWeb(c, status, "login.html", p)
}

// RepoURL is Scribble's source repository, linked from the web footer (#206).
const RepoURL = "https://github.com/johansundell/scribble"

// webFuncs are the functions web templates may call.
var webFuncs = template.FuncMap{
	"repoURL":           func() string { return RepoURL },
	"notePath":          NotePath,
	"editPath":          EditPath,
	"renamePath":        RenamePath,
	"deletePath":        DeletePath,
	"sharePath":         SharePath,
	"remindPath":        RemindPath,
	"pinPath":           PinPath,
	"autolinkPath":      AutoLinkPath,
	"tickPath":          TickPath,
	"historyPath":       HistoryPath,
	"deleteQuestion":    deleteQuestion,
	"stopQuestion":      stopQuestion,
	"restoreQuestion":   restoreQuestion,
	"timeTag":           timeTag,
	"nextTag":           nextTag,
	"doneTag":           doneTag,
	"newsDate":          newsDate,
	"authenticatorApps": func() []authenticatorApp { return authenticatorApps },
	"webStyles":         func() []styles.Style { return styles.All },
	"styleIDs":          styles.IDs,
}

// authenticatorApp is an authenticator app and its store pages, which the
// public demo's login screen and the setup page link to (#231). The URLs
// have no locale, so each store picks the visitor's region.
type authenticatorApp struct{ Name, Play, AppStore string }

var authenticatorApps = []authenticatorApp{
	{
		Name:     "Google Authenticator",
		Play:     "https://play.google.com/store/apps/details?id=com.google.android.apps.authenticator2",
		AppStore: "https://apps.apple.com/app/google-authenticator/id388497605",
	},
	{
		Name:     "Microsoft Authenticator",
		Play:     "https://play.google.com/store/apps/details?id=com.azure.authenticator",
		AppStore: "https://apps.apple.com/app/microsoft-authenticator/id983156458",
	},
}

// timeTag shows t in UTC, in a <time> that note.js shows in the reader's
// own time zone and language.
func timeTag(t time.Time) template.HTML {
	return timeElement(t, "2006-01-02 15:04 UTC", "")
}

// timeElement is a <time> that shows t in UTC in layout. attrs is HTML for
// more attributes, with a space before each.
func timeElement(t time.Time, layout, attrs string) template.HTML {
	t = t.UTC()
	return template.HTML(`<time datetime="` + t.Format(time.RFC3339) + `"` + attrs + `>` + t.Format(layout) + `</time>`)
}

// renderWeb renders tmplFile inside the app layout. Web pages use
// html/template, so note text and form values are escaped. Only pages behind
// the login get the news and the reminder data.
func (h *Handler) renderWeb(c *gin.Context, status int, tmplFile string, data webPage) error {
	if data.LoggedIn {
		data.News = h.pageNews()
		var err error
		if data.Push, err = h.pushData(c); err != nil {
			return err
		}
	}
	tmpl, err := template.New(tmplFile).Funcs(webFuncs).ParseFS(h.templates, "tmpl/"+tmplFile, "tmpl/app.html", "tmpl/look.html", "tmpl/brand.html", "tmpl/authenticator_apps.html", "tmpl/editor.html", "tmpl/md_help.html")
	if err != nil {
		return httperror.ReturnWithHTTPStatus(err, http.StatusInternalServerError)
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(status)
	if err := tmpl.ExecuteTemplate(c.Writer, "app", data); err != nil {
		return httperror.ReturnWithHTTPStatus(err, http.StatusInternalServerError)
	}
	return nil
}

// SafeNext returns next when it is a plain path to a web app page, and
// AppHome otherwise, so the login can't send anyone to another site, or to
// the API, health check, shares or assets on this one (#95).
func SafeNext(next string) string {
	if strings.Contains(next, `\`) {
		return AppHome
	}
	u, err := url.Parse(next)
	if err != nil || u.Scheme != "" || u.Host != "" || u.Opaque != "" {
		return AppHome
	}
	if !strings.HasPrefix(u.Path, "/") {
		return AppHome
	}
	// Only a clean path: "/note/../x" is not where it seems to go.
	if u.Path != "/" && path.Clean(u.Path) != strings.TrimSuffix(u.Path, "/") {
		return AppHome
	}
	if !isAppPage(u.Path) {
		return AppHome
	}
	return next
}

// isAppPage reports whether p is a web app page: the list, the new-note
// editor, the shared links, the deleted notes, or a page under a note or title.
func isAppPage(p string) bool {
	switch p {
	case AppHome, NewPath, SharedLinksPath, DeletedPath:
		return true
	}
	for _, prefix := range []string{NotePrefix, TitlePrefix} {
		if len(p) > len(prefix) && strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}
