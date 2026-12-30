package main

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/johansundell/scribble/auth"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/notes"
)

// shareEnv is a server with the web app on, which serves share links, and
// one note, Ideas.
type shareEnv struct {
	t    *testing.T
	c    *client.Client
	note *notes.Note
}

func newShareEnv(t *testing.T) *shareEnv {
	t.Helper()
	a, err := auth.New(auth.Config{TOTPKey: []byte("abcdefghij0123456789"), Secret: []byte("0123456789abcdef0123456789abcdef"), SessionTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	c := client.New(startServer(t, "tok", os.DirFS("../.."), a), "tok")
	n, err := c.Create(context.Background(), "# Ideas\nbuild a boat")
	if err != nil {
		t.Fatal(err)
	}
	return &shareEnv{t: t, c: c, note: n}
}

// share runs sn share and returns what it prints on stdout and stderr.
func (e *shareEnv) share(args ...string) (stdout, stderr string) {
	e.t.Helper()
	var out, errOut bytes.Buffer
	if err := cmdShare(context.Background(), e.c, &out, &errOut, args); err != nil {
		e.t.Fatalf("sn share %q: %v", args, err)
	}
	return out.String(), errOut.String()
}

// links are the note's working links, as the server has them.
func (e *shareEnv) links() notes.Share {
	e.t.Helper()
	sh, err := e.c.GetShare(context.Background(), e.note.ID)
	if err != nil {
		e.t.Fatal(err)
	}
	return sh
}

// status is what the page at url answers without a login.
func (e *shareEnv) status(url string) int {
	e.t.Helper()
	resp, err := http.Get(strings.TrimSpace(url))
	if err != nil {
		e.t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

// wantExpiresIn fails unless at is about d from now, and stderr says so.
func (e *shareEnv) wantExpiresIn(at *time.Time, stderr string, d time.Duration) {
	e.t.Helper()
	if at == nil || time.Until(*at).Round(time.Minute) != d {
		e.t.Fatalf("the link expires %v, want in %v", at, d)
	}
	if want := "expires " + at.Local().Format("2006-01-02 15:04") + "\n"; !strings.HasPrefix(stderr, want) {
		e.t.Errorf("stderr %q, want %q first", stderr, want)
	}
}

func TestShare_ViewLink(t *testing.T) {
	e := newShareEnv(t)

	link, stderr := e.share("ideas")
	if want := e.links().URL + "\n"; link != want || want == "\n" {
		t.Fatalf("printed %q, want %q", link, want)
	}
	if stderr != "never expires\n" {
		t.Errorf("stderr %q, want never expires", stderr)
	}
	if got := e.status(link); got != http.StatusOK {
		t.Errorf("the link answers %d without a login, want 200", got)
	}

	// --expires changes only the expiry, before and after the title.
	again, stderr := e.share("Ideas", "--expires", "7d")
	if again != link {
		t.Errorf("--expires changed the link from %q to %q", link, again)
	}
	e.wantExpiresIn(e.links().ExpiresAt, stderr, 7*24*time.Hour)
	_, stderr = e.share("--expires=1h", "Ideas")
	e.wantExpiresIn(e.links().ExpiresAt, stderr, time.Hour)

	// Showing the link leaves its expiry.
	before := e.links()
	again, stderr = e.share("Ideas")
	if again != link {
		t.Errorf("sharing again printed %q, want %q", again, link)
	}
	e.wantExpiresIn(e.links().ExpiresAt, stderr, time.Hour)
	if after := e.links(); !after.ExpiresAt.Equal(*before.ExpiresAt) {
		t.Errorf("showing the link moved its expiry from %v to %v", before.ExpiresAt, after.ExpiresAt)
	}

	if _, stderr = e.share("Ideas", "--expires", "never"); stderr != "never expires\n" || e.links().ExpiresAt != nil {
		t.Errorf("--expires never: stderr %q, links %+v", stderr, e.links())
	}
	if sh := e.links(); sh.EditURL != "" {
		t.Errorf("the view link's commands made an edit link: %+v", sh)
	}

	out, stderr := e.share("Ideas", "--stop")
	if out != "" || stderr != "stopped the view link of \"Ideas\"\n" {
		t.Errorf("--stop printed %q, stderr %q", out, stderr)
	}
	if got := e.status(link); got != http.StatusNotFound {
		t.Errorf("the stopped link answers %d, want 404", got)
	}
	out, stderr = e.share("Ideas", "--stop")
	if out != "" || stderr != "\"Ideas\" has no working view link\n" {
		t.Errorf("--stop again printed %q, stderr %q", out, stderr)
	}
}

func TestShare_EditLink(t *testing.T) {
	e := newShareEnv(t)
	const warning = "anyone with the link can edit the note\n"

	link, stderr := e.share("Ideas", "--edit")
	sh := e.links()
	if link != sh.EditURL+"\n" || sh.EditURL == "" || sh.URL != "" {
		t.Fatalf("printed %q, links %+v; want only the edit link", link, sh)
	}
	e.wantExpiresIn(sh.EditExpiresAt, stderr, 24*time.Hour)
	if !strings.HasSuffix(stderr, "\n"+warning) {
		t.Errorf("stderr %q, want the warning last", stderr)
	}
	if got := e.status(link); got != http.StatusOK {
		t.Errorf("the edit link answers %d without a login, want 200", got)
	}

	// The view link has an expiry of its own, which --edit never changes.
	view, _ := e.share("Ideas", "--expires", "30d")
	viewExpires := *e.links().ExpiresAt
	again, stderr := e.share("--edit", "--expires", "1h", "Ideas")
	if again != link {
		t.Errorf("--expires changed the edit link from %q to %q", link, again)
	}
	e.wantExpiresIn(e.links().EditExpiresAt, stderr, time.Hour)
	before := *e.links().EditExpiresAt
	if again, _ = e.share("Ideas", "--edit"); again != link || !e.links().EditExpiresAt.Equal(before) {
		t.Errorf("showing the edit link changed it: %q, %+v", again, e.links())
	}

	out, stderr := e.share("Ideas", "--stop", "--edit")
	if out != "" || stderr != "stopped the edit link of \"Ideas\"\n" {
		t.Errorf("--stop --edit printed %q, stderr %q", out, stderr)
	}
	if got := e.status(link); got != http.StatusNotFound {
		t.Errorf("the stopped edit link answers %d, want 404", got)
	}
	if sh := e.links(); sh.EditURL != "" || sh.URL+"\n" != view || !sh.ExpiresAt.Equal(viewExpires) {
		t.Errorf("after --edit commands the links are %+v, want view link %q as it was", sh, view)
	}
	if _, stderr = e.share("Ideas", "--stop", "--edit"); stderr != "\"Ideas\" has no working edit link\n" {
		t.Errorf("--stop --edit again: stderr %q", stderr)
	}

	// And --stop leaves the edit link.
	link, _ = e.share("Ideas", "--edit")
	e.share("Ideas", "--stop")
	if sh := e.links(); sh.URL != "" || sh.EditURL+"\n" != link {
		t.Errorf("after --stop the links are %+v, want edit link %q", sh, link)
	}
}

// Wrong arguments are refused before anything changes.
func TestShare_Refused(t *testing.T) {
	e := newShareEnv(t)
	e.share("Ideas", "--expires", "7d")
	before := e.links()
	for name, tc := range map[string]struct {
		args []string
		want string
	}{
		"other expiry":     {[]string{"Ideas", "--expires", "2y"}, "1h, 1d, 7d, 30d or never"},
		"empty expiry":     {[]string{"Ideas", "--expires="}, "1h, 1d, 7d, 30d or never"},
		"stop and expires": {[]string{"Ideas", "--stop", "--expires", "1d"}, "usage: sn share"},
		"unknown flag":     {[]string{"Ideas", "--revoke"}, "usage: sn share"},
		"no title":         {nil, "usage: sn share"},
		"two titles":       {[]string{"Ideas", "Plans"}, "usage: sn share"},
		"no such note":     {[]string{"Plans"}, `no note titled "Plans"`},
	} {
		t.Run(name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			err := cmdShare(context.Background(), e.c, &out, &errOut, tc.args)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want %q in it", err, tc.want)
			}
			if out.Len() != 0 || errOut.Len() != 0 {
				t.Errorf("printed %q and %q", out.String(), errOut.String())
			}
			if after := e.links(); after.URL != before.URL || !after.ExpiresAt.Equal(*before.ExpiresAt) || after.EditURL != "" {
				t.Errorf("the links went from %+v to %+v", before, after)
			}
		})
	}
}

func TestShare_WebAppOff(t *testing.T) {
	c := newClient(t)
	if _, err := c.Create(context.Background(), "# Ideas"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"Ideas"}, {"Ideas", "--edit"}, {"Ideas", "--expires", "1d"}} {
		err := cmdShare(context.Background(), c, &bytes.Buffer{}, &bytes.Buffer{}, args)
		if err == nil || err.Error() != "sharing is not available on this server" {
			t.Errorf("sn share %q: %v", args, err)
		}
	}

	// The server shows no links now, but --stop still revokes one made
	// while the web app was on, so it doesn't come back with it.
	var deleted []string
	c.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodDelete {
			deleted = append(deleted, r.URL.Path)
		}
		return http.DefaultTransport.RoundTrip(r)
	})
	var info bytes.Buffer
	if err := cmdShare(context.Background(), c, &bytes.Buffer{}, &info, []string{"Ideas", "--stop"}); err != nil {
		t.Fatal(err)
	}
	if len(deleted) != 1 || !strings.HasSuffix(deleted[0], "/share") || info.String() != "\"Ideas\" has no working view link\n" {
		t.Errorf("--stop sent DELETE %q and said %q", deleted, info.String())
	}
}

// A title that starts with - goes after --, and stdout has only the link.
func TestShare_DashTitle(t *testing.T) {
	e := newShareEnv(t)
	t.Setenv("SCRIBBLE_URL", e.c.BaseURL)
	t.Setenv("SCRIBBLE_TOKEN", "tok")
	n, err := e.c.Create(context.Background(), "# --stop")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runWith(&out, []string{"share", "--", "--stop"}); err != nil {
		t.Fatal(err)
	}
	sh, err := e.c.GetShare(context.Background(), n.ID)
	if err != nil || sh.URL == "" || out.String() != sh.URL+"\n" {
		t.Errorf("printed %q, links %+v, %v", out.String(), sh, err)
	}
}
