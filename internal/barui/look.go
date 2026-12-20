package barui

import (
	"slices"

	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
)

const borderWidth = 1.0

var tints = []string{menubar.TintNone, menubar.TintSolid, menubar.TintGradient}

var tintNames = []string{"없음", "단색", "그라데이션"}

func rgba(hex string, alpha float64) macos.RGBA {
	r, g, b, err := menubar.ParseColor(hex)
	if err != nil {
		return macos.RGBA{A: alpha}
	}
	return macos.RGBA{R: r, G: g, B: b, A: alpha}
}

func hex(c macos.RGBA) string {
	return menubar.FormatColor(c.R, c.G, c.B)
}

func barLook(l menubar.Look) macos.BarLook {
	l = l.Filled()
	var look macos.BarLook
	switch l.Tint {
	case menubar.TintSolid:
		look.Colors = []macos.RGBA{rgba(l.Color, l.Opacity)}
	case menubar.TintGradient:
		look.Colors = []macos.RGBA{rgba(l.Color, l.Opacity), rgba(l.Color2, l.Opacity)}
	}
	if l.Tint == menubar.TintNone && !l.Border {
		return macos.BarLook{}
	}
	look.Rounded = l.Rounded
	if l.Border {
		look.BorderWidth = borderWidth
		look.Border = rgba(l.BorderColor, 1)
	}
	return look
}

func (s *settingsWindow) changeLook(edit func(*menubar.Look), rebuild bool) {
	st := s.bar.sections.Settings()
	look := st.Look.Filled()
	edit(&look)
	st.Look = look
	s.bar.setSettings(st)
	if rebuild {
		later(s.refresh)
	}
}

func (s *settingsWindow) lookGroup(p *macos.Page) []macos.View {
	l := s.bar.sections.Settings().Look.Filled()
	selected := max(slices.Index(tints, l.Tint), 0)
	rows := []macos.View{
		p.Row("색조", p.PopUp(tintNames, selected, func(i int) {
			s.changeLook(func(l *menubar.Look) { l.Tint = tints[i] }, true)
		})),
	}
	if l.Tint != menubar.TintNone {
		wells := []macos.View{p.ColorWell(rgba(l.Color, 1), func(c macos.RGBA) {
			s.changeLook(func(l *menubar.Look) { l.Color = hex(c) }, false)
		})}
		if l.Tint == menubar.TintGradient {
			wells = append(wells, p.Symbol("arrow.right", 11, "secondaryLabelColor"), p.ColorWell(rgba(l.Color2, 1), func(c macos.RGBA) {
				s.changeLook(func(l *menubar.Look) { l.Color2 = hex(c) }, false)
			}))
		}
		rows = append(rows,
			p.Row("색", p.HStack(8, wells...)),
			p.Row("불투명도", p.Slider(l.Opacity, 0.05, 1, func(v float64) {
				s.changeLook(func(l *menubar.Look) { l.Opacity = v }, false)
			})),
		)
	}
	border := []macos.View{p.Switch(l.Border, func(on bool) {
		s.changeLook(func(l *menubar.Look) { l.Border = on }, true)
	})}
	if l.Border {
		border = append([]macos.View{p.ColorWell(rgba(l.BorderColor, 1), func(c macos.RGBA) {
			s.changeLook(func(l *menubar.Look) { l.BorderColor = hex(c) }, false)
		})}, border...)
	}
	rows = append(rows,
		p.Row("둥근 모양", p.Switch(l.Rounded, func(on bool) {
			s.changeLook(func(l *menubar.Look) { l.Rounded = on }, false)
		})),
		p.Row("테두리", p.HStack(10, border...)),
	)
	return []macos.View{
		p.Label("메뉴 막대 색", macos.TextHeadline),
		p.Group(rows...),
		p.Label("메뉴 막대 뒤에 색을 깔아요. 항목은 그 위에 그대로 보여요. 둥근 모양은 막대 안쪽에 알약 모양으로 그려요.", macos.TextFootnote),
		p.Space(12),
	}
}
