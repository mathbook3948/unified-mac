package barui

import (
	"image"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/mathbook3948/unified-mac/internal/menubar"
)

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
	id      string
	name    string
	icon    []byte
	running bool
	off     bool
	section menubar.Section
}

type pane struct {
	icon     fyne.Resource
	title    string
	subtitle string
}

const (
	paneLayout = iota
	paneGeneral
)

var panes = []pane{
	paneLayout:  {theme.GridIcon(), "레이아웃", "보이는 항목, 숨긴 항목, 항상 숨긴 항목"},
	paneGeneral: {theme.SettingsIcon(), "일반", "숨긴 항목을 보이고 다시 숨기는 방법"},
}

type view struct {
	rows       []appRow
	settings   menubar.Settings
	hasAccess  bool
	wallpaper  image.Image
	pane       int
	board      *board
	onMove     func(id string, to menubar.Section)
	onSettings func(menubar.Settings)
	onGrant    func()
	setContent func(fyne.CanvasObject)
}

func (v *view) render() {
	p := currentPalette()
	side := container.New(&stackRows{}, gap(1, 10))
	for i, pn := range panes {
		side.Add(newSidebarItem(pn.icon, pn.title, i == v.pane, func() {
			v.pane = i
			v.render()
		}))
	}
	sideBg := canvas.NewRectangle(p.sidebar)
	edge := canvas.NewRectangle(p.separator)
	edge.SetMinSize(fyne.NewSize(0.5, 1))
	sidebar := container.NewStack(sideBg, container.NewBorder(nil, nil, nil, edge,
		container.New(&inset{left: 10, right: 10}, container.NewVBox(side))))
	sidebar = container.NewStack(gap(180, 1), sidebar)

	pn := panes[v.pane]
	header := container.New(&inset{left: 24, top: 18, right: 24, bottom: 12}, container.New(&stackRows{},
		label(pn.title, 15, p.text, true),
		label(pn.subtitle, 11, p.secondary, false),
	))
	var body fyne.CanvasObject
	switch v.pane {
	case paneGeneral:
		body = v.generalPane()
	default:
		body = v.layoutPane()
	}
	content := container.NewBorder(header, nil, nil, nil,
		container.NewVScroll(container.New(&inset{left: 20, right: 20, bottom: 20}, container.NewVBox(body))))
	bg := canvas.NewRectangle(p.window)
	v.setContent(container.NewThemeOverride(container.NewStack(bg,
		container.NewBorder(nil, nil, sidebar, nil, content)), settingsTheme{}))
}

func (v *view) barRows() []appRow {
	var rows []appRow
	for _, r := range v.rows {
		if r.running && !r.off {
			rows = append(rows, r)
		}
	}
	slices.SortStableFunc(rows, func(a, b appRow) int {
		return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})
	return rows
}

func (v *view) layoutPane() fyne.CanvasObject {
	if !v.hasAccess {
		return v.accessCard()
	}
	v.board = newBoard(v.barRows(), v.wallpaper, v.onMove)
	return container.New(&stackRows{},
		v.board.content(),
		footnote("아이콘을 끌어서 구역 사이로 옮겨요. 아이콘을 클릭해서 옮길 구역을 골라도 돼요. 지금 실행 중이고 메뉴 막대에 항목을 둔 앱만 보여요."),
	)
}

func (v *view) accessCard() fyne.CanvasObject {
	p := currentPalette()
	icon := widget.NewIcon(theme.WarningIcon())
	title := container.NewHBox(container.NewGridWrap(fyne.NewSquareSize(18), icon), label("메뉴 막대 항목을 숨기려면 허용이 필요해요", 13, p.text, true))
	body := container.New(&stackRows{}, gap(1, 8))
	for _, line := range []string{
		"macOS 27은 메뉴 막대 항목을 앱 단위로 숨겨요.",
		"시스템 설정 › 메뉴 막대의 “메뉴 막대에 허용” 스위치와 같은 방법이라,",
		"그 스위치가 저장된 파일 하나에만 접근하면 돼요.",
		"",
		"파일 선택을 누르고 group.com.apple.controlcenter.plist를 고른 뒤 허용을 눌러요.",
	} {
		body.Add(label(line, 13, p.secondary, false))
	}
	grant := widget.NewButton("파일 선택…", v.onGrant)
	grant.Importance = widget.HighImportance
	return card(container.New(&inset{left: 14, top: 14, right: 14, bottom: 14}, container.New(&stackRows{},
		title, body, gap(1, 10), container.NewHBox(layout.NewSpacer(), grant),
	)))
}

func (v *view) generalPane() fyne.CanvasObject {
	labels := make([]string, len(rehideChoices))
	for i, c := range rehideChoices {
		labels[i] = rehideLabel(c)
	}
	selected := slices.Index(rehideChoices, v.settings.RehideAfter)
	if selected < 0 {
		labels = append(labels, rehideLabel(v.settings.RehideAfter))
		selected = len(labels) - 1
	}
	rehide := newPopupButton(labels, selected, func(i int) {
		st := v.settings
		if i < len(rehideChoices) {
			st.RehideAfter = rehideChoices[i]
		}
		v.change(st)
	})
	hover := newToggle(v.settings.ShowOnHover, func(on bool) {
		st := v.settings
		st.ShowOnHover = on
		v.change(st)
	})
	scroll := newToggle(v.settings.ShowOnScroll, func(on bool) {
		st := v.settings
		st.ShowOnScroll = on
		v.change(st)
	})
	p := currentPalette()
	hint := func(s string) fyne.CanvasObject { return label(s, 13, p.secondary, false) }
	var access fyne.CanvasObject = hint("허용됨")
	if !v.hasAccess {
		b := widget.NewButton("파일 선택…", v.onGrant)
		b.Importance = widget.HighImportance
		access = b
	}
	return container.New(&stackRows{},
		sectionHeader("숨긴 항목 보이기"),
		card(
			formRow("다시 숨기기", rehide),
			formRow("메뉴 막대에 마우스를 올리면 보이기", hover),
			formRow("메뉴 막대에서 스크롤하면 보이기·숨기기", scroll),
		),
		footnote("보인 뒤 정한 시간이 지나면 다시 숨겨요. 스크롤은 위로 하면 보이고 아래로 하면 숨겨요."),
		sectionHeader("‹ 아이콘"),
		card(
			formRow("클릭", hint("숨긴 항목 보이기·숨기기")),
			formRow("⌥ 클릭", hint("항상 숨긴 항목까지 보이기")),
			formRow("오른쪽 클릭", hint("이 창 열기")),
		),
		sectionHeader("권한"),
		card(formRow("Control Center 설정 파일", access)),
	)
}

func (v *view) change(st menubar.Settings) {
	v.settings = st
	v.onSettings(st)
}
