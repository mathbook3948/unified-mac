// Package menubar hides other apps' menu bar items on macOS 27, where
// MenuBarAgent draws the menu bar and a wide status item no longer pushes
// items off screen. It flips the same per-app switches as System Settings ›
// Menu Bar › Allow in the Menu Bar.
package menubar

import (
	"errors"
	"fmt"
	"slices"

	"howett.net/plist"
)

// AllowListKey is the preference that holds Control Center's app list.
const AllowListKey = "trackedApplications"

// ErrFormat means the app list is not shaped the way this package knows.
var ErrFormat = errors.New("menubar: unknown app list format")

// AllowList is Control Center's list of apps with menu bar items. It is an
// array that alternates keys and entries. MenuBarAgent makes every entry and
// ignores one written from scratch, so only isAllowed is ever changed and
// every other field is written back as it was read.
type AllowList struct {
	items []any
	own   map[string]int
}

// ParseAllowList decodes the binary property list stored under AllowListKey.
func ParseAllowList(data []byte) (*AllowList, error) {
	var items []any
	if _, err := plist.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrFormat, err)
	}
	if len(items)%2 != 0 {
		return nil, fmt.Errorf("%w: odd number of items", ErrFormat)
	}
	l := &AllowList{items: items, own: map[string]int{}}
	for i := 0; i < len(items); i += 2 {
		entry, ok := items[i+1].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: entry %d is not a dictionary", ErrFormat, i/2)
		}
		if _, ok := entry["isAllowed"].(bool); !ok {
			return nil, fmt.Errorf("%w: entry %d has no isAllowed", ErrFormat, i/2)
		}
		if id := bundleID(items[i]); id != "" {
			if _, dup := l.own[id]; !dup {
				l.own[id] = i + 1
			}
		}
	}
	return l, nil
}

func bundleID(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	b, ok := m["bundle"].(map[string]any)
	if !ok {
		return ""
	}
	id, _ := b["_0"].(string)
	return id
}

// Apps lists the bundle IDs that have an entry of their own, sorted.
func (l *AllowList) Apps() []string {
	ids := make([]string, 0, len(l.own))
	for id := range l.own {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func (l *AllowList) entry(i int) map[string]any {
	return l.items[i].(map[string]any)
}

func (l *AllowList) switches(id string) []int {
	if i, ok := l.own[id]; ok {
		return []int{i}
	}
	var found []int
	for i := 1; i < len(l.items); i += 2 {
		locations, _ := l.entry(i)["menuItemLocations"].([]any)
		if slices.ContainsFunc(locations, func(loc any) bool { return bundleID(loc) == id }) {
			found = append(found, i)
		}
	}
	return found
}

// Allowed reports whether id's items may show. An app with several
// switches counts as allowed when any of them is on. found is false when
// MenuBarAgent has not listed id yet.
func (l *AllowList) Allowed(id string) (allowed, found bool) {
	for _, i := range l.switches(id) {
		found = true
		if l.entry(i)["isAllowed"].(bool) {
			allowed = true
		}
	}
	return allowed, found
}

// SetAllowed switches id's items on or off. changed reports whether any
// switch moved.
func (l *AllowList) SetAllowed(id string, allowed bool) (changed, found bool) {
	for _, i := range l.switches(id) {
		found = true
		e := l.entry(i)
		if e["isAllowed"].(bool) != allowed {
			e["isAllowed"] = allowed
			changed = true
		}
	}
	return changed, found
}

// Encode returns the list as a binary property list.
func (l *AllowList) Encode() ([]byte, error) {
	return plist.Marshal(l.items, plist.BinaryFormat)
}
