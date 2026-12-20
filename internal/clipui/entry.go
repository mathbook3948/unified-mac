package clipui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

type searchEntry struct {
	widget.Entry
	optionDown bool
	onOption   func(down bool)
	onCommand  func(key fyne.KeyName, mod fyne.KeyModifier) bool
}

func newSearchEntry(onCommand func(fyne.KeyName, fyne.KeyModifier) bool, onOption func(bool)) *searchEntry {
	e := &searchEntry{onCommand: onCommand, onOption: onOption}
	e.ExtendBaseWidget(e)
	e.PlaceHolder = "검색"
	return e
}

func (e *searchEntry) KeyDown(ev *fyne.KeyEvent) {
	if ev.Name == desktop.KeyAltLeft || ev.Name == desktop.KeyAltRight {
		e.optionDown = true
		e.onOption(true)
	}
	e.Entry.KeyDown(ev)
}

func (e *searchEntry) KeyUp(ev *fyne.KeyEvent) {
	if ev.Name == desktop.KeyAltLeft || ev.Name == desktop.KeyAltRight {
		e.optionDown = false
		e.onOption(false)
	}
	e.Entry.KeyUp(ev)
}

func (e *searchEntry) TypedRune(r rune) {
	if e.optionDown {
		return
	}
	e.Entry.TypedRune(r)
}

func (e *searchEntry) TypedKey(ev *fyne.KeyEvent) {
	if e.onCommand(ev.Name, 0) {
		return
	}
	e.Entry.TypedKey(ev)
}

func (e *searchEntry) TypedShortcut(s fyne.Shortcut) {
	if cs, ok := s.(*desktop.CustomShortcut); ok && e.onCommand(cs.KeyName, cs.Modifier) {
		return
	}
	e.Entry.TypedShortcut(s)
}
