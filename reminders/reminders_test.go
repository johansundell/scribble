package reminders_test

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/johansundell/scribble/logging"
	"github.com/johansundell/scribble/reminders"
	"github.com/johansundell/scribble/store"
)

// phone is a browser with notifications on, behind its own push service,
// which answers with status and keeps what it gets.
type phone struct {
	t      *testing.T
	key    *ecdh.PrivateKey
	auth   []byte
	device store.Device
	// during, when set, runs while a message is being delivered.
	during func()

	mu     sync.Mutex
	status int
	got    []message
	header http.Header
}

// message is what the service worker gets.
type message struct {
	ID    int64     `json:"id"`
	Title string    `json:"title"`
	Path  string    `json:"path"`
	Due   time.Time `json:"due"`
}

func newPhone(t *testing.T, id string) *phone {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p := &phone{t: t, key: key, auth: []byte("0123456789abcdef"), status: http.StatusCreated}
	srv := httptest.NewServer(p)
	t.Cleanup(srv.Close)
	b64 := base64.RawURLEncoding.EncodeToString
	p.device = store.Device{ID: id, Endpoint: srv.URL + "/push/" + id, P256dh: b64(key.PublicKey().Bytes()), Auth: b64(p.auth)}
	return p
}

func (p *phone) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if p.during != nil {
		p.during()
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	body, _ := io.ReadAll(r.Body)
	if p.status == http.StatusCreated {
		text := p.decrypt(body)
		if strings.Contains(text, "secret text") {
			p.t.Errorf("the note's text was sent: %s", text)
		}
		var m message
		if err := json.Unmarshal([]byte(text), &m); err != nil {
			p.t.Errorf("message %q: %v", text, err)
		}
		p.got = append(p.got, m)
		p.header = r.Header
	}
	w.WriteHeader(p.status)
}

// decrypt opens an aes128gcm message as a browser does (RFC 8188, 8291).
func (p *phone) decrypt(b []byte) string {
	salt, keyLen := b[:16], int(b[20])
	sender, data := b[21:21+keyLen], b[21+keyLen:]
	pub, err := ecdh.P256().NewPublicKey(sender)
	if err != nil {
		p.t.Errorf("sender key: %v", err)
		return ""
	}
	secret, _ := p.key.ECDH(pub)
	info := "WebPush: info\x00" + string(p.key.PublicKey().Bytes()) + string(sender)
	ikm, _ := hkdf.Key(sha256.New, secret, p.auth, info, 32)
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	plain, err := gcm.Open(nil, nonce, data, nil)
	if err != nil {
		p.t.Errorf("decrypt: %v", err)
	}
	return strings.TrimSuffix(strings.TrimRight(string(plain), "\x00"), "\x02")
}

func (p *phone) answer(status int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status = status
}

func (p *phone) messages() []message {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]message(nil), p.got...)
}

type env struct {
	t     *testing.T
	store *store.SQLStore
	now   time.Time
	send  *reminders.Sender
}

func newEnv(t *testing.T) *env {
	t.Helper()
	s, err := store.NewSQLite(filepath.Join(t.TempDir(), "notes.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	e := &env{t: t, store: s, now: time.Now()}
	e.restart()
	return e
}

// restart makes a new sender on the same database.
func (e *env) restart() {
	e.t.Helper()
	var err error
	e.send, err = reminders.New(context.Background(), e.store, reminders.Config{
		Logger: logging.Std{}, Now: func() time.Time { return e.now }})
	if err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) note(body string) int64 {
	e.t.Helper()
	n, err := e.store.CreateNote(context.Background(), body)
	if err != nil {
		e.t.Fatal(err)
	}
	return n.ID
}

func (e *env) remind(id int64, due time.Time) {
	e.t.Helper()
	if err := e.store.AddReminder(context.Background(), id, due); err != nil {
		e.t.Fatal(err)
	}
}

// repeat sets a reminder that repeats from first, which is e.now.
func (e *env) repeat(id int64, rep store.Repeat) {
	e.t.Helper()
	sched, err := store.NewSchedule(rep, "Europe/Stockholm", e.now)
	if err != nil {
		e.t.Fatal(err)
	}
	if err := e.store.AddScheduled(context.Background(), id, sched); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) turnOn(phones ...*phone) {
	e.t.Helper()
	for _, p := range phones {
		if err := e.store.SaveDevice(context.Background(), p.device); err != nil {
			e.t.Fatal(err)
		}
	}
}

// round moves the clock on by d and sends what is due.
func (e *env) round(d time.Duration) {
	e.t.Helper()
	e.now = e.now.Add(d)
	if err := e.send.Round(context.Background()); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) wantUnsent(id int64, n int, reason string) {
	e.t.Helper()
	rs, err := e.store.NoteReminders(context.Background(), id)
	if err != nil {
		e.t.Fatal(err)
	}
	if len(rs) != n {
		e.t.Fatalf("%d unsent reminders, want %d: %+v", len(rs), n, rs)
	}
	for _, r := range rs {
		if !strings.Contains(r.LastError, reason) {
			e.t.Errorf("last error %q, want %q", r.LastError, reason)
		}
	}
}

func TestSend_ToEveryDeviceWhenDue(t *testing.T) {
	e := newEnv(t)
	a, b := newPhone(t, "a"), newPhone(t, "b")
	e.turnOn(a, b)
	id := e.note("# Water the plants\nsecret text")
	due := e.now.Add(time.Hour)
	e.remind(id, due)

	e.round(59 * time.Minute)
	if len(a.messages()) != 0 {
		t.Fatal("sent before it was due")
	}
	e.round(time.Minute)
	e.round(time.Minute) // only once
	for _, p := range []*phone{a, b} {
		got := p.messages()
		if len(got) != 1 {
			t.Fatalf("%s got %d messages, want 1", p.device.ID, len(got))
		}
		if m := got[0]; m.Title != "Water the plants" || m.Path != fmt.Sprintf("/note/%d", id) || m.Due.Sub(due).Abs() > time.Second || m.ID == 0 {
			t.Errorf("message = %+v", m)
		}
		if p.header.Get("Urgency") != "high" || p.header.Get("TTL") == "0" || !strings.HasPrefix(p.header.Get("Authorization"), "vapid ") {
			t.Errorf("headers = %v", p.header)
		}
	}
	e.wantUnsent(id, 0, "")
}

// A title can be longer than a push message may be.
func TestSend_LongTitle(t *testing.T) {
	e := newEnv(t)
	p := newPhone(t, "a")
	e.turnOn(p)
	e.remind(e.note("# "+strings.Repeat("å\"", 5000)), e.now)
	e.round(0)
	if got := p.messages(); len(got) != 1 || !strings.HasSuffix(got[0].Title, "…") {
		t.Errorf("messages = %d", len(got))
	}
}

func TestSend_LateAfterARestartWithTheSameKeys(t *testing.T) {
	e := newEnv(t)
	p := newPhone(t, "a")
	e.turnOn(p)
	key := e.send.PublicKey()
	e.remind(e.note("# Late"), e.now.Add(time.Hour))
	e.restart()
	if e.send.PublicKey() != key || key == "" {
		t.Errorf("public key %q, want %q", e.send.PublicKey(), key)
	}
	e.round(100 * 24 * time.Hour)
	if len(p.messages()) != 1 {
		t.Error("the late reminder was not sent")
	}
}

func TestSend_NotWhenRemovedOrDeleted(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	p := newPhone(t, "a")
	e.turnOn(p)
	removed, deleted := e.note("# Removed"), e.note("# Deleted")
	e.remind(removed, e.now.Add(time.Hour))
	rs, _ := e.store.NoteReminders(ctx, removed)
	if err := e.store.RemoveReminder(ctx, removed, rs[0].ID); err != nil {
		t.Fatal(err)
	}
	e.remind(deleted, e.now.Add(time.Hour))
	if err := e.store.DeleteNote(ctx, deleted); err != nil {
		t.Fatal(err)
	}
	e.round(2 * time.Hour)
	if got := p.messages(); len(got) != 0 {
		t.Errorf("sent %+v", got)
	}
}

func TestSend_RetriesWhileThePushServiceFails(t *testing.T) {
	e := newEnv(t)
	p := newPhone(t, "a")
	e.turnOn(p)
	id := e.note("# Alpha")
	e.remind(id, e.now)
	p.answer(http.StatusServiceUnavailable)
	e.round(0)
	e.wantUnsent(id, 1, "503")

	// The waits grow, to an hour at most.
	last := time.Duration(0)
	for range 12 {
		wait := time.Duration(0)
		for before := e.attempts(id); e.attempts(id) == before; wait += 15 * time.Second {
			e.round(15 * time.Second)
		}
		if wait < last || wait > time.Hour {
			t.Fatalf("waited %v after %v", wait, last)
		}
		last = wait
	}
	if last != time.Hour {
		t.Errorf("the longest wait is %v, want 1h", last)
	}
	p.answer(http.StatusCreated)
	e.round(time.Hour)
	if len(p.messages()) != 1 {
		t.Error("not sent when the push service was back")
	}
	e.wantUnsent(id, 0, "")
}

func (e *env) attempts(id int64) int {
	rs, err := e.store.NoteReminders(context.Background(), id)
	if err != nil || len(rs) != 1 {
		e.t.Fatalf("reminders %+v, %v", rs, err)
	}
	return rs[0].Attempts
}

func TestSend_OneWorkingDeviceIsEnough(t *testing.T) {
	e := newEnv(t)
	bad, good := newPhone(t, "a"), newPhone(t, "b")
	bad.answer(http.StatusInternalServerError)
	e.turnOn(bad, good)
	id := e.note("# Alpha")
	e.remind(id, e.now)
	e.round(0)
	e.wantUnsent(id, 0, "")
	if len(good.messages()) != 1 {
		t.Error("the working device got nothing")
	}
	if ds, _ := e.store.Devices(context.Background()); len(ds) != 2 {
		t.Errorf("%d devices, want both kept", len(ds))
	}
}

func TestSend_GoneDeviceIsRemovedAndTheNextOneGetsIt(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusGone} {
		e := newEnv(t)
		gone := newPhone(t, "a")
		gone.answer(status)
		e.turnOn(gone)
		id := e.note("# Alpha")
		e.remind(id, e.now)
		e.round(0)
		if ds, _ := e.store.Devices(context.Background()); len(ds) != 0 {
			t.Errorf("%d: device kept", status)
		}
		e.wantUnsent(id, 1, "No device has notifications on")

		// Turning on the next device doesn't wait for the retry.
		next := newPhone(t, "b")
		e.turnOn(next)
		e.round(time.Second)
		if len(next.messages()) != 1 {
			t.Errorf("%d: the next device got nothing", status)
		}
		e.wantUnsent(id, 0, "")
	}
}

// A device turned on while the others are being tried doesn't wait for the
// retry.
func TestSend_DeviceTurnedOnMeanwhile(t *testing.T) {
	e := newEnv(t)
	bad, next := newPhone(t, "a"), newPhone(t, "b")
	bad.answer(http.StatusInternalServerError)
	bad.during = func() { e.turnOn(next) }
	e.turnOn(bad)
	id := e.note("# Alpha")
	e.remind(id, e.now)
	e.round(0)
	if len(next.messages()) != 1 {
		t.Error("the new device got nothing")
	}
	e.wantUnsent(id, 0, "")
}

// Once one device has a reminder it counts as sent, so a server that stops
// just then still sends it to the others.
func TestSend_StoppingStillReachesEveryDevice(t *testing.T) {
	e := newEnv(t)
	a, b, c := newPhone(t, "a"), newPhone(t, "b"), newPhone(t, "c")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b.during = cancel
	e.turnOn(a, b, c)
	id := e.note("# Alpha")
	e.remind(id, e.now)
	e.send.Round(ctx)
	if len(c.messages()) != 1 {
		t.Error("the last device got nothing")
	}
	e.wantUnsent(id, 0, "")
}

const day = 24 * time.Hour

// newRepeatEnv has the clock at noon UTC on 1 June, far from the summer time
// changes, so that a day is 24 hours.
func newRepeatEnv(t *testing.T) (*env, *phone) {
	t.Helper()
	e := newEnv(t)
	e.now = time.Date(2027, 6, 1, 12, 0, 0, 0, time.UTC)
	p := newPhone(t, "a")
	e.turnOn(p)
	return e, p
}

// wantDues checks when the messages p got were due.
func wantDues(t *testing.T, p *phone, dues ...time.Time) {
	t.Helper()
	got := p.messages()
	if len(got) != len(dues) {
		t.Fatalf("got %+v, want %d messages", got, len(dues))
	}
	for i, m := range got {
		if !m.Due.Equal(dues[i]) {
			t.Errorf("message %d was due %v, want %v", i, m.Due, dues[i])
		}
	}
}

func TestSend_RepeatingComesBack(t *testing.T) {
	e, p := newRepeatEnv(t)
	id := e.note("# Bins\nsecret text")
	first := e.now
	e.repeat(id, store.EveryWeek)
	e.round(0)
	e.round(time.Minute) // once each time
	wantDues(t, p, first)
	if topic := p.header.Get("Topic"); topic == "" {
		t.Error("no topic, so a phone that is off would get every time it missed")
	}
	e.restart()
	e.round(7*day - 2*time.Minute)
	wantDues(t, p, first)
	e.round(time.Minute)
	wantDues(t, p, first, first.Add(7*day))
	e.wantUnsent(id, 1, "")
}

func TestSend_RepeatingMissedTimesAreSentAsOne(t *testing.T) {
	e, p := newRepeatEnv(t)
	id := e.note("# Alpha")
	first := e.now
	e.repeat(id, store.EveryDay)
	e.round(5*day + time.Hour)
	e.round(time.Minute)
	wantDues(t, p, first.Add(5*day))
	e.round(day)
	wantDues(t, p, first.Add(5*day), first.Add(6*day))
}

func TestSend_RepeatingWhileNoDeviceCanGetIt(t *testing.T) {
	e, p := newRepeatEnv(t)
	id := e.note("# Alpha")
	first := e.now
	e.repeat(id, store.EveryDay)
	p.answer(http.StatusServiceUnavailable)
	e.round(0)
	// It fails for almost two days, the last time half an hour before the
	// next one comes, with an hour to the retry.
	for range 6 * 24 {
		e.round(10 * time.Minute)
	}
	e.round(day - 30*time.Minute)
	e.wantUnsent(id, 1, "503")
	// The next time is tried when it comes, not when the retry is due.
	p.answer(http.StatusCreated)
	e.round(30 * time.Minute)
	wantDues(t, p, first.Add(2*day))
	if n, _, _ := e.store.FailedReminders(context.Background()); n != 0 {
		t.Errorf("%d failed after it was sent", n)
	}
	e.round(day)
	wantDues(t, p, first.Add(2*day), first.Add(3*day))
}

func TestRun_StopsWithItsContext(t *testing.T) {
	e := newEnv(t)
	p := newPhone(t, "a")
	e.turnOn(p)
	e.remind(e.note("# Alpha"), e.now)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		e.send.Run(ctx)
		close(done)
	}()
	for deadline := time.Now().Add(5 * time.Second); len(p.messages()) == 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("Run sent nothing at its start")
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run didn't stop")
	}
}
