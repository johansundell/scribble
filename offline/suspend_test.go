package offline_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/offline"
)

func TestSuspendHandsTheFileOver(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	s, err := offline.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.Queue(0, "# Mine", 0); err != nil {
		t.Fatal(err)
	}

	s.Suspend()
	other, err := offline.Open(path)
	if err != nil {
		t.Fatalf("another process can't open the copy: %v", err)
	}
	if n := len(other.List("", "")); n != 1 {
		t.Errorf("the other process sees %d notes, want the queued one", n)
	}
	// Nothing is written over what the other process does.
	if _, err := s.Queue(0, "# Lost", 0); err == nil {
		t.Error("a suspended copy took an edit")
	}
	if _, err := s.Sync(context.Background(), client.New("http://127.0.0.1:0", "")); err != nil {
		t.Errorf("a suspended copy tried to sync: %v", err)
	}
	if err := s.Resume(); err == nil {
		t.Error("Resume took the lock from the other process")
	}
	other.Close()

	if err := s.Resume(); err != nil {
		t.Fatal(err)
	}
	if again, err := offline.Open(path); err == nil {
		again.Close()
		t.Error("the copy is not locked after Resume")
	}
	if _, err := s.Queue(0, "# Kept", 0); err != nil {
		t.Errorf("an edit after Resume: %v", err)
	}
}
