package barui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type palette struct {
	window, sidebar, card, separator, text, secondary, accent, selection, control, track, hover color.Color
}

var darkPalette = palette{
	window:    color.NRGBA{0x1e, 0x1e, 0x20, 0xff},
	sidebar:   color.NRGBA{0x26, 0x26, 0x29, 0xff},
	card:      color.NRGBA{0x2b, 0x2b, 0x2e, 0xff},
	separator: color.NRGBA{0x3a, 0x3a, 0x3d, 0xff},
	text:      color.NRGBA{0xf2, 0xf2, 0xf5, 0xff},
	secondary: color.NRGBA{0x98, 0x98, 0x9e, 0xff},
	accent:    color.NRGBA{0x0a, 0x84, 0xff, 0xff},
	selection: color.NRGBA{0x0a, 0x84, 0xff, 0x55},
	control:   color.NRGBA{0x3c, 0x3c, 0x40, 0xff},
	track:     color.NRGBA{0x48, 0x48, 0x4c, 0xff},
	hover:     color.NRGBA{0xff, 0xff, 0xff, 0x14},
}

var lightPalette = palette{
	window:    color.NRGBA{0xf5, 0xf5, 0xf7, 0xff},
	sidebar:   color.NRGBA{0xe9, 0xe9, 0xec, 0xff},
	card:      color.NRGBA{0xff, 0xff, 0xff, 0xff},
	separator: color.NRGBA{0xe1, 0xe1, 0xe5, 0xff},
	text:      color.NRGBA{0x1d, 0x1d, 0x1f, 0xff},
	secondary: color.NRGBA{0x6e, 0x6e, 0x73, 0xff},
	accent:    color.NRGBA{0x00, 0x7a, 0xff, 0xff},
	selection: color.NRGBA{0x00, 0x7a, 0xff, 0x30},
	control:   color.NRGBA{0xff, 0xff, 0xff, 0xff},
	track:     color.NRGBA{0xe3, 0xe3, 0xe8, 0xff},
	hover:     color.NRGBA{0x00, 0x00, 0x00, 0x0d},
}

func currentPalette() palette {
	if a := fyne.CurrentApp(); a != nil && a.Settings().ThemeVariant() == theme.VariantLight {
		return lightPalette
	}
	return darkPalette
}

type settingsTheme struct{}

func (settingsTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	p := darkPalette
	if variant == theme.VariantLight {
		p = lightPalette
	}
	switch name {
	case theme.ColorNameBackground:
		return p.window
	case theme.ColorNameForeground:
		return p.text
	case theme.ColorNamePrimary:
		return p.accent
	case theme.ColorNameButton:
		return p.control
	case theme.ColorNameInputBackground, theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return p.card
	case theme.ColorNameSeparator, theme.ColorNameInputBorder:
		return p.separator
	case theme.ColorNameHover:
		return p.hover
	case theme.ColorNamePlaceHolder, theme.ColorNameDisabled:
		return p.secondary
	case theme.ColorNameSelection:
		return p.selection
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (settingsTheme) Font(s fyne.TextStyle) fyne.Resource { return theme.DefaultTheme().Font(s) }

func (settingsTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }

func (settingsTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 13
	case theme.SizeNameCaptionText:
		return 11
	case theme.SizeNameSubHeadingText:
		return 15
	case theme.SizeNameHeadingText:
		return 20
	case theme.SizeNameInnerPadding:
		return 6
	case theme.SizeNameInputRadius:
		return 6
	}
	return theme.DefaultTheme().Size(name)
}

func label(s string, size float32, col color.Color, bold bool) *canvas.Text {
	t := canvas.NewText(s, col)
	t.TextSize = size
	t.TextStyle = fyne.TextStyle{Bold: bold}
	return t
}

func gap(w, h float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func card(rows ...fyne.CanvasObject) fyne.CanvasObject {
	p := currentPalette()
	bg := canvas.NewRectangle(p.card)
	bg.CornerRadius = 10
	bg.StrokeColor = p.separator
	bg.StrokeWidth = 0.5
	box := container.New(&stackRows{})
	for i, r := range rows {
		if i > 0 {
			line := canvas.NewRectangle(p.separator)
			line.SetMinSize(fyne.NewSize(1, 0.5))
			box.Add(container.New(&inset{left: 12}, line))
		}
		box.Add(r)
	}
	return container.NewStack(bg, box)
}

func formRow(title string, trailing fyne.CanvasObject) fyne.CanvasObject {
	p := currentPalette()
	return container.New(&inset{left: 12, right: 12},
		container.NewStack(gap(1, 40), container.NewBorder(nil, nil,
			container.NewCenter(label(title, 13, p.text, false)),
			container.NewCenter(trailing))))
}

func sectionHeader(s string) fyne.CanvasObject {
	return container.New(&inset{left: 4, top: 14, bottom: 6}, label(s, 13, currentPalette().text, true))
}

func footnote(s string) fyne.CanvasObject {
	l := widget.NewLabel(s)
	l.Wrapping = fyne.TextWrapWord
	l.SizeName = theme.SizeNameCaptionText
	l.Importance = widget.LowImportance
	return l
}

type stackRows struct{}

func (stackRows) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	y := float32(0)
	for _, o := range objects {
		h := o.MinSize().Height
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(size.Width, h))
		y += h
	}
}

func (stackRows) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var s fyne.Size
	for _, o := range objects {
		m := o.MinSize()
		s.Width = max(s.Width, m.Width)
		s.Height += m.Height
	}
	return s
}

type inset struct{ left, top, right, bottom float32 }

func (in *inset) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		o.Move(fyne.NewPos(in.left, in.top))
		o.Resize(fyne.NewSize(size.Width-in.left-in.right, size.Height-in.top-in.bottom))
	}
}

func (in *inset) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var s fyne.Size
	for _, o := range objects {
		s = s.Max(o.MinSize())
	}
	return s.AddWidthHeight(in.left+in.right, in.top+in.bottom)
}

type toggle struct {
	widget.BaseWidget
	on       bool
	onChange func(bool)
}

func newToggle(on bool, onChange func(bool)) *toggle {
	t := &toggle{on: on, onChange: onChange}
	t.ExtendBaseWidget(t)
	return t
}

func (t *toggle) Tapped(*fyne.PointEvent) {
	t.on = !t.on
	t.Refresh()
	if t.onChange != nil {
		t.onChange(t.on)
	}
}

func (t *toggle) Cursor() desktop.Cursor { return desktop.PointerCursor }

func (t *toggle) CreateRenderer() fyne.WidgetRenderer {
	track := canvas.NewRectangle(color.Transparent)
	track.CornerRadius = 11
	knob := canvas.NewCircle(color.White)
	r := &toggleRenderer{t: t, track: track, knob: knob}
	r.Refresh()
	return r
}

type toggleRenderer struct {
	t     *toggle
	track *canvas.Rectangle
	knob  *canvas.Circle
}

func (r *toggleRenderer) Layout(size fyne.Size) {
	y := (size.Height - 22) / 2
	r.track.Move(fyne.NewPos(0, y))
	r.track.Resize(fyne.NewSize(38, 22))
	x := float32(2)
	if r.t.on {
		x = 18
	}
	r.knob.Move(fyne.NewPos(x, y+2))
	r.knob.Resize(fyne.NewSquareSize(18))
}

func (r *toggleRenderer) MinSize() fyne.Size { return fyne.NewSize(38, 22) }

func (r *toggleRenderer) Refresh() {
	p := currentPalette()
	if r.t.on {
		r.track.FillColor = p.accent
	} else {
		r.track.FillColor = p.track
	}
	r.track.Refresh()
	r.Layout(r.t.Size())
	r.knob.Refresh()
}

func (r *toggleRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.track, r.knob} }

func (r *toggleRenderer) Destroy() {}

type popupButton struct {
	widget.BaseWidget
	options  []string
	selected int
	onSelect func(int)
}

func newPopupButton(options []string, selected int, onSelect func(int)) *popupButton {
	b := &popupButton{options: options, selected: selected, onSelect: onSelect}
	b.ExtendBaseWidget(b)
	return b
}

func (b *popupButton) Tapped(*fyne.PointEvent) {
	c := fyne.CurrentApp().Driver().CanvasForObject(b)
	if c == nil {
		return
	}
	items := make([]*fyne.MenuItem, len(b.options))
	for i, o := range b.options {
		item := fyne.NewMenuItem(o, func() {
			b.selected = i
			b.Refresh()
			b.onSelect(i)
		})
		item.Checked = i == b.selected
		items[i] = item
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(b).AddXY(0, b.Size().Height+2)
	widget.ShowPopUpMenuAtPosition(fyne.NewMenu("", items...), c, pos)
}

func (b *popupButton) Cursor() desktop.Cursor { return desktop.PointerCursor }

func (b *popupButton) CreateRenderer() fyne.WidgetRenderer {
	p := currentPalette()
	bg := canvas.NewRectangle(p.control)
	bg.CornerRadius = 6
	bg.StrokeColor = p.separator
	bg.StrokeWidth = 0.5
	text := label("", 13, p.text, false)
	chevron := widget.NewIcon(theme.MenuDropDownIcon())
	r := &popupRenderer{b: b, bg: bg, text: text, chevron: chevron}
	r.Refresh()
	return r
}

type popupRenderer struct {
	b       *popupButton
	bg      *canvas.Rectangle
	text    *canvas.Text
	chevron *widget.Icon
}

func (r *popupRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	ts := r.text.MinSize()
	r.text.Move(fyne.NewPos(10, (size.Height-ts.Height)/2))
	r.text.Resize(ts)
	r.chevron.Move(fyne.NewPos(size.Width-22, (size.Height-16)/2))
	r.chevron.Resize(fyne.NewSquareSize(16))
}

func (r *popupRenderer) MinSize() fyne.Size {
	w := float32(0)
	for _, o := range r.b.options {
		w = max(w, fyne.MeasureText(o, 13, fyne.TextStyle{}).Width)
	}
	return fyne.NewSize(w+40, 26)
}

func (r *popupRenderer) Refresh() {
	if r.b.selected >= 0 && r.b.selected < len(r.b.options) {
		r.text.Text = r.b.options[r.b.selected]
	}
	r.text.Refresh()
}

func (r *popupRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.text, r.chevron}
}

func (r *popupRenderer) Destroy() {}

type sidebarItem struct {
	widget.BaseWidget
	icon     fyne.Resource
	title    string
	selected bool
	hovered  bool
	onTap    func()
}

func newSidebarItem(icon fyne.Resource, title string, selected bool, onTap func()) *sidebarItem {
	s := &sidebarItem{icon: icon, title: title, selected: selected, onTap: onTap}
	s.ExtendBaseWidget(s)
	return s
}

func (s *sidebarItem) Tapped(*fyne.PointEvent) { s.onTap() }

func (s *sidebarItem) MouseIn(*desktop.MouseEvent) {
	s.hovered = true
	s.Refresh()
}

func (s *sidebarItem) MouseMoved(*desktop.MouseEvent) {}

func (s *sidebarItem) MouseOut() {
	s.hovered = false
	s.Refresh()
}

func (s *sidebarItem) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 7
	r := &sidebarRenderer{s: s, bg: bg, icon: widget.NewIcon(s.icon), text: label(s.title, 13, currentPalette().text, false)}
	r.Refresh()
	return r
}

type sidebarRenderer struct {
	s    *sidebarItem
	bg   *canvas.Rectangle
	icon *widget.Icon
	text *canvas.Text
}

func (r *sidebarRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.icon.Move(fyne.NewPos(10, (size.Height-16)/2))
	r.icon.Resize(fyne.NewSquareSize(16))
	ts := r.text.MinSize()
	r.text.Move(fyne.NewPos(34, (size.Height-ts.Height)/2))
	r.text.Resize(ts)
}

func (r *sidebarRenderer) MinSize() fyne.Size {
	return fyne.NewSize(34+r.text.MinSize().Width+10, 30)
}

func (r *sidebarRenderer) Refresh() {
	p := currentPalette()
	switch {
	case r.s.selected:
		r.bg.FillColor = p.selection
	case r.s.hovered:
		r.bg.FillColor = p.hover
	default:
		r.bg.FillColor = color.Transparent
	}
	r.text.TextStyle = fyne.TextStyle{Bold: r.s.selected}
	r.bg.Refresh()
	r.text.Refresh()
}

func (r *sidebarRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.icon, r.text}
}

func (r *sidebarRenderer) Destroy() {}
