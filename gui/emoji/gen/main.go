// Command gen writes list.txt, the emoji the picker offers, from Unicode's
// data: those without skin tones that Fyne draws correctly. Run it in
// gui/emoji with go generate, after an update of Fyne or to take a newer
// Unicode. It needs the network; the build and the app don't.
package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2/test"
	"github.com/johansundell/scribble/gui/emoji/internal/drawn"
)

const (
	emojiURL = "https://www.unicode.org/Public/emoji/16.0/emoji-test.txt"
	cldrURL  = "https://raw.githubusercontent.com/unicode-org/cldr/release-46/common/"
)

const header = `# The emoji the picker offers, by category: the emoji, its name and its
# keywords, with tabs between. Made by gen from Unicode 16 and CLDR 46; see
# LICENSE. Don't edit it: run go generate.
`

func main() {
	log.SetFlags(0)
	test.NewApp()
	out, err := list()
	if err == nil {
		err = os.WriteFile("list.txt", out, 0o644)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func list() ([]byte, error) {
	keywords := map[string]string{}
	for _, file := range []string{"annotations/en.xml", "annotationsDerived/en.xml"} {
		if err := addKeywords(keywords, cldrURL+file); err != nil {
			return nil, err
		}
	}
	raw, err := get(emojiURL)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	out.WriteString(header)
	total, kept := 0, 0
	group := ""
	for line := range strings.Lines(string(raw)) {
		if g, ok := strings.CutPrefix(line, "# group: "); ok {
			group = strings.TrimSpace(g)
			if group != "Component" { // skin tones and hair
				fmt.Fprintf(&out, "= %s\n", group)
			}
			continue
		}
		// 1F600 ; fully-qualified # 😀 E1.0 grinning face
		codes, rest, _ := strings.Cut(line, ";")
		status, comment, ok := strings.Cut(rest, "#")
		if !ok || strings.TrimSpace(status) != "fully-qualified" {
			continue
		}
		text, err := parse(codes)
		if err != nil {
			return nil, err
		}
		if strings.ContainsFunc(text, func(r rune) bool { return r >= 0x1F3FB && r <= 0x1F3FF }) {
			continue // a skin tone
		}
		total++
		if p := drawn.Problem(text); p != "" {
			log.Printf("left out %s: %s", strings.TrimSpace(comment), p)
			continue
		}
		kept++
		fields := strings.SplitN(strings.TrimSpace(comment), " ", 3)
		if len(fields) != 3 {
			return nil, fmt.Errorf("no name in %q", line)
		}
		words, ok := keywords[strings.ReplaceAll(text, "\uFE0F", "")]
		if !ok {
			return nil, fmt.Errorf("no keywords for %s", fields[2])
		}
		fmt.Fprintf(&out, "%s\t%s\t%s\n", text, fields[2], words)
	}
	log.Printf("kept %d of %d", kept, total)
	return out.Bytes(), nil
}

// parse is the text with the code points in codes: "1F3F3 FE0F".
func parse(codes string) (string, error) {
	var text strings.Builder
	for _, code := range strings.Fields(codes) {
		r, err := strconv.ParseInt(code, 16, 32)
		if err != nil {
			return "", err
		}
		text.WriteRune(rune(r))
	}
	return text.String(), nil
}

// addKeywords adds the keywords in the CLDR file at url. Its emoji have no
// variation selectors.
func addKeywords(keywords map[string]string, url string) error {
	raw, err := get(url)
	if err != nil {
		return err
	}
	var doc struct {
		Annotations []struct {
			Emoji string `xml:"cp,attr"`
			Type  string `xml:"type,attr"` // "tts" for the name
			Text  string `xml:",chardata"`
		} `xml:"annotations>annotation"`
	}
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("%s: %w", url, err)
	}
	for _, a := range doc.Annotations {
		if a.Type == "" {
			words := strings.Fields(strings.ReplaceAll(a.Text, "|", " "))
			slices.Sort(words)
			keywords[a.Emoji] = strings.Join(slices.Compact(words), " ")
		}
	}
	return nil
}

func get(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}
