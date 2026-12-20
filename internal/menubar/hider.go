package menubar

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// Store reads and writes the app list's raw value.
type Store interface {
	Read() ([]byte, error)
	Write(data []byte) error
}

// Hider switches apps off and back on. It remembers in a journal file
// which apps it switched off, so it never switches on an app the user
// turned off in System Settings, and so a crash or force quit is undone at
// the next launch.
type Hider struct {
	store   Store
	journal string
	off     map[string]bool
	loaded  bool
}

// NewHider keeps its journal at journalPath.
func NewHider(store Store, journalPath string) *Hider {
	return &Hider{store: store, journal: journalPath, off: map[string]bool{}}
}

// Apply hides exactly the apps in hide and shows every app it hid before
// that is not in hide. It returns the apps in hide that MenuBarAgent has
// not listed yet, which it will hide once they are listed. An app it hid
// stays in the journal until the list showing it again is written, and
// while MenuBarAgent does not list it, so a later Apply can still show it.
func (h *Hider) Apply(hide []string) (unlisted []string, err error) {
	if err := h.load(); err != nil {
		return nil, err
	}
	data, err := h.store.Read()
	if err != nil {
		return nil, err
	}
	list, err := ParseAllowList(data)
	if err != nil {
		return nil, err
	}
	changed := false
	for _, id := range hide {
		allowed, found := list.Allowed(id)
		switch {
		case !found:
			unlisted = append(unlisted, id)
		case allowed:
			list.SetAllowed(id, false)
			h.off[id] = true
			changed = true
		}
	}
	var shown []string
	for id := range h.off {
		if slices.Contains(hide, id) {
			continue
		}
		c, found := list.SetAllowed(id, true)
		if !found {
			continue
		}
		changed = changed || c
		shown = append(shown, id)
	}
	if err := h.save(); err != nil {
		return unlisted, err
	}
	if changed {
		out, err := list.Encode()
		if err != nil {
			return unlisted, err
		}
		if err := h.store.Write(out); err != nil {
			return unlisted, err
		}
	}
	if len(shown) == 0 {
		return unlisted, nil
	}
	for _, id := range shown {
		delete(h.off, id)
	}
	return unlisted, h.save()
}

// Hidden lists the apps this Hider has switched off, sorted.
func (h *Hider) Hidden() []string {
	ids := make([]string, 0, len(h.off))
	for id := range h.off {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func (h *Hider) load() error {
	if h.loaded {
		return nil
	}
	data, err := os.ReadFile(h.journal)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err == nil {
		var ids []string
		if err := json.Unmarshal(data, &ids); err != nil {
			return err
		}
		for _, id := range ids {
			h.off[id] = true
		}
	}
	h.loaded = true
	return nil
}

func (h *Hider) save() error {
	data, err := json.Marshal(h.Hidden())
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(h.journal), 0o755); err != nil {
		return err
	}
	tmp := h.journal + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, h.journal)
}
