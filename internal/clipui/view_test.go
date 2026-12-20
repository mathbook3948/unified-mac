package clipui

import (
	"testing"
	"time"

	"github.com/mathbook3948/unified-mac/internal/clipboard"
	"github.com/mathbook3948/unified-mac/internal/macos"
)

type event struct {
	kind  string
	title string
	paste bool
	plain bool
	all   bool
}

type fakeScreen struct {
	rows     []macos.HistoryRow
	selected int
	footer   map[int]string
}

func (f *fakeScreen) SetRows(rows []macos.HistoryRow, _ bool) { f.rows = rows }
func (f *fakeScreen) Select(i int)                            { f.selected = i }
func (f *fakeScreen) SetFooterTitle(i int, title, _ string)   { f.footer[i] = title }

func newTestView(t *testing.T, titles ...string) (*view, *fakeScreen, *clipboard.History, *[]event) {
	t.Helper()
	h := clipboard.NewHistory(200, nil, func(free []byte) byte { return free[0] })
	start := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	for i := len(titles) - 1; i >= 0; i-- {
		c := []clipboard.Content{{Type: clipboard.TypeString, Data: []byte(titles[i])}}
		h.Add(c, titles[i], "", start.Add(time.Duration(len(titles)-i)*time.Second))
	}
	var events []event
	ui := &fakeScreen{footer: map[int]string{}}
	v := &view{
		ui:     ui,
		search: h.Search,
		onActivate: func(it *clipboard.Item, a action, plain bool) {
			events = append(events, event{kind: "activate", title: it.Title, paste: a == actionPaste, plain: plain})
		},
		onDelete:   func(it *clipboard.Item) { events = append(events, event{kind: "delete", title: it.Title}) },
		onPin:      func(it *clipboard.Item) { events = append(events, event{kind: "pin", title: it.Title}) },
		onClear:    func(all bool) { events = append(events, event{kind: "clear", all: all}) },
		onSettings: func() { events = append(events, event{kind: "settings"}) },
		onClose:    func() { events = append(events, event{kind: "close"}) },
	}
	v.setQuery("")
	return v, ui, h, &events
}

func press(v *view, name string, m macos.Modifiers) { v.key(macos.Key{Name: name, Modifiers: m}) }

func last(events *[]event) event {
	if len(*events) == 0 {
		return event{}
	}
	return (*events)[len(*events)-1]
}

func TestKeysActLikeMaccy(t *testing.T) {
	none := macos.Modifiers{}
	opt := macos.Modifiers{Option: true}
	cmd := macos.Modifiers{Command: true}
	cases := []struct {
		name  string
		press func(v *view)
		want  event
	}{
		{"return copies the first row", func(v *view) { press(v, "return", none) }, event{kind: "activate", title: "a"}},
		{"down then return copies the second row", func(v *view) {
			press(v, "down", none)
			press(v, "return", none)
		}, event{kind: "activate", title: "b"}},
		{"up stops at the top", func(v *view) {
			press(v, "up", none)
			press(v, "return", none)
		}, event{kind: "activate", title: "a"}},
		{"option return pastes", func(v *view) { press(v, "return", opt) }, event{kind: "activate", title: "a", paste: true}},
		{"option shift return pastes plain", func(v *view) {
			press(v, "return", macos.Modifiers{Option: true, Shift: true})
		}, event{kind: "activate", title: "a", paste: true, plain: true}},
		{"command 3 copies the third row", func(v *view) { press(v, "3", cmd) }, event{kind: "activate", title: "c"}},
		{"option 2 pastes the second row", func(v *view) { press(v, "2", opt) }, event{kind: "activate", title: "b", paste: true}},
		{"option p pins the selected row", func(v *view) {
			press(v, "down", none)
			press(v, "p", opt)
		}, event{kind: "pin", title: "b"}},
		{"option delete deletes the selected row", func(v *view) { press(v, "delete", opt) }, event{kind: "delete", title: "a"}},
		{"option command delete clears", func(v *view) {
			press(v, "delete", macos.Modifiers{Option: true, Command: true})
		}, event{kind: "clear"}},
		{"shift option command delete clears all", func(v *view) {
			press(v, "delete", macos.Modifiers{Option: true, Command: true, Shift: true})
		}, event{kind: "clear", all: true}},
		{"command comma opens settings", func(v *view) { press(v, ",", cmd) }, event{kind: "settings"}},
		{"escape closes", func(v *view) { press(v, "escape", none) }, event{kind: "close"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v, _, _, events := newTestView(t, "a", "b", "c")
			tc.press(v)
			if got := last(events); got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestPinnedRowAnswersCommandLetterAndKeepsDigitsForTheRest(t *testing.T) {
	v, ui, h, events := newTestView(t, "a", "b", "c")
	c := h.Search("c")[0]
	h.TogglePin(c.ID)
	v.reload()
	if got := ui.rows[0].Shortcut; got != "⌘"+string(rune(c.Pin[0]-'a'+'A')) {
		t.Errorf("pinned row shortcut = %q, want ⌘ and its pin", got)
	}
	if got := ui.rows[1].Shortcut; got != "⌘1" {
		t.Errorf("first unpinned row shortcut = %q, want ⌘1", got)
	}
	press(v, c.Pin, macos.Modifiers{Command: true})
	if got := last(events); got.title != "c" {
		t.Errorf("command+pin activated %+v, want c", got)
	}
	press(v, "1", macos.Modifiers{Command: true})
	if got := last(events); got.title != "a" {
		t.Errorf("command+1 activated %+v, want a", got)
	}
}

func TestSearchFiltersAndHoverSelects(t *testing.T) {
	v, ui, _, events := newTestView(t, "apple", "banana", "한글 메모")
	v.setQuery("an")
	if len(ui.rows) != 1 || ui.rows[0].Title != "banana" {
		t.Fatalf("after an, rows = %+v, want only banana", ui.rows)
	}
	v.setQuery("메모")
	if len(ui.rows) != 1 || ui.rows[0].Title != "한글 메모" {
		t.Fatalf("after 메모, rows = %+v, want only 한글 메모", ui.rows)
	}
	v.setQuery("")
	v.hover(2)
	if ui.selected != 2 {
		t.Errorf("hovering row 2 selected %d", ui.selected)
	}
	press(v, "return", macos.Modifiers{})
	if got := last(events); got.title != "한글 메모" {
		t.Errorf("return after hover activated %+v, want the hovered row", got)
	}
}

func TestOptionTurnsClearIntoClearAll(t *testing.T) {
	v, ui, _, _ := newTestView(t, "a")
	v.optionChanged(true)
	if ui.footer[footerClear] != "모두 지우기" {
		t.Errorf("footer with option = %q", ui.footer[footerClear])
	}
	v.optionChanged(false)
	if ui.footer[footerClear] != "기록 지우기" {
		t.Errorf("footer without option = %q", ui.footer[footerClear])
	}
}
