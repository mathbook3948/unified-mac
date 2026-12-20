package barui

import (
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
)

var sectionNames = []string{"보이기", "숨기기", "항상 숨기기"}

var rehideChoices = []int{0, 5, 10, 15, 30, 60}

func rehideLabel(seconds int) string {
	switch {
	case seconds == 0:
		return "다시 숨기지 않음"
	case seconds%60 == 0:
		return strconv.Itoa(seconds/60) + "분 뒤 다시 숨기기"
	}
	return strconv.Itoa(seconds) + "초 뒤 다시 숨기기"
}

type appRow struct {
	id   string
	info macos.AppInfo
	off  bool
}

type settingsWindow struct {
	bar    *Bar
	window fyne.Window
	icons  map[string]macos.AppInfo
}

// OpenSettings shows the window that sorts apps into sections.
func (b *Bar) OpenSettings() {
	if b.window == nil {
		w := b.app.NewWindow("메뉴 막대 정리")
		w.SetCloseIntercept(w.Hide)
		w.Resize(fyne.NewSize(480, 600))
		b.window = &settingsWindow{bar: b, window: w, icons: map[string]macos.AppInfo{}}
	}
	b.window.rebuild()
	macos.BringToFront()
	b.window.window.Show()
	b.window.window.RequestFocus()
}

func (s *settingsWindow) rebuild() {
	b := s.bar
	if !b.HasAccess() {
		grant := widget.NewButton("파일 선택…", func() {
			if b.grantAccess() {
				s.rebuild()
			}
		})
		grant.Importance = widget.HighImportance
		text := widget.NewLabel("macOS 27은 메뉴 막대 항목을 앱 단위로 숨겨요. 시스템 설정 › 메뉴 막대의 “메뉴 막대에 허용” 스위치와 같은 방법이에요.\n\n그 스위치가 저장된 파일 하나에 접근하도록 허용해 주세요. 열리는 창에서 “group.com.apple.controlcenter.plist”를 고르고 허용을 누르면 돼요.")
		text.Wrapping = fyne.TextWrapWord
		s.window.SetContent(container.NewPadded(container.NewVBox(text, grant)))
		return
	}
	s.window.SetContent(container.NewBorder(s.options(), nil, nil, nil, container.NewVScroll(s.list())))
}

func (s *settingsWindow) options() fyne.CanvasObject {
	b := s.bar
	st := b.sections.Settings()
	labels := make([]string, len(rehideChoices))
	for i, c := range rehideChoices {
		labels[i] = rehideLabel(c)
	}
	rehide := widget.NewSelect(labels, func(label string) {
		st := b.sections.Settings()
		st.RehideAfter = rehideChoices[slices.Index(labels, label)]
		b.setSettings(st)
	})
	if i := slices.Index(rehideChoices, st.RehideAfter); i >= 0 {
		rehide.SetSelected(labels[i])
	} else {
		rehide.PlaceHolder = rehideLabel(st.RehideAfter)
	}
	hover := widget.NewCheck("메뉴 막대에 마우스를 올리면 보이기", func(on bool) {
		st := b.sections.Settings()
		st.ShowOnHover = on
		b.setSettings(st)
	})
	hover.SetChecked(st.ShowOnHover)
	scroll := widget.NewCheck("메뉴 막대에서 스크롤하면 보이기·숨기기", func(on bool) {
		st := b.sections.Settings()
		st.ShowOnScroll = on
		b.setSettings(st)
	})
	scroll.SetChecked(st.ShowOnScroll)
	help := widget.NewLabel("아이콘 클릭: 숨긴 항목 보기 · ⌥클릭: 항상 숨긴 항목까지 · 오른쪽 클릭: 이 창")
	help.Wrapping = fyne.TextWrapWord
	help.Importance = widget.LowImportance
	return container.NewVBox(container.NewPadded(container.NewVBox(rehide, hover, scroll, help)), widget.NewSeparator())
}

func (s *settingsWindow) rows() []appRow {
	ids, list := s.bar.apps()
	rows := make([]appRow, 0, len(ids))
	hiddenByUs := s.bar.hider.Hidden()
	for _, id := range ids {
		info, ok := s.icons[id]
		if !ok {
			info, ok = macos.LookUpApp(id, 64)
			if !ok {
				info.Name = id
			}
			s.icons[id] = info
		}
		allowed, _ := list.Allowed(id)
		rows = append(rows, appRow{id: id, info: info, off: !allowed && !slices.Contains(hiddenByUs, id)})
	}
	slices.SortFunc(rows, func(a, b appRow) int {
		return strings.Compare(strings.ToLower(a.info.Name), strings.ToLower(b.info.Name))
	})
	return rows
}

func (s *settingsWindow) list() fyne.CanvasObject {
	box := container.NewVBox()
	for _, r := range s.rows() {
		box.Add(s.row(r))
	}
	if len(box.Objects) == 0 {
		box.Add(widget.NewLabel("메뉴 막대에 항목을 둔 앱이 아직 없어요."))
	}
	return box
}

func (s *settingsWindow) row(r appRow) fyne.CanvasObject {
	var icon fyne.CanvasObject
	if len(r.info.Icon) > 0 {
		img := canvas.NewImageFromResource(fyne.NewStaticResource(r.id+".png", r.info.Icon))
		img.FillMode = canvas.ImageFillContain
		img.SetMinSize(fyne.NewSquareSize(24))
		icon = img
	} else {
		img := canvas.NewImageFromResource(theme.FileApplicationIcon())
		img.SetMinSize(fyne.NewSquareSize(24))
		icon = img
	}
	name := widget.NewLabel(r.info.Name)
	name.Truncation = fyne.TextTruncateEllipsis
	if r.off {
		name.SetText(r.info.Name + " (시스템 설정에서 꺼짐)")
		name.Importance = widget.LowImportance
	}
	section := widget.NewSelect(sectionNames, nil)
	section.SetSelected(sectionNames[s.bar.sections.Settings().SectionOf(r.id)])
	section.OnChanged = func(label string) {
		to := menubar.Section(slices.Index(sectionNames, label))
		s.bar.setSettings(s.bar.sections.Settings().Move(r.id, to))
	}
	return container.NewBorder(nil, nil, icon, section, name)
}
