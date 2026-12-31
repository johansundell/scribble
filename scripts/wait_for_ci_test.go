package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const runURL = "https://github.com/x/y/actions/runs/1"

// newRelease is a project with this repo's own release target, whose gh
// answers with the given lines, one per call, and then repeats the last.
func newRelease(t *testing.T, answers ...string) *project {
	t.Helper()
	p := newProject(t, "main")
	for from, to := range map[string]string{"../Makefile": "Makefile", "wait-for-ci.sh": "scripts/wait-for-ci.sh"} {
		raw, err := os.ReadFile(from)
		if err != nil {
			t.Fatal(err)
		}
		to = filepath.Join(p.dir, to)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(to, raw, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	p.git(p.dir, "add", ".")
	p.git(p.dir, "commit", "-qm", "release")
	p.git(p.dir, "push", "-qu", "origin", "main")
	file := filepath.Join(p.bin, "answers")
	if err := os.WriteFile(file, []byte(strings.Join(answers, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p.stub("gh", `answer=$(head -n 1 '`+file+`')
if [ "$(wc -l < '`+file+`')" -gt 1 ]; then sed -i.bak 1d '`+file+`'; fi
[ "$answer" != error ] || exit 1
echo "$answer"`)
	p.env = append(p.env, "CI_POLL=0.01", "CI_START_TIMEOUT=60", "CI_TIMEOUT=60")
	return p
}

// release runs the real make release, without the builds.
func (p *project) release() (string, error) {
	p.t.Helper()
	path, err := exec.LookPath("make")
	if err != nil {
		p.t.Skip("no make")
	}
	cmd := exec.Command(path, "-o", "dist", "release", "VERSION=v9.9.9")
	cmd.Dir, cmd.Env = p.dir, p.env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestReleaseAfterCIPassed(t *testing.T) {
	for name, answers := range map[string][]string{
		"passed already":  {"completed " + runURL + " success"},
		"starts late":     {"", "", "queued " + runURL + " ", "in_progress " + runURL + " ", "completed " + runURL + " success"},
		"request failed":  {"error", "completed " + runURL + " success"},
		"failed mid-wait": {"in_progress " + runURL + " ", "error", "completed " + runURL + " success"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newRelease(t, answers...)
			sha := p.git(p.dir, "rev-parse", "HEAD")
			out, err := p.release()
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			calls := p.calls()
			if !strings.Contains(calls, "--commit "+sha+" ") {
				t.Errorf("did not ask for the run of %s: %s", sha, calls)
			}
			// The tag goes on the commit that CI checked.
			if _, publish, ok := strings.Cut(calls, "github-release "); !ok || !strings.Contains(publish, " "+sha+" ") {
				t.Errorf("did not publish %s: %s", sha, calls)
			}
		})
	}
}

func TestReleaseStopsWithoutCI(t *testing.T) {
	for name, tc := range map[string]struct{ answer, want string }{
		"failed":       {"completed " + runURL + " failure", "CI ended with 'failure'"},
		"cancelled":    {"completed " + runURL + " cancelled", "CI ended with 'cancelled'"},
		"never starts": {"", "no CI run found"},
		"no answer":    {"error", "no CI run found"},
		"never ends":   {"in_progress " + runURL + " ", "has not finished"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newRelease(t, tc.answer)
			p.env = append(p.env, "CI_START_TIMEOUT=1", "CI_TIMEOUT=1")
			out, err := p.release()
			if err == nil || !strings.Contains(out, tc.want) {
				t.Errorf("err = %v, output %q, want %q", err, out, tc.want)
			}
			if strings.Contains(p.calls(), "github-release") {
				t.Errorf("published anyway: %s", p.calls())
			}
		})
	}
}

// Without gh, make release could not wait for CI, so nothing is pushed.
func TestBumpReleaseNeedsGhToWaitForCI(t *testing.T) {
	p := newRelease(t, "")
	if err := os.Remove(filepath.Join(p.bin, "gh")); err != nil {
		t.Fatal(err)
	}
	// Only the stubs and what the script uses, as gh may be installed here.
	for _, tool := range []string{"bash", "git", "grep", "sed"} {
		path, err := exec.LookPath(tool)
		if err != nil {
			t.Skip("no " + tool)
		}
		if err := os.Symlink(path, filepath.Join(p.bin, tool)); err != nil {
			t.Fatal(err)
		}
	}
	p.env = append(p.env, "PATH="+p.bin)
	before := p.git(p.dir, "rev-parse", "HEAD")
	if out, err := p.run(); err == nil || !strings.Contains(out, "gh is not on PATH") {
		t.Errorf("err = %v, output %q", err, out)
	}
	if p.git(p.dir, "rev-parse", "HEAD") != before || p.calls() != "" {
		t.Errorf("went ahead anyway; calls %q", p.calls())
	}
}

// What is published must be what CI checked: the archives are built from the
// working tree, and GitHub leaves an existing tag where it is.
func TestReleaseOnlyWhatCIChecked(t *testing.T) {
	for name, tc := range map[string]struct {
		setup func(p *project)
		want  string
	}{
		"uncommitted change": {func(p *project) { p.write("x", "") }, "changed since the release started"},
		"tag on another commit": {func(p *project) {
			p.git(p.dir, "push", "-q", "origin", "HEAD~1:refs/tags/v9.9.9")
		}, "v9.9.9 is already on another commit"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newRelease(t, "completed "+runURL+" success")
			tc.setup(p)
			out, err := p.release()
			if err == nil || !strings.Contains(out, tc.want) {
				t.Errorf("err = %v, output %q, want %q", err, out, tc.want)
			}
			if strings.Contains(p.calls(), "github-release") {
				t.Errorf("published anyway: %s", p.calls())
			}
		})
	}
}

// A release whose upload failed can be finished from the same commit.
func TestReleaseAgainFromTheSameCommit(t *testing.T) {
	p := newRelease(t, "completed "+runURL+" success")
	p.git(p.dir, "push", "-q", "origin", "HEAD:refs/tags/v9.9.9")
	if out, err := p.release(); err != nil || !strings.Contains(p.calls(), "github-release") {
		t.Errorf("err = %v, calls %q\n%s", err, p.calls(), out)
	}
}
