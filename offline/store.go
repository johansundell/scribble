// Package offline keeps a local copy of a scribble server's notes, so the
// GUI starts instantly and can browse, search and edit with the server out
// of reach. Sync sends the edits made meanwhile and fetches only what
// changed on the server since the last sync (GET /changes?since=N).
package offline

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/notes"
)

// Edit is a local change that has not reached the server yet.
type Edit struct {
	// ID is the note's server ID, or a negative local ID for a note
	// created offline.
	ID   int64  `json:"id"`
	Body string `json:"body"`
	// BaseRevision is the revision the edit started from, so the server
	// refuses it if someone else saved since. 0 for a new note.
	BaseRevision int64     `json:"base_revision"`
	Queued       time.Time `json:"queued"`
	// Err is the server's answer when it refused the edit (a stale
	// revision, a taken title, ...). A refused edit is kept but not sent
	// again until it is queued anew or dropped.
	Err *client.Error `json:"err,omitempty"`
	// FromReset marks a new note made from an edit of a database that was
	// replaced (#167). If its title is taken on the new one, it is saved
	// as "<title> (from this computer)" instead of being refused.
	FromReset bool `json:"from_reset,omitempty"`

	version int64 // tells a re-queued edit apart while a sync sends it
}

// Report says what a Sync did with the queued edits.
type Report struct {
	Failed []int64 // edits the server refused, see Edit.Err
	// Reset is true when the server's database turned out to be a
	// different one than the copy was made from (#167, ADR 2): the copy
	// was replaced with the new database's notes. See TakeReset.
	Reset bool
}

// fromThisComputer goes after the title of a note made from an edit of a
// replaced database when the new one has the title already (#167).
const fromThisComputer = " (from this computer)"

// Store is the local copy. It is safe for concurrent use.
type Store struct {
	path string // "" keeps the copy in memory only
	lock *lockHandle

	syncing   sync.Mutex // one Sync at a time
	mu        sync.Mutex
	suspended bool   // see Suspend
	seq       int64  // the server's latest_seq as of the last sync
	dbID      string // the server's database ID as of the last sync
	notes     map[int64]notes.Note
	edits     []Edit          // in the order they were queued
	localID   int64           // the last local ID handed out
	sent      map[int64]int64 // local ID -> server ID of notes created offline
	// acked maps a note's server ID and the revision one of our edits
	// started from to the revision the server gave that edit, so an
	// editor still on the old revision is not stale against itself. A
	// note created offline is recorded as an edit from revision 0.
	acked   map[int64]map[int64]int64
	version int64
	// shared is the notes with a share link, by server ID (#282). A link
	// may have expired since the server listed it: see ShareMarks.
	shared map[int64]notes.ShareMarks
	// sharedAt is the version at which a note's marks were changed here,
	// so a sync already under way keeps them over its older answer. An
	// entry goes once a sync that started after it has been answered.
	sharedAt map[int64]int64
	// moved is non-nil from a reset until TakeReset: it maps note IDs from
	// before the reset to the local IDs of the new notes their edits
	// became. Until then the GUI only knows IDs from before the reset, so
	// Queue and ServerID take every positive ID as one of those.
	moved map[int64]int64
}

// state is the file format.
type state struct {
	LatestSeq  int64              `json:"latest_seq"`
	DatabaseID string             `json:"database_id,omitempty"`
	LocalID    int64              `json:"local_id"`
	Notes      []notes.Note       `json:"notes"`
	Edits      []Edit             `json:"edits"`
	Sent       map[int64]int64    `json:"sent,omitempty"`
	Shared     []notes.ShareMarks `json:"shared,omitempty"`
}

// Open loads the copy saved at path, or starts an empty one if there is no
// file yet. An empty path keeps the copy in memory only.
// If path is non-empty, Open acquires an exclusive lock on path + ".lock".
// When another process holds the lock, Open returns an error wrapping ErrLocked.
func Open(path string) (*Store, error) {
	s := &Store{path: path, notes: map[int64]notes.Note{}, sent: map[int64]int64{}, acked: map[int64]map[int64]int64{},
		shared: map[int64]notes.ShareMarks{}, sharedAt: map[int64]int64{}}
	if path == "" {
		return s, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	lock, err := acquireLock(path + ".lock")
	if err != nil {
		return nil, err
	}
	s.lock = lock

	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		_ = s.lock.Close()
		return nil, err
	}
	var st state
	if err := json.Unmarshal(b, &st); err != nil {
		_ = s.lock.Close()
		return nil, err
	}
	s.seq, s.dbID, s.localID, s.edits = st.LatestSeq, st.DatabaseID, st.LocalID, st.Edits
	if st.Sent != nil {
		s.sent = st.Sent
	}
	for _, n := range st.Notes {
		s.notes[n.ID] = n
	}
	for _, m := range st.Shared {
		s.shared[m.ID] = m
	}
	return s, nil
}

// Close releases the store's exclusive lock on the cache file.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lock != nil {
		err := s.lock.Close()
		s.lock = nil
		return err
	}
	return nil
}

// errSuspended is what changing a suspended copy gives.
var errSuspended = errors.New("the notes saved on this computer are handed over to another Scribble")

// Suspend hands the file over to another process (#370): it waits for a sync
// under way to end and releases the lock. Until Resume, Sync does nothing and
// nothing is written, so the other process's changes are not lost.
func (s *Store) Suspend() {
	s.syncing.Lock()
	defer s.syncing.Unlock()
	s.mu.Lock()
	s.suspended = true
	s.mu.Unlock()
	_ = s.Close() // the file is closed whatever it says, and the lock with it
}

// Resume takes the file back after Suspend, when no other process has used it.
func (s *Store) Resume() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.suspended {
		return nil
	}
	if s.path != "" {
		lock, err := acquireLock(s.path + ".lock")
		if err != nil {
			return err
		}
		s.lock = lock
	}
	s.suspended = false
	return nil
}

func (s *Store) isSuspended() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.suspended
}

// DefaultPath is where the GUI keeps its copy of the server at baseURL.
// It holds unsynced edits, so it lives with the user's config rather than
// in a cache the system may clear.
func DefaultPath(baseURL string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	// The host keeps the name readable; the hash of the whole URL keeps
	// servers that differ only in port or path apart.
	baseURL = strings.TrimRight(baseURL, "/")
	host := "server"
	if u, err := url.Parse(baseURL); err == nil && u.Hostname() != "" {
		// Only characters every file system takes: an IPv6 address
		// has colons.
		host = strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' {
				return r
			}
			return '_'
		}, u.Hostname())
	}
	sum := sha256.Sum256([]byte(baseURL))
	return filepath.Join(dir, "scribble", host+"-"+hex.EncodeToString(sum[:8])+".json"), nil
}

// save writes the copy to disk. Callers hold s.mu.
func (s *Store) save() error {
	if s.suspended {
		return errSuspended
	}
	if s.path == "" {
		return nil
	}
	st := state{LatestSeq: s.seq, DatabaseID: s.dbID, LocalID: s.localID, Edits: s.edits, Sent: s.sent}
	for _, n := range s.notes {
		st.Notes = append(st.Notes, n)
	}
	slices.SortFunc(st.Notes, func(a, b notes.Note) int { return cmp.Compare(a.ID, b.ID) })
	for _, m := range s.shared {
		st.Shared = append(st.Shared, m)
	}
	slices.SortFunc(st.Shared, func(a, b notes.ShareMarks) int { return cmp.Compare(a.ID, b.ID) })
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), filepath.Base(s.path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // fails harmlessly once renamed
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path)
}

// LatestSeq is the server's change counter as of the last sync.
func (s *Store) LatestSeq() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seq
}

func (s *Store) editIndex(id int64) int {
	return slices.IndexFunc(s.edits, func(e Edit) bool { return e.ID == id })
}

// ServerID returns the server ID of a note created offline once a Sync has
// sent it, and any other id as it is.
func (s *Store) ServerID(id int64) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.serverID(id)
}

func (s *Store) serverID(id int64) int64 {
	if nid, ok := s.moved[id]; ok && id > 0 {
		id = nid
	}
	if sid, ok := s.sent[id]; ok {
		return sid
	}
	return id
}

// Queue records body as the new text of note id, to be sent by the next
// Sync; id 0 makes a new note, which gets a negative local ID until then.
// baseRevision is the revision the edit started from. It returns the note
// as it now reads locally.
func (s *Store) Queue(id int64, body string, baseRevision int64) (notes.Note, error) {
	if notes.TitleOf(body) == "" {
		return notes.Note{}, errors.New("a note needs a title on its first line")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	edits, localID := slices.Clone(s.edits), s.localID
	fromReset, oldID, added := false, id, false
	if s.moved != nil && id > 0 {
		// An ID from before a reset the GUI has not taken yet: never the
		// new database's note that has it now.
		nid, ok := s.moved[id]
		if !ok {
			s.localID--
			nid, added = s.localID, true
			s.moved[id] = nid
		}
		id, baseRevision, fromReset = nid, 0, true
	}
	if sid, ok := s.sent[id]; ok {
		// Created offline and sent meanwhile: the editor's revision 0 is
		// the one we created it from.
		id, baseRevision = sid, s.rebase(sid, 0)
	} else if baseRevision != 0 {
		baseRevision = s.rebase(id, baseRevision)
	}
	if id == 0 {
		s.localID--
		id = s.localID
	}
	s.version++
	e := Edit{ID: id, Body: body, BaseRevision: baseRevision, Queued: time.Now(), FromReset: fromReset, version: s.version}
	if i := s.editIndex(id); i >= 0 {
		e.FromReset = e.FromReset || s.edits[i].FromReset
		s.edits[i] = e
	} else {
		s.edits = append(s.edits, e)
	}
	n, _ := s.get(id)
	if err := s.save(); err != nil {
		// Not on disk, so not queued: it must not be sent later.
		s.edits, s.localID = edits, localID
		if added {
			delete(s.moved, oldID)
		}
		return notes.Note{}, err
	}
	return n, nil
}

// rebase moves revision base of note id past our own edits the server has
// taken since, and no further. Callers hold s.mu.
func (s *Store) rebase(id, base int64) int64 {
	for {
		next, ok := s.acked[id][base]
		if !ok || next == base {
			return base
		}
		base = next
	}
}

func (s *Store) ack(id, from, to int64) {
	if s.acked[id] == nil {
		s.acked[id] = map[int64]int64{}
	}
	s.acked[id][from] = to
}

// retryable reports whether the server's answer is a passing trouble, or
// about the token or this client being too old rather than the edit itself,
// so the edit is worth sending again (by a newer version, for a 426).
func retryable(e *client.Error) bool {
	switch e.Status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusRequestTimeout, http.StatusUpgradeRequired, http.StatusTooManyRequests:
		return true
	}
	return e.Status >= 500
}

// Drop throws away the queued edit of note id, if any.
func (s *Store) Drop(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.editIndex(id); i >= 0 {
		e := s.edits[i]
		s.edits = slices.Delete(s.edits, i, i+1)
		if err := s.save(); err != nil {
			s.edits = slices.Insert(s.edits, i, e)
			return err
		}
	}
	return nil
}

// Put records note n as the server just returned it, unless the copy
// already holds a newer version. It lets the GUI show the result of a
// rename at once, whether or not the sync after it gets through.
func (s *Store) Put(n notes.Note) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old, ok := s.notes[n.ID]; ok && old.Seq > n.Seq {
		return nil
	}
	s.notes[n.ID] = n
	return s.save()
}

// Remove forgets note id and any queued edit of it, once the server has
// deleted it.
func (s *Store) Remove(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.notes, id)
	s.setShareMarks(notes.ShareMarks{ID: id})
	if i := s.editIndex(id); i >= 0 {
		s.edits = slices.Delete(s.edits, i, i+1)
	}
	return s.save()
}

// ShareMarks returns which of note id's share links work now (#282), as of
// the last sync or SetShareMarks. A link that has expired since is left out.
func (s *Store) ShareMarks(id int64) notes.ShareMarks {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.shared[id]
	m.ID = id // also for a note with none
	return m.Working(time.Now())
}

// SetShareMarks records note m.ID's share links as the server just made or
// revoked them. It lets the GUI show the change at once; a sync already
// under way does not undo it.
func (s *Store) SetShareMarks(m notes.ShareMarks) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setShareMarks(m)
	return s.save()
}

// setShareMarks is SetShareMarks for callers that hold s.mu, and save.
func (s *Store) setShareMarks(m notes.ShareMarks) {
	s.version++
	s.sharedAt[m.ID] = s.version
	if m.View || m.Edit {
		s.shared[m.ID] = m
	} else {
		delete(s.shared, m.ID)
	}
}

// replaceShareMarks takes list, the server's answer to a sync that started
// at version start, as the new marks, except for notes whose marks changed
// here since. Callers hold s.mu, and save.
func (s *Store) replaceShareMarks(list []notes.ShareMarks, start int64) {
	old := s.shared
	s.shared = make(map[int64]notes.ShareMarks, len(list))
	for _, m := range list {
		s.shared[m.ID] = m
	}
	for id, at := range s.sharedAt {
		if at <= start {
			delete(s.sharedAt, id)
		} else if m, ok := old[id]; ok {
			s.shared[id] = m
		} else {
			delete(s.shared, id)
		}
	}
}

// Pending returns the queued edit of note id.
func (s *Store) Pending(id int64) (Edit, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.editIndex(id); i >= 0 {
		return s.edits[i], true
	}
	return Edit{}, false
}

// Server returns note id as the server last sent it, without local edits.
func (s *Store) Server(id int64) (notes.Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.notes[id]
	return n, ok
}

// Get returns note id as it reads locally: with its queued edit, if any.
// A queued edit's note carries the edit's base revision.
func (s *Store) Get(id int64) (notes.Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.get(id)
}

func (s *Store) get(id int64) (notes.Note, bool) {
	n, ok := s.notes[id]
	if i := s.editIndex(id); i >= 0 {
		e := s.edits[i]
		if !ok {
			n = notes.Note{ID: id, CreatedAt: e.Queued}
		}
		n.Title, n.Body, n.Revision, n.UpdatedAt = notes.TitleOf(e.Body), e.Body, e.BaseRevision, e.Queued
		return n, true
	}
	return n, ok
}

// all returns every note as it reads locally, pinned first and then newest
// first, like the server lists them. Callers hold s.mu.
func (s *Store) all() []notes.Note {
	out := make([]notes.Note, 0, len(s.notes)+len(s.edits))
	for id := range s.notes {
		n, _ := s.get(id)
		out = append(out, n)
	}
	for _, e := range s.edits {
		if _, ok := s.notes[e.ID]; !ok {
			n, _ := s.get(e.ID)
			out = append(out, n)
		}
	}
	slices.SortFunc(out, func(a, b notes.Note) int {
		if a.Pinned != b.Pinned {
			if a.Pinned {
				return -1
			}
			return 1
		}
		if c := b.UpdatedAt.Compare(a.UpdatedAt); c != 0 {
			return c
		}
		return cmp.Compare(b.ID, a.ID)
	})
	return out
}

// List returns the notes, pinned first and then newest first, narrowed like the server's
// GET /notes: q matches titles and bodies case-insensitively and project
// keeps the notes tagged #project.
func (s *Store) List(project, q string) []notes.Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []notes.Note{}
	for _, n := range s.all() {
		if q != "" && !n.Matches(q) {
			continue
		}
		if project != "" && !notes.HasProject(n.Body, project) {
			continue
		}
		out = append(out, n)
	}
	return out
}

// Projects returns the #project names in use, lowercase and sorted.
func (s *Store) Projects() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []string{}
	for _, n := range s.all() {
		out = append(out, notes.Projects(n.Body)...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// ByTitle finds a note by exact, case-insensitive title.
func (s *Store) ByTitle(title string) (notes.Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, n := range s.all() {
		if strings.EqualFold(n.Title, title) {
			return n, true
		}
	}
	return notes.Note{}, false
}

// Backlinks returns the notes that contain a [[link]] to note id.
func (s *Store) Backlinks(id int64) []notes.Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	target, ok := s.get(id)
	out := []notes.Note{}
	if !ok {
		return out
	}
	for _, n := range s.all() {
		if n.ID != id && notes.HasLinkTo(n.Body, target.Title) {
			out = append(out, n)
		}
	}
	return out
}

// Sync sends the queued edits to the server, then fetches what changed
// there since the last sync, and which notes are shared. An edit the server
// refuses is kept with its Err set and listed in the Report; an unreachable
// server stops the sync with an error and leaves the queue as it was. When
// the server's database was replaced, the copy is replaced too and unsent
// edits become new notes (see Report.Reset). A suspended copy is not synced.
func (s *Store) Sync(ctx context.Context, c *client.Client) (Report, error) {
	s.syncing.Lock()
	defer s.syncing.Unlock()
	var r Report
	if s.isSuspended() {
		return r, nil
	}
	// An edit sent to a replaced database would land on whichever note now
	// has its ID, and the reset would lose track of a note just created,
	// so look first when there is one to send. Only edits queued before
	// the look are sent; later ones wait for the next sync.
	queue := s.queue()
	if len(queue) > 0 {
		if err := s.pull(ctx, c, &r); err != nil {
			return r, err
		}
		queue = s.queue() // a reset gave the edits new IDs
	}
	if err := s.push(ctx, c, &r, queue); err != nil {
		return r, err
	}
	return r, s.pull(ctx, c, &r)
}

func (s *Store) queue() []Edit {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.edits)
}

// TakeReset returns, once, what the last reset not yet taken moved: the
// note IDs from before it that had unsent edits, mapped to the local IDs of
// the new notes those became. ok is false when there was no such reset.
// Until it is called, Queue and ServerID take positive IDs as ones from
// before the reset; the GUI calls it once it has let go of them.
func (s *Store) TakeReset() (moved map[int64]int64, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	moved, ok = s.moved, s.moved != nil
	s.moved = nil
	return moved, ok
}

// ResetWaiting reports whether there is a reset for TakeReset to return. A
// sync that found one may still be sending edits.
func (s *Store) ResetWaiting() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.moved != nil
}

func (s *Store) push(ctx context.Context, c *client.Client, r *Report, queue []Edit) error {
	for _, e := range queue {
		if e.Err != nil {
			continue
		}
		var n *notes.Note
		var err error
		if e.ID < 0 {
			n, err = c.Create(ctx, e.Body)
			if e.FromReset && client.IsTitleTaken(err) {
				n, err = c.Create(ctx, notes.SetTitle(e.Body, notes.TitleOf(e.Body)+fromThisComputer))
			}
		} else {
			n, err = c.Update(ctx, e.ID, e.Body, e.BaseRevision)
		}
		var refused *client.Error
		if err != nil && (!errors.As(err, &refused) || retryable(refused)) {
			return err
		}
		s.mu.Lock()
		i := s.editIndex(e.ID)
		if i < 0 && e.ID < 0 && n != nil {
			// A new note dropped (deleted) while it was being created.
			s.mu.Unlock()
			if err := c.Delete(ctx, n.ID); err != nil {
				return err
			}
			continue
		}
		switch {
		case i < 0:
			// Dropped while it was being sent.
		case refused != nil:
			if s.edits[i].version == e.version {
				s.edits[i].Err = refused
				r.Failed = append(r.Failed, e.ID)
			}
		case s.edits[i].version == e.version:
			s.edits = slices.Delete(s.edits, i, i+1)
		default:
			// Edited again while it was being sent: the newer text
			// goes next time, on top of what the server now has.
			s.edits[i].ID, s.edits[i].BaseRevision = n.ID, n.Revision
		}
		if n != nil {
			s.notes[n.ID] = *n
			s.ack(n.ID, e.BaseRevision, n.Revision)
			if e.ID < 0 {
				s.sent[e.ID] = n.ID
			}
		}
		err = s.save()
		s.mu.Unlock()
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) pull(ctx context.Context, c *client.Client, r *Report) error {
	s.mu.Lock()
	seq, start := s.seq, s.version
	s.mu.Unlock()
	cs, err := c.Changes(ctx, seq)
	if err != nil {
		return err
	}
	s.mu.Lock()
	replaced := cs.DatabaseID != "" && s.dbID != "" && cs.DatabaseID != s.dbID
	s.mu.Unlock()
	if replaced {
		// Download the new database first, so that if this fails the copy
		// still has the old notes to read, and the next sync tries again.
		if cs, err = c.Changes(ctx, 0); err != nil {
			return err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if replaced {
		s.reset(r)
	}
	if cs.DatabaseID != "" {
		s.dbID = cs.DatabaseID // a copy from before database IDs adopts it
	}
	s.replaceShareMarks(cs.Shared, start)
	for _, n := range cs.Notes {
		if n.Deleted {
			delete(s.notes, n.ID)
			delete(s.shared, n.ID)
		} else if old, ok := s.notes[n.ID]; !ok || old.Seq <= n.Seq {
			s.notes[n.ID] = n
		}
	}
	s.seq = max(s.seq, cs.LatestSeq)
	return s.save()
}

// reset forgets the copy of a database that was replaced, and turns each
// unsent edit into a new note to send again, so nothing typed is lost and
// nothing is written over the new database's note with the same ID. An
// edit the old database refused is tried again on the new one. Callers
// hold s.mu and s.syncing, and save.
func (s *Store) reset(r *Report) {
	if s.moved == nil {
		s.moved = map[int64]int64{}
	}
	for i, e := range s.edits {
		id := e.ID
		if id > 0 {
			s.localID--
			id = s.localID
			s.moved[e.ID] = id
		}
		s.edits[i] = Edit{ID: id, Body: e.Body, Queued: e.Queued, FromReset: true, version: e.version}
	}
	for local, server := range s.sent {
		if id, ok := s.moved[server]; ok {
			s.moved[local] = id
		}
	}
	s.seq = 0
	s.notes, s.sent, s.acked = map[int64]notes.Note{}, map[int64]int64{}, map[int64]map[int64]int64{}
	s.shared, s.sharedAt = map[int64]notes.ShareMarks{}, map[int64]int64{}
	r.Reset = true
}
