package gui_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/gui"
	"github.com/johansundell/scribble/notes"
)

// shareEnabled reports whether the Share button and File > Share note… are
// enabled, failing if they disagree.
func shareEnabled(t *testing.T, ui *gui.UI, w fyne.Window) bool {
	t.Helper()
	item := menuItem(t, w, "File", "Share note…")
	if item.Disabled != ui.Share.Disabled() {
		t.Fatalf("menu item disabled=%v, button disabled=%v", item.Disabled, ui.Share.Disabled())
	}
	return !ui.Share.Disabled()
}

// dialogLink is the share link's selectable label in the dialog on top of
// w, nil if it shows none.
func dialogLink(w fyne.Window) *widget.Label {
	for _, o := range shownObjects(w.Canvas().Overlays().Top()) {
		if l, ok := o.(*widget.Label); ok && l.Selectable {
			return l
		}
	}
	return nil
}

// dialogHasQR reports whether the dialog on top of w shows a QR code.
func dialogHasQR(w fyne.Window) bool {
	for _, o := range shownObjects(w.Canvas().Overlays().Top()) {
		if img, ok := o.(*canvas.Image); ok && img.Resource != nil && img.Resource.Name() == "share-qr.png" {
			return true
		}
	}
	return false
}

// hasDialogButton reports whether the dialog on top of w shows a button
// labelled text.
func hasDialogButton(w fyne.Window, text string) bool {
	for _, o := range shownObjects(w.Canvas().Overlays().Top()) {
		if b, ok := o.(*widget.Button); ok && b.Text == text {
			return true
		}
	}
	return false
}

// shownText is the text of the labels the dialog on top of w shows, which
// leaves out the tab that is not selected.
func shownText(w fyne.Window) string {
	var out []string
	for _, o := range shownObjects(w.Canvas().Overlays().Top()) {
		if l, ok := o.(*widget.Label); ok {
			out = append(out, l.Text)
		}
	}
	return strings.Join(out, "\n")
}

// shareTabs is the tabs of the Share dialog on top of w.
func shareTabs(t *testing.T, w fyne.Window) *container.AppTabs {
	t.Helper()
	for _, o := range test.LaidOutObjects(w.Canvas().Overlays().Top()) {
		if tabs, ok := o.(*container.AppTabs); ok {
			return tabs
		}
	}
	t.Fatal("the dialog has no tabs")
	return nil
}

// tabNames is the labels of the Share dialog's tabs.
func tabNames(t *testing.T, w fyne.Window) []string {
	t.Helper()
	var out []string
	for _, item := range shareTabs(t, w).Items {
		out = append(out, item.Text)
	}
	return out
}

// selectTab selects the Share dialog's tab whose label starts with name.
func selectTab(t *testing.T, w fyne.Window, name string) {
	t.Helper()
	tabs := shareTabs(t, w)
	for _, item := range tabs.Items {
		if strings.HasPrefix(item.Text, name) {
			tabs.Select(item)
			return
		}
	}
	t.Fatalf("no tab %q in %q", name, tabNames(t, w))
}

// expiryPicker is the expiry picker the dialog on top of w shows, nil if
// none.
func expiryPicker(w fyne.Window) *widget.Select {
	for _, o := range shownObjects(w.Canvas().Overlays().Top()) {
		if s, ok := o.(*widget.Select); ok {
			return s
		}
	}
	return nil
}

// untilExpiry is how long until exp, to the minute, or -1 for nil.
func untilExpiry(exp *time.Time) time.Duration {
	if exp == nil {
		return -1
	}
	return time.Until(*exp).Round(time.Minute)
}

const editWarning = "Anyone with the edit link can change the note, without logging in."

func TestShareDialogHasAViewTabAndAnEditTab(t *testing.T) {
	c := newSharingServer(t)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	ui.List.Select(0)

	test.Tap(ui.Share)
	if got := tabNames(t, w); !slices.Equal(got, []string{"View link", "Edit link"}) {
		t.Fatalf("tabs %q", got)
	}
	if p := expiryPicker(w); p == nil || p.Selected != "Never" {
		t.Fatalf("view link's picker %v, want Never", p)
	}
	if p := expiryPicker(w); !slices.Equal(p.Options, []string{"In 1 hour", "In 1 day", "In 7 days", "In 30 days", "Never"}) {
		t.Errorf("picker offers %q", p.Options)
	}
	if strings.Contains(shownText(w), editWarning) {
		t.Error("the view tab warns about the edit link")
	}

	selectTab(t, w, "Edit link")
	if p := expiryPicker(w); p == nil || p.Selected != "In 1 day" {
		t.Fatalf("edit link's picker %v, want In 1 day", p)
	}
	if !strings.Contains(shownText(w), editWarning) {
		t.Errorf("the edit tab says %q, want the warning", shownText(w))
	}
	if !hasDialogButton(w, "Create edit link") || hasDialogButton(w, "Create public link") {
		t.Error("the edit tab lacks Create edit link")
	}
}

func TestShareDialogCreatesAndRevokesAnEditLink(t *testing.T) {
	c := newSharingServer(t)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	ui.List.Select(0)

	test.Tap(ui.Share)
	selectTab(t, w, "Edit link")
	tapDialogButton(t, w, "Create edit link")
	sh := serverShare(t, c, "Ideas")
	if sh.EditURL == "" || untilExpiry(sh.EditExpiresAt) != 24*time.Hour || sh.URL != "" {
		t.Fatalf("Create edit link made %+v, want only an edit link for 1 day", sh)
	}
	if got := tabNames(t, w); !slices.Equal(got, []string{"View link", "Edit link ●"}) {
		t.Errorf("tabs %q, want the edit link marked live", got)
	}
	if link := dialogLink(w); link == nil || link.Text != sh.EditURL {
		t.Fatalf("edit tab shows link %v, want %q", link, sh.EditURL)
	}
	if !dialogHasQR(w) || !strings.Contains(shownText(w), "Expires in 1 day (") || !strings.Contains(shownText(w), editWarning) {
		t.Errorf("edit tab says %q, want the QR code, the expiry and the warning", shownText(w))
	}
	tapDialogButton(t, w, "Copy link")
	if got := fyne.CurrentApp().Clipboard().Content(); got != sh.EditURL {
		t.Errorf("clipboard holds %q, want %q", got, sh.EditURL)
	}

	// The view tab still has no link.
	selectTab(t, w, "View link")
	if dialogLink(w) != nil || !hasDialogButton(w, "Create public link") {
		t.Fatal("the view tab shows the edit link")
	}

	selectTab(t, w, "Edit link")
	tapDialogButton(t, w, "Revoke link")
	if got := serverShare(t, c, "Ideas"); got.EditURL != "" {
		t.Fatalf("Revoke link left the edit link: %+v", got)
	}
	if got := tabNames(t, w); !slices.Equal(got, []string{"View link", "Edit link"}) {
		t.Errorf("tabs %q after revoking", got)
	}
	if dialogLink(w) != nil || !hasDialogButton(w, "Create edit link") {
		t.Error("the edit tab did not go back to no link")
	}
}

func TestShareDialogViewLinkWithAnExpiry(t *testing.T) {
	c := newSharingServer(t)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	ui.List.Select(0)

	test.Tap(ui.Share)
	expiryPicker(w).SetSelected("In 7 days")
	tapDialogButton(t, w, "Create public link")
	sh := serverShare(t, c, "Ideas")
	if sh.URL == "" || untilExpiry(sh.ExpiresAt) != 7*24*time.Hour {
		t.Fatalf("Create public link made %+v, want a link for 7 days", sh)
	}
	if !strings.Contains(shownText(w), "Expires in 7 days (") {
		t.Errorf("dialog says %q", shownText(w))
	}
	if got := tabNames(t, w); !slices.Equal(got, []string{"View link ●", "Edit link"}) {
		t.Errorf("tabs %q, want the view link marked live", got)
	}
}

// shareBodies keeps the bodies of the share requests sent through it.
type shareBodies []string

func (s *shareBodies) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/share") {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		*s = append(*s, string(b))
		r = r.Clone(r.Context())
		r.Body = io.NopCloser(bytes.NewReader(b))
	}
	return http.DefaultTransport.RoundTrip(r)
}

// A new link of either kind is in the style the app is in then (#323).
func TestShareDialogSendsTheStyle(t *testing.T) {
	c := newSharingServer(t)
	create(t, c, "# Ideas\nfly")
	var sent shareBodies
	c.HTTP.Transport = &sent
	ui, w := open(t, c)
	ui.List.Select(0)

	ui.Appearance.Style = "rose"
	test.Tap(ui.Share)
	tapDialogButton(t, w, "Create public link")
	ui.Appearance.Style = "paper"
	selectTab(t, w, "Edit link")
	tapDialogButton(t, w, "Create edit link")
	if len(sent) != 2 || !strings.Contains(sent[0], `"style":"rose"`) || !strings.Contains(sent[1], `"style":"paper"`) {
		t.Errorf("share requests %q, want rose, then paper", []string(sent))
	}
	if sh := serverShare(t, c, "Ideas"); sh.URL == "" || sh.EditURL == "" {
		t.Errorf("links %+v, want both", sh)
	}
}

// A server below API level 8 takes no expiry and makes no edit links: the
// dialog shares as before (#142).
func TestShareDialogAgainstAnOlderServer(t *testing.T) {
	c := newSharingServerAt(t, 7)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	ui.List.Select(0)

	test.Tap(ui.Share)
	if got := tabNames(t, w); !slices.Equal(got, []string{"View link"}) {
		t.Fatalf("tabs %q, want no edit tab", got)
	}
	if expiryPicker(w) != nil {
		t.Error("the dialog offers an expiry")
	}
	tapDialogButton(t, w, "Create public link")
	if sh := serverShare(t, c, "Ideas"); sh.URL == "" || sh.ExpiresAt != nil {
		t.Fatalf("Create public link made %+v, want a link that never expires", sh)
	}
	if !strings.Contains(shownText(w), "Never expires") {
		t.Errorf("dialog says %q", shownText(w))
	}
}

func TestShareExpiryText(t *testing.T) {
	exp := time.Date(2026, 12, 4, 14, 30, 0, 0, time.Local)
	for _, tc := range []struct {
		left time.Duration
		want string
	}{
		{6*24*time.Hour + time.Hour, "Expires in 6 days (Dec 4, 14:30)"},
		{7*24*time.Hour - time.Second, "Expires in 7 days (Dec 4, 14:30)"},
		{24*time.Hour - time.Second, "Expires in 1 day (Dec 4, 14:30)"},
		{5 * time.Hour, "Expires in 5 hours (Dec 4, 14:30)"},
		{time.Hour - time.Second, "Expires in 1 hour (Dec 4, 14:30)"},
		{90 * time.Second, "Expires in 2 minutes (Dec 4, 14:30)"},
		{20 * time.Second, "Expires in less than a minute (Dec 4, 14:30)"},
	} {
		if got := gui.ShareExpiryTextForTest(exp.Add(-tc.left), &exp); got != tc.want {
			t.Errorf("%v before: %q, want %q", tc.left, got, tc.want)
		}
	}
	if got := gui.ShareExpiryTextForTest(exp, nil); got != "Never expires" {
		t.Errorf("no expiry: %q", got)
	}
}

func TestShareNeedsASavedNoteAndTheServer(t *testing.T) {
	c := newSharingServer(t)
	cb := plug(c)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)

	if shareEnabled(t, ui, w) {
		t.Error("Share enabled with no note open")
	}
	ui.List.Select(0)
	if !shareEnabled(t, ui, w) {
		t.Fatal("Share disabled on a saved note")
	}
	test.Tap(ui.EditToggle)
	test.Type(ui.Editor, "x")
	if shareEnabled(t, ui, w) {
		t.Error("Share enabled with unsaved edits")
	}
	test.Tap(ui.Save)
	if !shareEnabled(t, ui, w) {
		t.Fatal("Share disabled once the edits are saved")
	}
	// Opening the dialog while it is disabled does nothing.
	test.Tap(ui.NewNote)
	if shareEnabled(t, ui, w) {
		t.Error("Share enabled on an unsaved draft")
	}
	menuItem(t, w, "File", "Share note…").Action()
	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("Share note… opened a dialog for a draft")
	}

	ui.List.UnselectAll()
	ui.List.Select(0)
	tapDialogButton(t, w, "Discard") // leaving the draft asks first
	if !shareEnabled(t, ui, w) {
		t.Fatal("Share disabled on a saved note")
	}
	cb.unplugged.Store(true)
	ui.Sync()
	if shareEnabled(t, ui, w) {
		t.Error("Share enabled while offline")
	}
	cb.unplugged.Store(false)
	ui.Sync()
	if !shareEnabled(t, ui, w) {
		t.Error("Share still disabled once the server is back")
	}
}

func TestShareDialogCreatesCopiesAndRevokesALink(t *testing.T) {
	c := newSharingServer(t)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	ui.List.Select(0)

	test.Tap(ui.Share)
	if !strings.Contains(dialogText(w), "Anyone with this public link can read the note without credentials.") {
		t.Fatalf("private note's dialog says %q", dialogText(w))
	}
	if dialogLink(w) != nil || dialogHasQR(w) || hasDialogButton(w, "Revoke link") {
		t.Fatal("a private note's dialog shows a link")
	}

	tapDialogButton(t, w, "Create public link")
	sh := serverShare(t, c, "Ideas")
	if sh.Token == "" {
		t.Fatal("Create public link did not share the note")
	}
	link := dialogLink(w)
	if link == nil || link.Text != sh.URL || !strings.HasSuffix(link.Text, "/s/"+sh.Token) {
		t.Fatalf("dialog shows link %v, want %q", link, sh.URL)
	}
	if !dialogHasQR(w) {
		t.Error("the dialog shows no QR code")
	}
	if hasDialogButton(w, "Create public link") {
		t.Error("a shared note's dialog still offers to create a link")
	}
	if !strings.Contains(shownText(w), "Never expires") {
		t.Errorf("dialog says %q, want Never expires", shownText(w))
	}

	tapDialogButton(t, w, "Copy link")
	if got := fyne.CurrentApp().Clipboard().Content(); got != sh.URL {
		t.Errorf("clipboard holds %q, want %q", got, sh.URL)
	}

	tapDialogButton(t, w, "Revoke link")
	if got := serverShare(t, c, "Ideas"); got.Token != "" {
		t.Fatalf("Revoke link left the note shared: %+v", got)
	}
	if dialogLink(w) != nil || dialogHasQR(w) || !hasDialogButton(w, "Create public link") {
		t.Fatal("the dialog did not go back to the private state")
	}

	tapDialogButton(t, w, "Done")
	if w.Canvas().Overlays().Top() != nil {
		t.Error("Done left the dialog open")
	}
}

func TestShareMenuShowsAnExistingLink(t *testing.T) {
	c := newSharingServer(t)
	create(t, c, "# Ideas\nfly")
	n := byTitle(t, c, "Ideas")
	sh, err := c.ShareNote(context.Background(), n.ID, "", "")
	if err != nil {
		t.Fatal(err)
	}
	ui, w := open(t, c)
	ui.List.Select(0)

	menuItem(t, w, "File", "Share note…").Action()
	if link := dialogLink(w); link == nil || link.Text != sh.URL {
		t.Fatalf("dialog shows link %v, want %q", link, sh.URL)
	}
	if !dialogHasQR(w) || !hasDialogButton(w, "Revoke link") {
		t.Error("the dialog lacks the QR code or Revoke link")
	}
}

func TestShareRefusedWhenTheServerHasNoWebApp(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	ui.List.Select(0)

	test.Tap(ui.Share)
	tapDialogButton(t, w, "Create public link")
	if !strings.Contains(dialogText(w), "WEB_TOTP_SECRET") {
		t.Fatalf("dialog says %q, want why sharing is off", dialogText(w))
	}
	if dialogLink(w) != nil {
		t.Error("the dialog shows a link")
	}
}

// serverShare is the share link of the note titled title, as the server
// has it.
func serverShare(t *testing.T, c *client.Client, title string) notes.Share {
	t.Helper()
	sh, err := c.GetShare(context.Background(), byTitle(t, c, title).ID)
	if err != nil {
		t.Fatal(err)
	}
	return sh
}

func TestShareFailuresKeepTheDialogAsItWas(t *testing.T) {
	c := newSharingServer(t)
	cb := plug(c)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	ui.List.Select(0)

	// The server drops before the dialog opens: no dialog, the reason in
	// the status line, and Share greys out.
	cb.unplugged.Store(true)
	test.Tap(ui.Share)
	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("a dialog opened without the server")
	}
	if !strings.Contains(ui.Status.Text, "unreachable") || shareEnabled(t, ui, w) {
		t.Fatalf("status %q, Share enabled %v", ui.Status.Text, !ui.Share.Disabled())
	}

	cb.unplugged.Store(false)
	ui.Sync()
	test.Tap(ui.Share)
	tapDialogButton(t, w, "Create public link")
	sh := serverShare(t, c, "Ideas")

	// The server drops before Revoke: the link stays, with the reason.
	cb.unplugged.Store(true)
	tapDialogButton(t, w, "Revoke link")
	if link := dialogLink(w); link == nil || link.Text != sh.URL {
		t.Fatalf("a failed revoke changed the link to %v", link)
	}
	if !strings.Contains(dialogText(w), "unreachable") {
		t.Errorf("dialog says %q", dialogText(w))
	}
	cb.unplugged.Store(false)
	if got := serverShare(t, c, "Ideas"); got.Token != sh.Token {
		t.Errorf("the server's link changed: %+v", got)
	}
	if shareEnabled(t, ui, w) {
		t.Error("Share enabled after the server was found unreachable")
	}
}

// A server from before share links (API level 3) has no endpoints for them.
func TestShareNeedsAServerWithShareLinks(t *testing.T) {
	c := startServer(t, nil, 3)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	ui.List.Select(0)
	if shareEnabled(t, ui, w) {
		t.Error("Share enabled against an API level 3 server")
	}
}
