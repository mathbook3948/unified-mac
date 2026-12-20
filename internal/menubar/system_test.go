package menubar

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type fakePrefs map[string]int

func (f fakePrefs) Int(key string) (int, bool) {
	v, ok := f[key]
	return v, ok
}

func (f fakePrefs) SetInt(key string, value int, remove bool) error {
	if remove {
		delete(f, key)
	} else {
		f[key] = value
	}
	return nil
}

const (
	wifi    = "com.apple.menuextra.wifi"
	sound   = "com.apple.menuextra.sound"
	display = "com.apple.menuextra.display"
)

func TestSystemHiderPutsBackWhatItReplaced(t *testing.T) {
	prefs := fakePrefs{"Sound": 18}
	h := NewSystemHider(prefs, NewJournal(filepath.Join(t.TempDir(), "system.json")))
	if _, err := h.Apply([]string{wifi, sound, "com.example.app"}); err != nil {
		t.Fatal(err)
	}
	if prefs["WiFi"] != SystemHidden || prefs["Sound"] != SystemHidden {
		t.Fatalf("not hidden: %v", prefs)
	}
	if got := h.Hidden(); !slices.Equal(got, []string{sound, wifi}) {
		t.Errorf("hidden %v", got)
	}
	if _, err := h.Apply(nil); err != nil {
		t.Fatal(err)
	}
	if _, found := prefs["WiFi"]; found || prefs["Sound"] != 18 {
		t.Errorf("not put back: %v", prefs)
	}
	if len(h.Hidden()) != 0 {
		t.Errorf("still hidden %v", h.Hidden())
	}
}

func TestSystemHiderLeavesItemsTheUserHid(t *testing.T) {
	prefs := fakePrefs{"Display": SystemHidden}
	h := NewSystemHider(prefs, NewJournal(filepath.Join(t.TempDir(), "system.json")))
	h.Apply([]string{display})
	h.Apply(nil)
	if prefs["Display"] != SystemHidden {
		t.Errorf("showed an item the user hid: %v", prefs)
	}
	for _, item := range h.Present() {
		if item.ID == display {
			t.Error("an item the user hid is listed")
		}
	}
}

func TestSystemHiderLetsGoWhenTheUserShowsItAgain(t *testing.T) {
	prefs := fakePrefs{"Sound": 2}
	h := NewSystemHider(prefs, NewJournal(filepath.Join(t.TempDir(), "system.json")))
	h.Apply([]string{sound})
	prefs["Sound"] = 18
	h.Apply(nil)
	if prefs["Sound"] != 18 || len(h.Hidden()) != 0 {
		t.Errorf("prefs %v, hidden %v", prefs, h.Hidden())
	}
}

func TestSystemHiderUndoesACrashAtTheNextLaunch(t *testing.T) {
	journal := filepath.Join(t.TempDir(), "system.json")
	prefs := fakePrefs{"Sound": 18}
	NewSystemHider(prefs, NewJournal(journal)).Apply([]string{sound})
	next := NewSystemHider(prefs, NewJournal(journal))
	if _, err := next.Apply(nil); err != nil {
		t.Fatal(err)
	}
	if prefs["Sound"] != 18 {
		t.Errorf("not put back after relaunch: %v", prefs)
	}
}

func TestSystemHiderListsPresentItems(t *testing.T) {
	prefs := fakePrefs{"Bluetooth": 18, "Sound": SystemHidden}
	h := NewSystemHider(prefs, NewJournal(filepath.Join(t.TempDir(), "system.json")))
	var ids []string
	for _, item := range h.Present() {
		ids = append(ids, item.ID)
	}
	if !slices.Contains(ids, wifi) || !slices.Contains(ids, "com.apple.menuextra.bluetooth") {
		t.Errorf("missing items: %v", ids)
	}
	if slices.Contains(ids, sound) || slices.Contains(ids, "com.apple.menuextra.airdrop") {
		t.Errorf("listed items that are off: %v", ids)
	}
}

type failingStore struct{}

func (failingStore) Read() ([]byte, error) { return nil, errors.New("no access") }
func (failingStore) Write([]byte) error    { return errors.New("no access") }

func TestSplitHidesSystemItemsWithoutTheAppList(t *testing.T) {
	dir := t.TempDir()
	prefs := fakePrefs{}
	s := Split{
		Apps:   NewHider(failingStore{}, NewJournal(filepath.Join(dir, "apps.json"))),
		System: NewSystemHider(prefs, NewJournal(filepath.Join(dir, "system.json"))),
	}
	_, err := s.Apply([]string{wifi, "com.example.app"})
	if err == nil {
		t.Error("the app list error was lost")
	}
	if prefs["WiFi"] != SystemHidden {
		t.Errorf("system item not hidden: %v", prefs)
	}
}

func TestSystemHiderHidesNothingItCannotRecord(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	prefs := fakePrefs{"Sound": 18}
	h := NewSystemHider(prefs, NewJournal(filepath.Join(t.TempDir(), "system.json")))
	if _, err := h.Apply(nil); err != nil {
		t.Fatal(err)
	}
	h.journal.path = filepath.Join(blocker, "system.json")
	if _, err := h.Apply([]string{sound}); err == nil {
		t.Fatal("Apply succeeded without a journal")
	}
	if prefs["Sound"] != 18 {
		t.Errorf("Sound = %d, hidden with no record of the old value", prefs["Sound"])
	}
}
