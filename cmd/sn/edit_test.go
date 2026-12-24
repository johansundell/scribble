package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// An edit is saved when the editor succeeds. When it fails, the note is left
// alone and changed text is kept in the temporary file (#267).
func TestCmdEdit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake editor is a shell script")
	}
	const before, after = "# Ideas\n\nold\n", "# Ideas\n\nold\nnew\n"
	cases := map[string]struct {
		editor  string // the script; $1 is the file to edit
		want    string // the note afterwards
		wantErr string // the error up to the path, "" for none
		kept    string // the text in the file left behind, "" for no file
	}{
		"saved":                   {editor: `echo new >> "$1"`, want: after},
		"no changes":              {editor: "true", want: before},
		"editor fails unchanged":  {editor: "exit 3", want: before, wantErr: "editor failed: exit status 3"},
		"editor fails after save": {editor: `echo new >> "$1"; exit 3`, want: before, wantErr: "editor failed: exit status 3 (your edit is saved in ", kept: after},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			c := newClient(t)
			if _, err := c.Create(ctx, before); err != nil {
				t.Fatal(err)
			}
			script := writeFile(t, filepath.Join(t.TempDir(), "editor"), tc.editor)
			tmp := t.TempDir()
			t.Setenv("TMPDIR", tmp)
			t.Setenv("VISUAL", "sh "+script)

			err := cmdEdit(ctx, c, []string{"Ideas"})

			left, globErr := filepath.Glob(filepath.Join(tmp, "scribble-*.md"))
			if globErr != nil {
				t.Fatal(globErr)
			}
			wantErr := tc.wantErr
			if tc.kept == "" {
				if len(left) != 0 {
					t.Errorf("left %v behind", left)
				}
			} else {
				if len(left) != 1 {
					t.Fatalf("files left behind = %v, want one (error: %v)", left, err)
				}
				b, readErr := os.ReadFile(left[0])
				if readErr != nil {
					t.Fatal(readErr)
				}
				if string(b) != tc.kept {
					t.Errorf("kept %q, want %q", b, tc.kept)
				}
				wantErr += left[0] + ")"
			}
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != wantErr {
				t.Errorf("error = %q, want %q", got, wantErr)
			}
			n, err := c.ByTitle(ctx, "Ideas")
			if err != nil {
				t.Fatal(err)
			}
			if n.Body != tc.want {
				t.Errorf("note = %q, want %q", n.Body, tc.want)
			}
		})
	}
}
