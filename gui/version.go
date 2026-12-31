package gui

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
)

// tooOldText is the update message shown once the server refuses this version.
func (ui *UI) tooOldText() string {
	if ui.Updater != nil {
		return "This version is too old for the server. Update it to go on."
	}
	return "This version is too old for the server. Download the latest release."
}

// releaseURL is the page of release version.
const releaseURL = client.Releases + "/tag/"

// openURL opens a link in the browser. Swappable for testing.
var openURL = func(u *url.URL) error { return fyne.CurrentApp().OpenURL(u) }

// newVersionWidgets builds the update message (Upgrade) and the "a newer
// version is out" link (NewRelease), both hidden until needed.
func (ui *UI) newVersionWidgets() {
	ui.UpgradeLabel = widget.NewLabel("")
	ui.UpgradeButton = widget.NewButton("Download", func() {
		if ui.Updater != nil {
			ui.update()
			return
		}
		u, _ := url.Parse(client.ReleasesURL)
		ui.report(openURL(u))
	})
	ui.UpgradeButton.Importance = widget.HighImportance
	ui.Upgrade = container.NewHBox(ui.UpgradeLabel, ui.UpgradeButton)
	ui.Upgrade.Hide()
	ui.NewRelease = widget.NewHyperlink("", nil)
	ui.NewRelease.Hide()
}

// setOutdated is the app's state once the server refuses this version as
// too old (ADR 8): the update message stays up and the indicator says
// "Update needed". Syncing stops and queued edits stay on disk for a newer
// version to send. The notes stay readable from the local copy.
func (ui *UI) setOutdated() {
	ui.outdated.Store(true)
	ui.ConnStatus.show(theme.ColorNameWarning, "Update needed")
	ui.UpgradeLabel.SetText(ui.tooOldText())
	if ui.Updater != nil {
		ui.UpgradeButton.SetText(updateText)
	}
	ui.Upgrade.Show()
	ui.updateButtons()
}

// noticeNewRelease shows "Scribble vX.Y.Z is available" (NewRelease) while the
// server runs a newer release than this app, and hides it otherwise. It is
// called after each sync, to keep the link in step with what a click installs
// (#373).
func (ui *UI) noticeNewRelease() {
	server, _ := ui.c.ServerVersion()
	if !client.NewerRelease(appVersion(), server) {
		ui.newRelease = ""
		ui.NewRelease.Hide()
		return
	}
	ui.newRelease = server
	ui.offerRelease(ui.NewRelease, ui.update)
	ui.NewRelease.Show()
}

// offerRelease makes l say that newRelease is available and, when clicked,
// call update or, without an Updater, open the release's page.
func (ui *UI) offerRelease(l *widget.Hyperlink, update func()) {
	text := "Scribble " + ui.newRelease + " is available"
	if ui.Updater != nil {
		text += " · " + updateText
		l.OnTapped = update
	}
	_ = l.SetURLFromString(releaseURL + ui.newRelease)
	l.SetText(text)
}
