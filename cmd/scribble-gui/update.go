package main

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	"fyne.io/fyne/v2"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/selfupdate"
)

const (
	// startWait is how long the new version is watched: if it fails within
	// it, the old one is put back.
	startWait = time.Second
	// removeOldAfter is how long the new version runs before it removes the
	// old one, well after startWait.
	removeOldAfter = 10 * time.Second
)

// updater is Update and restart (#370), a gui.Updater.
type updater struct {
	app     *selfupdate.App
	version string // the running release
	// env is the environment scribble-gui was started with, for the new
	// version. With the values loadEnv adds, it would take the saved login
	// for one set by hand, and not renew it.
	env []string
	// release gives up what the new version needs before it starts, and
	// retake takes it back if it did not start. Set by startUI.
	release, retake func()
}

// releaseVersion is the release this app is, given the version built into it
// and what Fyne's packager noted. The Windows build has only the latter, as
// fyne-cross loses our -ldflags. In a dev build, which is not packaged,
// meta.Release is false and meta.Version is a made-up 0.0.1.
func releaseVersion(built string, meta fyne.AppMetadata) string {
	if !client.IsRelease(built) && meta.Release {
		return "v" + meta.Version
	}
	return built
}

// newUpdater is the updater of the program exe, which is release version and
// was started with env on goos and goarch. It is nil when exe is not a
// released app: on Linux, in a dev build and outside a .app on macOS.
func newUpdater(exe, goos, goarch, version string, env []string) *updater {
	app := selfupdate.Find(exe, goos, goarch)
	if app == nil || !client.IsRelease(version) {
		return nil
	}
	return &updater{app: app, version: version, env: env, release: func() {}, retake: func() {}}
}

// Download implements gui.Updater.
func (u *updater) Download(ctx context.Context, version string) error {
	if !client.IsRelease(version) {
		latest, err := u.app.Latest(ctx)
		if err != nil {
			return err
		}
		if !client.NewerRelease(u.version, latest) {
			return fmt.Errorf("There is no newer release than this one, %s.", u.version)
		}
		version = latest
	}
	return u.app.Download(ctx, version)
}

// Install implements gui.Updater.
func (u *updater) Install() error {
	// A login renewed meanwhile would be saved in the app that goes.
	savingLogin.Lock()
	defer savingLogin.Unlock()
	return u.app.Replace(func(program string) error {
		u.release()
		err := startApp(program, u.env)
		if err != nil {
			u.retake()
		}
		return err
	})
}

// startApp starts program with the environment env, to go on when this
// process ends. It is an error if program fails within startWait.
func startApp(program string, env []string) error {
	cmd := exec.Command(program)
	cmd.Env = env
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	select {
	case err := <-ended:
		return err
	case <-time.After(startWait):
		return nil
	}
}

// Discard implements gui.Updater.
func (u *updater) Discard() { u.app.Discard() }
