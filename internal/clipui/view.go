package clipui

import (
	"strconv"
	"strings"

	"github.com/mathbook3948/unified-mac/internal/clipboard"
	"github.com/mathbook3948/unified-mac/internal/macos"
)

const (
	thumbHeight = 40
	quickKeys   = 9
)

const (
	footerClear = iota
	footerSettings
)

type action int

const (
	actionCopy action = iota
	actionPaste
)

type screen interface {
	SetRows(rows []macos.HistoryRow, complete bool)
	Select(i int)
	SetFooterTitle(i int, title, shortcut string)
}

type view struct {
	ui       screen
	query    string
	items    []*clipboard.Item
	selected int

	search     func(string) []*clipboard.Item
	onActivate func(it *clipboard.Item, a action, plain bool)
	onDelete   func(it *clipboard.Item)
	onPin      func(it *clipboard.Item)
	onClear    func(all bool)
	onSettings func()
	onClose    func()
}

func footer() []macos.HistoryRow {
	return []macos.HistoryRow{
		{Title: clearTitle(false), Shortcut: clearShortcut(false)},
		{Title: "설정…", Shortcut: "⌘,"},
	}
}

func clearTitle(all bool) string {
	if all {
		return "모두 지우기"
	}
	return "기록 지우기"
}

func clearShortcut(all bool) string {
	if all {
		return "⇧⌥⌘⌫"
	}
	return "⌥⌘⌫"
}

func (v *view) setQuery(q string) {
	v.query = q
	v.reload()
}

func (v *view) reload() {
	v.items = v.search(v.query)
	rows := make([]macos.HistoryRow, len(v.items))
	for i, it := range v.items {
		rows[i] = macos.HistoryRow{ID: it.ID, Title: clipboard.Display(it.Title), Image: it.Thumbnail, Shortcut: v.keyLabel(i)}
	}
	v.ui.SetRows(rows, v.query == "")
	v.selected = 0
	v.ui.Select(0)
}

func (v *view) optionChanged(down bool) {
	v.ui.SetFooterTitle(footerClear, clearTitle(down), clearShortcut(down))
}

func (v *view) footerPressed(i int) {
	switch i {
	case footerClear:
		v.onClear(modifiersNow().option)
	case footerSettings:
		v.onSettings()
	}
}

func (v *view) hover(i int) {
	if i < len(v.items) {
		v.selected = i
		v.ui.Select(i)
	}
}

func (v *view) pick(i int) {
	if i < len(v.items) {
		v.activate(v.items[i], modifiersNow())
	}
}

func (v *view) keyLabel(id int) string {
	it := v.items[id]
	if it.Pin != "" {
		return "⌘" + strings.ToUpper(it.Pin)
	}
	n := 0
	for _, other := range v.items[:id] {
		if other.Pin == "" {
			n++
		}
	}
	if n < quickKeys {
		return "⌘" + strconv.Itoa(n+1)
	}
	return ""
}

func (v *view) quickItem(n int) *clipboard.Item {
	for _, it := range v.items {
		if it.Pin != "" {
			continue
		}
		if n == 0 {
			return it
		}
		n--
	}
	return nil
}

func (v *view) pinItem(key string) *clipboard.Item {
	for _, it := range v.items {
		if it.Pin == key {
			return it
		}
	}
	return nil
}

func (v *view) current() *clipboard.Item {
	if v.selected < len(v.items) {
		return v.items[v.selected]
	}
	return nil
}

func (v *view) move(delta int) {
	if len(v.items) == 0 {
		return
	}
	v.selected = min(max(v.selected+delta, 0), len(v.items)-1)
	v.ui.Select(v.selected)
}

func (v *view) activate(it *clipboard.Item, m modifiers) {
	a := actionCopy
	if m.option {
		a = actionPaste
	}
	v.onActivate(it, a, m.shift)
}

func digit(name string) (int, bool) {
	if len(name) == 1 && name[0] >= '1' && name[0] <= '9' {
		return int(name[0] - '1'), true
	}
	return 0, false
}

func (v *view) key(k macos.Key) bool {
	cmd, opt, shift := k.Command, k.Option, k.Shift
	plain := !cmd && !opt && !shift
	switch {
	case k.Name == "up" && plain:
		v.move(-1)
	case k.Name == "down" && plain:
		v.move(1)
	case k.Name == "escape":
		v.onClose()
	case k.Name == "return" && !cmd:
		if it := v.current(); it != nil {
			v.activate(it, modifiers{option: opt, shift: shift})
		}
	case k.Name == "delete" && cmd && opt:
		v.onClear(shift)
	case k.Name == "delete" && opt:
		if it := v.current(); it != nil {
			v.onDelete(it)
		}
	case k.Name == "p" && opt && !cmd:
		if it := v.current(); it != nil {
			v.onPin(it)
		}
	case k.Name == "," && cmd:
		v.onSettings()
	case cmd || opt:
		n, isDigit := digit(k.Name)
		var it *clipboard.Item
		if isDigit {
			it = v.quickItem(n)
		} else if cmd {
			it = v.pinItem(k.Name)
		}
		if it == nil {
			return false
		}
		v.activate(it, modifiers{option: opt, shift: shift})
	default:
		return false
	}
	return true
}

type modifiers struct{ option, shift bool }

func modifiersNow() modifiers {
	m := macos.CurrentModifiers()
	return modifiers{option: m.Option, shift: m.Shift}
}
