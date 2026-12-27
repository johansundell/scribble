package handlers

import (
	"bytes"
	"html"
	"html/template"
	"net/url"
	"slices"
	"strconv"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/johansundell/scribble/images"
	"github.com/johansundell/scribble/notes"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// webMarkdown renders notes for the web app: GFM, with raw HTML shown as
// text (never passed through) by escapedHTML. Fenced code in a language
// Chroma knows is highlighted with classes (#160), which app.css colours for
// light and dark; any other code block stays plain.
var webMarkdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM, highlighting.NewHighlighting(
		highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
	)),
	goldmark.WithRendererOptions(renderer.WithNodeRenderers(
		util.Prioritized(escapedHTML{}, 100),
		util.Prioritized(imageLinks{}, 100),
		util.Prioritized(taskBoxes{}, 100),
	)),
)

// renderNote renders body as HTML. [[links]] point at /title/<title>,
// with class "missing" when exists says there is no such note, and #project
// tags at that project's list. Links to anything but http(s) and mailto are
// dropped, keeping their text, and so are images from anywhere but http(s)
// and the server's own /images/ (#201). An image that isn't in a link opens
// itself in a new tab (#274).
func renderNote(body string, exists func(title string) bool) (template.HTML, error) {
	return renderMarkdown(body, exists, func(path string) string { return path })
}

// renderSharedNote renders body for a share link's public page (#83).
// [[links]] and #project tags go through the login screen, and a [[link]] is
// never marked missing: that would tell the reader which notes exist.
func renderSharedNote(body string) (template.HTML, error) {
	return renderMarkdown(body, func(string) bool { return true }, LoginTo)
}

// renderMarkdown renders body, sending [[links]] and #project tags to
// to(their web app path).
func renderMarkdown(body string, exists func(title string) bool, to func(path string) string) (template.HTML, error) {
	source := []byte(notes.LinkifyProjectsForView(notes.LinkifyForView(body)))
	doc := webMarkdown.Parser().Parse(text.NewReader(source))
	numberTasks(doc, body)
	fixLinks(doc, source, exists, to)
	linkImages(doc, source)
	var buf bytes.Buffer
	if err := webMarkdown.Renderer().Render(&buf, source, doc); err != nil {
		return "", err
	}
	return template.HTML(buf.String()), nil
}

// linkSchemes are the URL schemes a link in a note may use.
var linkSchemes = []string{"http", "https", "mailto"}

// fixLinks points [[links]] and #project tags at to(their web app path)
// and drops unsafe links.
func fixLinks(doc ast.Node, source []byte, exists func(string) bool, to func(string) string) {
	var drop []ast.Node
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			u, err := url.Parse(string(n.Destination))
			if title, ok := notes.LinkTitle(u); ok && err == nil {
				n.Destination = []byte(to(TitlePath(title)))
				if !exists(title) {
					n.SetAttributeString("class", []byte("missing"))
				}
			} else if err == nil && u.Scheme == "project" && projectTag(u.Host) != "" {
				n.Destination = []byte(to(ProjectPath(u.Host)))
			} else if !allowedURL(string(n.Destination), linkSchemes...) {
				drop = append(drop, n)
			}
		case *ast.AutoLink:
			if n.AutoLinkType == ast.AutoLinkURL && !allowedURL(string(n.URL(source)), linkSchemes...) {
				drop = append(drop, n)
			}
		case *ast.Image:
			if !allowedURL(string(n.Destination), "http", "https") && !images.IsPath(string(n.Destination)) {
				drop = append(drop, n)
			}
		}
		return ast.WalkContinue, nil
	})
	for _, n := range drop {
		unwrap(n, source)
	}
}

// unwrap replaces a link or image with its text.
func unwrap(n ast.Node, source []byte) {
	parent := n.Parent()
	if a, ok := n.(*ast.AutoLink); ok {
		parent.ReplaceChild(parent, n, ast.NewString(a.Label(source)))
		return
	}
	for c := n.FirstChild(); c != nil; {
		next := c.NextSibling()
		parent.InsertBefore(parent, n, c)
		c = next
	}
	parent.RemoveChild(parent, n)
}

// allowedURL reports whether raw is an absolute URL with one of schemes.
func allowedURL(raw string, schemes ...string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	for _, s := range schemes {
		if u.Scheme == s {
			return true
		}
	}
	return false
}

// linkImages wraps every image that isn't already in a link in an imageLink.
// It runs after fixLinks, so an image whose unsafe link was dropped gets one.
func linkImages(doc ast.Node, source []byte) {
	var found []*ast.Image
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			return ast.WalkSkipChildren, nil
		case *ast.Image:
			found = append(found, n)
			// What is inside is only its alt text.
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	for _, img := range found {
		link := &imageLink{dest: img.Destination, noAlt: !hasText(img, source)}
		img.Parent().ReplaceChild(img.Parent(), img, link)
		link.AppendChild(link, img)
	}
}

// hasText reports whether n holds any text but spaces.
func hasText(n ast.Node, source []byte) bool {
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		var value []byte
		switch c := c.(type) {
		case *ast.Text:
			value = c.Segment.Value(source)
		case *ast.String:
			value = c.Value
		}
		if len(bytes.TrimSpace(value)) > 0 || hasText(c, source) {
			return true
		}
	}
	return false
}

// imageLink is the link around an image that opens it in a new tab. It is
// its own node because goldmark leaves aria-label out of an ast.Link.
type imageLink struct {
	ast.BaseInline
	dest  []byte
	noAlt bool // the image has no alt text to name the link
}

var kindImageLink = ast.NewNodeKind("ImageLink")

func (*imageLink) Kind() ast.NodeKind { return kindImageLink }

func (n *imageLink) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

// imageLinks renders imageLink nodes.
type imageLinks struct{}

func (imageLinks) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindImageLink, renderImageLink)
}

func renderImageLink(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</a>")
		return ast.WalkContinue, nil
	}
	n := node.(*imageLink)
	_, _ = w.WriteString(`<a href="`)
	// Escaped as goldmark escapes the image's src.
	_, _ = w.Write(util.EscapeHTML(util.URLEscape(n.dest, true)))
	_, _ = w.WriteString(`" target="_blank" rel="noopener"`)
	if n.noAlt {
		_, _ = w.WriteString(` aria-label="Open image"`)
	}
	_ = w.WriteByte('>')
	return ast.WalkContinue, nil
}

// taskAttr says which of the note's tasks a box is: its index in notes.Tasks.
// tasks.js posts it when the box is ticked on a page that allows it (#329).
const taskAttr = "data-task"

// numberTasks gives the boxes in doc, rendered from body, their taskAttr. A
// task that can't be ticked gets none, and neither does any if doc doesn't
// have the same tasks as body: a box must never stand for another task.
func numberTasks(doc ast.Node, body string) {
	var boxes []*east.TaskCheckBox
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if box, ok := n.(*east.TaskCheckBox); ok && entering {
			boxes = append(boxes, box)
		}
		return ast.WalkContinue, nil
	})
	if len(boxes) == 0 {
		return
	}
	tasks := notes.Tasks(body)
	if !slices.EqualFunc(boxes, tasks, func(b *east.TaskCheckBox, t notes.Task) bool { return b.IsChecked == t.Done }) {
		return
	}
	for i, box := range boxes {
		if !tasks[i].Fixed {
			box.SetAttributeString(taskAttr, strconv.Itoa(i))
		}
	}
}

// taskBoxes renders a task's box as goldmark does, with its taskAttr. It is
// disabled: tasks.js enables the ones that can be ticked.
type taskBoxes struct{}

func (taskBoxes) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(east.KindTaskCheckBox, renderTaskBox)
}

func renderTaskBox(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	_, _ = w.WriteString("<input")
	if node.(*east.TaskCheckBox).IsChecked {
		_, _ = w.WriteString(` checked=""`)
	}
	_, _ = w.WriteString(` disabled="" type="checkbox"`)
	if task, ok := node.AttributeString(taskAttr); ok {
		_, _ = w.WriteString(` ` + taskAttr + `="` + task.(string) + `"`)
	}
	_, _ = w.WriteString("> ")
	return ast.WalkContinue, nil
}

// escapedHTML renders raw HTML in a note as the text it is, so a note can
// never run script in the page.
type escapedHTML struct{}

func (escapedHTML) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindHTMLBlock, renderHTMLBlock)
	reg.Register(ast.KindRawHTML, renderRawHTML)
}

func renderHTMLBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.HTMLBlock)
	_, _ = w.WriteString(`<p class="raw-html">`)
	lines := n.Lines()
	for i := range lines.Len() {
		line := lines.At(i)
		_, _ = w.WriteString(html.EscapeString(string(line.Value(source))))
	}
	if n.HasClosure() {
		_, _ = w.WriteString(html.EscapeString(string(n.ClosureLine.Value(source))))
	}
	_, _ = w.WriteString("</p>\n")
	return ast.WalkContinue, nil
}

func renderRawHTML(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	n := node.(*ast.RawHTML)
	for i := range n.Segments.Len() {
		seg := n.Segments.At(i)
		_, _ = w.WriteString(html.EscapeString(string(seg.Value(source))))
	}
	return ast.WalkSkipChildren, nil
}
