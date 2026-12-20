package barui

import (
	"fmt"

	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
)

type shortcut struct {
	title string
	get   func(menubar.Settings) string
	set   func(*menubar.Settings, string)
	run   func(b *Bar)
}

func shortcuts() []shortcut {
	return []shortcut{
		{
			title: "숨긴 항목 보이기·숨기기",
			get:   func(s menubar.Settings) string { return s.HiddenKey },
			set:   func(s *menubar.Settings, k string) { s.HiddenKey = k },
			run:   func(b *Bar) { b.sections.Toggle(false) },
		},
		{
			title: "항상 숨긴 항목까지 보이기·숨기기",
			get:   func(s menubar.Settings) string { return s.AllKey },
			set:   func(s *menubar.Settings, k string) { s.AllKey = k },
			run:   func(b *Bar) { b.sections.Toggle(true) },
		},
		{
			title: "숨긴 항목 목록 열기",
			get:   func(s menubar.Settings) string { return s.ListKey },
			set:   func(s *menubar.Settings, k string) { s.ListKey = k },
			run:   func(b *Bar) { b.openList() },
		},
	}
}

func (b *Bar) registerHotkeys() {
	for _, h := range b.hotkeys {
		h.Unregister()
	}
	b.hotkeys = nil
	b.hotkeyErrs = map[int]error{}
	st := b.sections.Settings()
	for i, sc := range shortcuts() {
		key := sc.get(st)
		if key == "" {
			continue
		}
		code, mods, err := macos.ParseShortcut(key)
		if err == nil {
			var h *macos.Hotkey
			if h, err = macos.RegisterHotkey(code, mods, func() { sc.run(b) }); err == nil {
				b.hotkeys = append(b.hotkeys, h)
				continue
			}
		}
		b.hotkeyErrs[i] = fmt.Errorf("%s: %w", macos.ShortcutLabel(key), err)
	}
}
