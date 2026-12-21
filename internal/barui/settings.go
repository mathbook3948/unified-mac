package barui

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
	"github.com/mathbook3948/unified-mac/internal/settingsui"
)

// The IDs of the panes Panes makes, for settingsui.Window.Open.
const (
	PaneItems   = "menubar.items"
	PaneShowing = "menubar.showing"
	PaneLook    = "menubar.look"
)

type section struct {
	id    menubar.Section
	title string
	hint  string
	move  string
}

var sections = []section{
	{menubar.ShowingVisible, "보이는 항목", "여기로 끌어 오면 보여요.", "보이는 항목으로"},
	{menubar.ShowingHidden, "숨긴 항목", "여기로 끌어 오면 숨겨요.", "숨긴 항목으로"},
	{menubar.ShowingAll, "항상 숨긴 항목", "여기로 끌어 오면 항상 숨겨요.", "항상 숨긴 항목으로"},
}

var rehideChoices = []int{0, 5, 10, 15, 30, 60}

func rehideLabel(seconds int) string {
	switch {
	case seconds == 0:
		return "안 함"
	case seconds%60 == 0:
		return strconv.Itoa(seconds/60) + "분 뒤"
	}
	return strconv.Itoa(seconds) + "초 뒤"
}

type appRow struct {
	id       string
	name     string
	icon     []byte
	snapshot []byte
	symbol   string
	running  bool
	off      bool
	section  menubar.Section
}

func layoutBars(rows []appRow) []macos.LayoutBar {
	shown := slices.Clone(rows)
	shown = slices.DeleteFunc(shown, func(r appRow) bool { return !r.running || r.off })
	slices.SortStableFunc(shown, func(a, b appRow) int {
		return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})
	bars := make([]macos.LayoutBar, len(sections))
	for i, s := range sections {
		bars[i] = macos.LayoutBar{Title: s.title, Hint: s.hint, Move: s.move}
		for _, r := range shown {
			if r.section == s.id {
				bars[i].Items = append(bars[i].Items, macos.BarItem{ID: r.id, Name: r.name, Icon: r.icon, Snapshot: r.snapshot, Symbol: r.symbol})
			}
		}
		bars[i].Count = strconv.Itoa(len(bars[i].Items)) + "개"
	}
	return bars
}

type pages struct {
	bar      *Bar
	icons    map[string]macos.AppInfo
	backdrop []byte
}

// Panes makes the menu bar's settings panes for w, which the menu bar
// also opens and refreshes.
func (b *Bar) Panes(w *settingsui.Window) []settingsui.Pane {
	b.settings = w
	s := &pages{bar: b, icons: map[string]macos.AppInfo{}}
	return []settingsui.Pane{
		{ID: PaneItems, SidebarPane: macos.SidebarPane{Title: "메뉴 막대 항목", Subtitle: "보이는 항목, 숨긴 항목, 항상 숨긴 항목", Symbol: "menubar.rectangle"}, Build: s.layout},
		{ID: PaneShowing, SidebarPane: macos.SidebarPane{Title: "숨긴 항목 보이기", Subtitle: "숨긴 항목을 보이고 다시 숨기는 방법과 단축키", Symbol: "eye"}, Build: s.showing},
		{ID: PaneLook, SidebarPane: macos.SidebarPane{Title: "메뉴 막대 모양", Subtitle: "메뉴 막대 색과 항목 간격", Symbol: "paintbrush"}, Build: s.appearance},
	}
}

func (s *pages) refresh() {
	s.bar.settings.Refresh()
}

func (s *pages) grant() {
	macos.Do(func() {
		if s.bar.GrantAccess() {
			s.refresh()
		}
	})
}

func (s *pages) layout(p *macos.Page) macos.View {
	move := func(id string, to int) {
		macos.Do(func() {
			s.bar.setSettings(s.bar.sections.Settings().Move(id, sections[to].id))
			s.refresh()
		})
	}
	if s.backdrop == nil {
		s.backdrop = macos.MenuBarBackdrop(800)
	}
	if time.Since(s.bar.snaps.captured) > captureEvery {
		s.bar.captureItems()
	}
	var views []macos.View
	if !s.bar.HasAccess() {
		views = append(views, p.Group(p.Inset(p.VStack(10,
			p.HStack(6, p.Symbol("exclamationmark.triangle.fill", 14, "systemOrangeColor"), p.Label("앱 항목을 숨기려면 허용이 필요해요", macos.TextHeadline)),
			p.Label("group.com.apple.controlcenter.plist를 골라 허용해요.", macos.TextFootnote),
			p.Button("파일 선택…", true, s.grant),
		), 14, 14, 14, 14).Fill()))
	}
	return p.VStack(12, append(views,
		p.LayoutBars(layoutBars(s.rows()), s.backdrop, move),
	)...)
}

func (s *pages) showing(p *macos.Page) macos.View {
	st := s.bar.sections.Settings()
	labels := make([]string, len(rehideChoices))
	for i, c := range rehideChoices {
		labels[i] = rehideLabel(c)
	}
	selected := slices.Index(rehideChoices, st.RehideAfter)
	if selected < 0 {
		labels = append(labels, rehideLabel(st.RehideAfter))
		selected = len(labels) - 1
	}
	change := func(edit func(*menubar.Settings)) {
		st := s.bar.sections.Settings()
		edit(&st)
		s.bar.setSettings(st)
	}
	views := []macos.View{
		p.Label("보이는 방법", macos.TextHeadline),
		p.Group(
			p.Row("다시 숨기기", p.PopUp(labels, selected, func(i int) {
				if i < len(rehideChoices) {
					change(func(st *menubar.Settings) { st.RehideAfter = rehideChoices[i] })
				}
			})),
			p.Row("메뉴 막대에 마우스를 올리면 보이기", p.Switch(st.ShowOnHover, func(on bool) {
				change(func(st *menubar.Settings) { st.ShowOnHover = on })
			})),
			p.Row("메뉴 막대에서 스크롤하면 보이기·숨기기", p.Switch(st.ShowOnScroll, func(on bool) {
				change(func(st *menubar.Settings) { st.ShowOnScroll = on })
			})),
		),
		p.Space(12),
	}
	views = append(views, s.shortcuts(p)...)
	return p.VStack(8, append(views,
		p.Space(12),
		p.Label("문제 해결", macos.TextHeadline),
		p.Group(p.Row("메뉴 막대 다시 불러오기", p.Button("새로고침", false, func() { macos.Do(s.bar.refreshAgent) }))),
	)...)
}

func (s *pages) rows() []appRow {
	ids, list := s.bar.apps()
	hiddenByUs := s.bar.hider.Hidden()
	settings := s.bar.sections.Settings()
	rows := make([]appRow, 0, len(ids))
	for _, id := range ids {
		info, ok := s.icons[id]
		if !ok || !info.Running {
			info, ok = macos.LookUpApp(id, 64)
			if !ok {
				info.Name = id
			}
			s.icons[id] = info
		}
		allowed, _ := list.Allowed(id)
		rows = append(rows, appRow{
			id:       id,
			name:     info.Name,
			icon:     info.Icon,
			snapshot: s.bar.snaps.get(id),
			running:  info.Running,
			off:      !allowed && !slices.Contains(hiddenByUs, id),
			section:  settings.SectionOf(id),
		})
	}
	for _, item := range s.bar.system.Present() {
		rows = append(rows, appRow{
			id:      item.ID,
			name:    item.Name,
			symbol:  item.Symbol,
			running: true,
			section: settings.SectionOf(item.ID),
		})
	}
	return rows
}

func (s *pages) shortcuts(p *macos.Page) []macos.View {
	st := s.bar.sections.Settings()
	var rows []macos.View
	var errs []macos.View
	for i, sc := range shortcuts() {
		rows = append(rows, p.Row(sc.title, p.ShortcutRecorder(sc.get(st), "기록하려면 클릭", "키를 누르세요…", func(key string) {
			macos.Do(func() {
				st := s.bar.sections.Settings()
				sc.set(&st, key)
				s.bar.setSettings(st)
				s.refresh()
			})
		})))
		if err := s.bar.hotkeyErrs[i]; err != nil {
			errs = append(errs, p.Label(err.Error()+" — 다른 앱이 이미 쓰는 단축키일 수 있어요.", macos.TextFootnote))
		}
	}
	views := []macos.View{p.Label("단축키", macos.TextHeadline), p.Group(rows...)}
	views = append(views, errs...)
	return append(views, p.Label("단축키 칸을 누른 뒤 ⌘, ⌥, ⌃ 중 하나와 함께 키를 눌러요. Delete는 단축키를 지우고 Esc는 취소해요.", macos.TextFootnote))
}
