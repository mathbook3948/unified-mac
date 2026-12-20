package barui

import (
	"log"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"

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
		info := b.info(id)
		if !info.Running {
			continue
		}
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
	if b.icon == nil {
		return
	}
	var entries []listEntry
	for _, e := range b.hiddenEntries(macos.AccessibilityAllowed(false)) {
		if e.section == menubar.ShowingHidden || all {
			entries = append(entries, e)
		}
	}
	if len(entries) == 0 {
		b.openList()
		return
	}
	items := make([]macos.BarItem, len(entries))
	for i, e := range entries {
		items[i] = macos.BarItem{ID: e.id, Symbol: e.symbol, Snapshot: b.snaps.get(e.id), Icon: e.icon}
	}
	b.strip.Show(b.icon, items, func(i int) { b.open(entries[i]) })
}

func (b *Bar) openList() {
	if b.icon == nil {
		return
	}
	canPress := macos.AccessibilityAllowed(false)
	entries := b.hiddenEntries(canPress)
	var rows []macos.MenuItem
	last := menubar.ShowingVisible
	for _, e := range entries {
		if e.section != last {
			if last != menubar.ShowingVisible {
				rows = append(rows, macos.MenuItem{Separator: true})
			}
			rows = append(rows, macos.MenuItem{Title: sectionTitle(e.section)})
			last = e.section
		}
		rows = append(rows, macos.MenuItem{Title: e.name, Icon: e.icon, Symbol: e.symbol, OnClick: func() { b.open(e) }})
	}
	if len(entries) == 0 {
		rows = append(rows, macos.MenuItem{Title: "실행 중인 숨긴 항목이 없어요"})
	}
	rows = append(rows, macos.MenuItem{Separator: true})
	if !canPress {
		rows = append(rows, macos.MenuItem{Title: "제어 권한 허용… (숨긴 채로 열기)", Symbol: "hand.raised", OnClick: macos.AskAccessibility})
	}
	rows = append(rows,
		macos.MenuItem{Title: "숨긴 항목 보이기", OnClick: func() { b.sections.Show(menubar.ShowingHidden) }},
		macos.MenuItem{Title: "설정 열기…", OnClick: func() { b.settings.Open(PaneItems) }},
	)
	b.icon.PopUp(rows)
}

func sectionTitle(s menubar.Section) string {
	for _, sec := range sections {
		if sec.id == s {
			return sec.title
		}
	}
	return ""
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
		fyne.Do(func() {
			if err := item.Press(); err != nil {
				log.Printf("menu bar: press %s after showing: %v", e.id, err)
			}
		})
	})
}
