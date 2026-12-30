package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johansundell/scribble/handlers"
	"github.com/johansundell/scribble/news"
)

// sn news sets, shows and removes the news on one instance, and another one
// with the same file follows.
func TestNews(t *testing.T) {
	t.Setenv("SCRIBBLE_TOKEN", "tok")
	path := filepath.Join(t.TempDir(), "news")
	johan := newServerURL(t, "tok", handlers.WithNews(news.NewBoard(path, "Johan"), nil))
	isabel := newServerURL(t, "tok", handlers.WithNews(news.NewBoard(path, ""), nil))
	sn := func(url string, args ...string) (string, error) {
		t.Helper()
		t.Setenv("SCRIBBLE_URL", url)
		var out bytes.Buffer
		err := runWith(&out, append([]string{"news"}, args...))
		return out.String(), err
	}
	want := func(url, want string, args ...string) {
		t.Helper()
		if got, err := sn(url, args...); err != nil || got != want {
			t.Errorf("sn news %q printed %q, %v; want %q", args, got, err, want)
		}
	}

	want(isabel, "no news\n")
	out, err := sn(johan, "Pizza", "on Friday")
	line, date, ok := strings.Cut(out, " · Johan, ")
	if err != nil || !ok || line != "Pizza on Friday" {
		t.Fatalf("set: %q, %v", out, err)
	}
	if at, err := time.ParseInLocation("2006-01-02 15:04\n", date, time.Local); err != nil || time.Since(at) > 2*time.Minute {
		t.Errorf("set: the date is %q", date)
	}
	want(isabel, out)

	// After --, the text may be a flag.
	if out, err := sn(isabel, "--", "--clear"); err != nil || !strings.HasPrefix(out, "--clear · 2") {
		t.Errorf("sn news -- --clear: %q, %v", out, err)
	}
	for _, args := range [][]string{{""}, {"a\nb"}} {
		if _, err := sn(johan, args...); err == nil || err.Error() != news.ErrText.Error() {
			t.Errorf("sn news %q: %v, want %v", args, err, news.ErrText)
		}
	}
	if _, err := sn(johan, "--clear", "text"); err == nil || !strings.HasPrefix(err.Error(), "usage: ") {
		t.Errorf("sn news --clear text: %v, want the usage", err)
	}

	want(isabel, "removed the news\n", "--clear")
	want(johan, "no news\n")
}

func TestNewsIsNotSetUp(t *testing.T) {
	t.Setenv("SCRIBBLE_TOKEN", "tok")
	t.Setenv("SCRIBBLE_URL", newServerURL(t, "tok"))
	for _, args := range [][]string{{"news"}, {"news", "x"}, {"news", "--clear"}} {
		if err := runWith(&bytes.Buffer{}, args); err == nil || !strings.HasPrefix(err.Error(), "news is not set up on this server") {
			t.Errorf("sn %q: %v", args, err)
		}
	}
}
