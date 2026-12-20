package barui

import (
	"image/color"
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
		return "다시 숨기지 않음"
	case seconds%60 == 0:
		return strconv.Itoa(seconds/60) + "분 뒤"
	}
	return strconv.Itoa(seconds) + "초 뒤"
}

type section struct {
	id    menubar.Section
	title string
	short string
	about string
}

var sections = []section{
	{menubar.ShowingVisible, "메뉴 막대", "보이기", "늘 메뉴 막대에 보여요."},
	{menubar.ShowingHidden, "숨김", "숨김", "‹ 아이콘을 누르면 잠깐 보여요."},
	{menubar.ShowingAll, "항상 숨김", "항상 숨김", "⌥ 누른 채 ‹ 아이콘을 누를 때만 보여요."},
}

type appRow struct {
	id      string
	name    string
	icon    []byte
	running bool
	off     bool
	section menubar.Section
}

type view struct {
	rows       []appRow
	settings   menubar.Settings
	hasAccess  bool
	query      string
	onMove     func(id string, to menubar.Section)
	onSettings func(menubar.Settings)
	onGrant    func()
	setContent func(fyne.CanvasObject)
	tab        int
}

func (v *view) render() {
	if !v.hasAccess {
		v.setContent(v.accessPage())
		return
	}
	tabs := container.NewAppTabs(
		container.NewTabItem("항목", v.itemsPage()),
		container.NewTabItem("동작", v.behaviorPage()),
	)
	tabs.SelectIndex(v.tab)
	tabs.OnSelected = func(t *container.TabItem) { v.tab = tabs.SelectedIndex() }
	v.setContent(tabs)
}

func caption(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	l.SizeName = theme.SizeNameCaptionText
	return l
}

func gap(height float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(1, height))
	return r
}

func heading(text string) *widget.Label {
	l := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	l.SizeName = theme.SizeNameSubHeadingText
	return l
}

func panel(content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	bg.CornerRadius = theme.Size(theme.SizeNameInputRadius) * 2
	return container.NewStack(bg, container.NewPadded(content))
}

func (v *view) accessPage() fyne.CanvasObject {
	icon := widget.NewIcon(theme.VisibilityOffIcon())
	iconBox := container.NewCenter(container.NewGridWrap(fyne.NewSquareSize(56), icon))
	title := widget.NewLabelWithStyle("메뉴 막대 정리를 쓰려면 허용이 필요해요", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	title.SizeName = theme.SizeNameSubHeadingText
	body := widget.NewLabelWithStyle("macOS 27은 메뉴 막대 항목을 앱 단위로 숨겨요.\n시스템 설정 › 메뉴 막대의 “메뉴 막대에 허용”과 같은 방법이라\n그 스위치가 저장된 파일 하나에만 접근하면 돼요.", fyne.TextAlignCenter, fyne.TextStyle{})
	steps := widget.NewLabel("1   아래 버튼을 눌러요\n2   열린 창에서 group.com.apple.controlcenter.plist를 골라요\n3   허용을 눌러요")
	grant := widget.NewButtonWithIcon("파일 선택…", theme.FolderOpenIcon(), v.onGrant)
	grant.Importance = widget.HighImportance
	return container.NewVBox(
		layout.NewSpacer(),
		iconBox, title, body,
		gap(8),
		container.NewCenter(panel(steps)),
		gap(8),
		container.NewCenter(grant),
		layout.NewSpacer(),
	)
}

func segmented(selected menubar.Section, onSelect func(menubar.Section)) fyne.CanvasObject {
	options := make([]fyne.CanvasObject, len(sections))
	for i, s := range sections {
		options[i] = newSegmentOption(s.short, s.id == selected, func() { onSelect(s.id) })
	}
	return segmentTrack(options...)
}

func (v *view) appIcon(r appRow) fyne.CanvasObject {
	var img *canvas.Image
	if len(r.icon) > 0 {
		img = canvas.NewImageFromResource(fyne.NewStaticResource(r.id+".png", r.icon))
	} else {
		img = canvas.NewImageFromResource(theme.FileApplicationIcon())
	}
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSquareSize(28))
	if !r.running {
		img.Translucency = 0.5
	}
	return img
}

func (v *view) row(r appRow) fyne.CanvasObject {
	name := widget.NewLabel(r.name)
	name.Truncation = fyne.TextTruncateEllipsis
	var sub string
	switch {
	case r.off:
		sub = "시스템 설정에서 꺼 둠"
	case !r.running:
		sub = "실행 중 아님"
	}
	text := fyne.CanvasObject(name)
	if sub != "" {
		s := caption(sub)
		s.Importance = widget.LowImportance
		text = container.New(layout.NewCustomPaddedVBoxLayout(-theme.Padding()*2), name, s)
	}
	seg := container.NewGridWrap(fyne.NewSize(220, 30), segmented(r.section, func(to menubar.Section) { v.onMove(r.id, to) }))
	return container.NewBorder(nil, nil, container.NewCenter(v.appIcon(r)), container.NewCenter(seg), text)
}

func (v *view) visibleRows() []appRow {
	q := strings.ToLower(strings.TrimSpace(v.query))
	var rows []appRow
	for _, r := range v.rows {
		if q == "" || strings.Contains(strings.ToLower(r.name), q) || strings.Contains(strings.ToLower(r.id), q) {
			rows = append(rows, r)
		}
	}
	slices.SortStableFunc(rows, func(a, b appRow) int {
		if a.running != b.running {
			if a.running {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})
	return rows
}

func (v *view) itemsPage() fyne.CanvasObject {
	search := widget.NewEntry()
	search.SetPlaceHolder("앱 검색")
	search.ActionItem = widget.NewIcon(theme.SearchIcon())
	search.SetText(v.query)
	list := container.NewVBox()
	fill := func() {
		list.RemoveAll()
		rows := v.visibleRows()
		for i := len(sections) - 1; i >= 0; i-- {
			s := sections[i]
			var in []fyne.CanvasObject
			for _, r := range rows {
				if r.section == s.id {
					if len(in) > 0 {
						in = append(in, widget.NewSeparator())
					}
					in = append(in, v.row(r))
				}
			}
			head := container.NewBorder(nil, nil, nil, widget.NewLabel(strconv.Itoa(countIn(rows, s.id))), heading(s.title))
			list.Add(head)
			list.Add(caption(s.about))
			if len(in) == 0 {
				in = append(in, caption("비어 있어요. 아래 앱에서 “"+s.short+"”을 누르면 여기로 와요."))
			}
			list.Add(panel(container.NewVBox(in...)))
			list.Add(gap(12))
		}
	}
	fill()
	search.OnChanged = func(q string) {
		v.query = q
		fill()
	}
	return container.NewBorder(container.NewPadded(search), nil, nil, nil, container.NewVScroll(container.NewPadded(list)))
}

func countIn(rows []appRow, s menubar.Section) int {
	n := 0
	for _, r := range rows {
		if r.section == s {
			n++
		}
	}
	return n
}

func (v *view) behaviorPage() fyne.CanvasObject {
	labels := make([]string, len(rehideChoices))
	for i, c := range rehideChoices {
		labels[i] = rehideLabel(c)
	}
	rehide := widget.NewSelect(labels, nil)
	if i := slices.Index(rehideChoices, v.settings.RehideAfter); i >= 0 {
		rehide.SetSelected(labels[i])
	} else {
		rehide.PlaceHolder = rehideLabel(v.settings.RehideAfter)
	}
	rehide.OnChanged = func(label string) {
		st := v.settings
		st.RehideAfter = rehideChoices[slices.Index(labels, label)]
		v.onSettings(st)
	}
	hover := widget.NewCheck("메뉴 막대에 마우스를 올리면 보이기", nil)
	hover.SetChecked(v.settings.ShowOnHover)
	hover.OnChanged = func(on bool) {
		st := v.settings
		st.ShowOnHover = on
		v.onSettings(st)
	}
	scroll := widget.NewCheck("메뉴 막대에서 스크롤하면 보이기·숨기기", nil)
	scroll.SetChecked(v.settings.ShowOnScroll)
	scroll.OnChanged = func(on bool) {
		st := v.settings
		st.ShowOnScroll = on
		v.onSettings(st)
	}
	shortcuts := widget.NewForm(
		widget.NewFormItem("클릭", widget.NewLabel("숨긴 항목 보기·숨기기")),
		widget.NewFormItem("⌥ 클릭", widget.NewLabel("항상 숨긴 항목까지 보기")),
		widget.NewFormItem("오른쪽 클릭", widget.NewLabel("이 창 열기")),
	)
	return container.NewVScroll(container.NewPadded(container.NewVBox(
		heading("숨긴 항목 보이기"),
		panel(container.NewVBox(
			container.NewBorder(nil, nil, widget.NewLabel("다시 숨기기"), container.NewGridWrap(fyne.NewSize(180, 36), rehide)),
			widget.NewSeparator(),
			hover,
			scroll,
		)),
		gap(16),
		heading("‹ 아이콘"),
		panel(shortcuts),
	)))
}
