package gui

import (
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/notes"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// noteImage is an image in the viewer, on a row of its own. It replaces
// Fyne's ImageSegment, which loads images on the UI thread and from the
// user's own disk (#278): its visual draws the picture once a viewer has
// loaded it, and the alt text until then.
type noteImage struct {
	alt     string              // "Image" if the note gives none
	dest    string              // where the note says it is
	src     *imageSource        // nil if the note may not show that
	quoting int                 // how many blockquotes it is in
	bullet  *widget.TextSegment // the list bullet before it on its row, nil if none
	// link is what a click opens, nil for nothing: the author's link
	// around the image, or the image itself. It is not drawn; eachLink
	// hooks it like the note's other links.
	link *widget.HyperlinkSegment

	v      *Viewer  // what shows it
	pic    *picture // nil until loaded
	failed bool     // loading it failed
	again  bool     // load it once more if it fails

	visual *fyne.Container
	drawn  *canvas.Image
	label  *widget.Label // the alt text
	target *imageTarget
}

func (i *noteImage) Inline() bool    { return false }
func (i *noteImage) Textual() string { return "" }

// Visual returns the one visual of i: Fyne forgets those of segments in
// lists, and making a new one would draw the picture anew.
func (i *noteImage) Visual() fyne.CanvasObject {
	if i.visual == nil {
		i.drawn = &canvas.Image{}
		i.drawn.Hide()
		i.label = widget.NewLabel(i.alt)
		i.label.Wrapping = fyne.TextWrapWord
		i.label.Importance = widget.LowImportance
		i.target = &imageTarget{i: i}
		i.target.ExtendBaseWidget(i.target)
		if i.link == nil {
			i.target.Hide()
		}
		// runCollector takes a container ending in a text or link for one.
		i.visual = &fyne.Container{Layout: imageLayout{i}, Objects: []fyne.CanvasObject{i.drawn, i.label, i.target}}
	}
	return i.visual
}

func (i *noteImage) Update(fyne.CanvasObject) {
	if i.pic != nil && i.drawn.Image == nil {
		i.drawn.Image = i.pic.image
		i.drawn.Show()
		i.drawn.Refresh()
		i.label.Hide()
	}
	// The visual may stay the same size, and so not be laid out.
	i.visual.Layout.Layout(i.visual.Objects, i.visual.Size())
}

func (i *noteImage) Select(_, _ fyne.Position) {}
func (i *noteImage) SelectedText() string      { return "" }
func (i *noteImage) Unselect()                 {}

// open opens what a click on the image leads to.
func (i *noteImage) open() {
	if i.link.OnTapped != nil {
		i.link.OnTapped()
		return
	}
	if err := openURL(i.link.URL); err != nil {
		fyne.LogError("Failed to open "+i.link.URL.String(), err)
	}
}

// indent is how far the image is from the left of its visual: as far as
// Fyne indents text in a blockquote. Beside a bullet, the visual is
// already indented.
func (i *noteImage) indent() float32 {
	if i.bullet != nil {
		return 0
	}
	return i.quoteIndent()
}

func (i *noteImage) quoteIndent() float32 {
	return i.v.Theme().Size(theme.SizeNameLineSpacing) * 4 * float32(i.quoting)
}

// room is the width the image may take, 0 if not known yet. The visual's
// own size does not tell: Fyne asks for its height first, and leaves out
// that a bullet pushes it to the right.
func (i *noteImage) room() float32 {
	th := i.v.Theme()
	w := i.v.Size().Width - 2*th.Size(theme.SizeNameInnerPadding) - i.quoteIndent()
	if i.bullet != nil {
		w -= fyne.MeasureText(i.bullet.Text, th.Size(theme.SizeNameText), i.bullet.Style.TextStyle).Width
	}
	return max(w, 0)
}

// size is the size of the picture, shrunk to the room there is, or of the
// alt text.
func (i *noteImage) size() fyne.Size {
	room := i.room()
	if i.pic != nil {
		s := i.pic.size
		if room > 0 && s.Width > room {
			s = fyne.NewSize(room, s.Height*room/s.Width)
		}
		return s
	}
	th := i.v.Theme()
	pad := 2 * th.Size(theme.SizeNameInnerPadding)
	i.label.Resize(fyne.NewSize(room+pad, i.label.Size().Height)) // wraps it
	w := fyne.MeasureText(i.alt, th.Size(theme.SizeNameText), fyne.TextStyle{}).Width
	return fyne.NewSize(min(w, room), i.label.MinSize().Height-pad)
}

// imageLayout lays out the visual of a noteImage.
type imageLayout struct{ i *noteImage }

func (l imageLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, l.i.size().Height)
}

func (l imageLayout) Layout([]fyne.CanvasObject, fyne.Size) {
	i := l.i
	at, size := fyne.NewPos(i.indent(), 0), i.size()
	i.target.Move(at)
	i.target.Resize(size)
	if i.pic != nil {
		i.drawn.Move(at)
		i.drawn.Resize(size)
		return
	}
	pad := i.v.Theme().Size(theme.SizeNameInnerPadding) // a label's own
	i.label.Move(at.SubtractXY(pad, pad))
	i.label.Resize(fyne.NewSize(i.label.Size().Width, size.Height+2*pad))
}

// imageTarget takes the clicks on an image, or on the alt text in its
// place. The rest of the row stays the viewer's, for selecting text.
type imageTarget struct {
	widget.BaseWidget
	i *noteImage
}

func (t *imageTarget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(&fyne.Container{})
}

// Tapped opens the image, or the link around it.
func (t *imageTarget) Tapped(*fyne.PointEvent) { t.i.open() }

// Cursor shows that the image can be clicked.
func (t *imageTarget) Cursor() desktop.Cursor { return desktop.PointerCursor }

// foundImages is what takeImages took out of a note's Markdown.
type foundImages struct {
	images []*noteImage
	links  []imageLink
	// cellAlts are the segments placed for images in table cells. Their
	// text is not the note's, so it is not selected.
	cellAlts map[widget.RichTextSegment]bool
}

// imageLink is a link to place where one with an image in it was, or, in a
// table cell, an image.
type imageLink struct {
	text  string
	url   *url.URL // nil if it leads nowhere
	isAlt bool     // text is an image's alt text
}

// linkPlaceholder is the URL scheme of the links takeImages leaves.
const linkPlaceholder = "scribble-image-link"

// In a task item, which only holds text, the placeholders are a number
// between two of Unicode's private characters.
const (
	taskImage = "\uE000"
	taskText  = "\uE001"
	taskEnd   = "\uE002"
)

var taskPlaceholder = regexp.MustCompile("([" + taskImage + taskText + "])([0-9]+)" + taskEnd)

// takeImages returns md with its images, and the links with an image in
// them, replaced by numbered placeholders for place to find in what Fyne
// makes of it. Fyne itself keeps only the alt text of a linked image, and
// no alt text of any other. baseURL is the server's address.
func takeImages(md, baseURL string) (string, *foundImages) {
	found := &foundImages{cellAlts: map[widget.RichTextSegment]bool{}}
	source := []byte(md)
	links := &endingLinkParser{InlineParser: parser.NewLinkParser(), ends: map[ast.Node]int{}}
	inline := parser.DefaultInlineParsers()
	for i := range inline {
		if inline[i].Value == links.InlineParser {
			inline[i].Value = links
		}
	}
	doc := goldmark.New(goldmark.WithParser(parser.NewParser(
		parser.WithBlockParsers(parser.DefaultBlockParsers()...),
		parser.WithInlineParsers(inline...),
		parser.WithParagraphTransformers(parser.DefaultParagraphTransformers()...),
	)), markdownExtensions).Parser().Parse(text.NewReader(source))

	var out strings.Builder
	last := 0
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		_, isLink := n.(*ast.Link)
		_, isImage := n.(*ast.Image)
		if !entering || !isLink && !isImage {
			return ast.WalkContinue, nil
		}
		if isImage || hasImage(n) {
			out.WriteString(md[last:n.Pos()])
			out.WriteString(found.take(n, source, baseURL))
			last = links.ends[n]
		}
		return ast.WalkSkipChildren, nil
	})
	out.WriteString(md[last:])
	return out.String(), found
}

// endingLinkParser is goldmark's parser of links and images, noting where
// in the source each ends, which the nodes do not tell.
type endingLinkParser struct {
	parser.InlineParser
	ends map[ast.Node]int
}

func (p *endingLinkParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	n := p.InlineParser.Parse(parent, block, pc)
	switch n.(type) {
	case *ast.Link, *ast.Image:
		_, rest := block.Position()
		p.ends[n] = rest.Start
	}
	return n
}

// CloseBlock hands on what the goldmark parser does at the end of a block.
func (p *endingLinkParser) CloseBlock(parent ast.Node, block text.Reader, pc parser.Context) {
	p.InlineParser.(parser.CloseBlocker).CloseBlock(parent, block, pc)
}

func hasImage(n ast.Node) bool {
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if c.Kind() == ast.KindImage || hasImage(c) {
			return true
		}
	}
	return false
}

// linkPiece is an image, or the text between images, in a link.
type linkPiece struct {
	image *noteImage // nil for text
	text  string
}

// take records n, an image or a link with images in it, and returns the
// Markdown to put in its place.
func (f *foundImages) take(n ast.Node, source []byte, baseURL string) string {
	quoting, inCell, inTask := 0, false, false
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case ast.KindBlockquote:
			quoting++
		case extast.KindTableCell:
			inCell = true
		case ast.KindTextBlock:
			if c := p.FirstChild(); c != nil && c.Kind() == extast.KindTaskCheckBox {
				inTask = true
			}
		}
	}
	var around *url.URL // the author's link
	if l, ok := n.(*ast.Link); ok {
		around = linkURL(destination(l.Destination))
	}

	var out []string
	for _, p := range pieces(n, source) {
		l := imageLink{text: p.text, url: around}
		if i := p.image; i != nil {
			i.quoting = quoting
			i.src = newImageSource(i.dest, baseURL)
			if l.url == nil && i.src != nil {
				l.url = i.src.url
			}
			if l.url != nil {
				i.link = &widget.HyperlinkSegment{Text: i.alt, URL: l.url}
			}
			l.text, l.isAlt = i.alt, true
		}
		switch {
		case p.image != nil && !inCell:
			number := strconv.Itoa(len(f.images))
			f.images = append(f.images, p.image)
			if inTask {
				out = append(out, taskImage+number+taskEnd)
			} else {
				out = append(out, `![](image "`+number+`")`)
			}
		default:
			number := strconv.Itoa(len(f.links))
			f.links = append(f.links, l)
			if inTask {
				out = append(out, taskText+number+taskEnd)
			} else {
				out = append(out, "[link]("+linkPlaceholder+":"+number+")")
			}
		}
	}
	return strings.Join(out, " ")
}

// pieces splits n, an image or a link, into its images and the text between
// them.
func pieces(n ast.Node, source []byte) []linkPiece {
	var out []linkPiece
	var words strings.Builder
	endText := func() {
		if t := cleanText(words.String()); t != "" {
			out = append(out, linkPiece{text: t})
		}
		words.Reset()
	}
	_ = ast.Walk(n, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if img, ok := n.(*ast.Image); ok {
			endText()
			i := &noteImage{alt: plainText(img, source), dest: destination(img.Destination)}
			if i.alt == "" {
				i.alt = "Image"
			}
			out = append(out, linkPiece{image: i})
			return ast.WalkSkipChildren, nil
		}
		writeText(&words, n, source)
		return ast.WalkContinue, nil
	})
	endText()
	return out
}

// destination is a link's or image's destination without its escapes, as
// the web app writes it to the page.
func destination(raw []byte) string { return string(util.URLEscape(raw, true)) }

// linkURL is where a link around an image leads, nil unless it is a web
// address, a mail address, or a link to a note or project.
func linkURL(dest string) *url.URL {
	u, err := url.Parse(strings.TrimSpace(dest))
	if err != nil {
		return nil
	}
	if _, isNote := notes.LinkTitle(u); isNote || isProjectLink(u) {
		return u
	}
	switch u.Scheme {
	case "http", "https", "mailto":
		return u
	}
	return nil
}

// plainText is the text in n, without its formatting.
func plainText(n ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			writeText(&b, n, source)
		}
		return ast.WalkContinue, nil
	})
	return cleanText(b.String())
}

// writeText writes n's own text to b, if it has any.
func writeText(b *strings.Builder, n ast.Node, source []byte) {
	switch n := n.(type) {
	case *ast.Text:
		b.Write(util.UnescapePunctuations(n.Value(source)))
		if n.SoftLineBreak() || n.HardLineBreak() {
			b.WriteByte(' ')
		}
	case *ast.String:
		b.Write(n.Value)
	case *ast.AutoLink:
		b.Write(n.Label(source))
	}
}

// cleanText decodes the entities in s and makes it one line.
func cleanText(s string) string { return strings.Join(strings.Fields(html.UnescapeString(s)), " ") }

// place puts the images and links takeImages found in place of their
// placeholders in segs, giving each image its own row.
func (f *foundImages) place(segs []widget.RichTextSegment) []widget.RichTextSegment {
	out := make([]widget.RichTextSegment, 0, len(segs))
	for _, s := range segs {
		switch s := s.(type) {
		case *widget.ListSegment:
			s.Items = f.place(s.Items)
			besideBullets(s)
		case *widget.ParagraphSegment:
			s.Texts = f.place(s.Texts)
		case *widget.TableSegment:
			for _, row := range append([][][]widget.RichTextSegment{s.Headers}, s.Rows...) {
				for i := range row {
					row[i] = f.placeInCell(row[i])
				}
			}
		case *widget.HyperlinkSegment:
			if l := f.link(s); l != nil {
				out = append(out, l.fill(s))
				continue
			}
		case *widget.CheckBoxSegment:
			out = append(out, s)
			for _, i := range f.takeTask(s) {
				out = append(endRow(out), i)
			}
			continue
		case *widget.ImageSegment:
			i, err := strconv.Atoi(s.Title)
			if err != nil || i < 0 || i >= len(f.images) {
				continue // cannot be: takeImages took every image
			}
			out = endRow(out)
			out = append(out, f.images[i])
			continue
		case *widget.TextSegment:
			if len(out) == 0 || !isImage(out[len(out)-1]) {
				break
			}
			// The image has ended the row, and with it the paragraph.
			if !s.Inline() && s.Text == "" {
				continue
			}
			if isProse(s) {
				if s.Text = strings.TrimLeft(s.Text, " "); s.Text == "" {
					continue
				}
			}
		}
		out = append(out, s)
	}
	return out
}

// placeInCell is place for a table cell, which only holds text and links.
func (f *foundImages) placeInCell(segs []widget.RichTextSegment) []widget.RichTextSegment {
	for i, s := range segs {
		s, ok := s.(*widget.HyperlinkSegment)
		if !ok {
			continue
		}
		if l := f.link(s); l != nil {
			segs[i] = l.fill(s)
			f.cellAlts[segs[i]] = l.isAlt
		}
	}
	return segs
}

// takeTask puts the text it holds the place of in the task item s, and
// returns the images to show below it.
func (f *foundImages) takeTask(s *widget.CheckBoxSegment) []*noteImage {
	var imgs []*noteImage
	found := false
	text := taskPlaceholder.ReplaceAllStringFunc(s.Text, func(mark string) string {
		m := taskPlaceholder.FindStringSubmatch(mark)
		i, err := strconv.Atoi(m[2])
		switch {
		case err != nil:
		case m[1] == taskImage && i < len(f.images):
			found = true
			imgs = append(imgs, f.images[i])
			return " "
		case m[1] == taskText && i < len(f.links):
			found = true
			return f.links[i].text
		}
		return mark // the note's own text
	})
	if found {
		s.Text = strings.Join(strings.Fields(text), " ")
	}
	return imgs
}

// link returns the link s holds the place of, nil if it is an ordinary one.
func (f *foundImages) link(s *widget.HyperlinkSegment) *imageLink {
	if s.URL == nil || s.URL.Scheme != linkPlaceholder {
		return nil
	}
	i, err := strconv.Atoi(s.URL.Opaque)
	if err != nil || i < 0 || i >= len(f.links) {
		return nil // the note's own text
	}
	return &f.links[i]
}

// fill turns s, the placeholder of l, into l, or into its text if it leads
// nowhere.
func (l *imageLink) fill(s *widget.HyperlinkSegment) widget.RichTextSegment {
	s.Text, s.URL = l.text, l.url
	if l.url != nil {
		return s
	}
	t := &widget.TextSegment{Style: widget.RichTextStyleInline, Text: s.Text}
	t.Style.TextStyle = s.TextStyle
	if s.SizeName != "" {
		t.Style.SizeName = s.SizeName
	}
	return t
}

// endRow ends the row of text at the end of segs, if there is one.
func endRow(segs []widget.RichTextSegment) []widget.RichTextSegment {
	for len(segs) > 0 {
		t, ok := segs[len(segs)-1].(*widget.TextSegment)
		if !ok || !isProse(t) {
			break
		}
		if t.Text = strings.TrimRight(t.Text, " "); t.Text != "" {
			break
		}
		segs = segs[:len(segs)-1]
	}
	if len(segs) > 0 && segs[len(segs)-1].Inline() {
		segs = append(segs, &widget.TextSegment{Style: widget.RichTextStyleParagraph})
	}
	return segs
}

// besideBullets tells the images that start an item of l about the bullet
// they share a row with.
func besideBullets(l *widget.ListSegment) {
	for _, row := range l.Segments() {
		row, ok := row.(*widget.ParagraphSegment)
		if !ok || len(row.Texts) != 2 { // a list in the list has no bullet
			continue
		}
		bullet, ok := row.Texts[0].(*widget.TextSegment)
		item, isItem := row.Texts[1].(*widget.ParagraphSegment)
		if !ok || !isItem || len(item.Texts) == 0 {
			continue
		}
		if img, ok := item.Texts[0].(*noteImage); ok {
			img.bullet = bullet
		}
	}
}

func isImage(s widget.RichTextSegment) bool {
	_, ok := s.(*noteImage)
	return ok
}

// isProse reports whether t is text in a row, other than code, whose spaces
// matter.
func isProse(t *widget.TextSegment) bool { return t.Inline() && !t.Style.TextStyle.Monospace }
