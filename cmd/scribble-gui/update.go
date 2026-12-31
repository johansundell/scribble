package main

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/selfupdate"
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
		cmd := exec.Command(program)
		cmd.Env = u.env
		if err := cmd.Start(); err != nil {
			u.retake()
			return err
		}
		_ = cmd.Process.Release()
		return nil
	})
}

// Discard implements gui.Updater.
func (u *updater) Discard() { u.app.Discard() }
