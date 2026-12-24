package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha512"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The installer (#130) against a fake GitHub that serves one release,
// v1.2.3, laid out as make dist lays it out.

const (
	fakeMan = ".TH SN 1"
	fakeSn  = "#!/bin/sh\n[ \"$1\" = man ] && echo '" + fakeMan + "'\n"
	// fakeOldSn is a release from before sn man (#264).
	fakeOldSn = "#!/bin/sh\necho \"sn: unknown command\" >&2\nexit 1\n"
)

type fakeRelease struct {
	srv     *httptest.Server
	script  string // absolute, so tests can change directory
	badHash bool
}

func newFakeRelease(t *testing.T) *fakeRelease {
	t.Helper()
	return newFakeReleaseOf(t, fakeSn)
}

// newFakeReleaseOf is a release whose sn is the script sn.
func newFakeReleaseOf(t *testing.T, sn string) *fakeRelease {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the installer is for Linux and macOS")
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh")
	}
	name := "scribble_v1.2.3_" + runtime.GOOS + "_" + runtime.GOARCH
	archive := tarGz(t, map[string]string{"sn": sn, "scribble-server": "server"})
	sum := sha512.Sum512(archive)

	script, err := filepath.Abs("../../scripts/install-sn.sh")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeRelease{script: script}
	mux := http.NewServeMux()
	mux.HandleFunc("/johansundell/scribble/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/johansundell/scribble/releases/tag/v1.2.3", http.StatusFound)
	})
	mux.HandleFunc("/johansundell/scribble/releases/tag/v1.2.3", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("/johansundell/scribble/releases/download/v1.2.3/"+name+".tar.gz", func(w http.ResponseWriter, r *http.Request) {
		w.Write(archive)
	})
	mux.HandleFunc("/johansundell/scribble/releases/download/v1.2.3/"+name+".sha512", func(w http.ResponseWriter, r *http.Request) {
		h := hex.EncodeToString(sum[:])
		if f.badHash {
			h = strings.Repeat("0", len(h))
		}
		w.Write([]byte(h + "  " + name + ".tar.gz\n"))
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func tarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte(body))
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	gz.Close()
	return buf.Bytes()
}

// install runs the script with env on top of a clean environment.
func (f *fakeRelease) install(t *testing.T, dir string, env []string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("sh", append([]string{f.script}, args...)...)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "VERSION=") && !strings.HasPrefix(kv, "INSTALL_DIR=") && !strings.HasPrefix(kv, "GITHUB_URL=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, append([]string{"GITHUB_URL=" + f.srv.URL, "INSTALL_DIR=" + dir}, env...)...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func wantSn(t *testing.T, dir, body string) {
	t.Helper()
	p := filepath.Join(dir, "sn")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != body {
		t.Errorf("%s holds %q, want %q", p, b, body)
	}
	if body == fakeSn {
		if st, err := os.Stat(p); err != nil {
			t.Error(err)
		} else if st.Mode().Perm() != 0o755 {
			t.Errorf("%s has mode %v, want 0755", p, st.Mode().Perm())
		}
	}
	if _, err := os.Stat(p + ".new"); err == nil {
		t.Errorf("%s.new was left behind", p)
	}
}

func TestInstallLatest(t *testing.T) {
	f := newFakeRelease(t)
	// A directory that doesn't exist yet, in one the user can write to.
	dir := filepath.Join(t.TempDir(), "bin")
	out, err := f.install(t, dir, nil)
	if err != nil {
		t.Fatalf("%v:\n%s", err, out)
	}
	wantSn(t, dir, fakeSn)
	if want := "installed sn v1.2.3 to " + filepath.Join(dir, "sn"); !strings.Contains(out, want) {
		t.Errorf("output lacks %q:\n%s", want, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "scribble-server")); err == nil {
		t.Error("installed more than sn")
	}
}

// A relative INSTALL_DIR is relative to where the script was started, not
// to its temporary directory.
func TestInstallRelativeDir(t *testing.T) {
	f := newFakeRelease(t)
	cwd := t.TempDir()
	t.Chdir(cwd)
	out, err := f.install(t, "bin", nil)
	if err != nil {
		t.Fatalf("%v:\n%s", err, out)
	}
	wantSn(t, filepath.Join(cwd, "bin"), fakeSn)
}

// wantMan checks the man page under prefix; body "" means there is none.
func wantMan(t *testing.T, prefix, body string) {
	t.Helper()
	p := filepath.Join(prefix, "share/man/man1/sn.1")
	b, err := os.ReadFile(p)
	if body == "" {
		if err == nil {
			t.Errorf("%s was installed", p)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != body {
		t.Errorf("%s holds %q, want %q", p, b, body)
	}
	if _, err := os.Stat(p + ".new"); err == nil {
		t.Errorf("%s.new was left behind", p)
	}
}

func TestInstallManPage(t *testing.T) {
	f := newFakeRelease(t)
	for _, bin := range []string{"bin", "bin/"} {
		prefix := t.TempDir()
		out, err := f.install(t, prefix+"/"+bin, nil)
		if err != nil {
			t.Fatalf("%v:\n%s", err, out)
		}
		wantSn(t, filepath.Join(prefix, "bin"), fakeSn)
		wantMan(t, prefix, fakeMan+"\n")
		if strings.Contains(out, "man page not installed") {
			t.Errorf("output says the page was not installed:\n%s", out)
		}
	}
}

// Without a man page, sn is still installed, one line says so, and a page
// already there is kept.
func TestInstallSkipsManPage(t *testing.T) {
	const oldPage = "old page\n"
	for _, tc := range []struct {
		name, sn, bin string
		prepare       func(t *testing.T, prefix string)
		wantPage      string
	}{
		{"not a bin directory", fakeSn, "tools", nil, ""},
		{"sn without man", fakeOldSn, "bin", nil, ""},
		{"sn without man, with a page", fakeOldSn, "bin", func(t *testing.T, prefix string) {
			dir := filepath.Join(prefix, "share/man/man1")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "sn.1"), []byte(oldPage), 0o644); err != nil {
				t.Fatal(err)
			}
		}, oldPage},
		// A file where a directory is needed stops root and sudo too.
		{"man directory cannot be made", fakeSn, "bin", func(t *testing.T, prefix string) {
			if err := os.WriteFile(filepath.Join(prefix, "share"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeReleaseOf(t, tc.sn)
			prefix := t.TempDir()
			if tc.prepare != nil {
				tc.prepare(t, prefix)
			}
			dir := filepath.Join(prefix, tc.bin)
			out, err := f.install(t, dir, nil)
			if err != nil {
				t.Fatalf("%v:\n%s", err, out)
			}
			wantSn(t, dir, tc.sn)
			wantMan(t, prefix, tc.wantPage)
			lines := strings.Split(strings.TrimSpace(out), "\n")
			if len(lines) != 2 || !strings.HasPrefix(lines[1], "man page not installed: ") {
				t.Errorf("want the installed line and one about the man page, got:\n%s", out)
			}
		})
	}
}

// sudo is used for the man directory alone when only that needs it.
func TestInstallManPageWithSudo(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write anywhere")
	}
	f := newFakeRelease(t)
	prefix, tools := t.TempDir(), t.TempDir()
	share, log := filepath.Join(prefix, "share"), filepath.Join(tools, "log")
	if err := os.Mkdir(share, 0o555); err != nil {
		t.Fatal(err)
	}
	sudo := "#!/bin/sh\necho \"$*\" >>'" + log + "'\nchmod u+w '" + share + "'\nexec \"$@\"\n"
	if err := os.WriteFile(filepath.Join(tools, "sudo"), []byte(sudo), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", tools+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := filepath.Join(prefix, "bin")
	out, err := f.install(t, dir, nil)
	if err != nil {
		t.Fatalf("%v:\n%s", err, out)
	}
	wantSn(t, dir, fakeSn)
	wantMan(t, prefix, fakeMan+"\n")
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatalf("sudo was not used: %v", err)
	}
	if strings.Contains(string(b), dir) {
		t.Errorf("sudo was used for %s:\n%s", dir, b)
	}
}

func TestInstallVersionReplacesSn(t *testing.T) {
	f := newFakeRelease(t)
	for _, tc := range []struct {
		name string
		env  []string
		args []string
	}{
		{"argument", nil, []string{"v1.2.3"}},
		{"VERSION", []string{"VERSION=v1.2.3"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			os.WriteFile(filepath.Join(dir, "sn"), []byte("old"), 0o755)
			out, err := f.install(t, dir, tc.env, tc.args...)
			if err != nil {
				t.Fatalf("%v:\n%s", err, out)
			}
			wantSn(t, dir, fakeSn)
		})
	}
}

func TestInstallFailsAndKeepsSn(t *testing.T) {
	f := newFakeRelease(t)
	for _, tc := range []struct {
		name    string
		badHash bool
		args    []string
		want    string
	}{
		{"checksum mismatch", true, nil, "SHA-512"},
		{"invalid tag", false, []string{"1.2"}, "1.2"},
		{"invalid tag with suffix", false, []string{"v1.2.3-rc1"}, "v1.2.3-rc1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f.badHash = tc.badHash
			t.Cleanup(func() { f.badHash = false })
			dir := t.TempDir()
			os.WriteFile(filepath.Join(dir, "sn"), []byte("old"), 0o755)
			out, err := f.install(t, dir, nil, tc.args...)
			if err == nil {
				t.Fatalf("want a failure, got:\n%s", out)
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("output lacks %q:\n%s", tc.want, out)
			}
			wantSn(t, dir, "old")
		})
	}
}
