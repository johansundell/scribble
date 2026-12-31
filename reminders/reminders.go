// Package reminders sends the notes' reminders to the devices with
// notifications on, with Web Push (#361, ADR 20).
package reminders

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/SherClockHolmes/webpush-go"
	"github.com/johansundell/scribble/logging"
	"github.com/johansundell/scribble/store"
)

const (
	// interval is how often Run looks for reminders that are due.
	interval = 15 * time.Second
	// A failed reminder is tried again after minRetry, doubling up to
	// maxRetry.
	minRetry = 30 * time.Second
	maxRetry = time.Hour
	// ttl is how long, in seconds, a push service keeps a message for a
	// phone that is off: the four weeks they allow at most.
	ttl = 4 * 7 * 24 * 60 * 60
	// maxTitle is the longest title sent, in runes: a message holds 4 kB.
	maxTitle = 200
	// contact is who the messages are from, which push services require. The
	// project's page, as it is the same for every server.
	contact = "https://github.com/johansundell/scribble"
)

// Why a reminder was not sent, as the reminders pane shows it.
const (
	reasonNoDevice    = "No device has notifications on."
	reasonUnreachable = "The push service could not be reached."
)

// Store is where the reminders, devices and keys are; *store.SQLStore is one.
type Store interface {
	KeepPushKeys(ctx context.Context, k store.PushKeys) (store.PushKeys, error)
	DueReminder(ctx context.Context, now time.Time) (*store.Reminder, error)
	ReminderSent(ctx context.Context, r store.Reminder, at time.Time) error
	RetryReminder(ctx context.Context, id int64, at time.Time, reason string) error
	Devices(ctx context.Context) ([]store.Device, error)
	RemoveDevice(ctx context.Context, id string) error
}

// Config is optional; Now is for tests.
type Config struct {
	Logger logging.Logger
	Now    func() time.Time
}

// Sender sends the reminders. Create it with New and start it with Run.
type Sender struct {
	store  Store
	keys   store.PushKeys
	log    logging.Logger
	now    func() time.Time
	client *http.Client
}

// message is what the service worker (assets/js/sw.js) gets. It never holds
// the note's text.
type message struct {
	ID    int64     `json:"id"`
	Title string    `json:"title"`
	Path  string    `json:"path"`
	Due   time.Time `json:"due"`
}

// New returns a Sender for s, making the signing keys if s has none yet.
func New(ctx context.Context, s Store, cfg Config) (*Sender, error) {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return nil, fmt.Errorf("make push keys: %w", err)
	}
	keys, err := s.KeepPushKeys(ctx, store.PushKeys{Public: public, Private: private})
	if err != nil {
		return nil, fmt.Errorf("push keys: %w", err)
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Sender{
		store:  s,
		keys:   keys,
		log:    logging.OrStd(cfg.Logger),
		now:    cfg.Now,
		client: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// PublicKey is the key browsers subscribe with.
func (s *Sender) PublicKey() string {
	return s.keys.Public
}

// Run sends the due reminders now and then every interval, until ctx is
// done.
func (s *Sender) Run(ctx context.Context) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		if err := s.Round(ctx); err != nil && ctx.Err() == nil {
			s.log.Errorf("reminders: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// Round sends every reminder that is due. It reads them one at a time, so
// one removed meanwhile is not sent. Only database failures are errors; a
// reminder that can't be sent is kept for a retry.
func (s *Sender) Round(ctx context.Context) error {
	now := s.now()
	for {
		r, err := s.store.DueReminder(ctx, now)
		if err != nil || r == nil {
			return err
		}
		reason, err := s.send(ctx, *r)
		if err != nil {
			return err
		}
		if reason == "" {
			// Recorded even while stopping, or it would be sent twice.
			err = s.store.ReminderSent(context.WithoutCancel(ctx), *r, now)
		} else {
			retry := now.Add(retryAfter(r.Attempts))
			if r.Repeats() {
				// The next time doesn't wait for the retry of this one.
				if next := r.Next(now); next.Before(retry) {
					retry = next
				}
			}
			err = s.store.RetryReminder(ctx, r.ID, retry, reason)
		}
		if err != nil {
			return err
		}
	}
}

// retryAfter is how long to wait after a failure that came after failed
// earlier ones.
func retryAfter(failed int) time.Duration {
	wait := minRetry
	for ; failed > 0 && wait < maxRetry; failed-- {
		wait *= 2
	}
	return min(wait, maxRetry)
}

// nextDevice returns a device that is not in tried, and adds it, or nil when
// there is none.
func (s *Sender) nextDevice(ctx context.Context, tried map[string]bool) (*store.Device, error) {
	devices, err := s.store.Devices(ctx)
	if err != nil {
		return nil, err
	}
	for _, d := range devices {
		if !tried[d.ID] {
			tried[d.ID] = true
			return &d, nil
		}
	}
	return nil, nil
}

// send sends r to every device, also one turned on meanwhile, and removes
// the devices that are gone. It returns "" when at least one push service
// took it, else why none did.
func (s *Sender) send(ctx context.Context, r store.Reminder) (reason string, err error) {
	msg, err := json.Marshal(message{ID: r.ID, Title: shorten(r.Title), Path: fmt.Sprintf("/note/%d", r.NoteID), Due: r.Due})
	if err != nil {
		return "", err
	}
	topic := ""
	if r.Repeats() {
		topic = fmt.Sprintf("reminder-%d", r.ID)
	}
	sent := false
	reason = reasonNoDevice
	tried := map[string]bool{}
	for {
		d, err := s.nextDevice(ctx, tried)
		if err != nil {
			return "", err
		}
		if d == nil {
			break
		}
		status, err := s.push(ctx, *d, msg, topic)
		switch {
		case ctx.Err() != nil && !sent:
			return "", ctx.Err() // stopping: not a failure
		case err != nil:
			reason = reasonUnreachable
			s.log.Warningf("reminder %d: push service: %v", r.ID, err)
		case status == http.StatusNotFound || status == http.StatusGone:
			s.log.Infof("reminder %d: a device's notifications are gone (%d), so it was removed", r.ID, status)
			if err := s.store.RemoveDevice(context.WithoutCancel(ctx), d.ID); err != nil {
				s.log.Errorf("remove device: %v", err)
			}
		case status < 200 || status > 299:
			reason = fmt.Sprintf("The push service refused it (%d).", status)
			s.log.Warningf("reminder %d: push service answered %d", r.ID, status)
		default:
			sent = true
			// It won't be tried again, so stopping waits for the other devices.
			ctx = context.WithoutCancel(ctx)
		}
	}
	if sent {
		return "", nil
	}
	return reason, nil
}

// push sends msg to d and returns the push service's status. For a phone that
// is off, the push service keeps only the last message with the same topic,
// unless it is "".
func (s *Sender) push(ctx context.Context, d store.Device, msg []byte, topic string) (int, error) {
	res, err := webpush.SendNotificationWithContext(ctx, msg, &webpush.Subscription{
		Endpoint: d.Endpoint,
		Keys:     webpush.Keys{P256dh: d.P256dh, Auth: d.Auth},
	}, &webpush.Options{
		HTTPClient:      s.client,
		Subscriber:      contact,
		TTL:             ttl,
		Topic:           topic,
		Urgency:         webpush.UrgencyHigh,
		VAPIDPublicKey:  s.keys.Public,
		VAPIDPrivateKey: s.keys.Private,
	})
	if err != nil {
		// The URL is the device's address, which the log should not hold.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return 0, err
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16)) // so the connection is reused
	return res.StatusCode, nil
}

// shorten cuts title to what a message has room for.
func shorten(title string) string {
	if r := []rune(title); len(r) > maxTitle {
		return string(r[:maxTitle-1]) + "…"
	}
	return title
}
