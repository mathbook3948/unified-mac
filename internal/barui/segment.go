package barui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type segmentOption struct {
	widget.BaseWidget
	label    string
	selected bool
	hovered  bool
	onTap    func()
}

func newSegmentOption(label string, selected bool, onTap func()) *segmentOption {
	o := &segmentOption{label: label, selected: selected, onTap: onTap}
	o.ExtendBaseWidget(o)
	return o
}

func (o *segmentOption) Tapped(*fyne.PointEvent) {
	if !o.selected {
		o.onTap()
	}
}

func (o *segmentOption) MouseIn(*desktop.MouseEvent) {
	o.hovered = true
	o.Refresh()
}

func (o *segmentOption) MouseMoved(*desktop.MouseEvent) {}

func (o *segmentOption) MouseOut() {
	o.hovered = false
	o.Refresh()
}

func (o *segmentOption) Cursor() desktop.Cursor {
	return desktop.PointerCursor
}

func (o *segmentOption) CreateRenderer() fyne.WidgetRenderer {
	pill := canvas.NewRectangle(theme.Color(theme.ColorNameButton))
	pill.CornerRadius = theme.Size(theme.SizeNameInputRadius)
	text := canvas.NewText(o.label, theme.Color(theme.ColorNameForeground))
	text.Alignment = fyne.TextAlignCenter
	text.TextSize = theme.Size(theme.SizeNameCaptionText) + 1
	r := &segmentRenderer{o: o, pill: pill, text: text}
	r.Refresh()
	return r
}

type segmentRenderer struct {
	o    *segmentOption
	pill *canvas.Rectangle
	text *canvas.Text
}

func (r *segmentRenderer) Layout(size fyne.Size) {
	inset := float32(2)
	r.pill.Move(fyne.NewPos(inset, inset))
	r.pill.Resize(size.SubtractWidthHeight(inset*2, inset*2))
	ts := r.text.MinSize()
	r.text.Move(fyne.NewPos(0, (size.Height-ts.Height)/2))
	r.text.Resize(fyne.NewSize(size.Width, ts.Height))
}

func (r *segmentRenderer) MinSize() fyne.Size {
	ts := r.text.MinSize()
	return fyne.NewSize(ts.Width+theme.Padding()*4, ts.Height+theme.Padding()*2)
}

func (r *segmentRenderer) Refresh() {
	switch {
	case r.o.selected:
		r.pill.FillColor = theme.Color(theme.ColorNameButton)
		r.text.Color = theme.Color(theme.ColorNameForeground)
		r.text.TextStyle = fyne.TextStyle{Bold: true}
	case r.o.hovered:
		r.pill.FillColor = theme.Color(theme.ColorNameHover)
		r.text.Color = theme.Color(theme.ColorNameForeground)
		r.text.TextStyle = fyne.TextStyle{}
	default:
		r.pill.FillColor = theme.Color(theme.ColorNameInputBackground)
		r.text.Color = theme.Color(theme.ColorNamePlaceHolder)
		r.text.TextStyle = fyne.TextStyle{}
	}
	r.pill.Refresh()
	r.text.Refresh()
}

func (r *segmentRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.pill, r.text}
}

func (r *segmentRenderer) Destroy() {}

func segmentTrack(options ...fyne.CanvasObject) fyne.CanvasObject {
	track := canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	track.CornerRadius = theme.Size(theme.SizeNameInputRadius) + 2
	track.StrokeColor = theme.Color(theme.ColorNameSeparator)
	track.StrokeWidth = 1
	return container.NewStack(track, container.New(&evenRow{}, options...))
}

type evenRow struct{}

func (evenRow) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}
	w := size.Width / float32(len(objects))
	for i, o := range objects {
		o.Move(fyne.NewPos(float32(i)*w, 0))
		o.Resize(fyne.NewSize(w, size.Height))
	}
}

func (evenRow) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var w, h float32
	for _, o := range objects {
		m := o.MinSize()
		w = max(w, m.Width)
		h = max(h, m.Height)
	}
	return fyne.NewSize(w*float32(len(objects)), h)
}
