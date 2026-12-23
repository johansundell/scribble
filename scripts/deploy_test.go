// Package scripts tests the shell scripts in this folder.
package scripts

import (
	"crypto/sha512"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const testTag = "v9.9.9"

// fakeVPS is a folder that stands in for /opt, with a curl that serves a
// made-up release and answers health checks, and a systemctl that only writes
// down what it was asked to do.
type fakeVPS struct {
	t     *testing.T
	root  string // instead of /opt
	bin   string // the fake commands
	state string // the release files, the logs and the down-<port> markers
}

func newFakeVPS(t *testing.T) *fakeVPS {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("the deploy script runs on the Linux VPS")
	}
	for _, c := range []string{"bash", "tar", "sha512sum"} {
		if _, err := exec.LookPath(c); err != nil {
			t.Skipf("no %s", c)
		}
	}
	v := &fakeVPS{t: t, root: t.TempDir(), bin: t.TempDir(), state: t.TempDir()}

	// The release.
	files := t.TempDir()
	v.write(filepath.Join(files, "scribble-server"), "new server")
	v.write(filepath.Join(files, "sn"), "new sn")
	name := "scribble_" + testTag + "_linux_amd64"
	archive := filepath.Join(v.state, name+".tar.gz")
	if out, err := exec.Command("tar", "-czf", archive, "-C", files, "scribble-server", "sn").CombinedOutput(); err != nil {
		t.Fatalf("tar: %v\n%s", err, out)
	}
	raw, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	v.write(filepath.Join(v.state, name+".sha512"), fmt.Sprintf("%x  %s.tar.gz\n", sha512.Sum512(raw), name))

	v.command("uname", `echo x86_64`)
	v.command("systemctl", `echo "$*" >> "$STATE/systemctl.log"
[ ! -e "$STATE/norestart-$2" ]`)
	// With -o it downloads; without, it is a health check.
	v.command("curl", `out=
while [ $# -gt 1 ]; do
	if [ "$1" = -o ]; then out=$2; shift; fi
	shift
done
if [ -n "$out" ]; then exec cp "$STATE/${1##*/}" "$out"; fi
echo "$1" >> "$STATE/health.log"
port=${1##*:}
[ ! -e "$STATE/down-${port%%/*}" ] || exit 22
printf '{"dbStatus":"OK"}'`)
	return v
}

func (v *fakeVPS) write(path, body string) {
	v.t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		v.t.Fatal(err)
	}
}

func (v *fakeVPS) command(name, body string) {
	v.t.Helper()
	v.write(filepath.Join(v.bin, name), "#!/bin/sh\n"+body+"\n")
}

// install adds an instance in dir that runs an old server.
func (v *fakeVPS) install(dir, env string) {
	v.t.Helper()
	if err := os.Mkdir(filepath.Join(v.root, dir), 0o755); err != nil {
		v.t.Fatal(err)
	}
	v.write(filepath.Join(v.root, dir, "scribble-server"), "old server")
	v.write(filepath.Join(v.root, dir, ".env"), env)
}

// deploy runs deploy.sh and returns its output and whether it succeeded.
func (v *fakeVPS) deploy() (string, bool) {
	v.t.Helper()
	cmd := exec.Command("bash", "deploy.sh", testTag)
	cmd.Env = append(os.Environ(),
		"PATH="+v.bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"STATE="+v.state,
		"ROOT="+v.root,
		"HEALTH_TIMEOUT=1",
	)
	out, err := cmd.CombinedOutput()
	if _, exited := err.(*exec.ExitError); err != nil && !exited {
		v.t.Fatal(err)
	}
	return string(out), err == nil
}

// wantFile checks a file's content; "" means that it must not exist.
func (v *fakeVPS) wantFile(path, want string) {
	v.t.Helper()
	got, err := os.ReadFile(filepath.Join(v.root, path))
	if err != nil && !os.IsNotExist(err) {
		v.t.Fatal(err)
	}
	if string(got) != want {
		v.t.Errorf("%s holds %q, want %q", path, got, want)
	}
}

// wantLog checks a fake command's log: the services that systemctl restarted
// (without the word "restart"), or the URLs that curl checked.
func (v *fakeVPS) wantLog(name string, want ...string) {
	v.t.Helper()
	raw, err := os.ReadFile(filepath.Join(v.state, name))
	if err != nil && !os.IsNotExist(err) {
		v.t.Fatal(err)
	}
	if got := strings.Fields(strings.ReplaceAll(string(raw), "restart ", "")); !slices.Equal(got, want) {
		v.t.Errorf("%s has %q, want %q", name, got, want)
	}
}

func wantLines(t *testing.T, out string, want ...string) {
	t.Helper()
	lines := strings.Split(out, "\n")
	for _, w := range want {
		if !slices.Contains(lines, w) {
			t.Errorf("no line %q in the output:\n%s", w, out)
		}
	}
}

func TestDeployMainOnly(t *testing.T) {
	v := newFakeVPS(t)
	v.install("scribble", "PORT=127.0.0.1:8082\n")

	out, ok := v.deploy()
	if !ok {
		t.Fatalf("the deploy failed:\n%s", out)
	}
	v.wantFile("scribble/scribble-server", "new server")
	v.wantFile("scribble/scribble-server.prev", "old server")
	v.wantFile("scribble/sn", "")
	v.wantLog("systemctl.log", "scribble-server")
	v.wantLog("health.log", "http://127.0.0.1:8082/healthz")
	if !strings.HasSuffix(out, "\ndeployed "+testTag+"\n") {
		t.Errorf("the output does not end with the deployed tag:\n%s", out)
	}
}

func TestDeployEveryInstance(t *testing.T) {
	v := newFakeVPS(t)
	v.install("scribble", "PORT=127.0.0.1:8082\n")
	// The formats the server's .env reader takes.
	v.install("scribble-anna", "# PORT=:1\nWEB_PORT=:2\nPORT=\":8084\" # Anna\r\n")
	v.install("scribble-demo", "export PORT='127.0.0.1:8083'\n")
	v.install("scribble-work", "PORT = 0.0.0.0:8085")
	// Not an instance: no server in it.
	if err := os.Mkdir(filepath.Join(v.root, "scribble-backups"), 0o755); err != nil {
		t.Fatal(err)
	}

	out, ok := v.deploy()
	if !ok {
		t.Fatalf("the deploy failed:\n%s", out)
	}
	v.wantLog("systemctl.log", "scribble-server", "scribble-anna", "scribble-demo", "scribble-work")
	v.wantLog("health.log",
		"http://127.0.0.1:8082/healthz", "http://127.0.0.1:8084/healthz",
		"http://127.0.0.1:8083/healthz", "http://127.0.0.1:8085/healthz")
	for _, dir := range []string{"scribble", "scribble-anna", "scribble-demo", "scribble-work"} {
		v.wantFile(dir+"/scribble-server", "new server")
	}
	v.wantFile("scribble-demo/sn", "new sn") // for the nightly reset
	wantLines(t, out, "scribble-server: ok", "scribble-anna: ok", "scribble-demo: ok", "scribble-work: ok")
}

// Each way an instance can fail leaves it on its old server, and the others
// are still updated.
func TestDeployOneInstanceFails(t *testing.T) {
	for _, tc := range []struct {
		name     string
		service  string
		breakIt  func(v *fakeVPS)
		restarts []string
	}{
		{"main is unhealthy", "scribble-server",
			func(v *fakeVPS) { v.write(filepath.Join(v.state, "down-8082"), "") },
			[]string{"scribble-server", "scribble-server", "scribble-anna", "scribble-demo"}},
		{"instance is unhealthy", "scribble-anna",
			func(v *fakeVPS) { v.write(filepath.Join(v.state, "down-8084"), "") },
			[]string{"scribble-server", "scribble-anna", "scribble-anna", "scribble-demo"}},
		{"last instance is unhealthy", "scribble-demo",
			func(v *fakeVPS) { v.write(filepath.Join(v.state, "down-8083"), "") },
			[]string{"scribble-server", "scribble-anna", "scribble-demo", "scribble-demo"}},
		{"service does not restart", "scribble-anna",
			func(v *fakeVPS) { v.write(filepath.Join(v.state, "norestart-scribble-anna"), "") },
			[]string{"scribble-server", "scribble-anna", "scribble-anna", "scribble-demo"}},
		{"no PORT", "scribble-anna",
			func(v *fakeVPS) { v.write(filepath.Join(v.root, "scribble-anna", ".env"), "DEBUG=true\n") },
			[]string{"scribble-server", "scribble-demo"}},
		{"no .env", "scribble-anna",
			func(v *fakeVPS) { os.Remove(filepath.Join(v.root, "scribble-anna", ".env")) },
			[]string{"scribble-server", "scribble-demo"}},
		{"files cannot be installed", "scribble-anna",
			func(v *fakeVPS) {
				// A folder in the way of the new file, even for root.
				if err := os.MkdirAll(filepath.Join(v.root, "scribble-anna", "scribble-server.new", "scribble-server"), 0o755); err != nil {
					v.t.Fatal(err)
				}
			},
			[]string{"scribble-server", "scribble-demo"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newFakeVPS(t)
			v.install("scribble", "PORT=127.0.0.1:8082\n")
			v.install("scribble-anna", "PORT=127.0.0.1:8084\n")
			v.install("scribble-demo", "PORT=127.0.0.1:8083\n")
			v.write(filepath.Join(v.root, "scribble-demo", "sn"), "old sn")
			tc.breakIt(v)

			out, ok := v.deploy()
			if ok {
				t.Errorf("the deploy succeeded:\n%s", out)
			}
			v.wantLog("systemctl.log", tc.restarts...)
			for service, dir := range map[string]string{
				"scribble-server": "scribble", "scribble-anna": "scribble-anna", "scribble-demo": "scribble-demo",
			} {
				server, result := "new server", "ok"
				if service == tc.service {
					server, result = "old server", "FAILED"
				}
				v.wantFile(dir+"/scribble-server", server)
				wantLines(t, out, service+": "+result)
			}
			sn := "new sn"
			if tc.service == "scribble-demo" {
				sn = "old sn"
			}
			v.wantFile("scribble-demo/sn", sn)
			if strings.Contains(out, "\ndeployed "+testTag+"\n") {
				t.Errorf("the output says that the deploy succeeded:\n%s", out)
			}
		})
	}
}
