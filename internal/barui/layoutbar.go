package barui

import (
	"image"
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/mathbook3948/unified-mac/internal/menubar"
)

type section struct {
	id     menubar.Section
	title  string
	invite string
	action string
}

var sections = []section{
	{menubar.ShowingVisible, "보이는 항목", "여기로 끌어 오면 보여요.", "메뉴 막대에 보이기"},
	{menubar.ShowingHidden, "숨긴 항목", "여기로 끌어 오면 숨겨요.", "숨기기"},
	{menubar.ShowingAll, "항상 숨긴 항목", "여기로 끌어 오면 항상 숨겨요.", "항상 숨기기"},
}

type board struct {
	strips  []*strip
	onMove  func(id string, to menubar.Section)
	target  *strip
	pointer fyne.Position
}

type strip struct {
	section section
	frame   *canvas.Rectangle
	hovered *canvas.Text
	box     fyne.CanvasObject
}

func newBoard(rows []appRow, wallpaper image.Image, onMove func(string, menubar.Section)) *board {
	b := &board{onMove: onMove}
	for _, s := range sections {
		var in []appRow
		for _, r := range rows {
			if r.section == s.id {
				in = append(in, r)
			}
		}
		b.strips = append(b.strips, b.newStrip(s, in, wallpaper))
	}
	return b
}

func (b *board) content() fyne.CanvasObject {
	box := container.New(&stackRows{})
	for i, s := range b.strips {
		if i > 0 {
			box.Add(gap(1, 14))
		}
		box.Add(s.box)
	}
	return box
}

func (b *board) newStrip(s section, rows []appRow, wallpaper image.Image) *strip {
	p := currentPalette()
	st := &strip{section: s}
	var bg fyne.CanvasObject
	if wallpaper != nil {
		img := canvas.NewImageFromImage(wallpaper)
		img.FillMode = canvas.ImageFillStretch
		img.CornerRadius = 10
		bg = img
	} else {
		g := canvas.NewLinearGradient(color.NRGBA{0x2c, 0x3e, 0x63, 0xff}, color.NRGBA{0x4a, 0x35, 0x5c, 0xff}, 90)
		bg = container.NewStack(g)
	}
	veil := canvas.NewRectangle(color.NRGBA{0, 0, 0, 0x38})
	veil.CornerRadius = 10
	st.frame = canvas.NewRectangle(color.Transparent)
	st.frame.CornerRadius = 10
	st.frame.StrokeColor = color.NRGBA{0xff, 0xff, 0xff, 0x2a}
	st.frame.StrokeWidth = 1
	var items fyne.CanvasObject
	if len(rows) == 0 {
		hint := label(s.invite, 12, color.NRGBA{0xff, 0xff, 0xff, 0xc0}, false)
		items = container.NewBorder(nil, nil, container.NewHBox(gap(10, 1), container.NewCenter(hint)), nil)
	} else {
		row := container.NewHBox(layout.NewSpacer())
		for _, r := range rows {
			row.Add(newBarItem(r, st, b))
		}
		row.Add(gap(6, 1))
		items = row
	}
	bar := container.NewStack(bg, veil, container.New(&inset{top: 4, bottom: 4}, items), st.frame)
	sized := container.NewStack(gap(1, 40), bar)
	st.hovered = label("", 12, p.secondary, false)
	title := container.NewHBox(
		label(s.title, 12, p.text, true),
		label(strconv.Itoa(len(rows))+"개", 12, p.secondary, false),
	)
	head := container.New(&inset{left: 4, bottom: 6}, container.NewBorder(nil, nil, title, st.hovered))
	st.box = container.New(&stackRows{}, head, sized)
	return st
}

func (b *board) stripAt(pos fyne.Position) *strip {
	d := fyne.CurrentApp().Driver()
	for _, s := range b.strips {
		at := d.AbsolutePositionForObject(s.frame)
		size := s.frame.Size()
		if pos.X >= at.X && pos.X <= at.X+size.Width && pos.Y >= at.Y && pos.Y <= at.Y+size.Height {
			return s
		}
	}
	return nil
}

func (b *board) setTarget(t *strip) {
	if b.target == t {
		return
	}
	for _, s := range b.strips {
		if s == t {
			s.frame.StrokeColor = currentPalette().accent
			s.frame.StrokeWidth = 2
		} else {
			s.frame.StrokeColor = color.NRGBA{0xff, 0xff, 0xff, 0x2a}
			s.frame.StrokeWidth = 1
		}
		s.frame.Refresh()
	}
	b.target = t
}

func (b *board) dragged(item *barItem, pos fyne.Position) {
	b.pointer = pos
	t := b.stripAt(pos)
	if t == item.strip {
		t = nil
	}
	b.setTarget(t)
}

func (b *board) dropped(item *barItem) {
	t := b.target
	b.setTarget(nil)
	if t != nil && t.section.id != item.row.section {
		b.onMove(item.row.id, t.section.id)
	}
}

func (b *board) showMenu(item *barItem, pos fyne.Position) {
	c := fyne.CurrentApp().Driver().CanvasForObject(item)
	if c == nil {
		return
	}
	name := fyne.NewMenuItem(item.row.name, nil)
	name.Disabled = true
	items := []*fyne.MenuItem{name, fyne.NewMenuItemSeparator()}
	for _, s := range sections {
		mi := fyne.NewMenuItem(s.action, func() {
			if s.id != item.row.section {
				b.onMove(item.row.id, s.id)
			}
		})
		mi.Checked = s.id == item.row.section
		items = append(items, mi)
	}
	widget.ShowPopUpMenuAtPosition(fyne.NewMenu("", items...), c, pos)
}

type barItem struct {
	widget.BaseWidget
	row      appRow
	strip    *strip
	board    *board
	hovered  bool
	dragging bool
}

func newBarItem(r appRow, s *strip, b *board) *barItem {
	i := &barItem{row: r, strip: s, board: b}
	i.ExtendBaseWidget(i)
	return i
}

func (i *barItem) Tapped(e *fyne.PointEvent) { i.board.showMenu(i, e.AbsolutePosition) }

func (i *barItem) TappedSecondary(e *fyne.PointEvent) { i.board.showMenu(i, e.AbsolutePosition) }

func (i *barItem) Dragged(e *fyne.DragEvent) {
	if !i.dragging {
		i.dragging = true
		i.Refresh()
	}
	i.board.dragged(i, e.AbsolutePosition)
}

func (i *barItem) DragEnd() {
	i.dragging = false
	i.Refresh()
	i.board.dropped(i)
}

func (i *barItem) MouseIn(*desktop.MouseEvent) {
	i.hovered = true
	i.strip.hovered.Text = i.row.name
	i.strip.hovered.Refresh()
	i.Refresh()
}

func (i *barItem) MouseMoved(*desktop.MouseEvent) {}

func (i *barItem) MouseOut() {
	i.hovered = false
	i.strip.hovered.Text = ""
	i.strip.hovered.Refresh()
	i.Refresh()
}

func (i *barItem) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 6
	var img *canvas.Image
	if len(i.row.icon) > 0 {
		img = canvas.NewImageFromResource(fyne.NewStaticResource(i.row.id+".png", i.row.icon))
	} else {
		img = canvas.NewImageFromResource(theme.FileApplicationIcon())
	}
	img.FillMode = canvas.ImageFillContain
	r := &barItemRenderer{i: i, bg: bg, img: img}
	r.Refresh()
	return r
}

type barItemRenderer struct {
	i   *barItem
	bg  *canvas.Rectangle
	img *canvas.Image
}

func (r *barItemRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	const icon = 20
	r.img.Move(fyne.NewPos((size.Width-icon)/2, (size.Height-icon)/2))
	r.img.Resize(fyne.NewSquareSize(icon))
}

func (r *barItemRenderer) MinSize() fyne.Size { return fyne.NewSize(32, 28) }

func (r *barItemRenderer) Refresh() {
	switch {
	case r.i.dragging:
		r.bg.FillColor = color.NRGBA{0xff, 0xff, 0xff, 0x40}
		r.img.Translucency = 0.5
	case r.i.hovered:
		r.bg.FillColor = color.NRGBA{0xff, 0xff, 0xff, 0x30}
		r.img.Translucency = 0
	default:
		r.bg.FillColor = color.Transparent
		r.img.Translucency = 0
	}
	r.bg.Refresh()
	r.img.Refresh()
}

func (r *barItemRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.bg, r.img} }

func (r *barItemRenderer) Destroy() {}
