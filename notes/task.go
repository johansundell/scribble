package notes

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// Task is a task-list item of a note, "- [ ] text" or "- [x] text".
type Task struct {
	Done bool
	// Fixed is true for a task that can't be ticked: one on the title line,
	// since only a rename may change the title (#329).
	Fixed bool
	at    int // the offset of the character between its brackets
}

// Tasks returns the tasks in body, in order. A task's index is its number in
// SetTask. They are found with the Markdown parser, so "[ ]" in code is none.
func Tasks(body string) []Task {
	source := []byte(body)
	title := titleEnd(body)
	var out []Task
	_ = ast.Walk(webParser.Parse(text.NewReader(source)), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		box, ok := n.(*east.TaskCheckBox)
		if !ok || !entering {
			return ast.WalkContinue, nil
		}
		// A box is always the first thing in its block.
		start := box.Parent().Lines().At(0).Start
		at := start + strings.IndexByte(body[start:], '[') + 1
		out = append(out, Task{Done: box.IsChecked, Fixed: at <= title, at: at})
		return ast.WalkContinue, nil
	})
	return out
}

// SetTask ticks or unticks a task of body, by its index in Tasks, changing
// only the character between its brackets. It reports false, and changes
// nothing, when there is no such task or it is Fixed.
func SetTask(body string, task int, done bool) (string, bool) {
	tasks := Tasks(body)
	if task < 0 || task >= len(tasks) || tasks[task].Fixed {
		return body, false
	}
	t := tasks[task]
	if t.Done == done {
		return body, true
	}
	mark := " "
	if done {
		mark = "x"
	}
	return body[:t.at] + mark + body[t.at+1:], true
}
