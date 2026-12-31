package gui

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
)

// Update and restart (#370): the app downloads another release, puts it in
// its own place and starts it.

// updateText is the button and the link that start it.
const updateText = "Update and restart"

// updateTimeout is how long downloading a release may take.
const updateTimeout = 15 * time.Minute

// Updater replaces this app with another release. Its errors are sentences to
// show the user.
type Updater interface {
	// Download gets the release version ready to install, or the latest one
	// if version is not a release. The installed app is left alone.
	Download(ctx context.Context, version string) error
	// Install puts the downloaded release in the installed app's place and
	// starts it. If it can't, the installed app is put back.
	Install() error
	// Discard throws away what Download got.
	Discard()
}

// update asks about unsaved changes, as Quit does, then updates.
func (ui *UI) update() { ui.unlessUnsaved(ui.downloadUpdate) }

// downloadUpdate downloads the release the server runs behind a dialog that
// can cancel it, then installs it.
func (ui *UI) downloadUpdate() {
	if ui.updating {
		return
	}
	ui.updating = true
	version, _ := ui.c.ServerVersion()
	what := "Scribble " + version
	if !client.IsRelease(version) {
		version, what = "", "the latest Scribble"
	}
	discarded := ""
	if ui.hasUnsavedChanges() {
		discarded = ui.Editor.Text
	}

	ctx, cancel := context.WithTimeout(context.Background(), updateTimeout)
	bar := widget.NewProgressBarInfinite()
	d := dialog.NewCustom("Update Scribble", "Cancel",
		container.NewVBox(widget.NewLabel("Downloading "+what+"…"), bar), ui.w)
	d.SetOnClosed(cancel)
	d.Resize(fyne.NewSize(360, d.MinSize().Height))
	d.Show()
	go func() {
		err := ui.Updater.Download(ctx, version)
		if err == nil {
			err = ctx.Err()
		}
		if err == nil {
			// The new version takes over the notes on disk. Not on the UI
			// thread, as it waits for a sync under way.
			ui.store.Suspend()
		}
		onUI(func() {
			ui.updating = false
			bar.Stop()
			cancelled := errors.Is(ctx.Err(), context.Canceled)
			if !cancelled {
				d.Hide()
				if err == nil {
					err = ui.installUpdate(discarded)
				}
				if err == nil {
					ui.exit()
					return
				}
			}
			ui.Updater.Discard()
			rerr := ui.store.Resume()
			switch {
			case rerr != nil:
				rerr = fmt.Errorf("Edits can't be saved until you quit Scribble and start it again: %w.", rerr)
				if !cancelled {
					rerr = fmt.Errorf("%w %w", err, rerr)
				}
				ui.showUpdateProblem(version, rerr)
			case !cancelled:
				ui.showUpdateProblem(version, err)
			}
		})
	}()
}

// installUpdate installs the downloaded release and starts it. discarded is
// the unsaved text the user agreed to lose, "" if none.
func (ui *UI) installUpdate(discarded string) error {
	// A sync during the download may have put an edit the server refused back
	// in the editor, and that takes it out of the queue on disk.
	if ui.hasUnsavedChanges() && ui.Editor.Text != discarded {
		return errors.New("The server refused an edit, which is now back in the editor. Save it, then update again.")
	}
	return ui.Updater.Install()
}

// showUpdateProblem says why updating to version, "" for the latest, failed,
// with a link to download it by hand.
func (ui *UI) showUpdateProblem(version string, err error) {
	page := client.ReleasesURL
	if version != "" {
		page = releaseURL + version
	}
	u, _ := url.Parse(page)
	msg := widget.NewLabel(err.Error())
	msg.Wrapping = fyne.TextWrapWord
	d := dialog.NewCustom("Scribble was not updated", "Close",
		container.NewVBox(msg, widget.NewHyperlink("Open the release page", u)), ui.w)
	d.Resize(fyne.NewSize(460, d.MinSize().Height))
	d.Show()
}
