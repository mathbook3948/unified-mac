package menubar

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func readJournal(t *testing.T, path string) journalFile {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f journalFile
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatalf("journal %s: %v", data, err)
	}
	return f
}

func TestBothHidersWriteOneJournal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hidden.json")
	j := NewJournal(path)
	s := newStore(t)
	prefs := fakePrefs{"Sound": 18}
	if _, err := NewHider(s, j).Apply([]string{"com.a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewSystemHider(prefs, j).Apply([]string{sound}); err != nil {
		t.Fatal(err)
	}
	f := readJournal(t, path)
	if !reflect.DeepEqual(f.Apps, []string{"com.a"}) {
		t.Errorf("apps = %v, want com.a", f.Apps)
	}
	if v, ok := f.System[sound]; !ok || v == nil || *v != 18 {
		t.Errorf("system = %v, want Sound's old value 18", f.System)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), "hidden-system.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a separate system file was written: %v", err)
	}
}

func TestJournalReadsTheTwoFilesOfEarlierVersions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hidden.json")
	separate := filepath.Join(dir, "hidden-system.json")
	if err := os.WriteFile(path, []byte(`["com.a"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(separate, []byte(`{"`+sound+`":18}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := newStore(t)
	prefs := fakePrefs{"Sound": SystemHidden}
	j := NewJournal(path)
	if _, err := NewHider(s, j).Apply(nil); err != nil {
		t.Fatal(err)
	}
	if !allowed(t, s, "com.a") {
		t.Error("com.a, hidden by an earlier version, stayed hidden")
	}
	if _, err := os.Stat(separate); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the separate system file is still there: %v", err)
	}
	if f := readJournal(t, path); f.System[sound] == nil || *f.System[sound] != 18 {
		t.Errorf("system = %v, lost Sound's old value", f.System)
	}
	if _, err := NewSystemHider(prefs, NewJournal(path)).Apply(nil); err != nil {
		t.Fatal(err)
	}
	if prefs["Sound"] != 18 {
		t.Errorf("Sound = %d, want it shown again with 18", prefs["Sound"])
	}
}
