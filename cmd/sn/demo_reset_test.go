package main

import (
	"context"
	"encoding/base32"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/auth"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/handlers"
	"github.com/johansundell/scribble/notes"
	"github.com/johansundell/scribble/oauth"
	"github.com/johansundell/scribble/router"
	"github.com/johansundell/scribble/router/routertest"
	"github.com/johansundell/scribble/store"
)

// demoCheckToken is the access token the test reads the demo's notes with.
const demoCheckToken = "check"

// anyTokens accepts an access token that one of its validators accepts.
type anyTokens []router.TokenValidator

func (a anyTokens) ValidAccessToken(ctx context.Context, access string) bool {
	for _, v := range a {
		if v.ValidAccessToken(ctx, access) {
			return true
		}
	}
	return false
}

// newDemoServerURL starts a server with OAuth2 login on loginKey, as the
// demo has, that also takes demoCheckToken, and returns its address.
func newDemoServerURL(t *testing.T) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	s, err := store.NewSQLite(filepath.Join(t.TempDir(), "demo.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	a, err := auth.New(auth.Config{TOTPKey: loginKey, Secret: []byte(strings.Repeat("k", 32)), SessionTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	o, err := oauth.New(oauth.Config{Auth: a, Tokens: s})
	if err != nil {
		t.Fatal(err)
	}
	h, err := handlers.NewHandler(s, false, fstest.MapFS{}, "test", "dev")
	if err != nil {
		t.Fatal(err)
	}
	r, err := router.NewRouter(router.Config{
		Handler: h, OAuth: o, Tokens: anyTokens{o, routertest.Token(demoCheckToken)},
		LogSink: discardSink{}, Assets: fstest.MapFS{}, Version: "dev",
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv.URL
}

// The demo server's nightly reset (#161), against a real server, with a
// systemctl that only writes down what it was asked to do, an oathtool that
// prints a code for the demo's secret, and this test binary as sn. sn logs
// in with that code (#223).
func TestDemoReset(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the reset script runs on the Linux VPS")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	script, err := filepath.Abs("../../scripts/demo-reset.sh")
	if err != nil {
		t.Fatal(err)
	}
	notesDir, err := filepath.Abs("../../demo/notes")
	if err != nil {
		t.Fatal(err)
	}
	sn, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	url := newDemoServerURL(t)
	dir := t.TempDir()
	for _, f := range []string{"scribble-server.db", "scribble-server.db-wal", "scribble-server.db-shm"} {
		writeFile(t, filepath.Join(dir, f), "visitors' notes")
	}
	// As in docs/demo.md: quoted, and spaced out the way some apps show it.
	secret := base32.StdEncoding.EncodeToString(loginKey)
	writeFile(t, filepath.Join(dir, ".env"), "PORT=127.0.0.1:8083\nWEB_TOTP_SECRET=\""+secret[:16]+" "+secret[16:]+"\"\n")
	bin := t.TempDir()
	calls := filepath.Join(t.TempDir(), "systemctl.log")
	writeFile(t, filepath.Join(bin, "systemctl"), "#!/bin/sh\necho \"$*\" >> '"+calls+"'\n")
	writeFile(t, filepath.Join(bin, "oathtool"), "#!/bin/sh\n[ \"$*\" = '--totp -b "+secret+"' ] || { echo \"oathtool $*\" >&2; exit 1; }\necho "+auth.Code(loginKey, time.Now())+"\n")
	for _, f := range []string{"systemctl", "oathtool"} {
		if err := os.Chmod(filepath.Join(bin, f), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.Command("bash", script)
	cmd.Env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"SN_TEST_AS_SN=1",
		"DIR="+dir,
		"NOTES="+notesDir,
		"SN="+sn,
		"SCRIBBLE_URL="+url,
		"SCRIBBLE_TOKEN=stale", // the script must not use it
		"WEB_TOTP_SECRET=",     // read from .env
		"HEALTH_URL="+url+"/healthz",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("demo-reset.sh: %v\n%s", err, out)
	}

	// The service was stopped before its database went, and started again.
	got, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	if want := "stop scribble-demo\nstart scribble-demo\n"; string(got) != want {
		t.Errorf("systemctl was called with %q, want %q", got, want)
	}
	left, _ := filepath.Glob(filepath.Join(dir, "scribble-server.db*"))
	if len(left) != 0 {
		t.Errorf("database files left behind: %v", left)
	}

	// Every sample note is on the server, and they show what scribble does.
	ctx := context.Background()
	c := client.New(url, demoCheckToken)
	list, err := c.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(notesDir, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 || len(list) != len(files) {
		t.Fatalf("%d notes on the server, want one per file in demo/notes (%d)", len(list), len(files))
	}
	titles := map[string]bool{}
	var allTitles []string // for notes.AutoLink
	for _, n := range list {
		titles[strings.ToLower(n.Title)] = true
		allTitles = append(allTitles, n.Title)
	}
	var pinned, code, links int
	projects := map[string]bool{}
	for _, n := range list {
		if n.Pinned {
			pinned++
		}
		for _, p := range notes.Projects(n.Body) {
			projects[strings.ToLower(p)] = true
		}
		if strings.Contains(n.Body, "\n```") {
			code++
		}
		for _, l := range notes.Links(n.Body) {
			links++
			if !titles[strings.ToLower(l)] {
				t.Errorf("%q links to [[%s]], which is not a demo note", n.Title, l)
			}
		}
	}
	if pinned != 1 || len(projects) < 3 || code == 0 || links == 0 {
		t.Errorf("pinned %d (want 1), #projects %d (want at least 3), with code blocks %d, [[links]] %d; want some of each",
			pinned, len(projects), code, links)
	}

	// "Ideas" names other notes in plain text, for sn autolink to link.
	ideas, err := c.ByTitle(ctx, "Ideas")
	if err != nil {
		t.Fatal(err)
	}
	if _, n := notes.AutoLink(ideas.Body, allTitles); n < 3 {
		t.Errorf("sn autolink Ideas would link %d mention(s), want at least 3", n)
	}

	// The reset leaves one note in the deleted list, to undelete.
	deleted, err := c.Deleted(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(deleted) != 1 || deleted[0].Title != "Old todo" {
		t.Errorf("deleted notes: %+v, want just \"Old todo\"", deleted)
	}

	// The reset gave some notes a history.
	var history int
	for _, n := range list {
		vs, err := c.Versions(ctx, n.ID)
		if err != nil {
			t.Fatal(err)
		}
		if len(vs) > 1 {
			history++
		}
	}
	if history < 2 {
		t.Errorf("%d notes have more than one version, want at least 2", history)
	}
}
