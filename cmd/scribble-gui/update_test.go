package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha512"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
)

// The Windows build has its version only in Fyne's metadata (#370).
func TestReleaseVersion(t *testing.T) {
	for _, c := range []struct {
		name, built string
		meta        fyne.AppMetadata
		want        string
	}{
		{"macOS release", "v1.2.3", fyne.AppMetadata{Version: "1.2.3", Release: true}, "v1.2.3"},
		{"Windows release", "dev", fyne.AppMetadata{Version: "1.2.3", Release: true}, "v1.2.3"},
		{"dev build", "dev", fyne.AppMetadata{Version: "0.0.1"}, "dev"},
	} {
		if got := releaseVersion(c.built, c.meta); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestUpdaterOnlyForReleasedApps(t *testing.T) {
	mac := "/Applications/scribble-gui.app/Contents/MacOS/scribble-gui"
	for _, c := range []struct {
		exe, goos, goarch, version string
		want                       bool
	}{
		{"/apps/scribble-gui.exe", "windows", "amd64", "v1.0.0", true},
		{mac, "darwin", "arm64", "v1.0.0", true},
		{mac, "darwin", "arm64", "dev", false},
		{"/apps/scribble-gui.exe", "windows", "amd64", "", false},
		{"/usr/bin/scribble-gui", "linux", "amd64", "v1.0.0", false},
	} {
		if got := newUpdater(c.exe, c.goos, c.goarch, c.version, nil) != nil; got != c.want {
			t.Errorf("an updater for %+v: %v", c, got)
		}
	}
}

// fakeRelease serves release v1.2.3, the latest, with a Windows app holding
// program.
func fakeRelease(t *testing.T, program string) string {
	t.Helper()
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	tw := tar.NewWriter(gz)
	err := tw.WriteHeader(&tar.Header{Name: "scribble-gui.exe", Mode: 0o755, Size: int64(len(program)), Typeflag: tar.TypeReg})
	_, werr := tw.Write([]byte(program))
	if err := errors.Join(err, werr, tw.Close(), gz.Close()); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			http.Redirect(w, r, "/tag/v1.2.3", http.StatusFound)
		case "/tag/v1.2.3":
		case "/download/v1.2.3/scribble_v1.2.3_windows_amd64.tar.gz":
			w.Write(b.Bytes())
		case "/download/v1.2.3/scribble_v1.2.3_windows_amd64.sha512":
			fmt.Fprintf(w, "%x  scribble_v1.2.3_windows_amd64.tar.gz\n", sha512.Sum512(b.Bytes()))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// installed is an updater of an app at version, started with env.
func installed(t *testing.T, version, program string, env []string) (*updater, string) {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "scribble-gui.exe")
	if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	u := newUpdater(exe, "windows", "amd64", version, env)
	u.app.Releases = fakeRelease(t, program)
	return u, exe
}

// The new version gets the environment from before .env was read, without the
// login in it, and starts once the hotkeys are free.
func TestNewVersionGetsTheOriginalEnvironment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake app is a shell script")
	}
	for _, name := range []string{envURL, envToken, envRefresh, envExpiry, envRefreshExpiry} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
	t.Setenv("SCRIBBLE_HOTKEY", "none")
	env := os.Environ()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("SCRIBBLE_TOKEN=saved\nSCRIBBLE_URL=http://notes\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := loadEnv(dir); err != nil {
		t.Fatal(err)
	}
	if os.Getenv(envToken) != "saved" {
		t.Fatal("the .env file was not loaded")
	}

	out := filepath.Join(dir, "out")
	u, _ := installed(t, "v1.0.0", "#!/bin/sh\nenv > '"+out+".tmp' && mv '"+out+".tmp' '"+out+"'\n", env)
	released, retaken := false, false
	u.release, u.retake = func() { released = true }, func() { retaken = true }
	if err := u.Download(context.Background(), "v1.2.3"); err != nil {
		t.Fatal(err)
	}
	if err := u.Install(); err != nil {
		t.Fatal(err)
	}
	if !released || retaken {
		t.Errorf("hotkeys released %v, taken back %v", released, retaken)
	}
	var got []byte
	for deadline := time.Now().Add(10 * time.Second); got == nil; time.Sleep(10 * time.Millisecond) {
		if got, _ = os.ReadFile(out); got == nil && time.Now().After(deadline) {
			t.Fatal("the new version did not run")
		}
	}
	lines := strings.Split(string(got), "\n")
	if !slices.Contains(lines, "SCRIBBLE_HOTKEY=none") {
		t.Error("the new version lacks a variable from the original environment")
	}
	for _, l := range lines {
		if strings.HasPrefix(l, envToken+"=") || strings.HasPrefix(l, envURL+"=") {
			t.Errorf("the new version got %s from .env", l)
		}
	}
}

func TestVersionThatDoesNotStartIsUndone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("tested with a file Linux and macOS can't run")
	}
	for name, program := range map[string]string{"not a program": "\x00", "fails at once": "#!/bin/sh\nexit 2\n"} {
		t.Run(name, func(t *testing.T) {
			u, exe := installed(t, "v1.0.0", program, os.Environ())
			retaken := false
			u.retake = func() { retaken = true }
			if err := u.Download(context.Background(), "v1.2.3"); err != nil {
				t.Fatal(err)
			}
			if err := u.Install(); err == nil || !strings.Contains(err.Error(), "could not be started") {
				t.Errorf("error %v, want that it could not be started", err)
			}
			if !retaken {
				t.Error("the hotkeys were not taken back")
			}
			if b, _ := os.ReadFile(exe); string(b) != "old" {
				t.Errorf("the installed app is %q, want the old one", b)
			}
		})
	}
}

func TestUnknownServerVersionGivesTheLatestRelease(t *testing.T) {
	u, exe := installed(t, "v1.0.0", "new", nil)
	if err := u.Download(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(exe+".new", "scribble-gui.exe")); string(b) != "new" {
		t.Errorf("downloaded %q", b)
	}
	u, _ = installed(t, "v1.2.3", "new", nil)
	if err := u.Download(context.Background(), "dev"); err == nil || !strings.Contains(err.Error(), "no newer release") {
		t.Errorf("error %v, want that this is the latest", err)
	}
}
