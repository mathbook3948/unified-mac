package macos

import (
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"
)

const (
	hiddenBarInset   = 3.0
	hiddenBarGap     = 4.0
	hiddenBarRadius  = 9.0
	hiddenItemHeight = 24.0
	hiddenItemRadius = 5.0
	menuMaterial     = 5
	effectActive     = 1
	behindWindow     = 0
	hiddenBarReopen  = 300 * time.Millisecond
)

// HiddenBar shows hidden menu bar items in a strip of their own under the
// menu bar, drawn as they look there, as Thaw's bar does. Clicking one
// closes the strip and runs what Show was given for it.
type HiddenBar struct {
	panel    id
	spent    id
	items    []*hiddenBarItem
	monitors []id
	blocks   []objc.Block
	closedAt time.Time
}

type hiddenBarItem struct {
	view    id
	pressed func()
}

var hiddenBarItems sync.Map

var hiddenBarItemClass = sync.OnceValue(func() objc.Class {
	handle := func(fn func(*hiddenBarItem)) func(id, objc.SEL, id) {
		return func(self id, _ objc.SEL, _ id) {
			if it, ok := hiddenBarItems.Load(self); ok {
				fn(it.(*hiddenBarItem))
			}
		}
	}
	cls, err := objc.RegisterClass("UMHiddenBarItem", objc.GetClass("NSView"), nil, nil, []objc.MethodDef{
		{Cmd: sel("mouseEntered:"), Fn: handle(func(it *hiddenBarItem) { it.highlight(true) })},
		{Cmd: sel("mouseExited:"), Fn: handle(func(it *hiddenBarItem) { it.highlight(false) })},
		{Cmd: sel("mouseDown:"), Fn: handle(func(*hiddenBarItem) {})},
		{Cmd: sel("mouseUp:"), Fn: handle(func(it *hiddenBarItem) { it.pressed() })},
		{Cmd: sel("acceptsFirstMouse:"), Fn: func(_ id, _ objc.SEL, _ id) bool { return true }},
	})
	if err != nil {
		panic("macos: register hidden bar item: " + err.Error())
	}
	return cls
})

func (it *hiddenBarItem) highlight(on bool) {
	withPool(func() {
		var c id
		if on {
			c = class("NSColor").Send(sel("colorWithWhite:alpha:"), 1.0, 0.2).Send(sel("CGColor"))
		}
		it.view.Send(sel("layer")).Send(sel("setBackgroundColor:"), c)
	})
}

// Shown reports whether the strip is on screen.
func (h *HiddenBar) Shown() bool { return h.panel != 0 }

// JustClosed reports whether the strip closed a moment ago, as it does
// when the click that would toggle it lands outside it.
func (h *HiddenBar) JustClosed() bool { return time.Since(h.closedAt) < hiddenBarReopen }

// ShowAtMouse opens the strip with items under the menu bar of the screen
// the mouse is on, centered on the mouse. pressed runs with the index of
// the item clicked.
func (h *HiddenBar) ShowAtMouse(items []BarItem, pressed func(i int)) {
	h.Close()
	if len(items) == 0 {
		return
	}
	withPool(func() {
		row := class("NSStackView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		noAutoresize(row)
		row.Send(sel("setOrientation:"), stackHorizontal)
		row.Send(sel("setSpacing:"), 0.0)
		row.Send(sel("setEdgeInsets:"), edgeInsets{Top: hiddenBarInset, Left: hiddenBarInset, Bottom: hiddenBarInset, Right: hiddenBarInset})
		for i, it := range items {
			view := h.item(it, func() {
				h.Close()
				pressed(i)
			})
			row.Send(sel("addArrangedSubview:"), view)
		}
		row.Send(sel("layoutSubtreeIfNeeded"))
		fit := objc.Send[size](row, sel("fittingSize"))
		frame := hiddenBarFrame(fit)

		h.panel = class("NSPanel").Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"), frame, uint(windowStyleBorderless|windowStyleNonactivating), uint(backingBuffered), false)
		h.panel.Send(sel("setReleasedWhenClosed:"), false)
		h.panel.Send(sel("setOpaque:"), false)
		h.panel.Send(sel("setBackgroundColor:"), class("NSColor").Send(sel("clearColor")))
		h.panel.Send(sel("setHasShadow:"), true)
		h.panel.Send(sel("setHidesOnDeactivate:"), false)
		h.panel.Send(sel("setLevel:"), PopUpMenuLevel)
		h.panel.Send(sel("setCollectionBehavior:"), uint(joinAllSpaces|ignoresCycle|fullScreenNone))
		h.panel.Send(sel("setAppearance:"), class("NSAppearance").Send(sel("appearanceNamed:"), nsString("NSAppearanceNameDarkAqua")))

		effect := class("NSVisualEffectView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		effect.Send(sel("setMaterial:"), menuMaterial)
		effect.Send(sel("setBlendingMode:"), behindWindow)
		effect.Send(sel("setState:"), effectActive)
		effect.Send(sel("setWantsLayer:"), true)
		effect.Send(sel("layer")).Send(sel("setCornerRadius:"), hiddenBarRadius)
		effect.Send(sel("layer")).Send(sel("setMasksToBounds:"), true)
		h.panel.Send(sel("setContentView:"), effect)
		effect.Send(sel("addSubview:"), row)
		pinEdges(row, effect, edgeInsets{})
		h.panel.Send(sel("orderFrontRegardless"))
		h.watchClicks()
	})
}

func (h *HiddenBar) item(it BarItem, pressed func()) id {
	img, w, ih := barItemImage(it)
	view := id(hiddenBarItemClass()).Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
	noAutoresize(view)
	view.Send(sel("setWantsLayer:"), true)
	view.Send(sel("layer")).Send(sel("setCornerRadius:"), hiddenItemRadius)
	iv := class("NSImageView").Send(sel("imageViewWithImage:"), img)
	noAutoresize(iv)
	iv.Send(sel("setImageScaling:"), 0)
	view.Send(sel("addSubview:"), iv)
	fixed(iv, "widthAnchor", w)
	fixed(iv, "heightAnchor", ih)
	iv.Send(sel("centerXAnchor")).Send(sel("constraintEqualToAnchor:"), view.Send(sel("centerXAnchor"))).Send(sel("setActive:"), true)
	iv.Send(sel("centerYAnchor")).Send(sel("constraintEqualToAnchor:"), view.Send(sel("centerYAnchor"))).Send(sel("setActive:"), true)
	fixed(view, "widthAnchor", w)
	fixed(view, "heightAnchor", hiddenItemHeight)
	area := class("NSTrackingArea").Send(sel("alloc")).Send(sel("initWithRect:options:owner:userInfo:"),
		rect{}, uint(trackingEnteredExited|trackingActiveAlways|trackingInVisibleRect), view, id(0)).Send(sel("autorelease"))
	view.Send(sel("addTrackingArea:"), area)
	bi := &hiddenBarItem{view: view, pressed: pressed}
	hiddenBarItems.Store(view, bi)
	h.items = append(h.items, bi)
	return view
}

func hiddenBarFrame(fit size) rect {
	mouse := objc.Send[point](class("NSEvent"), sel("mouseLocation"))
	screens := class("NSScreen").Send(sel("screens"))
	screen := class("NSScreen").Send(sel("mainScreen"))
	for i := range objc.Send[uint](screens, sel("count")) {
		s := screens.Send(sel("objectAtIndex:"), i)
		f := objc.Send[rect](s, sel("frame"))
		if mouse.X >= f.X && mouse.X < f.X+f.W && mouse.Y >= f.Y && mouse.Y <= f.Y+f.H {
			screen = s
			break
		}
	}
	sf := objc.Send[rect](screen, sel("frame"))
	vf := objc.Send[rect](screen, sel("visibleFrame"))
	top := vf.Y + vf.H
	if top >= sf.Y+sf.H {
		top = sf.Y + sf.H - objc.Send[float64](class("NSStatusBar").Send(sel("systemStatusBar")), sel("thickness"))
	}
	x := max(sf.X+hiddenBarGap, min(mouse.X-fit.W/2, sf.X+sf.W-fit.W-hiddenBarGap))
	return rect{X: x, Y: top - hiddenBarGap - fit.H, W: fit.W, H: fit.H}
}

func (h *HiddenBar) watchClicks() {
	outside := objc.NewBlock(func(_ objc.Block, _ id) { h.Close() })
	inApp := objc.NewBlock(func(_ objc.Block, event id) id {
		if event.Send(sel("window")) != h.panel {
			h.Close()
		}
		return event
	})
	h.blocks = []objc.Block{outside, inApp}
	h.monitors = []id{
		class("NSEvent").Send(sel("addGlobalMonitorForEventsMatchingMask:handler:"), uint64(eventMaskMouseDowns), outside),
		class("NSEvent").Send(sel("addLocalMonitorForEventsMatchingMask:handler:"), uint64(eventMaskMouseDowns), inApp),
	}
	for _, m := range h.monitors {
		m.Send(sel("retain"))
	}
}

// Close takes the strip off screen.
func (h *HiddenBar) Close() {
	if h.panel == 0 {
		return
	}
	withPool(func() {
		for _, m := range h.monitors {
			class("NSEvent").Send(sel("removeMonitor:"), m)
			m.Send(sel("release"))
		}
		h.monitors = nil
		for _, b := range h.blocks {
			b.Release()
		}
		h.blocks = nil
		for _, it := range h.items {
			hiddenBarItems.Delete(it.view)
		}
		h.items = nil
		h.panel.Send(sel("orderOut:"), id(0))
		if h.spent != 0 {
			h.spent.Send(sel("release"))
		}
		h.spent, h.panel = h.panel, 0
	})
	h.closedAt = time.Now()
}
