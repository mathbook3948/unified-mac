package barui

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"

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

func later(fn func()) {
	go fyne.Do(fn)
}

func (s *pages) refresh() {
	s.bar.settings.Refresh()
}

func (s *pages) grant() {
	later(func() {
		if s.bar.GrantAccess() {
			s.refresh()
		}
	})
}

func (s *pages) layout(p *macos.Page) macos.View {
	move := func(id string, to int) {
		later(func() {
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
			p.Label("macOS 항목은 지금도 옮길 수 있어요. 앱 항목은 macOS 27이 앱 단위로 숨겨서, 시스템 설정 › 메뉴 막대의 “메뉴 막대에 허용” 스위치가 저장된 파일 하나에 접근해야 해요. 파일 선택을 누르고 group.com.apple.controlcenter.plist를 고른 뒤 허용을 눌러요.", macos.TextFootnote),
			p.Button("파일 선택…", true, s.grant),
		), 14, 14, 14, 14).Fill()))
	}
	return p.VStack(12, append(views,
		p.LayoutBars(layoutBars(s.rows()), s.backdrop, move),
		p.Label(itemsNote(), macos.TextFootnote),
		p.Label("아이콘을 끌어서 다른 구역으로 옮기거나, 아이콘을 클릭해서 옮길 구역을 골라요. 지금 실행 중이고 메뉴 막대에 항목을 둔 앱과, 시스템 설정 › 메뉴 막대에서 켜 둔 macOS 항목이 보여요. 시계와 제어 센터는 숨길 수 없어요.", macos.TextFootnote),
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
			p.Row("메뉴 막대 빈 곳을 클릭하면 숨긴 항목 막대 열기", p.Switch(st.ShowOnClick, func(on bool) {
				change(func(st *menubar.Settings) { st.ShowOnClick = on })
			})),
		),
		p.Label("보인 뒤 정한 시간이 지나면 다시 숨겨요. 스크롤은 위로 하면 보이고 아래로 하면 숨겨요. 숨긴 항목 막대는 메뉴 막대 아래에 숨긴 항목을 메뉴 막대 모양 그대로 따로 보여 주고, 하나를 누르면 그 항목을 열어요. 빈 곳은 클릭해도 메뉴나 창이 열리지 않는 곳이에요. 그래서 누르면 아무것도 열지 않고 켜고 끄기만 하는 항목도 함께 반응해요.", macos.TextFootnote),
		p.Space(12),
		p.Label("‹ 아이콘", macos.TextHeadline),
		p.Group(
			p.Row("클릭", p.Label("숨긴 항목 막대 열기", macos.TextSecondary)),
			p.Row("⌥ 클릭", p.Label("항상 숨긴 항목까지 막대에 열기", macos.TextSecondary)),
			p.Row("오른쪽 클릭", p.Label("숨긴 항목 목록 열기", macos.TextSecondary)),
		),
		p.Space(12),
	}
	views = append(views, s.shortcuts(p)...)
	return p.VStack(8, append(views,
		p.Space(12),
		p.Label("문제 해결", macos.TextHeadline),
		p.Group(p.Row("메뉴 막대 다시 불러오기", p.Button("새로고침", false, func() { later(s.bar.refreshAgent) }))),
		p.Label("숨긴 항목이 그대로 보이거나 새로 연 앱이 메뉴 막대 항목에 없으면 눌러요. 메뉴 막대가 한 번 깜빡여요. 일반에서 "+macos.ControlPermission+"를 허용해 두면, 숨겼는데도 남아 있는 항목을 찾아 30초에 한 번까지 알아서 해요.", macos.TextFootnote),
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
			later(func() {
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

func itemsNote() string {
	if canCapture() {
		return "숨긴 항목은 마지막으로 보였을 때 모양으로 그려요. 한 번도 보이지 않은 앱은 앱 아이콘으로 그려요."
	}
	return "일반에서 " + macos.ControlPermission + "와 화면 기록을 허용하면 앱 아이콘 대신 메뉴 막대에 보이는 모양 그대로 그려요."
}
