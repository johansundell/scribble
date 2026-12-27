package notes

import (
	"slices"
	"strings"
	"testing"
)

func TestSetTask(t *testing.T) {
	cases := []struct {
		name, body string
		task       int
		done       bool
		want       string
	}{
		{"tick", "T\n- [ ] a\n- [ ] b", 1, true, "T\n- [ ] a\n- [x] b"},
		{"untick", "T\n- [x] a\n- [x] b", 0, false, "T\n- [ ] a\n- [x] b"},
		{"untick a capital", "T\n* [X] a", 0, false, "T\n* [ ] a"},
		{"already so", "T\n- [X] a", 0, true, "T\n- [X] a"},
		{"same text", "T\n- [ ] milk\n- [ ] milk\n- [ ] milk", 1, true, "T\n- [ ] milk\n- [x] milk\n- [ ] milk"},
		{"nested", "T\n- [ ] a\n  - [ ] b\n    1. [ ] c\n- [ ] d", 2, true, "T\n- [ ] a\n  - [ ] b\n    1. [x] c\n- [ ] d"},
		{"after a nested list", "T\n- [ ] a\n  - [ ] b\n- [ ] c", 2, true, "T\n- [ ] a\n  - [ ] b\n- [x] c"},
		{"code blocks", "T\n```\n- [ ] no\n```\n\n    - [ ] no\n\n- [ ] yes\n\n  ```\n  - [ ] no\n  ```\n- [ ] too", 1, true,
			"T\n```\n- [ ] no\n```\n\n    - [ ] no\n\n- [ ] yes\n\n  ```\n  - [ ] no\n  ```\n- [x] too"},
		{"inline", "T\n- a [ ] b\n- `[ ]` c\n- [ ] d", 0, true, "T\n- a [ ] b\n- `[ ]` c\n- [x] d"},
		{"loose, quoted, tabs, CRLF", "T\r\n\r\n> -\t[ ] a\r\n>\r\n> -   [ ] b\r\n", 1, true, "T\r\n\r\n> -\t[ ] a\r\n>\r\n> -   [x] b\r\n"},
		{"below its mark", "T\n\n-\n  [ ] a", 0, true, "T\n\n-\n  [x] a"},
		{"å before", "T åäö\n- [ ] å\n- [ ] ö", 1, true, "T åäö\n- [ ] å\n- [x] ö"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, ok := SetTask(c.body, c.task, c.done); !ok || got != c.want {
				t.Errorf("SetTask(%q, %d, %v)\n got  %q %v\n want %q", c.body, c.task, c.done, got, ok, c.want)
			}
		})
	}
}

func TestSetTaskRefuses(t *testing.T) {
	for _, c := range []struct {
		name, body string
		task       int
	}{
		{"no such task", "T\n- [ ] a", 1},
		{"negative", "T\n- [ ] a", -1},
		{"no tasks", "T\n`- [ ] a`", 0},
		{"the title line", "\n- [ ] a\n- [ ] b", 0},
	} {
		if got, ok := SetTask(c.body, c.task, true); ok || got != c.body {
			t.Errorf("%s: SetTask gave %q %v", c.name, got, ok)
		}
	}
	// The task below the title can still be ticked, and keeps its number.
	if got, ok := SetTask("- [ ] a\n- [ ] b", 1, true); !ok || got != "- [ ] a\n- [x] b" {
		t.Errorf("below the title: %q %v", got, ok)
	}
}

// Rewriting [[links]] and #tags for a renderer must not change which tasks
// there are, or the rendered boxes would stand for other tasks.
func TestTasksSurviveLinkify(t *testing.T) {
	body := "T\n- [[x]]\n- [[X]] y\n- [ ] [[x]] #tag\n- #tag\n- [x] a@b.se [[A|B]]\n- [[ x ]]"
	view := LinkifyProjectsForView(LinkifyForView(body))
	var got []bool
	for _, task := range Tasks(view) {
		got = append(got, task.Done)
	}
	if want := []bool{false, true}; !slices.Equal(got, want) || len(Tasks(body)) != 2 {
		t.Errorf("tasks of %q are %v, want %v", view, got, want)
	}
	if !strings.Contains(view, "(note:///x)") {
		t.Errorf("the link to x is gone: %q", view)
	}
}
