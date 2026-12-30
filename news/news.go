// Package news keeps the news: one line of text that every instance on a
// server shows under its logo (#347). It is in one file, the only thing the
// instances share (ADR 19).
package news

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// MaxLength is how many characters the text may have.
const MaxLength = 200

// MaxAge is how long news is shown after it was posted (#351).
const MaxAge = 5 * 24 * time.Hour

// ErrText is why Post refuses a text.
var ErrText = fmt.Errorf("the news must be one line of plain text, at most %d characters", MaxLength)

// Item is the news, in the file and over the API.
type Item struct {
	Text string    `json:"text"`
	Name string    `json:"name,omitempty"` // who posted it: NEWS_NAME of that instance
	Time time.Time `json:"time"`
}

// Board is the file with the news, as one instance sees it.
type Board struct {
	path string
	name string
}

// NewBoard is the news in the file at path (NEWS_FILE). name (NEWS_NAME) is
// who posts through this instance; it may be "".
func NewBoard(path, name string) *Board {
	return &Board{path: path, name: name}
}

// checkText returns text trimmed, or ErrText. Control characters are
// refused too, as sn prints the text in a terminal.
func checkText(text string) (string, error) {
	text = strings.TrimSpace(text)
	notPlain := func(r rune) bool { return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' }
	if text == "" || utf8.RuneCountInString(text) > MaxLength || strings.ContainsFunc(text, notPlain) {
		return "", ErrText
	}
	return text, nil
}

// Get reads the news, or nil when there is none or it is older than MaxAge.
func (b *Board) Get() (*Item, error) {
	raw, err := os.ReadFile(b.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the news: %w", err)
	}
	var it Item
	if err := json.Unmarshal(raw, &it); err != nil {
		return nil, fmt.Errorf("read the news in %s: %w", b.path, err)
	}
	if it.Text, err = checkText(it.Text); err != nil {
		return nil, fmt.Errorf("read the news in %s: %w", b.path, err)
	}
	if it.Time.IsZero() {
		return nil, fmt.Errorf("read the news in %s: it has no time", b.path)
	}
	if time.Since(it.Time) >= MaxAge {
		return nil, nil
	}
	return &it, nil
}

// Post replaces the news, whoever posted it, and creates the folder if it is
// missing.
func (b *Board) Post(text string) (*Item, error) {
	text, err := checkText(text)
	if err != nil {
		return nil, err
	}
	it := &Item{Text: text, Name: b.name, Time: time.Now().UTC().Truncate(time.Second)}
	raw, err := json.Marshal(it)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(b.path), 0o755); err != nil {
		return nil, fmt.Errorf("save the news: %w", err)
	}
	if err := b.replace(raw); err != nil {
		return nil, fmt.Errorf("save the news: %w", err)
	}
	return it, nil
}

// replace writes raw beside the file and renames it, so another instance
// never reads half of it.
func (b *Board) replace(raw []byte) error {
	f, err := os.CreateTemp(filepath.Dir(b.path), ".news-*")
	if err != nil {
		return err
	}
	_, err = f.Write(raw)
	if err == nil {
		err = f.Chmod(0o644) // CreateTemp's file is for this user only
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), b.path)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

// Clear removes the news, if there is any.
func (b *Board) Clear() error {
	if err := os.Remove(b.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove the news: %w", err)
	}
	return nil
}
