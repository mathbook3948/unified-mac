package macos

import (
	"math"
	"sync"

	"github.com/ebitengine/purego/objc"
)

const (
	barHeight     = 40.0
	barIconSize   = 20.0
	barItemWidth  = 30.0
	dragThreshold = 3.0
)

// BarItem is an app's icon in a layout bar. An item with Symbol is drawn
// as that SF Symbol in white, as macOS draws its own menu bar items. An
// item with Snapshot, a PNG of its items captured from the menu bar, is
// drawn as that at its own size. Otherwise it is drawn as Icon, the app's
// icon.
type BarItem struct {
	ID       string
	Name     string
	Icon     []byte
	Snapshot []byte
	Symbol   string
}

// LayoutBar is one section of the menu bar, drawn as a strip of the
// desktop picture with its items on the right.
type LayoutBar struct {
	Title string
	Count string
	Hint  string
	Move  string
	Items []BarItem
}

type barItemView struct {
	view id
	item BarItem
}

type barView struct {
	view  id
	index int
	items []barItemView
}

type layoutBars struct {
	bars     []*barView
	specs    []LayoutBar
	onMove   func(id string, to int)
	page     *Page
	press    *barItemView
	from     *barView
	start    point
	ghost    id
	target   *barView
	dragging bool
}

var barsByView sync.Map

func barOf(view id) (*layoutBars, *barView) {
	v, ok := barsByView.Load(view)
	if !ok {
		return nil, nil
	}
	b := v.(*barView)
	g, _ := barsByView.Load(barKey(b))
	group, _ := g.(*layoutBars)
	return group, b
}

type groupKey struct{ bar *barView }

func barKey(b *barView) groupKey { return groupKey{b} }

func (l *layoutBars) forget() {
	for _, b := range l.bars {
		barsByView.Delete(b.view)
		barsByView.Delete(barKey(b))
	}
}

var layoutBarClass = sync.OnceValue(func() objc.Class {
	handle := func(fn func(l *layoutBars, b *barView, event id)) func(id, objc.SEL, id) {
		return func(self id, _ objc.SEL, event id) {
			if l, b := barOf(self); l != nil {
				fn(l, b, event)
			}
		}
	}
	cls, err := objc.RegisterClass("UMLayoutBar", objc.GetClass("NSView"), nil, nil, []objc.MethodDef{
		{Cmd: sel("mouseDown:"), Fn: handle((*layoutBars).mouseDown)},
		{Cmd: sel("mouseDragged:"), Fn: handle((*layoutBars).mouseDragged)},
		{Cmd: sel("mouseUp:"), Fn: handle((*layoutBars).mouseUp)},
		{Cmd: sel("rightMouseDown:"), Fn: handle((*layoutBars).rightMouseDown)},
		{Cmd: sel("acceptsFirstMouse:"), Fn: func(_ id, _ objc.SEL, _ id) bool { return true }},
	})
	if err != nil {
		panic("macos: register layout bar: " + err.Error())
	}
	return cls
})

func inside(view id, windowPoint point) bool {
	p := objc.Send[point](view, sel("convertPoint:fromView:"), windowPoint, id(0))
	b := objc.Send[rect](view, sel("bounds"))
	return p.X >= b.X && p.X <= b.X+b.W && p.Y >= b.Y && p.Y <= b.Y+b.H
}

func (b *barView) itemAt(windowPoint point) *barItemView {
	for i := range b.items {
		if inside(b.items[i].view, windowPoint) {
			return &b.items[i]
		}
	}
	return nil
}

func (l *layoutBars) barAt(windowPoint point) *barView {
	for _, b := range l.bars {
		if inside(b.view, windowPoint) {
			return b
		}
	}
	return nil
}

func location(event id) point {
	return objc.Send[point](event, sel("locationInWindow"))
}

func (l *layoutBars) mouseDown(b *barView, event id) {
	withPool(func() {
		l.start = location(event)
		l.from = b
		l.press = b.itemAt(l.start)
		l.dragging = false
	})
}

func (l *layoutBars) mouseDragged(_ *barView, event id) {
	if l.press == nil {
		return
	}
	withPool(func() {
		at := location(event)
		if !l.dragging {
			if math.Hypot(at.X-l.start.X, at.Y-l.start.Y) < dragThreshold {
				return
			}
			l.beginDrag()
		}
		l.moveGhost(at)
		t := l.barAt(at)
		if t == l.from {
			t = nil
		}
		l.setTarget(t)
	})
}

func (l *layoutBars) mouseUp(_ *barView, _ id) {
	press, from := l.press, l.from
	l.press = nil
	if press == nil {
		return
	}
	if !l.dragging {
		withPool(func() { l.showMenu(from, press) })
		return
	}
	var to *barView
	withPool(func() {
		to = l.target
		l.endDrag(press)
	})
	if to != nil && to != from {
		l.onMove(press.item.ID, to.index)
	}
}

func (l *layoutBars) rightMouseDown(b *barView, event id) {
	withPool(func() {
		if item := b.itemAt(location(event)); item != nil {
			l.showMenu(b, item)
		}
	})
}

func (l *layoutBars) beginDrag() {
	l.dragging = true
	l.press.view.Send(sel("setAlphaValue:"), 0.3)
	content := l.press.view.Send(sel("window")).Send(sel("contentView"))
	ghost := class("NSImageView").Send(sel("imageViewWithImage:"), l.press.view.Send(sel("image")))
	ghost.Send(sel("setFrame:"), rect{W: 26, H: 26})
	ghost.Send(sel("setWantsLayer:"), true)
	ghost.Send(sel("setAlphaValue:"), 0.9)
	content.Send(sel("addSubview:"), ghost)
	l.ghost = ghost
}

func (l *layoutBars) moveGhost(windowPoint point) {
	if l.ghost == 0 {
		return
	}
	content := l.ghost.Send(sel("superview"))
	p := objc.Send[point](content, sel("convertPoint:fromView:"), windowPoint, id(0))
	l.ghost.Send(sel("setFrameOrigin:"), point{p.X - 13, p.Y - 13})
}

func (l *layoutBars) endDrag(press *barItemView) {
	press.view.Send(sel("setAlphaValue:"), 1.0)
	if l.ghost != 0 {
		l.ghost.Send(sel("removeFromSuperview"))
		l.ghost = 0
	}
	l.setTarget(nil)
	l.dragging = false
}

func setOutline(b *barView, on bool) {
	layer := b.view.Send(sel("layer"))
	if on {
		layer.Send(sel("setBorderWidth:"), 2.0)
		layer.Send(sel("setBorderColor:"), nsColor("controlAccentColor").Send(sel("CGColor")))
		return
	}
	layer.Send(sel("setBorderWidth:"), 0.5)
	layer.Send(sel("setBorderColor:"), class("NSColor").Send(sel("colorWithWhite:alpha:"), 1.0, 0.25).Send(sel("CGColor")))
}

func (l *layoutBars) setTarget(t *barView) {
	if l.target == t {
		return
	}
	if l.target != nil {
		setOutline(l.target, false)
	}
	if t != nil {
		setOutline(t, true)
	}
	l.target = t
}

func (l *layoutBars) showMenu(from *barView, item *barItemView) {
	menu := class("NSMenu").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
	menu.Send(sel("setAutoenablesItems:"), false)
	title := class("NSMenuItem").Send(sel("alloc")).Send(sel("initWithTitle:action:keyEquivalent:"), nsString(item.item.Name), objc.SEL(0), nsString("")).Send(sel("autorelease"))
	title.Send(sel("setEnabled:"), false)
	menu.Send(sel("addItem:"), title)
	menu.Send(sel("addItem:"), class("NSMenuItem").Send(sel("separatorItem")))
	for i, spec := range l.specs {
		mi := class("NSMenuItem").Send(sel("alloc")).Send(sel("initWithTitle:action:keyEquivalent:"), nsString(spec.Move), objc.SEL(0), nsString("")).Send(sel("autorelease"))
		if i == from.index {
			mi.Send(sel("setState:"), controlStateOn)
		} else {
			to, id := i, item.item.ID
			l.page.bind(mi, func() { l.onMove(id, to) })
		}
		menu.Send(sel("addItem:"), mi)
	}
	h := objc.Send[rect](item.view, sel("bounds")).H
	menu.Send(sel("popUpMenuPositioningItem:atLocation:inView:"), id(0), point{0, h + 4}, item.view)
}

func whiteSymbol(name string, pointSize float64) id {
	img := symbol(name, pointSize)
	if img == 0 {
		return 0
	}
	white := class("NSColor").Send(sel("whiteColor"))
	cfg := class("NSImageSymbolConfiguration").Send(sel("configurationWithHierarchicalColor:"), white)
	return img.Send(sel("imageWithSymbolConfiguration:"), cfg)
}

func barItemImage(it BarItem) (img id, w, h float64) {
	if it.Symbol != "" {
		if img = whiteSymbol(it.Symbol, 14); img != 0 {
			return img, barItemWidth, barIconSize
		}
	}
	if img = imageFromPNG(it.Snapshot); img != 0 {
		sz := objc.Send[size](img, sel("size"))
		if sz.W > 0 && sz.H > 0 && sz.H <= barHeight {
			return img, sz.W, sz.H
		}
	}
	if img = imageFromPNG(it.Icon); img == 0 {
		img = class("NSImage").Send(sel("imageNamed:"), nsString("NSApplicationIcon"))
	}
	return img, barItemWidth, barIconSize
}

func backdropImage(png []byte) id {
	img := imageFromPNG(png)
	if img == 0 {
		return 0
	}
	return img.Send(sel("CGImageForProposedRect:context:hints:"), (*rect)(nil), id(0), id(0))
}

// LayoutBars draws bars, one per section, over backdrop, a PNG of the top
// of the desktop picture. Dragging an icon onto another bar, or picking a
// bar's Move entry from the menu an icon opens, calls onMove with the
// app's ID and the index of the bar. onMove runs inside the event, so it
// should defer rebuilding the page.
func (p *Page) LayoutBars(bars []LayoutBar, backdrop []byte, onMove func(id string, to int)) View {
	group := &layoutBars{specs: bars, onMove: onMove, page: p}
	p.bars = append(p.bars, group)
	var v View
	withPool(func() {
		cg := backdropImage(backdrop)
		var rows []View
		for i, spec := range bars {
			title := stack(stackHorizontal, 6, []View{p.Label(spec.Title, TextCaption), p.Label(spec.Count, TextCaptionSecondary)}, edgeInsets{Left: 2})
			rows = append(rows, adopt(title))
			bar := id(layoutBarClass()).Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
			bar.Send(sel("setWantsLayer:"), true)
			layer := bar.Send(sel("layer"))
			layer.Send(sel("setCornerRadius:"), 10.0)
			layer.Send(sel("setMasksToBounds:"), true)
			if cg != 0 {
				layer.Send(sel("setContents:"), cg)
				layer.Send(sel("setContentsGravity:"), nsString("resizeAspectFill"))
			} else {
				layer.Send(sel("setBackgroundColor:"), nsColor("systemIndigoColor").Send(sel("CGColor")))
			}
			bv := &barView{view: bar, index: i}
			setOutline(bv, false)
			inner := class("NSStackView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
			noAutoresize(inner)
			inner.Send(sel("setOrientation:"), stackHorizontal)
			inner.Send(sel("setSpacing:"), 4.0)
			inner.Send(sel("setEdgeInsets:"), edgeInsets{Left: 12, Right: 8})
			if len(spec.Items) == 0 {
				hint := class("NSTextField").Send(sel("labelWithString:"), nsString(spec.Hint))
				hint.Send(sel("setFont:"), font(12, 0))
				hint.Send(sel("setTextColor:"), class("NSColor").Send(sel("colorWithWhite:alpha:"), 1.0, 0.8))
				inner.Send(sel("addView:inGravity:"), hint, gravityLeading)
			}
			for _, it := range spec.Items {
				img, w, h := barItemImage(it)
				iv := noAutoresize(class("NSImageView").Send(sel("imageViewWithImage:"), img))
				iv.Send(sel("setImageScaling:"), 3)
				iv.Send(sel("setToolTip:"), nsString(it.Name))
				fixed(iv, "widthAnchor", w)
				fixed(iv, "heightAnchor", h)
				inner.Send(sel("addView:inGravity:"), iv, gravityTrailing)
				bv.items = append(bv.items, barItemView{view: iv, item: it})
			}
			bar.Send(sel("addSubview:"), inner)
			pinEdges(inner, bar, edgeInsets{})
			barV := adopt(bar)
			fixed(bar, "heightAnchor", barHeight)
			barV.fill = true
			rows = append(rows, barV)
			if i < len(bars)-1 {
				rows = append(rows, p.Space(8))
			}
			group.bars = append(group.bars, bv)
			barsByView.Store(bar, bv)
			barsByView.Store(barKey(bv), group)
		}
		v = adopt(stack(stackVertical, 6, rows, edgeInsets{}))
		v.fill = true
	})
	return v
}
