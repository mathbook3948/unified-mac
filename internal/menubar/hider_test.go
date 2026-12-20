package menubar

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
)

type memStore struct {
	data   []byte
	writes int
	fail   error
}

func (s *memStore) Read() ([]byte, error) { return s.data, nil }

func (s *memStore) Write(data []byte) error {
	if s.fail != nil {
		return s.fail
	}
	s.data = data
	s.writes++
	return nil
}

func allowed(t *testing.T, s *memStore, id string) bool {
	t.Helper()
	a, _ := parse(t, s.data).Allowed(id)
	return a
}

func newStore(t *testing.T) *memStore {
	return &memStore{data: fixture(t,
		bundle("com.a"), entry("com.a", true),
		bundle("com.b"), entry("com.b", true),
		bundle("com.user"), entry("com.user", false),
	)}
}

func TestApplyHidesAndShowsBack(t *testing.T) {
	s := newStore(t)
	h := NewHider(s, NewJournal(filepath.Join(t.TempDir(), "hidden.json")))
	if _, err := h.Apply([]string{"com.a"}); err != nil {
		t.Fatal(err)
	}
	if allowed(t, s, "com.a") || !allowed(t, s, "com.b") {
		t.Fatal("Apply(com.a) did not hide exactly com.a")
	}
	if _, err := h.Apply(nil); err != nil {
		t.Fatal(err)
	}
	if !allowed(t, s, "com.a") {
		t.Error("com.a still hidden after Apply(nil)")
	}
}

func TestApplyLeavesAppsTheUserTurnedOffAlone(t *testing.T) {
	s := newStore(t)
	h := NewHider(s, NewJournal(filepath.Join(t.TempDir(), "hidden.json")))
	h.Apply([]string{"com.user"})
	h.Apply(nil)
	if allowed(t, s, "com.user") {
		t.Error("Apply switched on an app the user had turned off")
	}
}

func TestApplyWritesOnlyWhenSomethingChanges(t *testing.T) {
	s := newStore(t)
	h := NewHider(s, NewJournal(filepath.Join(t.TempDir(), "hidden.json")))
	h.Apply([]string{"com.a"})
	h.Apply([]string{"com.a"})
	if s.writes != 1 {
		t.Errorf("writes = %d, want 1", s.writes)
	}
}

func TestApplyReportsUnlistedApps(t *testing.T) {
	s := newStore(t)
	h := NewHider(s, NewJournal(filepath.Join(t.TempDir(), "hidden.json")))
	unlisted, err := h.Apply([]string{"com.a", "com.notrunning"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(unlisted, []string{"com.notrunning"}) {
		t.Errorf("unlisted = %v", unlisted)
	}
}

func TestJournalUndoesHidingAfterACrash(t *testing.T) {
	s := newStore(t)
	journal := filepath.Join(t.TempDir(), "hidden.json")
	NewHider(s, NewJournal(journal)).Apply([]string{"com.a", "com.b"})

	h := NewHider(s, NewJournal(journal))
	if _, err := h.Apply(nil); err != nil {
		t.Fatal(err)
	}
	if !allowed(t, s, "com.a") || !allowed(t, s, "com.b") {
		t.Error("a new Hider did not show the apps the last one hid")
	}
	if len(h.Hidden()) != 0 {
		t.Errorf("Hidden() = %v after showing all", h.Hidden())
	}
}

func TestApplyShowsAnAppThatWasUnlistedForAWhile(t *testing.T) {
	s := newStore(t)
	h := NewHider(s, NewJournal(filepath.Join(t.TempDir(), "hidden.json")))
	if _, err := h.Apply([]string{"com.a"}); err != nil {
		t.Fatal(err)
	}
	listed := s.data
	s.data = fixture(t, bundle("com.b"), entry("com.b", true))
	if _, err := h.Apply(nil); err != nil {
		t.Fatal(err)
	}
	s.data = listed
	if _, err := h.Apply(nil); err != nil {
		t.Fatal(err)
	}
	if !allowed(t, s, "com.a") {
		t.Error("com.a stayed hidden after MenuBarAgent listed it again")
	}
}

func TestApplyKeepsTheJournalWhenShowingFails(t *testing.T) {
	s := newStore(t)
	journal := filepath.Join(t.TempDir(), "hidden.json")
	h := NewHider(s, NewJournal(journal))
	if _, err := h.Apply([]string{"com.a"}); err != nil {
		t.Fatal(err)
	}
	s.fail = errors.New("write failed")
	if _, err := h.Apply(nil); err == nil {
		t.Fatal("Apply(nil) succeeded with a failing store")
	}
	s.fail = nil
	if _, err := NewHider(s, NewJournal(journal)).Apply(nil); err != nil {
		t.Fatal(err)
	}
	if !allowed(t, s, "com.a") {
		t.Error("com.a stayed hidden after a failed write")
	}
}
