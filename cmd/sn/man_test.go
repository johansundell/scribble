package main

import (
	"bytes"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// commands are sn's commands, without help. The man page, the usage text,
// the bash completion and the README must each name exactly these (#264).
var commands = []string{
	"new", "show", "cat", "edit", "append", "appendcode", "ls", "search", "links", "backlinks",
	"projects", "pin", "unpin", "rename", "autolink", "share", "export", "import",
	"rm", "history", "diff", "restore", "deleted", "undelete",
	"news", "completion", "man", "version", "login", "logout",
}

// wordsIn are the words, split at spaces and commas, in the first group of
// every match of re in s.
func wordsIn(re, s string) []string {
	var out []string
	for _, m := range regexp.MustCompile(re).FindAllStringSubmatch(s, -1) {
		out = append(out, strings.FieldsFunc(m[1], func(r rune) bool { return r == ' ' || r == ',' })...)
	}
	return out
}

func TestEveryCommandIsDocumented(t *testing.T) {
	b, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, sections, ok := strings.Cut(string(b), "\n### Commands\n")
	if !ok {
		t.Fatal("the README has no Commands section")
	}
	sections, _, _ = strings.Cut(sections, "\n## ")
	_, manCommands, ok := strings.Cut(manPage, "\n.SH COMMANDS\n")
	if !ok {
		t.Fatal("the man page has no COMMANDS section")
	}
	manCommands, _, _ = strings.Cut(manCommands, "\n.SH ")
	usageCommands, _, _ := strings.Cut(usage, "\nExamples:\n")

	// The table's first cell may name several: `pin <title>`, `unpin <title>`.
	var table []string
	rows, _, _ := strings.Cut(sections, "\n### ")
	for _, line := range strings.Split(rows, "\n") {
		if strings.HasPrefix(line, "| `") {
			cell, _, _ := strings.Cut(line[2:], " | ")
			table = append(table, wordsIn("`([a-z]+)", cell)...)
		}
	}

	for name, got := range map[string][]string{
		"man page":        wordsIn(`(?m)^\.B sn ([a-z]+)`, manCommands),
		"usage text":      wordsIn(`(?m)^  sn ([a-z]+)`, usageCommands),
		"bash completion": wordsIn(`local commands="([^"]*)"`, bashCompletionScript),
		"README table":    table,
		"README sections": wordsIn(`(?m)^### ([a-z, ]+)$`, sections),
	} {
		got = slices.DeleteFunc(got, func(c string) bool { return c == "help" })
		slices.Sort(got)
		want := slices.Sorted(slices.Values(commands))
		if !slices.Equal(got, want) {
			t.Errorf("%s names\n%q, want\n%q", name, got, want)
		}
	}
}

// sn man needs no login, no server and no readable settings.
func TestMan(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SCRIBBLE_TOKEN", "")
	t.Setenv("SCRIBBLE_URL", "http://127.0.0.1:1")
	if err := os.Mkdir(home+"/.scribble", 0o755); err != nil { // reading it fails
		t.Fatal(err)
	}
	old := Version
	Version = "v9.8.7"
	t.Cleanup(func() { Version = old })

	var out bytes.Buffer
	if err := runWith(&out, []string{"man"}); err != nil {
		t.Fatal(err)
	}
	header := regexp.MustCompile(`(?m)^\.TH .*$`).FindString(out.String())
	if !strings.Contains(header, "v9.8.7") {
		t.Errorf("the .TH line %q lacks the version", header)
	}
	if strings.Contains(out.String(), "@VERSION@") {
		t.Error("a version placeholder was left in the page")
	}
	if err := runWith(&out, []string{"man", "show"}); err == nil || err.Error() != "usage: sn man" {
		t.Errorf("sn man show: %v, want the usage", err)
	}
}

func TestManPageFormatsWithoutWarnings(t *testing.T) {
	groff, err := exec.LookPath("groff")
	if err != nil {
		t.Skip("no groff")
	}
	cmd := exec.Command(groff, "-man", "-Tutf8", "-ww", "-z")
	cmd.Stdin = strings.NewReader(manPage)
	if out, err := cmd.CombinedOutput(); err != nil || len(out) > 0 {
		t.Errorf("groff: %v\n%s", err, out)
	}
}
