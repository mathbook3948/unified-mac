package menubar

import (
	"slices"
)

// Store reads and writes the app list's raw value.
type Store interface {
	Read() ([]byte, error)
	Write(data []byte) error
}

// Hider switches apps off and back on. It remembers in the journal which
// apps it switched off, so it never switches on an app the user turned off
// in System Settings, and so a crash or force quit is undone at the next
// launch.
type Hider struct {
	store   Store
	journal *Journal
}

// NewHider records what it hides in journal.
func NewHider(store Store, journal *Journal) *Hider {
	return &Hider{store: store, journal: journal}
}

// Apply hides exactly the apps in hide and shows every app it hid before
// that is not in hide. It returns the apps in hide that MenuBarAgent has
// not listed yet, which it will hide once they are listed. An app it hid
// stays in the journal until the list showing it again is written, and
// while MenuBarAgent does not list it, so a later Apply can still show it.
func (h *Hider) Apply(hide []string) (unlisted []string, err error) {
	if err := h.journal.load(); err != nil {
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
			h.journal.apps[id] = true
			changed = true
		}
	}
	var shown []string
	for id := range h.journal.apps {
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
	if err := h.journal.save(); err != nil {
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
		delete(h.journal.apps, id)
	}
	return unlisted, h.journal.save()
}

// Hidden lists the apps this Hider has switched off, sorted.
func (h *Hider) Hidden() []string {
	ids := make([]string, 0, len(h.journal.apps))
	for id := range h.journal.apps {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
