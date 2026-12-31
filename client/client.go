// Package client is a small Go client for the scribble server API. The CLI
// and the GUI both use it.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johansundell/scribble/news"
	"github.com/johansundell/scribble/notes"
)

// APILevel is the server API level this client is written for. The CLI and
// the GUI share it. Raise it with the server's when the client starts using
// what a new level adds (ADR 8).
const APILevel = 13

// Releases is the address of the releases, and ReleasesURL is where the
// latest one can be downloaded.
const (
	Releases    = "https://github.com/johansundell/scribble/releases"
	ReleasesURL = Releases + "/latest"
)

// DefaultURL is the server the clients use when SCRIBBLE_URL is unset.
const DefaultURL = "https://notes.sudde.net"

// ServerURL is SCRIBBLE_URL, or DefaultURL when it is unset or empty.
func ServerURL() string {
	if u := os.Getenv("SCRIBBLE_URL"); u != "" {
		return u
	}
	return DefaultURL
}

// SameServer reports whether a and b are the same server address, apart from
// a trailing /. A saved login is used only for the server it is for (#299).
func SameServer(a, b string) bool {
	return strings.TrimRight(a, "/") == strings.TrimRight(b, "/")
}

// Client talks to one scribble server.
type Client struct {
	BaseURL string // e.g. http://localhost:8080
	// Token is sent as the bearer token: an OAuth2 access token (#223:
	// the server takes no other). Set it before the first request; after
	// that use SetTokens.
	Token string
	// RefreshToken renews Token when it expires or is refused; "" when
	// Token is not to be renewed. Expiry is when Token expires and RefreshExpiry
	// when RefreshToken does; zero when unknown.
	RefreshToken  string
	Expiry        time.Time
	RefreshExpiry time.Time
	// ClientID is the OAuth2 client: ClientCLI or ClientGUI.
	ClientID string
	// TokensChanged, when set, is called with the new tokens after a
	// refresh, to save them. It must not call the client.
	TokensChanged func(Tokens)
	// SavedTokens, when set, reads the saved login again after the server
	// refused to renew this one: another process sharing it may have renewed
	// it (#268). It returns the zero Tokens when there is none to use. It
	// must not call the client.
	SavedTokens func() Tokens
	HTTP        *http.Client

	// Name, APILevel and Version are sent in X-Scribble-Client, so the
	// server can refuse clients that are too old. Name is "cli" or "gui";
	// APILevel 0 means the APILevel constant, and Version "" means "dev".
	Name     string
	APILevel int
	Version  string

	// authMu guards Token, RefreshToken, Expiry and RefreshExpiry once
	// requests start, and lets one request at a time refresh them.
	authMu sync.Mutex
	// waitedForSaved is set once the server refused the login in use and a
	// request waited the full savedWait for another to be saved (#273). New
	// tokens clear it. Guarded by authMu.
	waitedForSaved bool

	mu            sync.Mutex
	serverVersion string // X-Version of the last answer
	serverAPI     int    // X-Scribble-API of the last answer
}

// New returns a Client with a sensible timeout.
func New(baseURL, token string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Token:   token,
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
}

// Error is a non-2xx answer from the server. The server replies with the
// plain HTTP status text, so Message is short ("Not Found", ...).
type Error struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return fmt.Sprintf("server said %d %s", e.Status, e.Message) }

func hasStatus(err error, status int) bool {
	var e *Error
	return errors.As(err, &e) && e.Status == status
}

func IsNotFound(err error) bool     { return hasStatus(err, http.StatusNotFound) }
func IsTitleTaken(err error) bool   { return hasStatus(err, http.StatusConflict) }
func IsStale(err error) bool        { return hasStatus(err, http.StatusPreconditionFailed) }
func IsUnauthorized(err error) bool { return hasStatus(err, http.StatusUnauthorized) }

// IsSharingOff reports whether the server refused to share a note because
// its web app, which serves the links, is off (501).
func IsSharingOff(err error) bool { return hasStatus(err, http.StatusNotImplemented) }

// IsUpgradeRequired reports whether the server refused this client as too
// old for its API (426).
func IsUpgradeRequired(err error) bool { return hasStatus(err, http.StatusUpgradeRequired) }

// IsUnreachable reports whether err is a failure to get an answer from the
// server at all (no network, server down, timeout), rather than a refusal.
func IsUnreachable(err error) bool {
	var e *url.Error
	return errors.As(err, &e)
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, in, out any) error {
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.sendAuthed(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func notePath(id int64, suffix string) string {
	return "/notes/" + strconv.FormatInt(id, 10) + suffix
}

// List returns notes, newest first. A non-empty q searches titles and bodies.
func (c *Client) List(ctx context.Context, q string) ([]notes.Note, error) {
	return c.ListInProject(ctx, "", q)
}

// ListInProject is List narrowed to notes tagged #project ("#name" or
// "name"); an empty project lists every note.
func (c *Client) ListInProject(ctx context.Context, project, q string) ([]notes.Note, error) {
	var out []notes.Note
	query := url.Values{}
	if q != "" {
		query.Set("q", q)
	}
	if project != "" {
		query.Set("project", project)
	}
	return out, c.do(ctx, "GET", "/notes", query, nil, &out)
}

// Projects returns the #project names in use, lowercase and sorted.
func (c *Client) Projects(ctx context.Context) ([]string, error) {
	var out []string
	return out, c.do(ctx, "GET", "/projects", nil, nil, &out)
}

// ByTitle finds a note by exact (case-insensitive) title. It returns an
// *Error with Status 404 when there is none, so IsNotFound works.
func (c *Client) ByTitle(ctx context.Context, title string) (*notes.Note, error) {
	var out []notes.Note
	if err := c.do(ctx, "GET", "/notes", url.Values{"title": {title}}, nil, &out); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, &Error{Status: http.StatusNotFound, Message: "Not Found"}
	}
	return &out[0], nil
}

func (c *Client) Get(ctx context.Context, id int64) (*notes.Note, error) {
	var n notes.Note
	if err := c.do(ctx, "GET", notePath(id, ""), nil, nil, &n); err != nil {
		return nil, err
	}
	return &n, nil
}

// Create makes a new note; its title is the first line of body.
func (c *Client) Create(ctx context.Context, body string) (*notes.Note, error) {
	var n notes.Note
	err := c.do(ctx, "POST", "/notes", nil, map[string]any{"body": body}, &n)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// Update replaces a note's body. Pass the revision you edited from as
// baseRevision; if someone else saved since, IsStale(err) is true. Pass 0 to
// overwrite regardless.
func (c *Client) Update(ctx context.Context, id int64, body string, baseRevision int64) (*notes.Note, error) {
	var n notes.Note
	err := c.do(ctx, "PUT", notePath(id, ""), nil,
		map[string]any{"body": body, "base_revision": baseRevision}, &n)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (c *Client) Delete(ctx context.Context, id int64) error {
	return c.do(ctx, "DELETE", notePath(id, ""), nil, nil, nil)
}

// Backlinks returns the notes that contain a [[link]] to note id.
func (c *Client) Backlinks(ctx context.Context, id int64) ([]notes.Note, error) {
	var out []notes.Note
	return out, c.do(ctx, "GET", notePath(id, "/backlinks"), nil, nil, &out)
}

// Rename retitles a note and rewrites [[links]] to it in other notes.
func (c *Client) Rename(ctx context.Context, id int64, title string) (*notes.Note, error) {
	var n notes.Note
	err := c.do(ctx, "POST", notePath(id, "/rename"), nil, map[string]string{"title": title}, &n)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// Pin pins or unpins note id (#140) and returns it as the server now has it.
func (c *Client) Pin(ctx context.Context, id int64, pinned bool) (*notes.Note, error) {
	var n notes.Note
	if err := c.do(ctx, "POST", notePath(id, "/pin"), nil, map[string]bool{"pinned": pinned}, &n); err != nil {
		return nil, err
	}
	return &n, nil
}

// AutoLink turns bare mentions of other notes' titles in note id into
// [[links]] on the server (#240). It returns the note as the server now has
// it and how many mentions were linked; with none nothing was saved.
// baseRevision works as in Update. It needs server API level 9.
func (c *Client) AutoLink(ctx context.Context, id, baseRevision int64) (*notes.Note, int, error) {
	var out struct {
		Note   notes.Note `json:"note"`
		Linked int        `json:"linked"`
	}
	err := c.do(ctx, "POST", notePath(id, "/autolink"), nil,
		map[string]any{"base_revision": baseRevision}, &out)
	if err != nil {
		return nil, 0, err
	}
	return &out.Note, out.Linked, nil
}

// GetShare returns note id's live share link (#142), or the zero Share
// while it is private.
func (c *Client) GetShare(ctx context.Context, id int64) (notes.Share, error) {
	var sh notes.Share
	return sh, c.do(ctx, "GET", notePath(id, "/share"), nil, nil, &sh)
}

// shareRequest is the body of a share request: ttl is how long the link
// works, "1h", "1d", "7d", "30d" or "never" (#157), "" for never, and style
// the ID of the style a new link's pages are shown in (#323), "" for the
// default. With neither there is no body.
func shareRequest(ttl, style string) any {
	req := map[string]string{}
	if ttl != "" {
		req["ttl"] = ttl
	}
	if style != "" {
		req["style"] = style
	}
	if len(req) == 0 {
		return nil
	}
	return req
}

// ShareNote gives note id a public, read-only link for ttl, in style (see
// shareRequest), keeping its live one, and returns both of its links. The
// server refuses while its web app is off (see IsSharingOff).
func (c *Client) ShareNote(ctx context.Context, id int64, ttl, style string) (notes.Share, error) {
	var sh notes.Share
	return sh, c.do(ctx, "POST", notePath(id, "/share"), nil, shareRequest(ttl, style), &sh)
}

// UnshareNote revokes note id's public link.
func (c *Client) UnshareNote(ctx context.Context, id int64) error {
	return c.do(ctx, "DELETE", notePath(id, "/share"), nil, nil, nil)
}

// ShareEditNote gives note id an edit link (#195) for ttl, in style (see
// shareRequest), keeping its live one, and returns both of its links. It
// needs API level 8.
func (c *Client) ShareEditNote(ctx context.Context, id int64, ttl, style string) (notes.Share, error) {
	var sh notes.Share
	return sh, c.do(ctx, "POST", notePath(id, "/share/edit"), nil, shareRequest(ttl, style), &sh)
}

// UnshareEditNote revokes note id's edit link.
func (c *Client) UnshareEditNote(ctx context.Context, id int64) error {
	return c.do(ctx, "DELETE", notePath(id, "/share/edit"), nil, nil, nil)
}

// ChangeSet is the answer to Changes.
type ChangeSet struct {
	// Notes changed after the cursor; deleted ones have Deleted set.
	Notes []notes.Note `json:"notes"`
	// LatestSeq is the cursor to pass next time.
	LatestSeq int64 `json:"latest_seq"`
	// DatabaseID names the server's database (API level 6, #167). When it
	// differs from the one a copy was made from, the database was
	// replaced and the cursor and note IDs mean nothing any more. "" from
	// older servers.
	DatabaseID string `json:"database_id"`
	// Shared is every note with a working share link, whatever the cursor
	// (API level 11, #282). Empty while the server's web app is off.
	Shared []notes.ShareMarks `json:"shared"`
}

// Changes returns everything modified after sequence number since.
func (c *Client) Changes(ctx context.Context, since int64) (ChangeSet, error) {
	var cs ChangeSet
	err := c.do(ctx, "GET", "/changes", url.Values{"since": {strconv.FormatInt(since, 10)}}, nil, &cs)
	return cs, err
}

// Versions returns note id's kept versions, newest first, without bodies.
// It and the other history calls below need server API level 2.
func (c *Client) Versions(ctx context.Context, id int64) ([]notes.Version, error) {
	var out []notes.Version
	return out, c.do(ctx, "GET", notePath(id, "/versions"), nil, nil, &out)
}

// GetVersion returns note id's version at revision rev, with its body.
// IsNotFound(err) is true when that revision was not kept. (Version is
// taken: it is the client's own release.)
func (c *Client) GetVersion(ctx context.Context, id, rev int64) (*notes.Version, error) {
	var v notes.Version
	if err := c.do(ctx, "GET", notePath(id, "/versions/"+strconv.FormatInt(rev, 10)), nil, nil, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// Restore makes note id's version at rev its text again, as a new revision.
// baseRevision works as in Update; IsTitleTaken(err) is true when another
// note has the old title, or the note is deleted (Undelete it first).
func (c *Client) Restore(ctx context.Context, id, rev, baseRevision int64) (*notes.Note, error) {
	var n notes.Note
	err := c.do(ctx, "POST", notePath(id, "/versions/"+strconv.FormatInt(rev, 10)+"/restore"), nil,
		map[string]any{"base_revision": baseRevision}, &n)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// Deleted returns the deleted notes, most recently deleted first.
func (c *Client) Deleted(ctx context.Context) ([]notes.DeletedNote, error) {
	var out []notes.DeletedNote
	return out, c.do(ctx, "GET", "/notes/deleted", nil, nil, &out)
}

// Undelete brings deleted note id back with its last text. When a live note
// has its title, it comes back with " (revived)" after it. IsNotFound(err)
// is true when id is not a deleted note.
func (c *Client) Undelete(ctx context.Context, id int64) (*notes.Note, error) {
	var n notes.Note
	if err := c.do(ctx, "POST", notePath(id, "/undelete"), nil, nil, &n); err != nil {
		return nil, err
	}
	return &n, nil
}

// Export writes every note to w as the server's ZIP archive of Markdown
// files. It needs server API level 3.
func (c *Client) Export(ctx context.Context, w io.Writer) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.BaseURL+"/export", nil)
	if err != nil {
		return err
	}
	resp, err := c.sendAuthed(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, err = io.Copy(w, resp.Body)
	return err
}

// ImportResult is what an import did: Imported notes were created or
// overwritten, Skipped ones already existed (or had the same text).
type ImportResult struct {
	Imported int `json:"imported"`
	Skipped  int `json:"skipped"`
}

// Import uploads a ZIP archive of notes (as Export writes, or of .md, .txt
// and Tomboy .note files). Notes whose title exists are skipped, or with
// overwrite replaced. It needs server API level 3.
func (c *Client) Import(ctx context.Context, archive io.Reader, overwrite bool) (ImportResult, error) {
	var res ImportResult
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		err := mw.WriteField("overwrite", strconv.FormatBool(overwrite))
		if err == nil {
			var fw io.Writer
			if fw, err = mw.CreateFormFile("file", "notes.zip"); err == nil {
				if _, err = io.Copy(fw, archive); err == nil {
					err = mw.Close()
				}
			}
		}
		pw.CloseWithError(err)
	}()
	req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/import", pr)
	if err != nil {
		pr.Close()
		return res, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.sendAuthed(req)
	pr.Close() // ends the writer if the server answered before reading it all
	if err != nil {
		return res, err
	}
	defer resp.Body.Close()
	return res, json.NewDecoder(resp.Body).Decode(&res)
}

// UploadImage stores data, a PNG, JPEG, GIF or WebP file called name, on the
// server and returns its path, for a note to show it with ![…](<path>). It
// needs server API level 10.
func (c *Client) UploadImage(ctx context.Context, name string, data []byte) (string, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", name)
	if err == nil {
		_, err = fw.Write(data)
	}
	if err = errors.Join(err, mw.Close()); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/images", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.sendAuthed(req)
	if err != nil {
		// A refused image is answered with {"error": why}.
		var e *Error
		var refusal struct {
			Error string `json:"error"`
		}
		if errors.As(err, &e) && json.Unmarshal([]byte(e.Message), &refusal) == nil && refusal.Error != "" {
			e.Message = refusal.Error
		}
		return "", err
	}
	defer resp.Body.Close()
	var out struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	return out.URL, nil
}

// News returns the news that the server's instances share (#347), or nil when
// there is none. It and the two calls below need server API level 13, and
// the server refuses them with 501 while it has no news set up.
func (c *Client) News(ctx context.Context) (*news.Item, error) {
	var it news.Item
	if err := c.do(ctx, "GET", "/news", nil, nil, &it); err != nil {
		return nil, err
	}
	if it.Text == "" { // 204
		return nil, nil
	}
	return &it, nil
}

// SetNews replaces the news with text and returns it as the server saved it.
// The *Error of a refused text (400) says what is wrong with it.
func (c *Client) SetNews(ctx context.Context, text string) (*news.Item, error) {
	var it news.Item
	if err := c.do(ctx, "PUT", "/news", nil, map[string]string{"text": text}, &it); err != nil {
		return nil, err
	}
	return &it, nil
}

// ClearNews removes the news.
func (c *Client) ClearNews(ctx context.Context) error {
	return c.do(ctx, "DELETE", "/news", nil, nil, nil)
}

// sendAuthed sends req with the token and turns a non-2xx answer into an
// *Error. The caller closes the body of a 2xx answer. With a refresh token,
// an access token about to expire is renewed first, and a 401 renews it and
// sends req again, when its body can be sent again.
func (c *Client) sendAuthed(req *http.Request) (*http.Response, error) {
	token, err := c.bearer(req.Context())
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := c.send(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized && (req.Body == nil || req.GetBody != nil) {
		renewed, ok, err := c.renew(req.Context(), token)
		if err != nil {
			resp.Body.Close()
			return nil, err
		}
		if ok {
			resp.Body.Close()
			retry := req.Clone(req.Context())
			if req.GetBody != nil {
				if retry.Body, err = req.GetBody(); err != nil {
					return nil, err
				}
			}
			retry.Header.Set("Authorization", "Bearer "+renewed)
			if resp, err = c.send(retry); err != nil {
				return nil, err
			}
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		defer resp.Body.Close()
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, &Error{Status: resp.StatusCode, Message: strings.TrimSpace(string(msg))}
	}
	return resp, nil
}

// send adds X-Scribble-Client to req, sends it and notes the server's
// version and API level from the answer. A deadline of req's own takes the
// place of c.HTTP's timeout: an upload may need longer.
func (c *Client) send(req *http.Request) (*http.Response, error) {
	level, version := c.APILevel, c.Version
	if level == 0 {
		level = APILevel
	}
	if version == "" {
		version = "dev"
	}
	req.Header.Set("X-Scribble-Client", fmt.Sprintf("%s/%d %s", c.Name, level, version))
	hc := *c.HTTP
	if _, ok := req.Context().Deadline(); ok {
		hc.Timeout = 0
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	// An answer without the headers (a proxy's 502, say) keeps what we knew.
	if v := resp.Header.Get("X-Version"); v != "" {
		api, _ := strconv.Atoi(resp.Header.Get("X-Scribble-API"))
		c.mu.Lock()
		c.serverVersion, c.serverAPI = v, api
		c.mu.Unlock()
	}
	return resp, nil
}

// ServerVersion is the server's version and API level as of its last
// answer: "" and 0 before the first one.
func (c *Client) ServerVersion() (version string, api int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.serverVersion, c.serverAPI
}

// Health is what the server reports at /healthz.
type Health struct {
	Version string `json:"version"`
	API     int    `json:"api"`
	// Schema is the database schema version; 0 when the server has none.
	Schema int `json:"schema"`
}

// Health asks the server for its version and API level. It needs no token,
// and the server answers it whatever the client's level.
func (c *Client) Health(ctx context.Context) (Health, error) {
	var h Health
	req, err := http.NewRequestWithContext(ctx, "GET", c.BaseURL+"/healthz", nil)
	if err != nil {
		return h, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.send(req)
	if err != nil {
		return h, err
	}
	defer resp.Body.Close()
	// 503 means the server's storage is down; it still says who it is.
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusServiceUnavailable {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return h, &Error{Status: resp.StatusCode, Message: strings.TrimSpace(string(msg))}
	}
	return h, json.NewDecoder(resp.Body).Decode(&h)
}

// NewerRelease reports whether server is a newer release than own. Both are
// semver versions ("v1.2.3", the "v" optional); anything after the patch
// number is ignored. "dev" and versions that don't parse are never newer,
// nor older.
func NewerRelease(own, server string) bool {
	a, okA := parseVersion(own)
	b, okB := parseVersion(server)
	if !okA || !okB {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return b[i] > a[i]
		}
	}
	return false
}

var releaseTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

// IsRelease reports whether version is that of a release, such as "v1.2.3",
// and so also its tag: not "dev", "" or a build between two releases.
func IsRelease(version string) bool { return releaseTag.MatchString(version) }

func parseVersion(v string) ([3]int, bool) {
	var out [3]int
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}
