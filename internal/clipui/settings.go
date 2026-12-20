package clipui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"

	"github.com/mathbook3948/unified-mac/internal/clipboard"
	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/settingsui"
)

// PaneID is the ID of the clipboard's settings pane.
const PaneID = "clipboard"

var sizes = []int{50, 100, 200, 500, 999}

func registerHotkey(key string, fn func()) (*macos.Hotkey, error) {
	if key == "" {
		return nil, nil
	}
	code, mods, err := macos.ParseShortcut(key)
	if err != nil {
		return nil, err
	}
	return macos.RegisterHotkey(code, mods, fn)
}

// SetSettings uses s from now on: it registers the new shortcut and drops
// the items past the new size. It keeps the old settings when s has a rule
// that does not compile or a shortcut that cannot be registered.
func (c *Clipboard) SetSettings(s clipboard.Settings) error {
	rules, err := s.Rules()
	if err != nil {
		return err
	}
	if s.Hotkey != c.settings.Hotkey {
		h, err := registerHotkey(s.Hotkey, c.Open)
		if err != nil {
			return fmt.Errorf("%s: %w", macos.ShortcutLabel(s.Hotkey), err)
		}
		if c.hotkey != nil {
			c.hotkey.Unregister()
		}
		c.hotkey = h
	}
	c.settings, c.rules = s, rules
	if dropped := c.history.SetSize(s.Size); len(dropped) > 0 {
		c.drop(dropped)
	}
	return nil
}

type pane struct {
	clip   *Clipboard
	window *settingsui.Window
	save   func(clipboard.Settings)
	err    error
}

// Pane makes the clipboard's settings pane for w. save keeps the settings
// the user changes.
func (c *Clipboard) Pane(w *settingsui.Window, save func(clipboard.Settings)) settingsui.Pane {
	p := &pane{clip: c, window: w, save: save}
	return settingsui.Pane{
		ID:          PaneID,
		SidebarPane: macos.SidebarPane{Title: "클립보드", Subtitle: "복사한 항목 기록", Symbol: "doc.on.clipboard"},
		Build:       p.build,
	}
}

func sizeLabel(n int) string {
	return strconv.Itoa(n) + "개"
}

func (p *pane) change(edit func(*clipboard.Settings)) {
	go fyne.Do(func() {
		s := p.clip.settings
		edit(&s)
		p.err = p.clip.SetSettings(s)
		if p.err == nil {
			p.save(s)
		}
		p.window.Refresh()
	})
}

func (p *pane) clear() {
	go fyne.Do(func() {
		answer := macos.Ask("기록을 지울까요?", "고정하지 않은 기록을 모두 지워요. 되돌릴 수 없어요.", "지우기", "취소")
		if answer == 0 {
			p.clip.drop(p.clip.history.Clear())
		}
		p.window.Refresh()
	})
}

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "config.json"
	}
	return filepath.Join(dir, "UnifiedMac", "config.json")
}

func (p *pane) build(pg *macos.Page) macos.View {
	s := p.clip.settings
	labels := make([]string, len(sizes))
	for i, n := range sizes {
		labels[i] = sizeLabel(n)
	}
	selected := slices.Index(sizes, s.Size)
	if selected < 0 {
		labels = append(labels, sizeLabel(s.Size))
		selected = len(labels) - 1
	}
	views := []macos.View{
		pg.Label("기록", macos.TextHeadline),
		pg.Group(
			pg.Row("기록 열기", pg.ShortcutRecorder(s.Hotkey, "기록하려면 클릭", "키를 누르세요…", func(key string) {
				p.change(func(s *clipboard.Settings) { s.Hotkey = key })
			})),
			pg.Row("기록할 개수", pg.PopUp(labels, selected, func(i int) {
				if i < len(sizes) {
					p.change(func(s *clipboard.Settings) { s.Size = sizes[i] })
				}
			})),
			pg.Row("저장된 항목 "+sizeLabel(len(p.clip.history.Items())), pg.HStack(8,
				pg.Button("기록 열기", false, func() { go fyne.Do(p.clip.Open) }),
				pg.Button("기록 지우기…", false, p.clear),
			)),
		),
	}
	if p.err != nil {
		views = append(views, pg.Label(p.err.Error()+" — 다른 앱이 이미 쓰는 단축키일 수 있어요.", macos.TextFootnote))
	}
	views = append(views,
		pg.Label("고정한 항목은 개수에 들지 않고, 기록 지우기에도 남아요.", macos.TextFootnote),
		pg.Space(12),
		pg.Label("고를 때", macos.TextHeadline),
		pg.Group(
			pg.Row("바로 붙여넣기", pg.Switch(s.PasteByDefault, func(on bool) {
				p.change(func(s *clipboard.Settings) { s.PasteByDefault = on })
			})),
			pg.Row("서식 없이 붙여넣기", pg.Switch(s.RemoveFormattingByDefault, func(on bool) {
				p.change(func(s *clipboard.Settings) { s.RemoveFormattingByDefault = on })
			})),
		),
		pg.Label("⌥를 누른 채 고르면 붙여넣기를, ⇧를 누른 채 고르면 서식 없애기를 반대로 해요. 붙여넣으려면 일반에서 "+macos.ControlPermission+"를 허용해야 해요.", macos.TextFootnote),
		pg.Space(12),
		pg.Label("개인 정보", macos.TextHeadline),
		pg.Group(
			pg.Row("종료할 때 기록 지우기", pg.Switch(s.ClearOnQuit, func(on bool) {
				p.change(func(s *clipboard.Settings) { s.ClearOnQuit = on })
			})),
			pg.Row("기록하지 않는 앱", pg.Label(sizeLabel(len(s.IgnoredApps)), macos.TextSecondary)),
		),
		pg.Label("기록하지 않을 앱, 형식, 정규식은 "+configPath()+"에서 바꿔요. 기본으로 비밀번호 관리자가 숨김 표시한 항목은 기록하지 않아요.", macos.TextFootnote),
	)
	return pg.VStack(8, views...)
}
