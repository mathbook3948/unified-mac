package clipui

import (
	"fmt"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"github.com/mathbook3948/unified-mac/internal/clipboard"
)

type event struct {
	kind  string
	title string
	paste bool
	plain bool
	all   bool
}

func newTestView(t *testing.T, titles ...string) (*view, *clipboard.History, *[]event) {
	t.Helper()
	test.NewTempApp(t)
	h := clipboard.NewHistory(200, nil, func(free []byte) byte { return free[0] })
	start := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	for i := len(titles) - 1; i >= 0; i-- {
		c := []clipboard.Content{{Type: clipboard.TypeString, Data: []byte(titles[i])}}
		h.Add(c, titles[i], "", start.Add(time.Duration(len(titles)-i)*time.Second))
	}
	var events []event
	v := &view{
		query: h.Search,
		onActivate: func(it *clipboard.Item, a action, plain bool) {
			events = append(events, event{kind: "activate", title: it.Title, paste: a == actionPaste, plain: plain})
		},
		onDelete: func(it *clipboard.Item) { events = append(events, event{kind: "delete", title: it.Title}) },
		onPin:    func(it *clipboard.Item) { events = append(events, event{kind: "pin", title: it.Title}) },
		onClear:  func(all bool) { events = append(events, event{kind: "clear", all: all}) },
		onClose:  func() { events = append(events, event{kind: "close"}) },
	}
	v.build(test.NewWindow(nil))
	v.reload()
	return v, h, &events
}

func shortcut(v *view, key fyne.KeyName, mod fyne.KeyModifier) {
	v.search.TypedShortcut(&desktop.CustomShortcut{KeyName: key, Modifier: mod})
}

func last(events *[]event) event {
	if len(*events) == 0 {
		return event{}
	}
	return (*events)[len(*events)-1]
}

func TestKeysActLikeMaccy(t *testing.T) {
	cases := []struct {
		name  string
		press func(v *view)
		want  event
	}{
		{"return copies the first row", func(v *view) {
			v.search.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		}, event{kind: "activate", title: "a"}},
		{"down then return copies the second row", func(v *view) {
			v.search.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
			v.search.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		}, event{kind: "activate", title: "b"}},
		{"up stops at the top", func(v *view) {
			v.search.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
			v.search.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		}, event{kind: "activate", title: "a"}},
		{"option return pastes", func(v *view) {
			shortcut(v, fyne.KeyReturn, fyne.KeyModifierAlt)
		}, event{kind: "activate", title: "a", paste: true}},
		{"option shift return pastes plain", func(v *view) {
			shortcut(v, fyne.KeyReturn, fyne.KeyModifierAlt|fyne.KeyModifierShift)
		}, event{kind: "activate", title: "a", paste: true, plain: true}},
		{"command 3 copies the third row", func(v *view) {
			shortcut(v, fyne.Key3, fyne.KeyModifierSuper)
		}, event{kind: "activate", title: "c"}},
		{"option 2 pastes the second row", func(v *view) {
			shortcut(v, fyne.Key2, fyne.KeyModifierAlt)
		}, event{kind: "activate", title: "b", paste: true}},
		{"option p pins the selected row", func(v *view) {
			v.search.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
			shortcut(v, fyne.KeyP, fyne.KeyModifierAlt)
		}, event{kind: "pin", title: "b"}},
		{"option delete deletes the selected row", func(v *view) {
			shortcut(v, fyne.KeyBackspace, fyne.KeyModifierAlt)
		}, event{kind: "delete", title: "a"}},
		{"option command delete clears", func(v *view) {
			shortcut(v, fyne.KeyBackspace, fyne.KeyModifierAlt|fyne.KeyModifierSuper)
		}, event{kind: "clear"}},
		{"shift option command delete clears all", func(v *view) {
			shortcut(v, fyne.KeyBackspace, fyne.KeyModifierAlt|fyne.KeyModifierSuper|fyne.KeyModifierShift)
		}, event{kind: "clear", all: true}},
		{"escape closes", func(v *view) {
			v.search.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
		}, event{kind: "close"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v, _, events := newTestView(t, "a", "b", "c")
			tc.press(v)
			if got := last(events); got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestPinnedRowAnswersCommandLetterAndKeepsDigitsForTheRest(t *testing.T) {
	v, h, events := newTestView(t, "a", "b", "c")
	c := h.Search("c")[0]
	h.TogglePin(c.ID)
	v.reload()
	if got := v.keyLabel(0); got != "⌘"+string(rune(c.Pin[0]-'a'+'A')) {
		t.Errorf("pinned row label = %q, want ⌘ and its pin", got)
	}
	if got := v.keyLabel(1); got != "⌘1" {
		t.Errorf("first unpinned row label = %q, want ⌘1", got)
	}
	shortcut(v, fyne.KeyName(fmt.Sprintf("%c", c.Pin[0]-'a'+'A')), fyne.KeyModifierSuper)
	if got := last(events); got.title != "c" {
		t.Errorf("command+pin activated %+v, want c", got)
	}
	shortcut(v, fyne.Key1, fyne.KeyModifierSuper)
	if got := last(events); got.title != "a" {
		t.Errorf("command+1 activated %+v, want a", got)
	}
}

func TestTypingFiltersAndOptionCharactersAreDropped(t *testing.T) {
	v, _, events := newTestView(t, "apple", "banana", "한글 메모")
	test.Type(v.search, "an")
	if len(v.items) != 1 || v.items[0].Title != "banana" {
		t.Fatalf("after typing an, rows = %d, want only banana", len(v.items))
	}
	v.search.SetText("")
	test.Type(v.search, "메모")
	if len(v.items) != 1 || v.items[0].Title != "한글 메모" {
		t.Fatalf("after typing 메모, rows = %d, want only 한글 메모", len(v.items))
	}
	v.search.KeyDown(&fyne.KeyEvent{Name: desktop.KeyAltLeft})
	v.search.TypedRune('π')
	v.search.KeyUp(&fyne.KeyEvent{Name: desktop.KeyAltLeft})
	if v.search.Text != "메모" {
		t.Errorf("search = %q after option+p typed π, want 메모", v.search.Text)
	}
	v.search.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if got := last(events); got.title != "한글 메모" {
		t.Errorf("return activated %+v, want the filtered row", got)
	}
}
