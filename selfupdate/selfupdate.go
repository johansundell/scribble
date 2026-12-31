// Package selfupdate replaces the installed desktop app with another release
// from GitHub (#370). It handles the apps that are released: scribble-gui.exe
// on Windows and scribble-gui.app on macOS.
//
// The new app is downloaded and unpacked into a folder beside the installed
// one, <app>.new, so that putting it in place is a rename on the same disk.
// The installed app becomes <app>.old, which the next start removes.
//
// The errors are sentences to show the user.
package selfupdate

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/johansundell/scribble/client"
)

// App is an installed desktop app that can be replaced.
type App struct {
	// Releases is the address of the releases on GitHub. Tests change it.
	Releases string

	path    string // scribble-gui.exe or scribble-gui.app, as it is named here
	archive string // the release archive's name without .tar.gz; %s is the tag
	member  string // the app's name in the archive
	program string // the program to start, relative to a .app; "" for an exe

	replacing sync.Mutex // keeps RemoveOld out of a Replace
}

// Find is the installed app that the program exe belongs to, or nil if there
// is no released app for the system goos on goarch, or exe is not in one.
func Find(exe, goos, goarch string) *App {
	a := &App{Releases: client.Releases}
	switch {
	case goos == "windows" && goarch == "amd64":
		a.path = exe
		a.archive = "scribble_%s_windows_amd64"
		a.member = "scribble-gui.exe"
	case goos == "darwin" && (goarch == "arm64" || goarch == "amd64"):
		a.program = "Contents/MacOS/scribble-gui"
		bundle, inBundle := strings.CutSuffix(filepath.ToSlash(exe), "/"+a.program)
		if !inBundle || !strings.HasSuffix(bundle, ".app") {
			return nil
		}
		a.path = filepath.FromSlash(bundle)
		a.archive = "scribble-gui_%s_darwin_" + goarch
		a.member = "scribble-gui.app"
	default:
		return nil
	}
	return a
}

func (a *App) oldPath() string { return a.path + ".old" }
func (a *App) newDir() string  { return a.path + ".new" }

// RemoveOld removes the app an earlier Replace put aside. If it can't,
// because a copy of it is still running, the next call tries again.
//
// Call it once this app has run for a while: until then the version before
// may still put itself back, see Replace.
func (a *App) RemoveOld() error {
	a.replacing.Lock()
	defer a.replacing.Unlock()
	return os.RemoveAll(a.oldPath())
}

// Discard removes what Download unpacked.
func (a *App) Discard() { _ = os.RemoveAll(a.newDir()) }

// Latest is the tag of the latest release.
func (a *App) Latest(ctx context.Context) (string, error) {
	resp, err := get(ctx, a.Releases+"/latest")
	if err != nil {
		return "", fmt.Errorf("The latest release could not be looked up: %w.", err)
	}
	resp.Body.Close()
	// GitHub redirects to the release's page, .../releases/tag/<tag>.
	tag := path.Base(resp.Request.URL.Path)
	if resp.StatusCode != http.StatusOK || !client.IsRelease(tag) {
		return "", fmt.Errorf("The latest release could not be looked up: GitHub answered %s.", resp.Status)
	}
	return tag, nil
}

// Download downloads the app of release tag, checks it and unpacks it beside
// the installed one, for Replace. It first makes sure that it can write there.
func (a *App) Download(ctx context.Context, tag string) (err error) {
	a.Discard() // left by an update that was interrupted
	if err := os.Mkdir(a.newDir(), 0o700); err != nil {
		return fmt.Errorf("Scribble can't update itself, because the folder it is in can't be written to: %w.", err)
	}
	defer func() {
		if err != nil {
			a.Discard()
		}
	}()
	name := fmt.Sprintf(a.archive, tag)
	want, err := a.checksum(ctx, tag, name)
	if err != nil {
		return err
	}
	file := filepath.Join(a.newDir(), "download.tar.gz")
	got, err := a.save(ctx, tag, name+".tar.gz", file)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("The download for %s does not match its checksum. Nothing was replaced.", tag)
	}
	if err := a.unpack(file); err != nil {
		return fmt.Errorf("The download for %s could not be unpacked: %w. Nothing was replaced.", tag, err)
	}
	return nil
}

func get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	return http.DefaultClient.Do(req)
}

// open starts downloading file name of release tag.
func (a *App) open(ctx context.Context, tag, name string) (io.ReadCloser, error) {
	resp, err := get(ctx, a.Releases+"/download/"+tag+"/"+name)
	if err != nil {
		return nil, downloadError(tag, err)
	}
	if resp.StatusCode == http.StatusOK {
		return resp.Body, nil
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		// The macOS app is built after the release is published.
		return nil, fmt.Errorf("The download for %s is not ready yet. Try again in a few minutes.", tag)
	}
	return nil, downloadError(tag, fmt.Errorf("GitHub answered %s", resp.Status))
}

func downloadError(tag string, err error) error {
	return fmt.Errorf("%s could not be downloaded: %w. Nothing was replaced.", tag, err)
}

// checksum is the SHA-512 in archive name's .sha512 file, which holds it and
// the archive's file name as shasum writes them.
func (a *App) checksum(ctx context.Context, tag, name string) (string, error) {
	body, err := a.open(ctx, tag, name+".sha512")
	if err != nil {
		return "", err
	}
	defer body.Close()
	b, err := io.ReadAll(io.LimitReader(body, 4096))
	if err != nil {
		return "", downloadError(tag, err)
	}
	fields := strings.Fields(string(b))
	if len(fields) == 0 {
		return "", downloadError(tag, errors.New("its checksum file is empty"))
	}
	return strings.ToLower(fields[0]), nil
}

// save downloads file name of release tag to the file at to, and returns its
// SHA-512.
func (a *App) save(ctx context.Context, tag, name, to string) (string, error) {
	body, err := a.open(ctx, tag, name)
	if err != nil {
		return "", err
	}
	defer body.Close()
	f, err := os.Create(to)
	if err != nil {
		return "", downloadError(tag, err)
	}
	sum := sha512.New()
	_, err = io.Copy(io.MultiWriter(f, sum), body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", downloadError(tag, err)
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

// unpack takes only the app out of the archive at file, into newDir, and
// removes the archive.
func (a *App) unpack(file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer func() {
		f.Close()
		os.Remove(file)
	}()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(a.newDir()) // keeps every name inside it
	if err != nil {
		return err
	}
	defer root.Close()
	for tr := tar.NewReader(gz); ; {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		name := path.Clean(h.Name)
		if name != a.member && !strings.HasPrefix(name, a.member+"/") {
			continue
		}
		if err := unpackEntry(root, name, h, tr); err != nil {
			return err
		}
	}
	if info, err := root.Stat(path.Join(a.member, a.program)); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not in it", a.member)
	}
	return nil
}

func unpackEntry(root *os.Root, name string, h *tar.Header, r io.Reader) error {
	switch h.Typeflag {
	case tar.TypeDir:
		return root.MkdirAll(name, 0o755)
	case tar.TypeReg:
	default:
		return fmt.Errorf("%s is neither a file nor a folder", name)
	}
	if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, h.FileInfo().Mode().Perm())
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	if err == nil {
		err = f.Sync() // on disk before the installed app goes
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// Replace puts the app Download unpacked in the installed one's place and
// calls start with the program to run. If a step fails, start included, the
// installed app is put back. Nothing may change the .env file meanwhile: on
// macOS it is inside the app, and is copied to the new one.
func (a *App) Replace(start func(program string) error) error {
	a.replacing.Lock()
	defer a.replacing.Unlock()
	// If an earlier Replace could not put the installed app back, the only
	// one left is the old one, which is removed below.
	if _, err := os.Stat(a.path); err != nil {
		return fmt.Errorf("The installed version is not in its place: %w. If %s exists, rename it back.", err, a.oldPath())
	}
	unpacked := filepath.Join(a.newDir(), a.member)
	if a.program != "" {
		if err := copyEnv(filepath.Join(a.path, filepath.Dir(a.program)), filepath.Join(unpacked, filepath.Dir(a.program))); err != nil {
			return fmt.Errorf("The saved login could not be copied to the new version: %w. Nothing was replaced.", err)
		}
	}
	if err := os.RemoveAll(a.oldPath()); err != nil {
		return fmt.Errorf("The version before this one could not be removed: %w. Quit any other Scribble that is running and try again.", err)
	}
	if err := os.Rename(a.path, a.oldPath()); err != nil {
		return fmt.Errorf("The installed version could not be moved aside: %w. Nothing was replaced.", err)
	}
	if err := os.Rename(unpacked, a.path); err != nil {
		return a.putBack(fmt.Errorf("The new version could not be put in place: %w.", err))
	}
	if err := start(filepath.Join(a.path, a.program)); err != nil {
		err = fmt.Errorf("The new version could not be started: %w.", err)
		if merr := os.Rename(a.path, unpacked); merr != nil {
			return a.notPutBack(err, merr)
		}
		return a.putBack(err)
	}
	a.Discard()
	return nil
}

// putBack undoes moving the installed app aside, after err.
func (a *App) putBack(err error) error {
	if merr := os.Rename(a.oldPath(), a.path); merr != nil {
		return a.notPutBack(err, merr)
	}
	return fmt.Errorf("%w The old version was put back.", err)
}

func (a *App) notPutBack(err, merr error) error {
	return fmt.Errorf("%w The old version could not be put back (%w). It is at %s.", err, merr, a.oldPath())
}

// copyEnv copies the .env file, and the backup envfile may have made of it,
// from folder from to folder to, with their permissions. A symlink stays one.
func copyEnv(from, to string) error {
	for _, name := range []string{".env", ".env.bak"} {
		src, dst := filepath.Join(from, name), filepath.Join(to, name)
		info, err := os.Lstat(src)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			target, err := os.Readlink(src)
			if err == nil {
				err = os.Symlink(target, dst)
			}
			if err != nil {
				return err
			}
			continue
		}
		b, err := os.ReadFile(src)
		if err == nil {
			err = os.WriteFile(dst, b, 0o600)
		}
		if err == nil {
			err = os.Chmod(dst, info.Mode().Perm())
		}
		if err != nil {
			return err
		}
	}
	return nil
}
