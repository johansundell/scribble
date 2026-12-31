package selfupdate_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha512"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/johansundell/scribble/selfupdate"
)

const (
	winArchive = "scribble_v1.2.3_windows_amd64"
	macArchive = "scribble-gui_v1.2.3_darwin_arm64"
	macProgram = "Contents/MacOS/scribble-gui"
)

type file struct {
	name, body string
	mode       int64
}

// targz is an archive of files, as make dist and the macOS workflow make them.
func targz(t *testing.T, files ...file) []byte {
	t.Helper()
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	tw := tar.NewWriter(gz)
	for _, f := range files {
		h := &tar.Header{Name: f.name, Mode: f.mode, Size: int64(len(f.body)), Typeflag: tar.TypeReg}
		if strings.HasSuffix(f.name, "/") {
			h.Typeflag = tar.TypeDir
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(f.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(tw.Close(), gz.Close()); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func winFiles() []file {
	return []file{{"scribble-gui.exe", "new", 0o755}, {"scribble-server.exe", "server", 0o755}, {"sn.exe", "sn", 0o755}}
}

func macFiles() []file {
	return []file{
		{"scribble-gui.app/", "", 0o755},
		{"scribble-gui.app/Contents/Info.plist", "new plist", 0o644},
		{"scribble-gui.app/" + macProgram, "new", 0o755},
	}
}

// releases is a fake GitHub whose latest release is v1.2.3, with files.
func releases(t *testing.T, files map[string][]byte) string {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/releases/tag/v1.2.3", http.StatusFound)
	})
	mux.HandleFunc("/releases/tag/v1.2.3", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("/releases/download/v1.2.3/{file}", func(w http.ResponseWriter, r *http.Request) {
		b, ok := files[r.PathValue("file")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(b)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL + "/releases"
}

// release is archive name and its checksum, as files of a release.
func release(name string, archive []byte) map[string][]byte {
	return map[string][]byte{
		name + ".tar.gz": archive,
		name + ".sha512": fmt.Appendf(nil, "%x  %s.tar.gz\n", sha512.Sum512(archive), name),
	}
}

func write(t *testing.T, path, body string, mode fs.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	if b, err := os.ReadFile(path); err != nil || string(b) != want {
		t.Errorf("%s holds %q (%v), want %q", path, b, err, want)
	}
}

func assertGone(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("%s is still there (%v)", path, err)
	}
}

// installWin is an installed scribble-gui.exe with a login, and its path.
func installWin(t *testing.T, url string) (*selfupdate.App, string) {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "scribble-gui.exe")
	write(t, exe, "old", 0o755)
	write(t, filepath.Join(filepath.Dir(exe), ".env"), "login", 0o600)
	a := selfupdate.Find(exe, "windows", "amd64")
	a.Releases = url
	return a, exe
}

// installMac is an installed scribble-gui.app with a login, and its path.
func installMac(t *testing.T, url string) (*selfupdate.App, string) {
	t.Helper()
	app := filepath.Join(t.TempDir(), "scribble-gui.app")
	write(t, filepath.Join(app, macProgram), "old", 0o755)
	write(t, filepath.Join(app, "Contents/MacOS/.env"), "login", 0o640)
	a := selfupdate.Find(filepath.Join(app, macProgram), "darwin", "arm64")
	a.Releases = url
	return a, app
}

func TestFindOnlyReleasedApps(t *testing.T) {
	for _, c := range []struct {
		exe, goos, goarch string
		want              bool
	}{
		{"/apps/scribble-gui.exe", "windows", "amd64", true},
		{"/apps/scribble-gui.exe", "windows", "arm64", false},
		{"/Applications/scribble-gui.app/" + macProgram, "darwin", "arm64", true},
		{"/Applications/My notes.app/" + macProgram, "darwin", "amd64", true},
		{"/usr/local/bin/scribble-gui", "darwin", "arm64", false},
		{"/usr/bin/scribble-gui", "linux", "amd64", false},
	} {
		if got := selfupdate.Find(c.exe, c.goos, c.goarch) != nil; got != c.want {
			t.Errorf("Find(%q, %s, %s) found = %v, want %v", c.exe, c.goos, c.goarch, got, c.want)
		}
	}
}

func TestLatest(t *testing.T) {
	a, _ := installWin(t, releases(t, nil))
	if tag, err := a.Latest(context.Background()); err != nil || tag != "v1.2.3" {
		t.Errorf("Latest = %q, %v", tag, err)
	}
	a.Releases += "/missing"
	if tag, err := a.Latest(context.Background()); err == nil {
		t.Errorf("Latest without releases = %q, want an error", tag)
	}
}

func TestUpdateOnWindows(t *testing.T) {
	a, exe := installWin(t, releases(t, release(winArchive, targz(t, winFiles()...))))
	if err := a.Download(context.Background(), "v1.2.3"); err != nil {
		t.Fatal(err)
	}
	assertFile(t, exe, "old") // until Replace
	assertGone(t, filepath.Join(exe+".new", "sn.exe"))

	var started string
	if err := a.Replace(func(program string) error { started = program; return nil }); err != nil {
		t.Fatal(err)
	}
	if started != exe {
		t.Errorf("started %q, want %q", started, exe)
	}
	assertFile(t, exe, "new")
	assertFile(t, exe+".old", "old")
	assertFile(t, filepath.Join(filepath.Dir(exe), ".env"), "login")
	assertGone(t, exe+".new")

	if err := a.RemoveOld(); err != nil {
		t.Fatal(err)
	}
	assertGone(t, exe+".old")
	assertFile(t, exe, "new")
}

func TestUpdateOnMacOSKeepsTheLogin(t *testing.T) {
	a, app := installMac(t, releases(t, release(macArchive, targz(t, macFiles()...))))
	if err := a.Download(context.Background(), "v1.2.3"); err != nil {
		t.Fatal(err)
	}
	// Renewed since the download.
	env := filepath.Join(app, "Contents/MacOS/.env")
	write(t, env, "renewed login", 0)

	var started string
	if err := a.Replace(func(program string) error { started = program; return nil }); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(app, macProgram); started != want {
		t.Errorf("started %q, want %q", started, want)
	}
	assertFile(t, started, "new")
	assertFile(t, env, "renewed login")
	assertFile(t, filepath.Join(app, "Contents/Info.plist"), "new plist")
	if runtime.GOOS != "windows" {
		for path, want := range map[string]fs.FileMode{env: 0o640, started: 0o755} {
			if info, err := os.Stat(path); err != nil || info.Mode().Perm() != want {
				t.Errorf("%s has mode %v (%v), want %v", path, info.Mode(), err, want)
			}
		}
	}
	if err := a.RemoveOld(); err != nil {
		t.Fatal(err)
	}
	assertGone(t, app+".old")
}

func TestSymlinkedLoginStaysALink(t *testing.T) {
	a, app := installMac(t, releases(t, release(macArchive, targz(t, macFiles()...))))
	env, target := filepath.Join(app, "Contents/MacOS/.env"), filepath.Join(t.TempDir(), "my.env")
	write(t, target, "shared login", 0o600)
	if err := errors.Join(os.Remove(env), os.Symlink(target, env)); err != nil {
		t.Skip(err)
	}
	if err := a.Download(context.Background(), "v1.2.3"); err != nil {
		t.Fatal(err)
	}
	if err := a.Replace(func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if got, err := os.Readlink(env); err != nil || got != target {
		t.Errorf(".env links to %q (%v), want %q", got, err, target)
	}
}

func TestDownloadThatFailsReplacesNothing(t *testing.T) {
	good := targz(t, winFiles()...)
	checksum := release(winArchive, good)[winArchive+".sha512"]
	for _, c := range []struct {
		name  string
		files map[string][]byte
		want  string
	}{
		{"not there yet", nil, "The download for v1.2.3 is not ready yet. Try again in a few minutes."},
		{"only the checksum is there", map[string][]byte{winArchive + ".sha512": checksum}, "is not ready yet"},
		{"wrong checksum", map[string][]byte{winArchive + ".sha512": checksum, winArchive + ".tar.gz": []byte("other")}, "does not match its checksum"},
		{"empty checksum", map[string][]byte{winArchive + ".sha512": nil}, "checksum file is empty"},
		{"without the app", release(winArchive, targz(t, winFiles()[1:]...)), "scribble-gui.exe is not in it"},
		{"broken archive", release(winArchive, good[:len(good)/2]), "could not be unpacked"},
		{"not an archive", release(winArchive, []byte("hello")), "could not be unpacked"},
		{"the app outside its folder", release(winArchive, targz(t, file{"../scribble-gui.exe", "evil", 0o755})), "is not in it"},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, exe := installWin(t, releases(t, c.files))
			err := a.Download(context.Background(), "v1.2.3")
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %v, want %q in it", err, c.want)
			}
			assertFile(t, exe, "old")
			assertGone(t, exe+".new")
		})
	}
}

func TestDownloadCutOff(t *testing.T) {
	archive := targz(t, winFiles()...)
	files := release(winArchive, archive)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Base(r.URL.Path)
		if strings.HasSuffix(name, ".sha512") {
			w.Write(files[name])
			return
		}
		w.Header().Set("Content-Length", fmt.Sprint(len(archive)))
		w.Write(archive[:len(archive)/2])
	}))
	defer srv.Close()
	a, exe := installWin(t, srv.URL)
	if err := a.Download(context.Background(), "v1.2.3"); err == nil || !strings.Contains(err.Error(), "could not be downloaded") {
		t.Errorf("error %v, want that it could not be downloaded", err)
	}
	assertFile(t, exe, "old")
	assertGone(t, exe+".new")
}

func TestNoNetwork(t *testing.T) {
	srv := httptest.NewServer(nil)
	srv.Close()
	a, exe := installWin(t, srv.URL)
	if err := a.Download(context.Background(), "v1.2.3"); err == nil || !strings.Contains(err.Error(), "could not be downloaded") {
		t.Errorf("error %v, want that it could not be downloaded", err)
	}
	assertFile(t, exe, "old")
}

func TestFolderThatCannotBeWrittenToIsSaidBeforeDownloading(t *testing.T) {
	asked := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { asked = true }))
	defer srv.Close()
	a, exe := installWin(t, srv.URL)
	dir := filepath.Dir(exe)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o700)
	if os.Mkdir(filepath.Join(dir, "probe"), 0o700) == nil {
		t.Skip("this user can write anywhere")
	}
	if err := a.Download(context.Background(), "v1.2.3"); err == nil || !strings.Contains(err.Error(), "can't be written to") {
		t.Errorf("error %v, want that the folder can't be written to", err)
	}
	if asked {
		t.Error("it downloaded first")
	}
}

func TestOldAppComesBackWhenTheNewOneDoesNotStart(t *testing.T) {
	a, app := installMac(t, releases(t, release(macArchive, targz(t, macFiles()...))))
	if err := a.Download(context.Background(), "v1.2.3"); err != nil {
		t.Fatal(err)
	}
	err := a.Replace(func(string) error { return errors.New("no such luck") })
	if err == nil || !strings.Contains(err.Error(), "no such luck") || !strings.Contains(err.Error(), "The old version was put back.") {
		t.Errorf("error %v", err)
	}
	assertFile(t, filepath.Join(app, macProgram), "old")
	assertFile(t, filepath.Join(app, "Contents/MacOS/.env"), "login")
	assertGone(t, app+".old")
}

// After a rollback that failed too, the app is only at .old: trying again must
// not remove it.
func TestTheOnlyCopyIsNotRemoved(t *testing.T) {
	a, app := installMac(t, releases(t, release(macArchive, targz(t, macFiles()...))))
	if err := os.Rename(app, app+".old"); err != nil {
		t.Fatal(err)
	}
	if err := a.Download(context.Background(), "v1.2.3"); err != nil {
		t.Fatal(err)
	}
	if err := a.Replace(func(string) error { return nil }); err == nil {
		t.Error("it replaced an app that is not there")
	}
	assertFile(t, filepath.Join(app+".old", macProgram), "old")
	assertFile(t, filepath.Join(app+".old", "Contents/MacOS/.env"), "login")
}

func TestOldAppComesBackWhenTheNewOneCannotBePutInPlace(t *testing.T) {
	a, exe := installWin(t, "")
	// Nothing was downloaded, so the second rename fails.
	started := false
	err := a.Replace(func(string) error { started = true; return nil })
	if err == nil || !strings.Contains(err.Error(), "The old version was put back.") {
		t.Errorf("error %v", err)
	}
	if started {
		t.Error("it started something")
	}
	assertFile(t, exe, "old")
	assertGone(t, exe+".old")
}
