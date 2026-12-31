package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/johansundell/scribble/store"
	"github.com/johansundell/scribble/types"
)

// Reminders are sent wherever the web app is on, except on a public demo,
// also for a database that has devices and reminders from before.
func TestStartReminders(t *testing.T) {
	const secret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	for name, tc := range map[string]struct {
		web  types.WebSettings
		sent bool
	}{
		"web app":     {types.WebSettings{TOTPSecret: secret}, true},
		"public demo": {types.WebSettings{TOTPSecret: secret, PublicDemo: true}, false},
		"web app off": {types.WebSettings{}, false},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			pushed := make(chan struct{}, 1)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusCreated)
				pushed <- struct{}{}
			}))
			defer srv.Close()
			db, err := store.NewSQLite(filepath.Join(t.TempDir(), "notes.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			n, err := db.CreateNote(ctx, "# Alpha")
			if err != nil {
				t.Fatal(err)
			}
			if err := db.AddReminder(ctx, n.ID, time.Now().Add(-time.Minute)); err != nil {
				t.Fatal(err)
			}
			if err := db.SaveDevice(ctx, store.Device{ID: "a", Endpoint: srv.URL,
				// The example keys of RFC 8291.
				P256dh: "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4",
				Auth:   "BTBZMqHH6r4Tts7J_aSIgg"}); err != nil {
				t.Fatal(err)
			}

			key, stop, err := startReminders(db, tc.web)
			if err != nil {
				t.Fatal(err)
			}
			defer stop()
			if (key != "") != tc.sent {
				t.Errorf("key %q, reminders on: %v", key, tc.sent)
			}
			wait := 5 * time.Second
			if !tc.sent {
				wait = 100 * time.Millisecond
			}
			sent := false
			select {
			case <-pushed:
				sent = true
			case <-time.After(wait):
			}
			if sent != tc.sent {
				t.Errorf("sent = %v, want %v", sent, tc.sent)
			}
		})
	}
}
