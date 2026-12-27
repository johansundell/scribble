package gui

import (
	"context"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/notes"
	"rsc.io/qr"
)

// Share links (#142, #157, ADR 11, ADR 15): the Share dialog has a tab for
// each of the open note's two links, the public, read-only view link and
// the edit link. Each tab makes its link with an expiry, shows it as text
// and a QR code, and revokes it. It works the same as the web app's share
// pane, through the same server. The note list marks a note whose links
// work viewMark and editMark (#282), as the web app's list does.

const shareExplanation = "Anyone with this public link can read the note without credentials."

// shareEditWarning is the edit tab's warning, worded as the web app's.
const shareEditWarning = "Anyone with the edit link can change the note, without logging in. They can't rename or delete it, and they only see the versions made since the link was."

// viewMark and editMark come before the title, and any pinMark, of a note
// with a working view or edit link in the list.
const (
	viewMark = "🔗 "
	editMark = "✏️ "
)

// shareAPILevel is the server API level that added share links.
const shareAPILevel = 4

// shareEditAPILevel is the server API level that added the expiry of a new
// link and the edit link to the API (#157). Below it the dialog makes view
// links that never expire, as before.
const shareEditAPILevel = 8

// shareTTLs are the expiry picker's choices, in order: the label and the
// ttl sent for it.
var shareTTLs = []struct{ label, ttl string }{
	{"In 1 hour", "1h"},
	{"In 1 day", "1d"},
	{"In 7 days", "7d"},
	{"In 30 days", "30d"},
	{"Never", "never"},
}

// ttlOf is the ttl sent for the picker's label.
func ttlOf(label string) string {
	for _, c := range shareTTLs {
		if c.label == label {
			return c.ttl
		}
	}
	return ""
}

// canShare reports whether the open note can be shared now: it is on the
// server, saved, and the server is reachable and new enough.
func (ui *UI) canShare() bool {
	if ui.outdated.Load() || ui.offline || ui.current == nil || ui.current.ID <= 0 || ui.hasUnsavedChanges() {
		return false
	}
	_, api := ui.c.ServerVersion()
	return api == 0 || api >= shareAPILevel
}

// shareLink is one kind of link, as the dialog shows and makes it.
type shareLink struct {
	name       string // the tab's label
	about      string // what the tab says first
	create     string // the label of the button that makes it
	defaultTTL string // the picker's label to start with
	aboutLive  bool   // what the tab says first stays once the link is live
	url        func(notes.Share) string
	expires    func(notes.Share) *time.Time
	clear      func(*notes.Share)
	unmark     func(*notes.ShareMarks)
	share      func(c *client.Client, ctx context.Context, id int64, ttl, style string) (notes.Share, error)
	unshare    func(*client.Client, context.Context, int64) error
}

// viewLink and editLink are the note's two links (ADR 11, ADR 15).
var (
	viewLink = shareLink{
		name: "View link", about: shareExplanation, create: "Create public link", defaultTTL: "Never",
		url:     func(sh notes.Share) string { return sh.URL },
		expires: func(sh notes.Share) *time.Time { return sh.ExpiresAt },
		clear:   func(sh *notes.Share) { sh.Token, sh.URL, sh.ExpiresAt = "", "", nil },
		unmark:  func(m *notes.ShareMarks) { m.View, m.ViewExpiresAt = false, nil },
		share:   (*client.Client).ShareNote,
		unshare: (*client.Client).UnshareNote,
	}
	editLink = shareLink{
		name: "Edit link", about: shareEditWarning, aboutLive: true, create: "Create edit link", defaultTTL: "In 1 day",
		url:     func(sh notes.Share) string { return sh.EditURL },
		expires: func(sh notes.Share) *time.Time { return sh.EditExpiresAt },
		clear:   func(sh *notes.Share) { sh.EditURL, sh.EditExpiresAt = "", nil },
		unmark:  func(m *notes.ShareMarks) { m.Edit, m.EditExpiresAt = false, nil },
		share:   (*client.Client).ShareEditNote,
		unshare: (*client.Client).UnshareEditNote,
	}
)

// live is the link's URL while it works, "" when there is none or it has
// expired.
func (l *shareLink) live(sh notes.Share, now time.Time) string {
	if exp := l.expires(sh); exp != nil && !exp.After(now) {
		return ""
	}
	return l.url(sh)
}

// shareDialog is the open Share dialog of note id.
type shareDialog struct {
	ui       *UI
	id       int64
	resets   int  // ui.resets when the dialog opened
	level8   bool // the server is at shareEditAPILevel: it takes an expiry and makes edit links
	sh       notes.Share
	tabs     *container.AppTabs
	linkTabs []*shareTab
	d        dialog.Dialog
}

// shareTab is the dialog's tab of one link.
type shareTab struct {
	link     *shareLink
	ttlLabel string // the picker's choice
	item     *container.TabItem
	body     *fyne.Container // rebuilt by show
}

// showShare opens the Share dialog of the open note, as the server has it.
func (ui *UI) showShare() {
	if !ui.canShare() {
		return
	}
	id := ui.current.ID
	ctx, cancel := requestContext()
	sh, err := ui.c.GetShare(ctx, id)
	cancel()
	if ui.reportOnline(err) {
		return
	}
	_, api := ui.c.ServerVersion()
	s := &shareDialog{ui: ui, id: id, resets: ui.resets, level8: api == 0 || api >= shareEditAPILevel, tabs: container.NewAppTabs()}
	links := []*shareLink{&viewLink}
	if s.level8 {
		links = append(links, &editLink)
	}
	for _, l := range links {
		tab := &shareTab{link: l, ttlLabel: l.defaultTTL, body: container.NewVBox()}
		tab.item = container.NewTabItem(l.name, tab.body)
		s.linkTabs = append(s.linkTabs, tab)
		s.tabs.Append(tab.item)
	}
	s.d = dialog.NewCustom("Share "+ui.current.Title, "Done", s.tabs, ui.w)
	s.show(sh, nil, "")
	s.d.Show()
}

// show fills the dialog for links sh, with problem, if any, at the bottom
// of tab failed. The expiry text is worked out now; nothing updates it.
func (s *shareDialog) show(sh notes.Share, failed *shareTab, problem string) {
	s.sh = sh
	now := time.Now()
	for _, tab := range s.linkTabs {
		url := tab.link.live(sh, now)
		tab.item.Text = tab.link.name
		if url != "" {
			tab.item.Text += " ●"
		}
		var objs []fyne.CanvasObject
		about := widget.NewLabel(tab.link.about)
		about.Wrapping = fyne.TextWrapWord
		if url == "" {
			objs = append(objs, about)
			if s.level8 {
				picker := widget.NewSelect(nil, func(label string) { tab.ttlLabel = label })
				for _, c := range shareTTLs {
					picker.Options = append(picker.Options, c.label)
				}
				picker.SetSelected(tab.ttlLabel)
				objs = append(objs, container.NewBorder(nil, nil, widget.NewLabel("Expires"), nil, picker))
			}
			objs = append(objs, widget.NewButton(tab.link.create, func() { s.create(tab) }))
		} else {
			if tab.link.aboutLive {
				objs = append(objs, about)
			}
			// Selectable, not editable: the link is the server's.
			link := widget.NewLabel(url)
			link.Selectable = true
			objs = append(objs, link)
			if img := qrImage(url); img != nil {
				objs = append(objs, img)
			}
			objs = append(objs, widget.NewLabel(shareExpiryText(now, tab.link.expires(sh))))
			var copyButton *widget.Button
			copyButton = widget.NewButton("Copy link", func() {
				fyne.CurrentApp().Clipboard().SetContent(url)
				copyButton.SetText("Copied")
			})
			objs = append(objs, container.NewHBox(copyButton, widget.NewButton("Revoke link", func() { s.revoke(tab) })))
		}
		if tab == failed && problem != "" {
			l := widget.NewLabel(problem)
			l.Wrapping = fyne.TextWrapWord
			objs = append(objs, l)
		}
		tab.body.Objects = objs
		tab.body.Refresh()
	}
	s.tabs.Refresh()
	s.d.Resize(fyne.NewSize(max(440, s.d.MinSize().Width), s.d.MinSize().Height))
}

// closeIfReset closes the dialog if the server's database was replaced since
// it opened, and says so with outcome (see refuseAfterReset). It reports whether
// it did.
func (s *shareDialog) closeIfReset(outcome string) bool {
	if !s.ui.refuseAfterReset(s.resets, outcome) {
		return false
	}
	s.d.Hide()
	return true
}

// create makes tab's link with the chosen expiry, in the app's style (#323);
// a server below shareEditAPILevel is sent no expiry, for a link that never
// expires.
func (s *shareDialog) create(tab *shareTab) {
	if s.closeIfReset("No link was created.") {
		return
	}
	ttl := ""
	if s.level8 {
		ttl = ttlOf(tab.ttlLabel)
	}
	ctx, cancel := requestContext()
	defer cancel()
	sh, err := tab.link.share(s.ui.c, ctx, s.id, ttl, s.ui.Appearance.Style)
	if err != nil {
		s.show(s.sh, tab, s.failed(err))
		return
	}
	s.show(sh, nil, "")
	s.mark(notes.ShareMarks{
		ID:   s.id,
		View: sh.URL != "", ViewExpiresAt: sh.ExpiresAt,
		Edit: sh.EditURL != "", EditExpiresAt: sh.EditExpiresAt,
	})
}

// revoke clears tab's link, so it stops working.
func (s *shareDialog) revoke(tab *shareTab) {
	if s.closeIfReset("No link was revoked.") {
		return
	}
	ctx, cancel := requestContext()
	defer cancel()
	if err := tab.link.unshare(s.ui.c, ctx, s.id); err != nil {
		s.show(s.sh, tab, s.failed(err))
		return
	}
	sh := s.sh
	tab.link.clear(&sh)
	s.show(sh, nil, "")
	// Only this link's mark: a sync may know more of the other link than
	// the dialog, which shows it as it was when it opened.
	m := s.ui.store.ShareMarks(s.id)
	tab.link.unmark(&m)
	s.mark(m)
}

// mark shows m as the note's marks in the list.
func (s *shareDialog) mark(m notes.ShareMarks) {
	s.ui.report(s.ui.store.SetShareMarks(m))
	s.ui.List.Refresh()
}

// failed says why a share request failed, for the dialog, after noting
// what err says about the server (see serverTrouble).
func (s *shareDialog) failed(err error) string {
	switch {
	case client.IsSharingOff(err):
		return "The server has share links turned off. They are part of its web app, which runs once WEB_TOTP_SECRET is set on the server."
	case client.IsNotFound(err):
		return "The note is no longer on the server."
	}
	return s.ui.serverTrouble(err, "The server is unreachable. Sharing needs it; try again when it is back.")
}

// shareExpiryText says when a link expires, seen at now, in local time:
// "Expires in 6 days (Dec 4, 14:30)", or "Never expires" for exp nil.
func shareExpiryText(now time.Time, exp *time.Time) string {
	if exp == nil {
		return "Never expires"
	}
	return fmt.Sprintf("Expires in %s (%s)", timeLeft(exp.Sub(now)), exp.Local().Format("Jan 2, 15:04"))
}

// timeLeft is d in the largest whole unit it rounds to: "6 days", "1 hour",
// "2 minutes" or "less than a minute".
func timeLeft(d time.Duration) string {
	plural := func(n int64, unit string) string {
		if n == 1 {
			return "1 " + unit
		}
		return fmt.Sprintf("%d %ss", n, unit)
	}
	switch {
	case d < time.Minute:
		return "less than a minute"
	case d.Round(time.Minute) < time.Hour:
		return plural(int64(d.Round(time.Minute)/time.Minute), "minute")
	case d.Round(time.Hour) < 24*time.Hour:
		return plural(int64(d.Round(time.Hour)/time.Hour), "hour")
	}
	return plural(int64(d.Round(24*time.Hour)/(24*time.Hour)), "day")
}

// qrImage is text as a QR code for a phone to scan, nil if it is too long
// for one. The PNG has a white quiet zone, so it scans in dark mode too.
func qrImage(text string) *canvas.Image {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return nil
	}
	img := canvas.NewImageFromResource(fyne.NewStaticResource("share-qr.png", code.PNG()))
	img.FillMode = canvas.ImageFillContain
	img.ScaleMode = canvas.ImageScalePixels
	img.SetMinSize(fyne.NewSquareSize(200))
	return img
}
