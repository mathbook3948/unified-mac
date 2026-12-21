package barui

import (
	"log"
	"slices"
	"strings"
	"time"

	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
)

const (
	listIconPixels = 32
	pressAfterShow = 600 * time.Millisecond
)

type listEntry struct {
	id      string
	name    string
	icon    []byte
	symbol  string
	section menubar.Section
	item    *macos.MenuBarItem
}

// info finds an app's name and icon. A helper app that macOS does not
// index has them only while it runs, so an app first looked up while it
// was not running is looked up again once it is.
func (b *Bar) info(id string) macos.AppInfo {
	if b.appInfo == nil {
		b.appInfo = map[string]macos.AppInfo{}
	}
	info, ok := b.appInfo[id]
	if !ok || !info.Running {
		info, ok = macos.LookUpApp(id, listIconPixels)
		if !ok {
			info.Name = id
		}
		b.appInfo[id] = info
	}
	return info
}

func (b *Bar) hiddenEntries(canPress bool) []listEntry {
	st := b.sections.Settings()
	present := map[string]menubar.SystemItem{}
	for _, item := range b.system.Present() {
		present[item.ID] = item
	}
	var entries []listEntry
	for _, id := range slices.Concat(st.Hidden, st.AlwaysHidden) {
		section := st.SectionOf(id)
		if item, ok := present[id]; ok {
			entries = append(entries, listEntry{id: id, name: item.Name, symbol: item.Symbol, section: section})
			continue
		}
		if menubar.IsSystem(id) {
			continue
		}
		if !macos.AppRunning(id) {
			continue
		}
		info := b.info(id)
		e := listEntry{id: id, name: info.Name, icon: info.Icon, section: section}
		if !canPress {
			entries = append(entries, e)
			continue
		}
		items, err := macos.MenuBarItems(id)
		if err != nil {
			entries = append(entries, e)
			continue
		}
		for _, it := range items {
			e := e
			e.item = &it
			if len(items) > 1 && it.Title != "" {
				e.name = info.Name + " — " + it.Title
			}
			entries = append(entries, e)
		}
	}
	slices.SortStableFunc(entries, func(a, c listEntry) int {
		if a.section != c.section {
			return int(a.section - c.section)
		}
		return strings.Compare(strings.ToLower(a.name), strings.ToLower(c.name))
	})
	return entries
}

func (b *Bar) toggleStrip(all bool) {
	switch {
	case b.strip.Shown():
		b.strip.Close()
	case !b.strip.JustClosed():
		b.showStrip(all)
	}
}

func (b *Bar) showStrip(all bool) {
	canPress := macos.AccessibilityAllowed(false)
	var drawn map[string][]macos.Frame
	if canPress {
		var err error
		if drawn, err = macos.DrawnMenuBarItems(); err != nil {
			log.Printf("menu bar: item frames: %v", err)
		}
	}
	entries := stripEntries(b.hiddenEntries(canPress), all, drawn)
	if len(entries) == 0 {
		return
	}
	items := make([]macos.BarItem, len(entries))
	for i, e := range entries {
		items[i] = macos.BarItem{ID: e.id, Symbol: e.symbol, Snapshot: b.snaps.get(e.id), Icon: e.icon}
	}
	b.strip.ShowAtMouse(items, func(i int) { b.open(entries[i]) })
}

// stripEntries keeps the entries the strip shows: the hidden section, and
// with all the always-hidden one too. An app whose items the menu bar
// draws now is not hidden, whatever its section says, so it is left out
// rather than shown twice.
func stripEntries(entries []listEntry, all bool, drawn map[string][]macos.Frame) []listEntry {
	var kept []listEntry
	for _, e := range entries {
		if e.section != menubar.ShowingHidden && !all {
			continue
		}
		if len(drawn[e.id]) > 0 {
			continue
		}
		kept = append(kept, e)
	}
	return kept
}

func (b *Bar) open(e listEntry) {
	if e.item != nil {
		err := e.item.Press()
		if err == nil {
			return
		}
		log.Printf("menu bar: press %s: %v", e.id, err)
	}
	b.sections.Show(e.section)
	if e.item == nil {
		return
	}
	item := *e.item
	time.AfterFunc(pressAfterShow, func() {
		macos.Do(func() {
			if err := item.Press(); err != nil {
				log.Printf("menu bar: press %s after showing: %v", e.id, err)
			}
		})
	})
}
