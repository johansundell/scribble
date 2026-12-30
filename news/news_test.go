package news

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func mustGet(t *testing.T, b *Board) *Item {
	t.Helper()
	it, err := b.Get()
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	return it
}

// Two instances with the same file share the news, whoever posts it.
func TestBoardIsShared(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "folder", "news")
	johan, isabel := NewBoard(path, "Johan"), NewBoard(path, "")

	if it := mustGet(t, isabel); it != nil {
		t.Errorf("news before any was posted: %+v", it)
	}
	before := time.Now().Add(-time.Second)
	posted, err := johan.Post("  Pizza on Friday\n")
	if err != nil {
		t.Fatal(err)
	}
	it := mustGet(t, isabel)
	if it == nil || it.Text != "Pizza on Friday" || it.Name != "Johan" || it.Time.Before(before) || it.Time.After(time.Now()) {
		t.Errorf("the other instance reads %+v", it)
	}
	if *it != *posted {
		t.Errorf("Post returned %+v, Get %+v", posted, it)
	}

	if _, err := isabel.Post("Sushi instead"); err != nil {
		t.Fatal(err)
	}
	if it := mustGet(t, johan); it.Text != "Sushi instead" || it.Name != "" {
		t.Errorf("after new news: %+v", it)
	}

	// Clearing twice does no harm.
	for range 2 {
		if err := johan.Clear(); err != nil {
			t.Fatal(err)
		}
		if it := mustGet(t, isabel); it != nil {
			t.Errorf("news after Clear: %+v", it)
		}
	}
	// No temporary file is left.
	if files, _ := os.ReadDir(filepath.Dir(path)); len(files) != 0 {
		t.Errorf("files left: %v", files)
	}
}

func TestPostChecksTheText(t *testing.T) {
	b := NewBoard(filepath.Join(t.TempDir(), "news"), "")
	if _, err := b.Post(strings.Repeat("ö", MaxLength)); err != nil {
		t.Errorf("%d characters: %v", MaxLength, err)
	}
	if _, err := b.Post("kept"); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"", " \n ", strings.Repeat("ö", MaxLength+1), "one\ntwo", "one\rtwo", "one\u2028two", "one\u0085two", "\x1b[31mred"} {
		if _, err := b.Post(text); !errors.Is(err, ErrText) {
			t.Errorf("Post(%q) = %v, want ErrText", text, err)
		}
	}
	if it := mustGet(t, b); it.Text != "kept" {
		t.Errorf("a refused text replaced the news: %+v", it)
	}
}

// A broken file is an error, never news, and new news repairs it.
func TestBrokenFile(t *testing.T) {
	for name, content := range map[string]string{"empty": "", "not JSON": "Pizza", "no text": `{"time":"2026-12-30T12:00:00Z"}`,
		"two lines": `{"text":"a\nb","time":"2026-12-30T12:00:00Z"}`, "no time": `{"text":"Pizza"}`} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "news")
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
			b := NewBoard(path, "")
			if it, err := b.Get(); err == nil || it != nil {
				t.Errorf("Get = %+v, %v; want an error", it, err)
			}
			if _, err := b.Post("Pizza"); err != nil {
				t.Fatal(err)
			}
			if it := mustGet(t, b); it.Text != "Pizza" {
				t.Errorf("after Post: %+v", it)
			}
		})
	}
}

// News is gone MaxAge after it was posted, and posting it again brings it back.
func TestNewsExpires(t *testing.T) {
	path := filepath.Join(t.TempDir(), "news")
	b := NewBoard(path, "")
	for _, tc := range []struct {
		age   time.Duration
		shown bool
	}{{MaxAge - time.Minute, true}, {MaxAge, false}, {10 * MaxAge, false}} {
		raw, err := json.Marshal(Item{Text: "Pizza", Time: time.Now().Add(-tc.age)})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		if it := mustGet(t, b); (it != nil) != tc.shown {
			t.Errorf("news that is %v old: %+v, want shown = %v", tc.age, it, tc.shown)
		}
	}
	if _, err := b.Post("Pizza"); err != nil {
		t.Fatal(err)
	}
	if it := mustGet(t, b); it == nil {
		t.Error("no news after it was posted again")
	}
}

// An instance never reads half of what another one writes.
func TestReadWhileWriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "news")
	var wg sync.WaitGroup
	for _, name := range []string{"Johan", "Isabel"} {
		b := NewBoard(path, name)
		if _, err := b.Post(name); err != nil {
			t.Fatal(err)
		}
		wg.Go(func() {
			for range 100 {
				if _, err := b.Post(strings.Repeat(name, 20)); err != nil {
					t.Error(err)
				}
				if _, err := b.Get(); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
}
