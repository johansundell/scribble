package gui_test

import (
	"context"
	"net/http"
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
	"github.com/johansundell/scribble/gui/emoji"
	"github.com/johansundell/scribble/handlers"
	"github.com/johansundell/scribble/news"
	"github.com/johansundell/scribble/styles"
)

// newNewsServer is newServer with the news set up, and its board.
func newNewsServer(t *testing.T) (*client.Client, *news.Board) {
	t.Helper()
	b := news.NewBoard(filepath.Join(t.TempDir(), "news"), "Johan")
	return startServer(t, nil, 0, handlers.WithNews(b, nil)), b
}

func post(t *testing.T, b *news.Board, text string) {
	t.Helper()
	if _, err := b.Post(text); err != nil {
		t.Fatal(err)
	}
}

// assertNews checks the news row: "" for none.
func assertNews(t *testing.T, ui *gui.UI, want string) {
	t.Helper()
	got := ""
	if ui.News.Visible() {
		got = ui.News.Text
	}
	if got != want {
		t.Errorf("the news row says %q, want %q", got, want)
	}
}

// today is how the row shows the day of news posted now.
func today() string { return time.Now().Format("2 Jan") }

func TestNewsRowFollowsTheBackgroundSync(t *testing.T) {
	path := filepath.Join(t.TempDir(), "news")
	b := news.NewBoard(path, "Johan")
	c := startServer(t, nil, 0, handlers.WithNews(b, nil))
	ui, _ := open(t, c)
	gui.SyncInBackgroundForTest(ui)
	assertNews(t, ui, "")

	post(t, b, "Pizza on Friday 🍕")
	gui.SyncInBackgroundForTest(ui)
	assertNews(t, ui, "Pizza on Friday 🍕 · Johan, "+today())

	// Another instance that doesn't say who posts.
	post(t, news.NewBoard(path, ""), "Sushi instead")
	gui.SyncInBackgroundForTest(ui)
	assertNews(t, ui, "Sushi instead · "+today())

	if err := b.Clear(); err != nil {
		t.Fatal(err)
	}
	gui.SyncInBackgroundForTest(ui)
	assertNews(t, ui, "")
}

func TestNewsRowIsAsHighAsItsText(t *testing.T) {
	c, b := newNewsServer(t)
	ui, w := open(t, c)
	gui.SyncInBackgroundForTest(ui)
	top := func() float32 {
		return fyne.CurrentApp().Driver().AbsolutePositionForObject(ui.Project).Y
	}
	without := top()

	post(t, b, "Pizza")
	gui.SyncInBackgroundForTest(ui)
	one := top()
	if one <= without || ui.News.Size().Width < w.Canvas().Size().Width*0.95 {
		t.Errorf("the list starts at %v without news and %v with; the row is %v wide", without, one, ui.News.Size().Width)
	}

	post(t, b, strings.Repeat("Pizza on Friday ", 12))
	gui.SyncInBackgroundForTest(ui)
	if top() <= one || ui.News.Size().Height < ui.News.MinSize().Height {
		t.Errorf("long news: the list starts at %v, and at %v for short news", top(), one)
	}
	// A narrower window wraps it into more lines.
	wide := top()
	w.Resize(fyne.NewSize(600, 600))
	if top() <= wide {
		t.Errorf("the list starts at %v in a narrow window and %v in a wide one", top(), wide)
	}

	if err := b.Clear(); err != nil {
		t.Fatal(err)
	}
	gui.SyncInBackgroundForTest(ui)
	if top() != without {
		t.Errorf("the list starts at %v after the news was removed, want %v", top(), without)
	}
}

func TestNewsStaysWhileOfflineUntilItIsOld(t *testing.T) {
	c, b := newNewsServer(t)
	cb := plug(c)
	ui, _ := open(t, c)
	post(t, b, "Pizza")
	gui.SyncInBackgroundForTest(ui)

	cb.unplugged.Store(true)
	gui.SyncInBackgroundForTest(ui)
	assertNews(t, ui, "Pizza · Johan, "+today())

	later := func(d time.Duration) {
		t.Cleanup(gui.SetNewsNowForTest(func() time.Time { return time.Now().Add(d) }))
		gui.SyncInBackgroundForTest(ui)
	}
	later(news.MaxAge - time.Minute)
	assertNews(t, ui, "Pizza · Johan, "+today())
	later(news.MaxAge)
	assertNews(t, ui, "")
}

// A server without news (501) changes nothing else.
func TestFailedNewsFetchLeavesTheSyncAlone(t *testing.T) {
	c := newServer(t)
	ui, _ := open(t, c)
	create(t, c, "# Ideas\nfly")
	gui.SyncInBackgroundForTest(ui)

	assertTitles(t, ui, "Ideas")
	assertNews(t, ui, "")
	if ui.Status.Text != "" || ui.ConnLabel.Text != "Connected" {
		t.Errorf("status %q, connection %q", ui.Status.Text, ui.ConnLabel.Text)
	}
}

// newsDialog is the open News dialog.
type newsDialog struct {
	field  *widget.Entry
	picker *emoji.Picker
}

// openNews opens File > News….
func openNews(t *testing.T, w fyne.Window) newsDialog {
	t.Helper()
	menuItem(t, w, "File", "News…").Action()
	var d newsDialog
	var entries []*widget.Entry
	for _, o := range shownObjects(w.Canvas().Overlays().Top()) {
		switch o := o.(type) {
		case *widget.Entry:
			entries = append(entries, o)
		case *emoji.Picker:
			d.picker = o
		}
	}
	if d.picker == nil || len(entries) != 2 {
		t.Fatalf("the dialog has picker %v and %d text fields, want the news and the picker's search", d.picker, len(entries))
	}
	d.field = entries[0]
	if d.field == d.picker.Search {
		d.field = entries[1]
	}
	return d
}

// pick clicks emoji e in the dialog's picker.
func (d newsDialog) pick(t *testing.T, e string) {
	t.Helper()
	i := slices.IndexFunc(d.picker.Shown(), func(s emoji.Emoji) bool { return s.Text == e })
	if i < 0 {
		t.Fatalf("the picker doesn't show %s", e)
	}
	d.picker.Grid.Select(i)
}

func TestSetReplaceAndRemoveTheNews(t *testing.T) {
	c, b := newNewsServer(t)
	ui, w := open(t, c)

	d := openNews(t, w)
	if d.field.Text != "" || w.Canvas().Focused() != d.field {
		t.Errorf("starts with %q, focus on %T", d.field.Text, w.Canvas().Focused())
	}
	if hasDialogButton(w, "Remove") {
		t.Error("offers to remove news there isn't")
	}
	test.Type(d.field, "Pizza on Friday")
	tapDialogButton(t, w, "Post")
	assertNoDialog(t, w)
	assertNews(t, ui, "Pizza on Friday · Johan, "+today())
	if it, err := b.Get(); err != nil || it == nil || it.Text != "Pizza on Friday" {
		t.Errorf("the server has %+v, %v", it, err)
	}

	// The old news is selected, so typing replaces it. Enter posts.
	d = openNews(t, w)
	if d.field.Text != "Pizza on Friday" || d.field.SelectedText() != d.field.Text {
		t.Errorf("starts with %q, %q selected", d.field.Text, d.field.SelectedText())
	}
	test.Type(d.field, "Sushi")
	d.field.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	assertNoDialog(t, w)
	assertNews(t, ui, "Sushi · Johan, "+today())

	d = openNews(t, w)
	test.Type(d.field, "Never mind")
	tapDialogButton(t, w, "Cancel")
	assertNoDialog(t, w)
	assertNews(t, ui, "Sushi · Johan, "+today())

	openNews(t, w)
	tapDialogButton(t, w, "Remove")
	assertNoDialog(t, w)
	assertNews(t, ui, "")
	if it, err := b.Get(); err != nil || it != nil {
		t.Errorf("the server still has %+v, %v", it, err)
	}
}

func TestNewsTextIsCounted(t *testing.T) {
	c, b := newNewsServer(t)
	_, w := open(t, c)
	d := openNews(t, w)
	for _, tc := range []struct {
		text, counter string
		canPost       bool
	}{
		{"", "0 / 200", false},
		{"   ", "0 / 200", false},
		{"Å 🍕", "3 / 200", true},
		{strings.Repeat("ö", 200), "200 / 200", true},
		{strings.Repeat("ö", 200) + " ", "200 / 200", true}, // the server trims it
		{strings.Repeat("ö", 201), "201 / 200", false},
	} {
		d.field.SetText(tc.text)
		if !strings.Contains(shownText(w), tc.counter) {
			t.Errorf("%.10q…: the dialog says %q, want %q", tc.text, shownText(w), tc.counter)
		}
		if got := !dialogButton(t, w, "Post").Disabled(); got != tc.canPost {
			t.Errorf("%.10q…: Post enabled = %v", tc.text, got)
		}
	}
	// Enter doesn't get past a Post that is off.
	d.field.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if w.Canvas().Overlays().Top() == nil {
		t.Error("Enter closed the dialog")
	}
	if it, _ := b.Get(); it != nil {
		t.Errorf("Enter posted %q", it.Text)
	}
}

func TestPickedEmojiLandsAtTheCursor(t *testing.T) {
	c, _ := newNewsServer(t)
	_, w := open(t, c)
	d := openNews(t, w)
	test.Type(d.field, "Pizza!")
	d.field.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})

	w.Canvas().Focus(d.picker.Search)
	test.Type(d.picker.Search, "pizza")
	d.pick(t, "🍕")
	if w.Canvas().Focused() != d.field {
		t.Errorf("the focus is on %T", w.Canvas().Focused())
	}
	d.pick(t, "🍕")
	d.picker.Search.SetText("heart")
	d.pick(t, "❤️") // two characters
	test.Type(d.field, "?")
	if want := "Pizza🍕🍕❤️?!"; d.field.Text != want {
		t.Errorf("the field holds %q, want %q", d.field.Text, want)
	}
}

// Typing replaces the old news, which starts selected, but an emoji is added
// to it.
func TestPickedEmojiKeepsTheOldNews(t *testing.T) {
	c, b := newNewsServer(t)
	ui, w := open(t, c)
	post(t, b, "Pizza on Friday")
	gui.SyncInBackgroundForTest(ui)
	d := openNews(t, w)
	d.picker.Search.SetText("pizza")
	d.pick(t, "🍕")
	if want := "Pizza on Friday🍕"; d.field.Text != want {
		t.Errorf("the field holds %q, want %q", d.field.Text, want)
	}
}

func TestNewsDateIsLocal(t *testing.T) {
	old := time.Local
	t.Cleanup(func() { time.Local = old })
	time.Local = time.FixedZone("", 2*60*60)
	it := &news.Item{Text: "Pizza", Name: "Johan", Time: time.Date(2026, 12, 30, 23, 0, 0, 0, time.UTC)}
	if got, want := gui.NewsLineForTest(it), "Pizza · Johan, 31 Dec"; got != want {
		t.Errorf("the row says %q, want %q", got, want)
	}
}

func TestFailedPostKeepsTheDialogOpen(t *testing.T) {
	offline := "The server is unreachable."
	for _, tc := range []struct {
		name, text, want string
		client           func(*testing.T) *client.Client
		unplug           bool
	}{
		{"offline", "Pizza", offline, func(t *testing.T) *client.Client { c, _ := newNewsServer(t); return c }, true},
		{"no news on the server", "Pizza", "news is not set up on this server", newServer, false},
		{"refused", "Pizza\u2028Sushi", news.ErrText.Error(), func(t *testing.T) *client.Client { c, _ := newNewsServer(t); return c }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.client(t)
			cb := plug(c)
			ui, w := open(t, c)
			cb.unplugged.Store(tc.unplug)
			d := openNews(t, w)
			d.field.SetText(tc.text)
			dialogButton(t, w, "Post").OnTapped()
			for _, o := range objectsIn(w.Canvas().Overlays().Top()) {
				if l, ok := o.(*widget.Label); ok && strings.Contains(l.Text, tc.want) && l.Size().Height < l.MinSize().Height {
					t.Errorf("the message is %v high and needs %v", l.Size().Height, l.MinSize().Height)
				}
			}
			if got := shownText(w); !strings.Contains(got, tc.want) {
				t.Errorf("the dialog says %q, want %q", got, tc.want)
			}
			if d.field.Text != tc.text {
				t.Errorf("the field holds %q", d.field.Text)
			}
			assertNews(t, ui, "")
		})
	}
}

func TestFailedRemoveKeepsTheNews(t *testing.T) {
	c, b := newNewsServer(t)
	cb := plug(c)
	ui, w := open(t, c)
	post(t, b, "Pizza")
	gui.SyncInBackgroundForTest(ui)
	openNews(t, w)
	cb.unplugged.Store(true)
	tapDialogButton(t, w, "Remove")
	if !strings.Contains(shownText(w), "The server is unreachable.") {
		t.Errorf("the dialog says %q", shownText(w))
	}
	assertNews(t, ui, "Pizza · Johan, "+today())
}

// The answer to a fetch that was on its way when the user posted is old news.
func TestPostBeatsAFetchOnItsWay(t *testing.T) {
	c, b := newNewsServer(t)
	cb := plug(c)
	ui, w := open(t, c)
	post(t, b, "Old")
	cb.after = func(r *http.Request) {
		if r.Method == "GET" && r.URL.Path == "/news" {
			cb.after = nil
			d := openNews(t, w)
			d.field.SetText("New")
			tapDialogButton(t, w, "Post")
		}
	}
	gui.SyncInBackgroundForTest(ui)
	assertNews(t, ui, "New · Johan, "+today())
	if it, err := c.News(context.Background()); err != nil || it.Text != "New" {
		t.Errorf("the server has %+v, %v", it, err)
	}
}

// The styles' fonts draw some emoji themselves, but never in parts.
func TestEmojiAreOnePictureInEveryStyle(t *testing.T) {
	a := test.NewTempApp(t)
	const size = 20
	for _, st := range styles.All {
		gui.NewAppearance("", st.ID).Apply(a)
		for _, c := range emoji.Categories() {
			for _, e := range c.Emoji {
				if w := fyne.MeasureText(e.Text, size, fyne.TextStyle{}).Width; w > size {
					t.Errorf("%s: %s is %v wide", st.ID, e.Text, w)
				}
			}
		}
	}
}
