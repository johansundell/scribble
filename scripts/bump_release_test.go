package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// project is a clone of a bare origin with a Makefile at v0.1.9, and stub
// release tools on PATH that write their calls to a log.
type project struct {
	t             *testing.T
	dir, bin, log string
	env           []string
}

func makefile(version string) string {
	return "NAME := x\nVERSION := " + version + "\n\nrelease:\n\tgithub-release x\n"
}

func newProject(t *testing.T, branch string) *project {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("needs bash")
	}
	tmp := t.TempDir()
	p := &project{t: t, dir: filepath.Join(tmp, "work"), bin: filepath.Join(tmp, "bin"), log: filepath.Join(tmp, "log")}
	p.env = append(os.Environ(),
		"PATH="+p.bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GITHUB_TOKEN=x", "DRY_RUN=", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if err := os.Mkdir(p.bin, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"go", "gox", "github-release"} {
		p.stub(tool, "")
	}
	// make release publishes the tag of the version in the Makefile.
	p.stub("make", `git push -q origin "HEAD:refs/tags/$(sed -n 's/^VERSION := //p' Makefile)"`)
	origin := filepath.Join(tmp, "origin.git")
	p.git(tmp, "init", "-q", "--bare", "-b", branch, origin)
	p.git(tmp, "init", "-q", "-b", branch, p.dir)
	p.write("Makefile", makefile("v0.1.9"))
	p.git(p.dir, "add", ".")
	p.git(p.dir, "commit", "-qm", "first")
	p.git(p.dir, "remote", "add", "origin", origin)
	p.git(p.dir, "push", "-q", "origin", branch)
	return p
}

// stub puts a tool on PATH that logs its call and then runs script.
func (p *project) stub(tool, script string) {
	p.t.Helper()
	script = "#!/bin/sh\necho \"" + tool + " $*\" >> '" + p.log + "'\n" + script + "\n"
	if err := os.WriteFile(filepath.Join(p.bin, tool), []byte(script), 0o755); err != nil {
		p.t.Fatal(err)
	}
}

func (p *project) write(name, text string) {
	p.t.Helper()
	if err := os.WriteFile(filepath.Join(p.dir, name), []byte(text), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

func (p *project) git(dir string, args ...string) string {
	p.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = dir, p.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		p.t.Fatalf("git %q: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (p *project) run(args ...string) (string, error) {
	p.t.Helper()
	script, err := filepath.Abs("bump-release.sh")
	if err != nil {
		p.t.Fatal(err)
	}
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Dir, cmd.Env = p.dir, p.env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (p *project) calls() string {
	b, _ := os.ReadFile(p.log)
	return string(b)
}

func TestBumpRelease(t *testing.T) {
	for _, tc := range []struct{ branch, bump, want string }{
		{"master", "", "v0.1.10"},
		{"main", "minor", "v0.2.0"},
		{"main", "major", "v1.0.0"},
		{"main", "3.2.1", "v3.2.1"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			p := newProject(t, tc.branch)
			var args []string
			if tc.bump != "" {
				args = []string{tc.bump}
			}
			if out, err := p.run(args...); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if got := p.git(p.dir, "show", "origin/"+tc.branch+":Makefile"); got+"\n" != makefile(tc.want) {
				t.Errorf("pushed Makefile = %q", got)
			}
			if got := p.git(p.dir, "log", "-1", "--format=%s"); got != "chore: bump version to "+tc.want {
				t.Errorf("commit = %q", got)
			}
			if got := p.git(p.dir, "status", "--porcelain"); got != "" {
				t.Errorf("left behind: %s", got)
			}
			if got := p.calls(); got != "go test ./...\nmake release\n" {
				t.Errorf("calls = %q", got)
			}
		})
	}
}

// Each of these stops before anything is committed, pushed or released.
func TestBumpReleaseRefuses(t *testing.T) {
	for name, tc := range map[string]struct {
		setup func(p *project)
		args  []string
		want  string
	}{
		"dirty tree":      {func(p *project) { p.write("x", "") }, nil, "uncommitted"},
		"other branch":    {func(p *project) { p.git(p.dir, "switch", "-qc", "feat") }, nil, "releases are made from 'main'"},
		"failing tests":   {func(p *project) { p.stub("go", "exit 1") }, nil, "tests failed"},
		"same version":    {nil, []string{"v0.1.9"}, "already v0.1.9"},
		"existing tag":    {func(p *project) { p.git(p.dir, "tag", "v0.1.10") }, nil, "tag v0.1.10 already exists"},
		"bad version":     {nil, []string{"1.2.x"}, "invalid bump"},
		"no token":        {func(p *project) { p.env = append(p.env, "GITHUB_TOKEN=") }, nil, "GITHUB_TOKEN"},
		"unclear dry run": {func(p *project) { p.env = append(p.env, "DRY_RUN=yes") }, nil, "want 1 or 0"},
		"unpushed commit": {func(p *project) {
			p.git(p.dir, "commit", "-q", "--allow-empty", "-m", "local")
		}, nil, "not on origin"},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProject(t, "main")
			if tc.setup != nil {
				tc.setup(p)
			}
			before := p.git(p.dir, "rev-parse", "HEAD")
			out, err := p.run(tc.args...)
			if err == nil || !strings.Contains(out, tc.want) {
				t.Errorf("err = %v, output %q, want %q", err, out, tc.want)
			}
			if p.git(p.dir, "rev-parse", "HEAD") != before || strings.Contains(p.calls(), "make") {
				t.Errorf("went ahead anyway; calls %q", p.calls())
			}
		})
	}
}

func TestBumpReleaseDryRun(t *testing.T) {
	p := newProject(t, "main")
	p.git(p.dir, "switch", "-qc", "feat")
	out, err := p.run("minor", "--dry-run")
	if err != nil || !strings.Contains(out, "v0.1.9 -> v0.2.0") {
		t.Errorf("%v\n%s", err, out)
	}
	if got := p.calls(); got != "go test ./...\n" {
		t.Errorf("calls = %q", got)
	}
	if got := p.git(p.dir, "status", "--porcelain"); got != "" {
		t.Errorf("changed: %s", got)
	}
}

// make release may fail, or succeed without having published anything.
func TestBumpReleaseSaysHowToResume(t *testing.T) {
	for name, script := range map[string]string{"fails": "exit 1", "publishes nothing": ""} {
		t.Run(name, func(t *testing.T) {
			p := newProject(t, "main")
			p.stub("make", script)
			if out, err := p.run(); err == nil || !strings.Contains(out, "run 'make release', not bump-release") {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}

// A project that releases without github-release needs neither it nor a token.
func TestBumpReleaseChecksOnlyTheToolsUsed(t *testing.T) {
	p := newProject(t, "main")
	p.write("Makefile", "VERSION := v0.1.9\n\nrelease:\n\tgoreleaser\n")
	p.git(p.dir, "commit", "-qam", "other tool")
	p.git(p.dir, "push", "-q", "origin", "main")
	p.env = append(p.env, "GITHUB_TOKEN=")
	if out, err := p.run(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}
