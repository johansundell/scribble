package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/johansundell/scribble/client"
)

// -h and --help right after a subcommand print the usage, without a login
// and without touching any notes (#256).
func TestHelpAfterASubcommand(t *testing.T) {
	c := newClient(t)
	t.Setenv("SCRIBBLE_URL", c.BaseURL)
	for _, token := range []string{"tok", ""} {
		t.Setenv("SCRIBBLE_TOKEN", token)
		for _, cmd := range []string{
			"new", "show", "edit", "append", "appendcode", "ls", "search", "links", "backlinks",
			"projects", "pin", "unpin", "rename", "autolink", "export", "import",
			"rm", "history", "diff", "restore", "deleted", "undelete",
			"completion", "version", "login", "logout",
		} {
			for _, flag := range []string{"-h", "--help"} {
				var out bytes.Buffer
				if err := runWith(&out, []string{cmd, flag, "text"}); err != nil {
					t.Errorf("sn %s %s: %v", cmd, flag, err)
				}
				if !strings.Contains(out.String(), "Usage:\n") {
					t.Errorf("sn %s %s printed %q, want the usage", cmd, flag, out.String())
				}
			}
		}
	}
	list, err := c.List(context.Background(), "")
	if err != nil || len(list) != 0 {
		t.Errorf("notes after asking for help = %+v, %v; want none", list, err)
	}
}

// After --, a title may be --help, in commands with and without flags.
func TestDashDashBeforeATitle(t *testing.T) {
	ctx := context.Background()
	c := newClient(t)
	t.Setenv("SCRIBBLE_URL", c.BaseURL)
	t.Setenv("SCRIBBLE_TOKEN", "tok")

	for _, args := range [][]string{
		{"new", "--", "--help", "first"},
		{"append", "--", "--help", "second"},
		{"pin", "--", "--help"},
	} {
		if err := runWith(&bytes.Buffer{}, args); err != nil {
			t.Fatalf("sn %q: %v", args, err)
		}
	}
	var out bytes.Buffer
	if err := runWith(&out, []string{"show", "--", "--help"}); err != nil {
		t.Fatal(err)
	}
	if want := "# --help\n\nfirst\n\nsecond\n"; out.String() != want {
		t.Errorf("show printed %q, want %q", out.String(), want)
	}
	if err := runWith(&bytes.Buffer{}, []string{"rm", "--", "--help"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ByTitle(ctx, "--help"); !client.IsNotFound(err) {
		t.Errorf("after rm, ByTitle: %v, want not found", err)
	}
}

// Only the first argument asks for help; later ones are the note's text.
func TestHelpInTheTextIsText(t *testing.T) {
	c := newClient(t)
	t.Setenv("SCRIBBLE_URL", c.BaseURL)
	t.Setenv("SCRIBBLE_TOKEN", "tok")
	for _, args := range [][]string{{"new", "Work log", "-h"}, {"append", "Work log", "--help"}} {
		if err := runWith(&bytes.Buffer{}, args); err != nil {
			t.Fatalf("sn %q: %v", args, err)
		}
	}
	n, err := c.ByTitle(context.Background(), "Work log")
	if err != nil {
		t.Fatal(err)
	}
	if want := "# Work log\n\n-h\n\n--help\n"; n.Body != want {
		t.Errorf("body = %q, want %q", n.Body, want)
	}
}
