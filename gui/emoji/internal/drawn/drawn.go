// Package drawn checks how Fyne draws an emoji. The generator of the emoji
// list and its test share it; the app doesn't use it.
package drawn

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/theme"
	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/shaping"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

const (
	size = 100 // the text size it is drawn at
	// Fyne cuts off the right side of narrow pictures, down to nothing for
	// the narrowest, such as ⚡ (drawSVG in github.com/go-text/render
	// v0.2.1). Less than this much of one cut off is hard to see.
	maxCut = 0.1
	// It also shrinks a picture that does not fill its square. Smaller than
	// this, such as ➖, it can't be told what it is.
	minScale = 0.4
)

var emojiFont = sync.OnceValues(func() (*font.Face, error) {
	return font.ParseTTF(bytes.NewReader(theme.DefaultEmojiFont().Content()))
})

// Problem is what is wrong with how Fyne draws emoji s in its own font, or
// "". It needs a current app.
func Problem(s string) string {
	face, err := emojiFont()
	if err != nil {
		return err.Error()
	}
	text := []rune(s)
	for _, r := range text {
		if r == '\uFE0F' || r == '\u200D' { // asks for a picture; joins two
			continue
		}
		if _, ok := face.NominalGlyph(r); !ok {
			return fmt.Sprintf("%U is not in the font", r)
		}
	}
	// A picture is as wide as the text is high. One drawn in parts is wider,
	// and a character from the text font, such as ©, is narrower.
	if w := fyne.MeasureText(s, size, fyne.TextStyle{}).Width; w != size {
		return fmt.Sprintf("is %v wide, not one picture of %v", w, size)
	}
	// The monospace font has some emoji itself, such as ❤, in one colour.
	// That will do, but not for a part of a combined one.
	if w := fyne.MeasureText(s, size, fyne.TextStyle{Monospace: true}).Width; w > size {
		return fmt.Sprintf("is %v wide in the monospace font, not one picture of %v", w, size)
	}

	out := (&shaping.HarfbuzzShaper{}).Shape(shaping.Input{
		Text: text, RunEnd: len(text), Direction: di.DirectionLTR, Face: face, Size: fixed.I(size),
	})
	if len(out.Glyphs) != 1 {
		return fmt.Sprintf("is %d glyphs", len(out.Glyphs))
	}
	g := out.Glyphs[0]
	svg, ok := face.GlyphData(g.GlyphID).(font.GlyphSVG)
	if !ok {
		return "is not a picture in the font"
	}
	side := min(g.Width, -g.Height).Floor()
	if side < minScale*size {
		return fmt.Sprintf("is drawn at %d%% of its size", side*100/size)
	}
	whole, err := picture(svg, side)
	if err != nil {
		return err.Error()
	}
	if left := ink(shown(s)) / ink(whole); left < 1-maxCut {
		return fmt.Sprintf("only %.0f%% of it is drawn", 100*left)
	}
	return ""
}

// shown is s as Fyne draws it.
func shown(s string) image.Image {
	text := canvas.NewText(s, color.Black)
	text.TextSize = size
	c := software.NewTransparentCanvas()
	c.SetPadded(false)
	c.SetContent(text)
	return c.Capture()
}

// picture is the whole of svg, drawn side pixels wide and high with the
// library Fyne's text drawing uses.
func picture(svg font.GlyphSVG, side int) (image.Image, error) {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(svg.Source))
	if err != nil {
		return nil, err
	}
	icon.SetTarget(icon.ViewBox.X, icon.ViewBox.Y, float64(side), float64(side))
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	icon.Draw(rasterx.NewDasher(side, side, rasterx.NewScannerGV(side, side, img, img.Bounds())), 1)
	return img, nil
}

// ink is how much of img is covered.
func ink(img image.Image) float64 {
	sum := 0.0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			sum += float64(a) / 0xffff
		}
	}
	return sum
}
