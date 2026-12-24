package gui_test

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/gui"
	"github.com/johansundell/scribble/images"
)

// imageSite serves images, and hands every other request to api, if set.
type imageSite struct {
	*httptest.Server
	api *httputil.ReverseProxy

	mu     sync.Mutex
	files  map[string][]byte // by path
	asked  []*http.Request   // the requests for images
	down   bool              // images answer 503
	block  chan struct{}     // if set, images wait for it to close
	active int               // images being served
	most   int               // the most of them at a time
}

func newImageSite(t *testing.T) *imageSite {
	t.Helper()
	s := &imageSite{files: map[string][]byte{}}
	s.Server = httptest.NewServer(s)
	t.Cleanup(s.Close)
	return s
}

func (s *imageSite) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	data, ok := s.files[r.URL.Path]
	if !ok && s.api != nil {
		s.mu.Unlock()
		s.api.ServeHTTP(w, r)
		return
	}
	s.asked = append(s.asked, r)
	s.active++
	s.most = max(s.most, s.active)
	block, down := s.block, s.down
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.active--
		s.mu.Unlock()
	}()
	if block != nil {
		select {
		case <-block:
		case <-r.Context().Done():
			return
		}
	}
	switch {
	case down:
		http.Error(w, "down", http.StatusServiceUnavailable)
	case !ok:
		http.NotFound(w, r)
	default:
		_, _ = w.Write(data)
	}
}

// requests is how many times images were asked for.
func (s *imageSite) requests() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.asked)
}

func (s *imageSite) set(f func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f()
}

// upload serves data as an uploaded image and returns its path.
func (s *imageSite) upload(t *testing.T, data []byte) string {
	t.Helper()
	img, err := images.Prepare(data)
	if err != nil {
		t.Fatal(err)
	}
	s.set(func() { s.files[img.Path()] = img.Data })
	return img.Path()
}

// imageTest is a GUI whose notes show images: site is the server's
// address, arrivals what loaded images want done on the UI thread.
type imageTest struct {
	t        *testing.T
	c        *client.Client
	site     *imageSite
	arrivals chan func()
	cache    string // the disk cache
	opened   []string
	ui       *gui.UI
	w        fyne.Window
}

func newImageTest(t *testing.T) *imageTest {
	t.Helper()
	it := &imageTest{t: t, c: newServer(t), site: newImageSite(t), arrivals: make(chan func(), 100), cache: filepath.Join(t.TempDir(), "images")}
	api, err := url.Parse(it.c.BaseURL)
	if err != nil {
		t.Fatal(err)
	}
	it.site.api = httputil.NewSingleHostReverseProxy(api)
	it.c.BaseURL = it.site.URL
	t.Cleanup(gui.SetOnUIForTest(func(f func()) { it.arrivals <- f }))
	t.Cleanup(gui.SetImageCacheForTest(it.cache, 1<<20))
	t.Cleanup(gui.SetOpenURLForTest(func(u *url.URL) error {
		it.opened = append(it.opened, u.String())
		return nil
	}))
	return it
}

// open starts the GUI and opens a new note with body.
func (it *imageTest) open(body string) {
	it.t.Helper()
	create(it.t, it.c, body)
	it.start()
	it.ui.List.Select(0)
}

func (it *imageTest) start() { it.ui, it.w = open(it.t, it.c) }

// arrive waits until n more images have loaded or failed, and lets the
// viewer know.
func (it *imageTest) arrive(n int) {
	it.t.Helper()
	for range n {
		select {
		case f := <-it.arrivals:
			f()
		case <-time.After(10 * time.Second):
			it.t.Fatal("an image neither loaded nor failed")
		}
	}
}

// drawnImage is a picture on show, and where in the viewer.
type drawnImage struct {
	*canvas.Image
	pos fyne.Position
}

// walkViewer calls f for every visible object in v, with where it is.
func walkViewer(v *gui.Viewer, f func(fyne.CanvasObject, fyne.Position)) {
	var walk func(fyne.CanvasObject, fyne.Position)
	walk = func(o fyne.CanvasObject, pos fyne.Position) {
		if !o.Visible() {
			return
		}
		f(o, pos)
		var children []fyne.CanvasObject
		switch o := o.(type) {
		case *fyne.Container:
			children = o.Objects
		case fyne.Widget:
			children = test.WidgetRenderer(o).Objects()
		}
		for _, c := range children {
			walk(c, pos.Add(c.Position()))
		}
	}
	walk(v, fyne.Position{})
}

func drawnImages(v *gui.Viewer) []drawnImage {
	var out []drawnImage
	walkViewer(v, func(o fyne.CanvasObject, pos fyne.Position) {
		if i, ok := o.(*canvas.Image); ok && i.Image != nil && i.Resource == nil { // not an icon
			out = append(out, drawnImage{i, pos})
		}
	})
	return out
}

// assertImages fails unless the viewer shows pictures of these sizes.
func (it *imageTest) assertImages(want ...fyne.Size) {
	it.t.Helper()
	var got []fyne.Size
	for _, i := range drawnImages(it.ui.Viewer) {
		got = append(got, i.Size())
	}
	if !slices.Equal(got, want) {
		it.t.Fatalf("the viewer shows pictures of %v, want %v", got, want)
	}
}

func (it *imageTest) assertOpened(want ...string) {
	it.t.Helper()
	if !slices.Equal(it.opened, want) {
		it.t.Fatalf("opened %q, want %q", it.opened, want)
	}
	it.opened = nil
}

func shows(ui *gui.UI, text string) bool {
	return slices.ContainsFunc(drawnTexts(ui.Viewer), func(d drawnText) bool { return strings.Contains(d.Text.Text, text) })
}

// tap clicks the window where p is in the viewer.
func (it *imageTest) tap(p fyne.Position) {
	abs := fyne.CurrentApp().Driver().AbsolutePositionForObject(it.ui.Viewer)
	test.TapCanvas(it.w.Canvas(), abs.Add(p))
}

func picture(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	return img
}

func pngOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// stillWebP is a 3x2 WebP.
func stillWebP(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("UklGRhwAAABXRUJQVlA4TA8AAAAvAkAAAAcQ/Y/+ByKi/wEA")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// animatedWebP is a 3x2 WebP with stillWebP as its only frame.
func animatedWebP(t *testing.T) []byte {
	chunk := func(id string, data ...byte) []byte {
		return append(binary.LittleEndian.AppendUint32([]byte(id), uint32(len(data))), data...)
	}
	frame := append(make([]byte, 6), 2, 0, 0, 1, 0, 0, 100, 0, 0, 0)
	body := slices.Concat([]byte("WEBP"), chunk("VP8X", 2, 0, 0, 0, 2, 0, 0, 1, 0, 0),
		chunk("ANIM", make([]byte, 6)...), chunk("ANMF", append(frame, stillWebP(t)[12:]...)...))
	return chunk("RIFF", body...)
}

func TestImagesOfEveryFormat(t *testing.T) {
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, picture(30, 20), nil); err != nil {
		t.Fatal(err)
	}
	// Two frames; the first covers only a corner of the picture.
	frame := func(r image.Rectangle) *image.Paletted {
		return image.NewPaletted(r, color.Palette{color.White, color.Black})
	}
	var anim bytes.Buffer
	if err := gif.EncodeAll(&anim, &gif.GIF{
		Image:  []*image.Paletted{frame(image.Rect(10, 10, 20, 20)), frame(image.Rect(0, 0, 40, 30))},
		Delay:  []int{1, 1},
		Config: image.Config{Width: 40, Height: 30},
	}); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		data []byte
		want fyne.Size // zero: the alt text
	}{
		"PNG":           {pngOf(t, picture(50, 40)), fyne.NewSize(50, 40)},
		"JPEG":          {jpg.Bytes(), fyne.NewSize(30, 20)},
		"GIF":           {anim.Bytes(), fyne.NewSize(40, 30)},
		"WebP":          {stillWebP(t), fyne.NewSize(3, 2)},
		"animated WebP": {animatedWebP(t), fyne.Size{}},
		"SVG":           {[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9"/>`), fyne.Size{}},
		"damaged":       {pngOf(t, picture(50, 40))[:60], fyne.Size{}},
	} {
		t.Run(name, func(t *testing.T) {
			it := newImageTest(t)
			it.site.files["/pic"] = tc.data
			it.open("# Note\n\n![the alt](" + it.site.URL + "/pic)")
			it.arrive(1)
			if tc.want.IsZero() {
				it.assertImages()
			} else {
				it.assertImages(tc.want)
			}
			if got := shows(it.ui, "the alt"); got != tc.want.IsZero() {
				t.Errorf("alt text shown: %v", got)
			}
			if it.ui.Status.Text != "" {
				t.Errorf("status says %q", it.ui.Status.Text)
			}
		})
	}
}

// Only http(s) and the server's own images: never a file on this computer.
func TestImageSources(t *testing.T) {
	it := newImageTest(t)
	local := filepath.Join(t.TempDir(), "local.png")
	if err := os.WriteFile(local, pngOf(t, picture(5, 5)), 0o600); err != nil {
		t.Fatal(err)
	}
	it.open("# Note\n\n![one](" + local + ")\n\n![two](file://" + local + ")\n\n![three](local.png)\n\n" +
		"![four](data:image/png;base64,AAAA)\n\n![five](/images/nothash.png)\n\n![](ftp://example.com/x.png)")
	for _, alt := range []string{"one", "two", "three", "four", "five", "Image"} {
		if !shows(it.ui, alt) {
			t.Errorf("no alt text %q", alt)
		}
		p, h := textAt(t, it.ui, alt)
		it.tap(p.AddXY(2, h/2))
	}
	it.assertImages()
	it.assertOpened()
	if n := len(it.arrivals) + it.site.requests(); n != 0 {
		t.Errorf("%d images were loaded", n)
	}
}

func TestImageSizeFollowsTheWindow(t *testing.T) {
	it := newImageTest(t)
	it.site.files["/wide"] = pngOf(t, picture(3000, 1500)) // scaled down in memory too
	it.site.files["/small"] = pngOf(t, picture(60, 30))
	it.open("# Note\n\n![](" + it.site.URL + "/wide)\n\n![](" + it.site.URL + "/small)\n\nafter")
	it.arrive(2)

	check := func() float32 {
		t.Helper()
		room := it.ui.Viewer.Size().Width - 2*theme.InnerPadding()
		it.assertImages(fyne.NewSize(room, room/2), fyne.NewSize(60, 30))
		got := drawnImages(it.ui.Viewer)
		if got[0].pos.X != theme.InnerPadding() || got[1].pos.X != theme.InnerPadding() {
			t.Errorf("the images are at %v and %v, not to the left", got[0].pos, got[1].pos)
		}
		if got[1].pos.Y < got[0].pos.Y+room/2 {
			t.Error("the images overlap")
		}
		if p, _ := textAt(t, it.ui, "after"); p.Y < got[1].pos.Y+30 {
			t.Error("the text is over the image")
		}
		if b := got[0].Image.Image.Bounds(); b.Dx() != 2560 || b.Dy() != 1280 {
			t.Errorf("the wide picture is kept at %v", b)
		}
		return room
	}
	before := check()
	it.w.Resize(fyne.NewSize(600, 600))
	if after := check(); after >= before {
		t.Fatalf("the window did not get narrower: %v, was %v", after, before)
	}
}

// An image in a sentence gets its own row, and one that starts a list item
// stays beside the bullet, inside the pane.
func TestImageRows(t *testing.T) {
	it := newImageTest(t)
	it.site.files["/p"] = pngOf(t, picture(2000, 100))
	img := "![pic](" + it.site.URL + "/p)"
	it.open("# Note\n\nbefore " + img + " behind\n\n- " + img + "\n- item\n\n> " + img + "\n> quoted")
	it.arrive(1) // the same picture three times

	got := drawnImages(it.ui.Viewer)
	if len(got) != 3 {
		t.Fatalf("%d pictures shown", len(got))
	}
	right := it.ui.Viewer.Size().Width - theme.InnerPadding()
	for i, g := range got {
		if end := g.pos.X + g.Size().Width; end < right-1 || end > right+1 {
			t.Errorf("picture %d ends at %v, the pane at %v", i, end, right)
		}
	}
	before, h := textAt(t, it.ui, "before")
	behind, _ := textAt(t, it.ui, "behind")
	if got[0].pos.Y < before.Y+h || behind.Y < got[0].pos.Y+got[0].Size().Height {
		t.Errorf("rows at %v, %v and %v", before.Y, got[0].pos.Y, behind.Y)
	}
	if behind.X != before.X {
		t.Errorf("the text after the image starts at %v, not %v", behind.X, before.X)
	}
	bullet, _ := textAt(t, it.ui, "•")
	if bullet.Y != got[1].pos.Y || got[1].pos.X <= bullet.X {
		t.Errorf("the bullet is at %v, its picture at %v", bullet, got[1].pos)
	}
	if quoted, _ := textAt(t, it.ui, "quoted"); quoted.X != got[2].pos.X {
		t.Errorf("the quote's text is at %v, its picture at %v", quoted, got[2].pos)
	}
}

func TestClickingImages(t *testing.T) {
	it := newImageTest(t)
	pic := it.site.upload(t, pngOf(t, picture(50, 40)))
	full := it.site.URL + pic
	create(t, it.c, "# Target\nhi")
	img := "![](" + pic + ")"
	it.open("# Note\n\n" + img + "\n\n[" + img + "](https://example.com/a?b=1&amp;c=2)\n\n[" + img + "](mailto:a@example.com)\n\n" +
		"[" + img + "](javascript:alert)\n\n[" + img + "][ref]\n\n[" + img + "](project://home)\n\n![gone](" + it.site.URL + "/images/gone.png)\n\n" +
		"[" + img + "](note:///Target)\n\n[ref]: https://example.com/ref")
	it.arrive(2)

	got := drawnImages(it.ui.Viewer)
	if len(got) != 7 {
		t.Fatalf("%d pictures shown", len(got))
	}
	middle := func(i int) fyne.Position { return got[i].pos.AddXY(25, 20) }
	for i := range 5 {
		it.tap(middle(i))
	}
	it.assertOpened(full, "https://example.com/a?b=1&c=2", "mailto:a@example.com", full, "https://example.com/ref")

	it.tap(got[0].pos.AddXY(80, 20)) // beside the picture
	it.assertOpened()

	pointer := false
	walkViewer(it.ui.Viewer, func(o fyne.CanvasObject, pos fyne.Position) {
		if c, ok := o.(desktop.Cursorable); ok && pos == got[0].pos && o.Size() == fyne.NewSize(50, 40) {
			pointer = c.Cursor() == desktop.PointerCursor
		}
	})
	if !pointer {
		t.Error("no pointer cursor over the picture")
	}

	gone, h := textAt(t, it.ui, "gone") // failed, and still a link
	it.tap(gone.AddXY(2, h/2))
	it.assertOpened(it.site.URL + "/images/gone.png")

	it.tap(middle(5))
	if it.ui.Project.Selected != "home" {
		t.Errorf("the project link selected %q", it.ui.Project.Selected)
	}
	it.tap(middle(6))
	if !strings.HasPrefix(it.ui.Editor.Text, "# Target") {
		t.Errorf("the note link opened %q", it.ui.Editor.Text)
	}
	it.assertOpened()
}

// A link with text besides the image keeps both.
func TestImageAmongTheTextOfALink(t *testing.T) {
	it := newImageTest(t)
	it.site.files["/p"] = pngOf(t, picture(50, 40))
	it.open("# Note\n\n[see **this** ![pic](" + it.site.URL + "/p) here](https://example.com)")
	it.arrive(1)
	it.assertImages(fyne.NewSize(50, 40))
	for _, text := range []string{"see this", "here"} {
		if l := link(it.ui, text); l == nil || l.URL.String() != "https://example.com" {
			t.Errorf("link %q is %+v", text, l)
		}
	}
}

func TestImagesInTableCells(t *testing.T) {
	it := newImageTest(t)
	pic := it.site.upload(t, pngOf(t, picture(50, 40)))
	it.open("# Note\n\n| a | b |\n| --- | --- |\n| x ![cell one](" + pic + ") y | [![two](" + pic + ")](https://example.com) |\n| ![](" + pic + ") | ![bad](file:///x) |\n| [![three](" + pic + ") more](https://example.com/3) | z |\n\nend")
	it.assertImages()
	links := map[string]string{}
	for _, o := range test.LaidOutObjects(it.ui.Viewer) {
		if h, ok := o.(*widget.Hyperlink); ok {
			links[h.Text] = h.URL.String()
		}
	}
	full := it.site.URL + pic
	for text, want := range map[string]string{"cell one": full, "two": "https://example.com", "Image": full, "three": "https://example.com/3", "more": "https://example.com/3"} {
		if links[text] != want {
			t.Errorf("%q links to %q, want %q", text, links[text], want)
		}
	}
	if len(links) != 5 || !shows(it.ui, "bad") {
		t.Errorf("links %q", links)
	}
	if it.site.requests() != 0 {
		t.Error("an image in a table was loaded")
	}

	it.ui.Viewer.TypedShortcut(&fyne.ShortcutSelectAll{})
	got := it.ui.Viewer.SelectedText()
	for _, alt := range []string{"cell one", "two", "Image", "bad", "three"} {
		if strings.Contains(got, alt) {
			t.Errorf("selected %q, with the alt text %q", got, alt)
		}
	}
	if !strings.Contains(got, "more") {
		t.Errorf("selected %q, without the text of a link", got)
	}
	it.ui.Viewer.DoubleTapped(&fyne.PointEvent{Position: pointIn(t, it.ui, "more")})
	if got := it.ui.Viewer.SelectedText(); got != "more" {
		t.Errorf("double-clicking the text beside an image selected %q", got)
	}
	it.ui.Viewer.DoubleTapped(&fyne.PointEvent{Position: pointIn(t, it.ui, "end")})
	if got := it.ui.Viewer.SelectedText(); got != "end" {
		t.Errorf("double-clicking the text after the table selected %q", got)
	}
}

// A checkbox only holds text, so its images show below it.
func TestImagesInTaskItems(t *testing.T) {
	it := newImageTest(t)
	it.site.files["/p"] = pngOf(t, picture(50, 40))
	img := "![pic](" + it.site.URL + "/p)"
	it.open("# Note\n\n- [ ] buy " + img + " *some* milk\n- [x] [" + img + " a*b\\_c](https://example.com)\n- [ ] ![](" + it.site.URL + "/gone)\n- [ ] plain\n\nend")
	it.arrive(2)
	it.assertImages(fyne.NewSize(50, 40), fyne.NewSize(50, 40))
	got := drawnImages(it.ui.Viewer)
	it.tap(got[0].pos.AddXY(5, 5))
	it.tap(got[1].pos.AddXY(5, 5))
	it.assertOpened(it.site.URL+"/p", "https://example.com")
	// The checkbox's label is taller than its text.
	if p, h := textAt(t, it.ui, "buy some milk"); got[0].pos.Y < p.Y+h/2+theme.TextSize()/2 || got[0].pos.X != theme.InnerPadding() {
		t.Errorf("the picture at %v is over its item at %v", got[0].pos, p)
	}
	if !shows(it.ui, "Image") {
		t.Error("no text for the image that failed")
	}
	it.ui.Viewer.TypedShortcut(&fyne.ShortcutSelectAll{})
	text := it.ui.Viewer.SelectedText()
	for _, want := range []string{"buy some milk\n", "a*b_c\n", "plain\nend"} {
		if !strings.Contains(text, want) {
			t.Errorf("selected %q, missing %q", text, want)
		}
	}
	if strings.Contains(text, "Image") || strings.Contains(text, "pic") {
		t.Errorf("selected %q, with alt text", text)
	}
}

// A load that hangs from before the server came back is tried again too.
func TestImageStillLoadingWhenTheServerIsBackIsTriedAgain(t *testing.T) {
	it := newImageTest(t)
	cb := plug(it.c)
	hang := make(chan struct{})
	it.site.block, it.site.down = hang, true
	it.open("# Note\n\n![](" + it.site.upload(t, pngOf(t, picture(50, 40))) + ")")
	waitFor(t, "the image to be asked for", func() bool { return it.site.requests() == 1 })
	cb.unplugged.Store(true)
	it.ui.Sync()
	cb.unplugged.Store(false)
	it.ui.Sync()
	close(hang) // the first request fails
	failed := <-it.arrivals
	it.site.set(func() { it.site.down = false })
	failed()
	it.arrive(1)
	it.assertImages(fyne.NewSize(50, 40))
	if n := it.site.requests(); n != 2 {
		t.Errorf("%d requests", n)
	}
}

func TestSelectingAroundImages(t *testing.T) {
	it := newImageTest(t)
	it.site.files["/p"] = pngOf(t, picture(50, 40))
	img := "![some alt](" + it.site.URL + "/p)"
	it.open("# Title\n\n" + img + "\n\nbefore " + img + " behind\n\n" + img + "\n" + img + "\nnext *word*\n\n- " + img + "\n- last item")
	const want = "Title\nbefore\nbehind\nnext word\n"
	check := func() {
		t.Helper()
		it.ui.Viewer.TypedShortcut(&fyne.ShortcutSelectAll{})
		got := it.ui.Viewer.SelectedText()
		if !strings.HasPrefix(got, want) || strings.Contains(got, "alt") || !strings.HasSuffix(got, "last item") {
			t.Fatalf("selected %q, want %q first and no alt text", got, want)
		}
		for _, word := range []string{"before", "behind", "next", "word", "last"} {
			it.ui.Viewer.DoubleTapped(&fyne.PointEvent{Position: pointIn(t, it.ui, word)})
			if got := it.ui.Viewer.SelectedText(); got != word {
				t.Errorf("double-clicking %q selected %q", word, got)
			}
		}
	}
	check() // over the alt texts
	it.ui.Viewer.DoubleTapped(&fyne.PointEvent{Position: pointIn(t, it.ui, "last")})
	it.arrive(1)
	if got := it.ui.Viewer.SelectedText(); got != "last" {
		t.Errorf("the image's arrival changed the selection to %q", got)
	}
	check()
	drag(t, it.ui, "before", "behind")
	if got := it.ui.Viewer.SelectedText(); got != "before\nbehind" {
		t.Errorf("dragging across an image selected %q", got)
	}
}

func TestImagesSendNoLogin(t *testing.T) {
	it := newImageTest(t)
	other := newImageSite(t)
	other.files["/p"] = pngOf(t, picture(5, 5))
	it.open("# Note\n\n![](" + it.site.upload(t, pngOf(t, picture(6, 6))) + ")\n\n![](" + other.URL + "/p)")
	it.arrive(2)
	asked := append(it.site.asked, other.asked...)
	if len(asked) != 2 {
		t.Fatalf("%d requests", len(asked))
	}
	for _, r := range asked {
		for name, values := range r.Header {
			if name == "Authorization" || name == "Cookie" || strings.Contains(strings.Join(values, " "), "tok") {
				t.Errorf("sent %s: %q", name, values)
			}
		}
	}
}

func TestImageLimits(t *testing.T) {
	big := append(pngOf(t, picture(5, 5)), make([]byte, images.MaxBytes)...)
	huge := pngOf(t, image.NewPaletted(image.Rect(0, 0, 10_000, 5_001), color.Palette{color.White}))
	for name, data := range map[string][]byte{"bytes": big, "pixels": huge} {
		t.Run(name, func(t *testing.T) {
			it := newImageTest(t)
			it.site.files["/p"] = data
			it.open("# Note\n\n![alt](" + it.site.URL + "/p)")
			it.arrive(1)
			it.assertImages()
		})
	}
	t.Run("time", func(t *testing.T) {
		it := newImageTest(t)
		t.Cleanup(gui.SetImageTimeoutForTest(50 * time.Millisecond))
		it.site.files["/p"] = pngOf(t, picture(5, 5))
		it.site.block = make(chan struct{})
		it.open("# Note\n\n![alt](" + it.site.URL + "/p)")
		it.arrive(1)
		it.assertImages()
	})
}

func TestImagesLoadFourAtATimeUntilAnotherNoteOpens(t *testing.T) {
	it := newImageTest(t)
	release := make(chan struct{})
	it.site.block = release
	create(t, it.c, "# Other\nhi")
	body := "# Note\n"
	for _, p := range []string{"/a", "/b", "/c", "/d", "/e", "/f"} {
		it.site.files[p] = pngOf(t, picture(5, 5))
		body += "\n![](" + it.site.URL + p + ")\n"
	}
	it.open(body)
	waitFor(t, "four images to load", func() bool { return it.site.requests() == 4 })
	time.Sleep(50 * time.Millisecond)
	if n := it.site.requests(); n != 4 {
		t.Fatalf("%d images load at a time", n)
	}

	it.ui.List.Select(1)
	it.arrive(6) // all cancelled, with the site still blocked
	it.assertImages()
	if n := it.site.requests(); n != 4 {
		t.Errorf("%d images were asked for after another note opened", n)
	}

	close(release)
	it.ui.List.Select(0)
	it.arrive(6)
	if n := len(drawnImages(it.ui.Viewer)); n != 6 {
		t.Errorf("%d pictures shown", n)
	}
	if it.site.most > 4 {
		t.Errorf("%d images loaded at a time", it.site.most)
	}
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); !ok(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("waited in vain for " + what)
		}
	}
}

// Switching between Edit and view shows the pictures at once.
func TestImagesStayInMemory(t *testing.T) {
	it := newImageTest(t)
	it.site.files["/p"] = pngOf(t, picture(50, 40))
	create(t, it.c, "# Other\nhi")
	it.open("# Note\n\n![alt](" + it.site.URL + "/p)")
	it.arrive(1)
	test.Tap(it.ui.EditToggle)
	test.Tap(it.ui.EditToggle)
	it.assertImages(fyne.NewSize(50, 40))
	it.ui.List.Select(1)
	it.assertImages()
	it.ui.List.Select(0)
	it.assertImages(fyne.NewSize(50, 40))
	if n := it.site.requests(); n != 1 {
		t.Errorf("%d requests", n)
	}
	if _, err := os.Stat(it.cache); err == nil {
		t.Error("an image from another site was kept on disk")
	}
}

func TestFailedImagesAreTriedAgain(t *testing.T) {
	it := newImageTest(t)
	cb := plug(it.c)
	other := newImageSite(t)
	other.files["/p"] = pngOf(t, picture(20, 10))
	other.down, it.site.down = true, true
	it.open("# Note\n\n![](" + it.site.upload(t, pngOf(t, picture(50, 40))) + ")\n\n![](" + other.URL + "/p)")
	it.arrive(2)
	it.assertImages()

	other.set(func() { other.down = false })
	it.site.set(func() { it.site.down = false })
	it.ui.Sync() // nothing changed, and it was not offline
	if n := it.site.requests() + other.requests(); n != 2 || len(it.arrivals) != 0 {
		t.Fatalf("a sync that changed nothing tried again: %d requests", n)
	}

	cb.unplugged.Store(true)
	it.ui.Sync()
	cb.unplugged.Store(false)
	it.ui.Sync()
	it.arrive(1) // only the uploaded one
	it.assertImages(fyne.NewSize(50, 40))

	test.Tap(it.ui.EditToggle)
	test.Tap(it.ui.EditToggle)
	it.arrive(1)
	it.assertImages(fyne.NewSize(50, 40), fyne.NewSize(20, 10))
}

func TestViewedUploadsShowOffline(t *testing.T) {
	it := newImageTest(t)
	pic := it.site.upload(t, pngOf(t, picture(50, 40)))
	it.open("# Note\n\n![](" + pic + ")")
	it.arrive(1)

	// Restarted: nothing in memory.
	it.site.set(func() { it.site.down = true })
	reopen := func() {
		it.start()
		it.ui.List.Select(0)
		it.arrive(1)
	}
	reopen()
	it.assertImages(fyne.NewSize(50, 40))
	if n := it.site.requests(); n != 1 {
		t.Errorf("%d requests", n)
	}

	// A damaged file is not shown, but downloaded again.
	file := filepath.Join(it.cache, strings.TrimPrefix(pic, images.PathPrefix))
	if err := os.WriteFile(file, pngOf(t, picture(7, 7)), 0o600); err != nil {
		t.Fatal(err)
	}
	reopen()
	it.assertImages()
	it.site.set(func() { it.site.down = false })
	reopen()
	it.assertImages(fyne.NewSize(50, 40))
	if data, _ := os.ReadFile(file); !bytes.Equal(data, it.site.files[pic]) {
		t.Error("the damaged file was not replaced")
	}
}

// What the server sends for an uploaded image must be that image.
func TestUploadWithTheWrongBytesIsRefused(t *testing.T) {
	it := newImageTest(t)
	pic := it.site.upload(t, pngOf(t, picture(50, 40)))
	it.site.files[pic] = pngOf(t, picture(7, 7))
	it.open("# Note\n\n![alt](" + pic + ")")
	it.arrive(1)
	it.assertImages()
	if files, _ := os.ReadDir(it.cache); len(files) != 0 {
		t.Errorf("kept %v", files)
	}
}

func TestLeastRecentlyViewedUploadsLeaveTheDisk(t *testing.T) {
	it := newImageTest(t)
	var pics []string
	size := 0
	for i := range 3 {
		data := pngOf(t, picture(10+i, 10))
		size = max(size, len(data))
		pics = append(pics, it.site.upload(t, data))
	}
	t.Cleanup(gui.SetImageCacheForTest(it.cache, int64(2*size))) // room for two
	create(t, it.c, "# C\n\n![]("+pics[2]+")")
	create(t, it.c, "# B\n\n![]("+pics[1]+")")
	create(t, it.c, "# A\n\n![]("+pics[0]+")")
	file := func(i int) string { return filepath.Join(it.cache, strings.TrimPrefix(pics[i], images.PathPrefix)) }
	age := func(i int, d time.Duration) {
		t.Helper()
		at := time.Now().Add(-d)
		if err := os.Chtimes(file(i), at, at); err != nil {
			t.Fatal(err)
		}
	}
	it.start()
	it.ui.List.Select(0)
	it.arrive(1)
	it.ui.List.Select(1)
	it.arrive(1)
	age(0, 2*time.Hour)
	age(1, time.Hour)

	it.ui.List.Select(0) // from memory: viewed all the same
	waitFor(t, "the view to be noted", func() bool {
		info, err := os.Stat(file(0))
		return err == nil && time.Since(info.ModTime()) < time.Hour
	})
	it.ui.List.Select(2)
	it.arrive(1)
	for i, want := range []bool{true, false, true} {
		if _, err := os.Stat(file(i)); (err == nil) != want {
			t.Errorf("image %d is on disk: %v, want %v", i, err == nil, want)
		}
	}
}

func TestHistoryShowsImages(t *testing.T) {
	it := newImageTest(t)
	pic := it.site.upload(t, pngOf(t, picture(50, 40)))
	it.open("# Note\n\n[![](" + pic + ")](note:///Missing)")
	it.arrive(1)
	test.Tap(it.ui.History)
	v := historyViewer(t, it.w)
	got := drawnImages(v)
	if len(got) != 1 || got[0].Size() != fyne.NewSize(50, 40) {
		t.Fatalf("the history shows pictures %v", got)
	}
	// As with text links, a note link does nothing there.
	abs := fyne.CurrentApp().Driver().AbsolutePositionForObject(v)
	test.TapCanvas(it.w.Canvas(), abs.Add(got[0].pos).AddXY(5, 5))
	if len(listTitles(it.ui)) != 1 {
		t.Error("the note link created a note")
	}
}

// Text that looks like what the images are swapped for stays as it is, and
// so do images in code.
func TestMarkdownAroundImagesSurvives(t *testing.T) {
	it := newImageTest(t)
	it.open("# Note\n\n`![a](b)` and \\![c](https://example.com/c) [x](scribble-image-link:7) ![]()\n\n```go\n![d](e)\n```\n\n> quoted ![multi\n> line *alt*](f) more")
	for _, want := range []string{"![a](b)", "![d](e)", "multi line alt", "more"} {
		found := shows(it.ui, want)
		if want == "![d](e)" { // drawn in tokens
			it.ui.Viewer.TypedShortcut(&fyne.ShortcutSelectAll{})
			found = strings.Contains(it.ui.Viewer.SelectedText(), want)
		}
		if !found {
			t.Errorf("the viewer does not show %q", want)
		}
	}
	if link(it.ui, "c") == nil || link(it.ui, "x") == nil {
		t.Error("a link is gone")
	}
}
