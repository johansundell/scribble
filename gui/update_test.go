package gui_test

import (
	"context"
	"errors"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/gui"
	"github.com/johansundell/scribble/offline"
)

// fakeUpdater is a gui.Updater that records what is asked of it.
type fakeUpdater struct {
	downloadErr, installErr error
	wait                    bool // Download waits until it is cancelled
	onInstall               func()

	versions             []string
	installed, discarded int
}

func (f *fakeUpdater) Download(ctx context.Context, version string) error {
	f.versions = append(f.versions, version)
	if f.wait {
		<-ctx.Done()
		return ctx.Err()
	}
	return f.downloadErr
}

func (f *fakeUpdater) Install() error {
	f.installed++
	if f.onInstall != nil {
		f.onInstall()
	}
	return f.installErr
}

func (f *fakeUpdater) Discard() { f.discarded++ }

// uiQueue holds what the download hands to the UI thread; the returned
// function runs the next of it.
func uiQueue(t *testing.T) (next func()) {
	t.Helper()
	q := make(chan func(), 10)
	t.Cleanup(gui.SetOnUIForTest(func(f func()) { q <- f }))
	return func() {
		t.Helper()
		select {
		case f := <-q:
			f()
		case <-time.After(10 * time.Second):
			t.Fatal("the download did not end")
		}
	}
}

// openToUpdate opens an app at v0.1.0 on a server at v0.2.0, with a note
// "Ideas" open and a tray.
func openToUpdate(t *testing.T, up gui.Updater) (*gui.UI, *spyWindow) {
	t.Helper()
	setGUIVersion(t, "v0.1.0")
	c := newServerAt(t, "v0.2.0")
	other := client.New(c.BaseURL, "tok") // c is not to know the version yet
	other.APILevel = 2
	create(t, other, "# Ideas\nfly")
	plugged := plug(c)
	plugged.unplugged.Store(true) // the first sync must see the Updater
	ui, w := openWithSpy(t, c)
	ui.Updater = up
	ui.SetupTray(&fakeTray{}, nil)
	plugged.unplugged.Store(false)
	ui.Sync()
	ui.List.Select(0)
	return ui, w
}

func overlayText(w fyne.Window) string {
	top := w.Canvas().Overlays().Top()
	if top == nil {
		return ""
	}
	var out []string
	for _, o := range test.LaidOutObjects(top) {
		switch o := o.(type) {
		case *widget.Label:
			out = append(out, o.Text)
		case *widget.Hyperlink:
			out = append(out, o.Text+" "+o.URL.String())
		}
	}
	return strings.Join(out, "\n")
}

func TestNewReleaseLinkUpdatesAndQuits(t *testing.T) {
	next := uiQueue(t)
	up := &fakeUpdater{}
	ui, w := openToUpdate(t, up)
	if want := "Scribble v0.2.0 is available · Update and restart"; ui.NewRelease.Text != want {
		t.Errorf("the link says %q, want %q", ui.NewRelease.Text, want)
	}
	if up.versions != nil {
		t.Fatal("it updated without a click")
	}

	ui.NewRelease.OnTapped()
	if got := overlayText(w); !strings.Contains(got, "Downloading Scribble v0.2.0…") {
		t.Errorf("the dialog says %q", got)
	}
	next()
	if !slices.Equal(up.versions, []string{"v0.2.0"}) || up.installed != 1 {
		t.Errorf("downloaded %v, installed %d times", up.versions, up.installed)
	}
	if !w.closed {
		t.Error("the app did not quit; the tray must not keep it")
	}
}

func TestAboutUpdates(t *testing.T) {
	next := uiQueue(t)
	up := &fakeUpdater{}
	_, w := openToUpdate(t, up)
	menuItem(t, w, "Help", "About Scribble").Action()
	for _, o := range test.LaidOutObjects(w.Canvas().Overlays().Top()) {
		if l, ok := o.(*widget.Hyperlink); ok && strings.HasSuffix(l.Text, "Update and restart") {
			l.OnTapped()
			next()
			if up.installed != 1 || !w.closed {
				t.Errorf("installed %d times, quit %v", up.installed, w.closed)
			}
			return
		}
	}
	t.Error("About has no Update and restart")
}

func TestTooOldAppUpdates(t *testing.T) {
	next := uiQueue(t)
	c := newServerAt(t, "v0.2.0")
	c.APILevel = 1
	cb := plug(c)
	cb.unplugged.Store(true)
	ui, w := openWithSpy(t, c)
	up := &fakeUpdater{}
	ui.Updater = up
	cb.unplugged.Store(false)
	ui.Sync()
	if !ui.Upgrade.Visible() || ui.UpgradeButton.Text != "Update and restart" || strings.Contains(ui.UpgradeLabel.Text, "Download") {
		t.Errorf("shown %v: %q [%s]", ui.Upgrade.Visible(), ui.UpgradeLabel.Text, ui.UpgradeButton.Text)
	}
	ui.UpgradeButton.OnTapped()
	next()
	if !slices.Equal(up.versions, []string{"v0.2.0"}) || !w.closed {
		t.Errorf("downloaded %v, quit %v", up.versions, w.closed)
	}
}

// A server that is not a release leaves the choice to the Updater.
func TestUnknownServerVersionUpdatesToTheLatest(t *testing.T) {
	next := uiQueue(t)
	c := newServerAt(t, "dev")
	c.APILevel = 1
	ui, w := openWithSpy(t, c)
	up := &fakeUpdater{downloadErr: errors.New("No luck.")}
	ui.Updater = up
	ui.UpgradeButton.OnTapped()
	next()
	if !slices.Equal(up.versions, []string{""}) {
		t.Errorf("downloaded %q, want the latest", up.versions)
	}
	if got := overlayText(w); !strings.Contains(got, client.ReleasesURL) {
		t.Errorf("the dialog lacks the release page: %q", got)
	}
}

func TestUpdateAsksAboutUnsavedChanges(t *testing.T) {
	next := uiQueue(t)
	up := &fakeUpdater{}
	ui, w := openToUpdate(t, up)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nunsaved")

	ui.NewRelease.OnTapped()
	tapDialogButton(t, w, "Cancel")
	if up.versions != nil || ui.Editor.Text != "# Ideas\nunsaved" {
		t.Fatalf("cancelled, but downloaded %v with %q in the editor", up.versions, ui.Editor.Text)
	}
	ui.NewRelease.OnTapped()
	tapDialogButton(t, w, "Discard")
	next()
	if up.installed != 1 || !w.closed {
		t.Errorf("installed %d times, quit %v", up.installed, w.closed)
	}
}

// An edit refused during the download comes back to the editor, and is then
// nowhere else.
func TestUpdateStopsForAnEditRefusedMeanwhile(t *testing.T) {
	next := uiQueue(t)
	up := &fakeUpdater{}
	ui, w := openToUpdate(t, up)
	ui.NewRelease.OnTapped()
	ui.Editor.SetText("# Ideas\nrefused") // as restore does
	next()
	if up.installed != 0 || w.closed || up.discarded != 1 {
		t.Errorf("installed %d times, quit %v, discarded %d times", up.installed, w.closed, up.discarded)
	}
	if got := overlayText(w); !strings.Contains(got, "back in the editor") {
		t.Errorf("the dialog says %q", got)
	}
}

func TestUpdateThatFailsSaysWhyAndLinksToTheRelease(t *testing.T) {
	next := uiQueue(t)
	up := &fakeUpdater{downloadErr: errors.New("The download for v0.2.0 is not ready yet.")}
	ui, w := openToUpdate(t, up)
	ui.NewRelease.OnTapped()
	next()
	got := overlayText(w)
	for _, want := range []string{"The download for v0.2.0 is not ready yet.", "https://github.com/johansundell/scribble/releases/tag/v0.2.0"} {
		if !strings.Contains(got, want) {
			t.Errorf("the dialog lacks %q: %q", want, got)
		}
	}
	if up.installed != 0 || w.closed {
		t.Errorf("installed %d times, quit %v", up.installed, w.closed)
	}
	// It can be tried again.
	tapDialogButton(t, w, "Close")
	up.downloadErr = nil
	ui.NewRelease.OnTapped()
	next()
	if !w.closed {
		t.Error("the second try did not update")
	}
}

func TestUpdateCanBeCancelled(t *testing.T) {
	next := uiQueue(t)
	up := &fakeUpdater{wait: true}
	ui, w := openToUpdate(t, up)
	ui.NewRelease.OnTapped()
	tapDialogButton(t, w, "Cancel")
	next()
	if up.installed != 0 || up.discarded != 1 || w.closed || overlayText(w) != "" {
		t.Errorf("installed %d, discarded %d, quit %v, dialog %q", up.installed, up.discarded, w.closed, overlayText(w))
	}
}

// The new version can take the notes on disk when it starts, and gives them
// back when it does not.
func TestUpdateHandsOverTheNotesOnDisk(t *testing.T) {
	next := uiQueue(t)
	setGUIVersion(t, "v0.1.0")
	c := newServerAt(t, "v0.2.0")
	path := filepath.Join(t.TempDir(), "cache.json")
	ui, w := openCached(t, c, path)
	up := &fakeUpdater{installErr: errors.New("The new version could not be started.")}
	up.onInstall = func() {
		s, err := offline.Open(path)
		if err != nil {
			t.Errorf("the notes are still locked when the new version starts: %v", err)
			return
		}
		s.Close()
	}
	ui.Updater = up
	n := &counter{}
	c.HTTP.Transport = n
	ui.UpgradeButton.OnTapped()
	next()
	if up.installed != 1 {
		t.Fatal("it was not installed")
	}
	if got := overlayText(w); !strings.Contains(got, "could not be started") {
		t.Errorf("the dialog says %q", got)
	}
	// The old version goes on: locked, saving and syncing.
	if s, err := offline.Open(path); err == nil {
		s.Close()
		t.Error("the notes are not locked again")
	}
	if err := gui.QueueForTest(ui, 0, "# After", 0); err != nil {
		t.Errorf("an edit after the failed update: %v", err)
	}
	ui.Sync()
	if n.n.Load() == 0 {
		t.Error("it no longer syncs")
	}
}

// Without an Updater, as on Linux and in dev builds, both stay links.
func TestWithoutAnUpdaterTheReleasePageOpens(t *testing.T) {
	setGUIVersion(t, "v0.1.0")
	ui, _ := open(t, newServerAt(t, "v0.2.0"))
	if ui.NewRelease.OnTapped != nil || strings.Contains(ui.NewRelease.Text, "Update") {
		t.Errorf("the link is %q", ui.NewRelease.Text)
	}
	var opened string
	defer gui.SetOpenURLForTest(func(u *url.URL) error { opened = u.String(); return nil })()
	if ui.UpgradeButton.OnTapped(); ui.UpgradeButton.Text != "Download" || opened != client.ReleasesURL {
		t.Errorf("button %q opened %q", ui.UpgradeButton.Text, opened)
	}
}
