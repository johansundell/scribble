package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/johansundell/scribble/client"
)

// pipeStdin makes text the piped stdin for the rest of the test.
func pipeStdin(t *testing.T, text string) {
	t.Helper()
	f, err := os.Open(writeFile(t, filepath.Join(t.TempDir(), "stdin"), text))
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = f
	t.Cleanup(func() {
		os.Stdin = old
		f.Close()
	})
}

// appendcode adds text to a note as append does, in a code block (#262).
func TestAppendCode(t *testing.T) {
	cases := map[string]struct {
		body  string // the note before, "" for none
		stdin string
		runs  [][]string // the arguments after the title, for each run
		want  string
	}{
		"new note": {
			runs: [][]string{{"ls", "-l"}},
			want: "# Commands\n\n```\nls -l\n```\n",
		},
		"existing note": {
			body: "# Commands\n\nhandy ones\n\n\n",
			runs: [][]string{{"ls -l"}},
			want: "# Commands\n\nhandy ones\n\n```\nls -l\n```\n",
		},
		"repeated runs": {
			runs: [][]string{{"one"}, {"two"}},
			want: "# Commands\n\n```\none\n```\n\n```\ntwo\n```\n",
		},
		"piped stdin keeps its indentation": {
			stdin: "  if true; then\n    ls\n  fi\n\n",
			runs:  [][]string{nil},
			want:  "# Commands\n\n```\n  if true; then\n    ls\n  fi\n```\n",
		},
		"short backtick runs": {
			runs: [][]string{{"echo `date` ``"}},
			want: "# Commands\n\n```\necho `date` ``\n```\n",
		},
		"text with a fence": {
			runs: [][]string{{"```sh\nls\n```"}},
			want: "# Commands\n\n````\n```sh\nls\n```\n````\n",
		},
		"longest run decides": {
			runs: [][]string{{"a ````` b ``` c"}},
			want: "# Commands\n\n``````\na ````` b ``` c\n``````\n",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			c := newClient(t)
			t.Setenv("SCRIBBLE_URL", c.BaseURL)
			t.Setenv("SCRIBBLE_TOKEN", "tok")
			pipeStdin(t, tc.stdin)
			if tc.body != "" {
				if _, err := c.Create(ctx, tc.body); err != nil {
					t.Fatal(err)
				}
			}
			for _, args := range tc.runs {
				if err := runWith(&bytes.Buffer{}, append([]string{"appendcode", "Commands"}, args...)); err != nil {
					t.Fatalf("sn appendcode Commands %q: %v", args, err)
				}
			}
			n, err := c.ByTitle(ctx, "Commands")
			if err != nil {
				t.Fatal(err)
			}
			if n.Body != tc.want {
				t.Errorf("body = %q, want %q", n.Body, tc.want)
			}
		})
	}
}

func TestAppendRefusesMissingInput(t *testing.T) {
	c := newClient(t)
	t.Setenv("SCRIBBLE_URL", c.BaseURL)
	t.Setenv("SCRIBBLE_TOKEN", "tok")
	pipeStdin(t, "\n\n")

	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"appendcode", "Commands"}, "nothing to append (give text or pipe it in)"},
		{[]string{"appendcode"}, "usage: sn appendcode <title> [text...]"},
		{[]string{"append"}, "usage: sn append <title> [text...]"},
	} {
		if err := runWith(&bytes.Buffer{}, tc.args); err == nil || err.Error() != tc.want {
			t.Errorf("sn %q: err = %v, want %q", tc.args, err, tc.want)
		}
	}
	if _, err := c.ByTitle(context.Background(), "Commands"); !client.IsNotFound(err) {
		t.Errorf("ByTitle after empty text: %v, want not found", err)
	}
}
