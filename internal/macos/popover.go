package macos

import (
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"
)

const eventMaskMouseDowns = 1<<1 | 1<<3 | 1<<25

const (
	popoverBehaviorTransient = 1
	rectEdgeMinY             = 1
	popoverWidth             = 280.0
	popoverInset             = 6.0
	menuRowInset             = 8.0
	menuRowHeight            = 24.0
	levelTrackHeight         = 6.0
	levelHeight              = 12.0
	modifierFlagCommand      = 1 << 20
	trackingEnteredExited    = 0x01
	trackingActiveAlways     = 0x80
	trackingInVisibleRect    = 0x200
	reopenGuard              = 300 * time.Millisecond
)

// Popover is a panel that opens under a status item, as Control Center's
// do, and closes when the user clicks elsewhere.
type Popover struct {
	id       id
	page     *Page
	monitor  id
	outside  id
	blocks   []objc.Block
	keys     map[string]func()
	closedAt time.Time
}

var popovers sync.Map

var popoverDelegate = sync.OnceValue(func() objc.Class {
	cls, err := objc.RegisterClass("UMPopoverDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: sel("popoverDidClose:"),
		Fn: func(_ id, _ objc.SEL, note id) {
			if p, ok := popovers.Load(note.Send(sel("object"))); ok {
				p.(*Popover).closed()
			}
		},
	}})
	if err != nil {
		panic("macos: register popover delegate: " + err.Error())
	}
	return cls
})

// NewPopover makes a closed popover.
func NewPopover() *Popover {
	p := &Popover{}
	withPool(func() {
		p.id = class("NSPopover").Send(sel("alloc")).Send(sel("init"))
		p.id.Send(sel("setBehavior:"), popoverBehaviorTransient)
		p.id.Send(sel("setAnimates:"), true)
		p.id.Send(sel("setDelegate:"), id(popoverDelegate()).Send(sel("new")))
		popovers.Store(p.id, p)
	})
	return p
}

// Shown reports whether the popover is open.
func (p *Popover) Shown() bool {
	var on bool
	withPool(func() { on = sendBool(p.id, "isShown") })
	return on
}

// JustClosed reports whether the popover closed a moment ago, as it does
// when a click on its status item lands while it is open.
func (p *Popover) JustClosed() bool {
	return time.Since(p.closedAt) < reopenGuard
}

// Show puts root, made by page, in the popover and opens it under item,
// or swaps it in if the popover is open. root reaches nearly to the
// popover's sides, as menu rows do; other content goes in Indented. keys maps a key typed with
// Command, such as ",", to what it does while the popover is open.
func (p *Popover) Show(item *StatusItem, page *Page, root View, keys map[string]func()) {
	withPool(func() {
		if p.page != nil {
			p.page.release()
		}
		p.page, p.keys = page, keys
		container := class("NSView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		container.Send(sel("addSubview:"), root.id)
		root.id.Send(sel("release"))
		noAutoresize(root.id)
		pinEdges(root.id, container, edgeInsets{Top: 14, Left: popoverInset, Bottom: popoverInset, Right: popoverInset})
		vc := viewController(container)
		fixed(container, "widthAnchor", popoverWidth)
		container.Send(sel("layoutSubtreeIfNeeded"))
		fit := objc.Send[size](container, sel("fittingSize"))
		p.id.Send(sel("setContentViewController:"), vc)
		p.id.Send(sel("setContentSize:"), size{popoverWidth, fit.H})
		if sendBool(p.id, "isShown") {
			return
		}
		class("NSApplication").Send(sel("sharedApplication")).Send(sel("activateIgnoringOtherApps:"), true)
		button := item.id.Send(sel("button"))
		p.id.Send(sel("showRelativeToRect:ofView:preferredEdge:"), objc.Send[rect](button, sel("bounds")), button, rectEdgeMinY)
		p.watchKeys()
		p.closeOnClicksElsewhere()
	})
}

func (p *Popover) watchKeys() {
	block := objc.NewBlock(func(_ objc.Block, event id) id {
		if objc.Send[uint](event, sel("modifierFlags"))&modifierFlagCommand == 0 {
			return event
		}
		fn := p.keys[goString(event.Send(sel("charactersIgnoringModifiers")))]
		if fn == nil {
			return event
		}
		fn()
		return 0
	})
	p.blocks = append(p.blocks, block)
	p.monitor = class("NSEvent").Send(sel("addLocalMonitorForEventsMatchingMask:handler:"), uint64(eventMaskKeyDown), block)
	p.monitor.Send(sel("retain"))
}

func (p *Popover) closeOnClicksElsewhere() {
	block := objc.NewBlock(func(_ objc.Block, _ id) { p.id.Send(sel("performClose:"), id(0)) })
	p.blocks = append(p.blocks, block)
	p.outside = class("NSEvent").Send(sel("addGlobalMonitorForEventsMatchingMask:handler:"), uint64(eventMaskMouseDowns), block)
	p.outside.Send(sel("retain"))
}

// Close closes the popover.
func (p *Popover) Close() {
	withPool(func() { p.id.Send(sel("performClose:"), id(0)) })
}

func (p *Popover) closed() {
	p.closedAt = time.Now()
	for _, m := range []*id{&p.monitor, &p.outside} {
		if *m != 0 {
			class("NSEvent").Send(sel("removeMonitor:"), *m)
			(*m).Send(sel("release"))
			*m = 0
		}
	}
	for _, b := range p.blocks {
		b.Release()
	}
	p.blocks = nil
	if p.page != nil {
		p.page.release()
		p.page = nil
	}
	p.id.Send(sel("setContentViewController:"), id(0))
}

// Separator is a thin line across the stack it is put in.
func (p *Page) Separator() View {
	var v View
	withPool(func() {
		sep := class("NSBox").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		sep.Send(sel("setBoxType:"), boxSeparator)
		v = adopt(sep).Fill()
	})
	return v
}

// Line puts leading on the left and trailing on the right of a full-width
// row.
func (p *Page) Line(leading, trailing View) View {
	var v View
	withPool(func() {
		row := class("NSStackView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		noAutoresize(row)
		row.Send(sel("setOrientation:"), stackHorizontal)
		row.Send(sel("setAlignment:"), attributeCenterY)
		row.Send(sel("addView:inGravity:"), leading.id, gravityLeading)
		row.Send(sel("addView:inGravity:"), trailing.id, gravityTrailing)
		leading.id.Send(sel("release"))
		trailing.id.Send(sel("release"))
		v = adopt(row).Fill()
	})
	return v
}

func namedCGColor(name string) id {
	return nsColor(name).Send(sel("CGColor"))
}

// Level is a bar width points wide filled to fraction, from 0 to 1, in the
// NSColor tint names, with a mark at marker unless marker is 0 or 1 or
// more.
func (p *Page) Level(width, fraction, marker float64, tint string) View {
	var v View
	withPool(func() {
		view := class("NSView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		view.Send(sel("setWantsLayer:"), true)
		layer := view.Send(sel("layer"))
		top := (levelHeight - levelTrackHeight) / 2
		track := class("CALayer").Send(sel("layer"))
		track.Send(sel("setFrame:"), rect{Y: top, W: width, H: levelTrackHeight})
		track.Send(sel("setCornerRadius:"), levelTrackHeight/2)
		track.Send(sel("setMasksToBounds:"), true)
		track.Send(sel("setBackgroundColor:"), namedCGColor("quaternaryLabelColor"))
		fill := class("CALayer").Send(sel("layer"))
		fill.Send(sel("setFrame:"), rect{W: width * min(max(fraction, 0), 1), H: levelTrackHeight})
		fill.Send(sel("setBackgroundColor:"), namedCGColor(tint))
		track.Send(sel("addSublayer:"), fill)
		layer.Send(sel("addSublayer:"), track)
		if marker > 0 && marker < 1 {
			mark := class("CALayer").Send(sel("layer"))
			mark.Send(sel("setFrame:"), rect{X: width*marker - 1, W: 2, H: levelHeight})
			mark.Send(sel("setCornerRadius:"), 1.0)
			mark.Send(sel("setBackgroundColor:"), namedCGColor("labelColor"))
			layer.Send(sel("addSublayer:"), mark)
		}
		v = adopt(view)
		fixed(view, "widthAnchor", width)
		fixed(view, "heightAnchor", levelHeight)
	})
	return v
}

type menuRow struct {
	view    id
	labels  []id
	colors  []id
	pressed func()
}

var menuRows sync.Map

var menuRowClass = sync.OnceValue(func() objc.Class {
	handle := func(fn func(*menuRow)) func(id, objc.SEL, id) {
		return func(self id, _ objc.SEL, _ id) {
			if r, ok := menuRows.Load(self); ok {
				fn(r.(*menuRow))
			}
		}
	}
	cls, err := objc.RegisterClass("UMMenuRow", objc.GetClass("NSView"), nil, nil, []objc.MethodDef{
		{Cmd: sel("mouseEntered:"), Fn: handle(func(r *menuRow) { r.highlight(true) })},
		{Cmd: sel("mouseExited:"), Fn: handle(func(r *menuRow) { r.highlight(false) })},
		{Cmd: sel("mouseDown:"), Fn: handle(func(*menuRow) {})},
		{Cmd: sel("mouseUp:"), Fn: handle(func(r *menuRow) {
			r.highlight(false)
			r.pressed()
		})},
		{Cmd: sel("acceptsFirstMouse:"), Fn: func(_ id, _ objc.SEL, _ id) bool { return true }},
	})
	if err != nil {
		panic("macos: register menu row: " + err.Error())
	}
	return cls
})

func (r *menuRow) highlight(on bool) {
	withPool(func() {
		layer := r.view.Send(sel("layer"))
		if on {
			layer.Send(sel("setBackgroundColor:"), namedCGColor("selectedContentBackgroundColor"))
		} else {
			layer.Send(sel("setBackgroundColor:"), id(0))
		}
		for i, l := range r.labels {
			if on {
				l.Send(sel("setTextColor:"), nsColor("alternateSelectedControlTextColor"))
			} else {
				l.Send(sel("setTextColor:"), r.colors[i])
			}
		}
	})
}

// MenuRow is a row that looks and acts like a menu item: it highlights
// under the pointer and runs pressed when clicked. shortcut is shown on
// the right, such as "⌘Q".
func (p *Page) MenuRow(title, shortcut string, pressed func()) View {
	var v View
	withPool(func() {
		view := id(menuRowClass()).Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		view.Send(sel("setWantsLayer:"), true)
		view.Send(sel("layer")).Send(sel("setCornerRadius:"), 6.0)
		r := &menuRow{view: view, pressed: pressed}
		inner := class("NSStackView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		noAutoresize(inner)
		inner.Send(sel("setOrientation:"), stackHorizontal)
		inner.Send(sel("setEdgeInsets:"), edgeInsets{Left: menuRowInset, Right: menuRowInset})
		add := func(text, color string, gravity int) {
			l := class("NSTextField").Send(sel("labelWithString:"), nsString(text))
			l.Send(sel("setFont:"), font(13, 0))
			l.Send(sel("setTextColor:"), nsColor(color))
			inner.Send(sel("addView:inGravity:"), l, gravity)
			r.labels = append(r.labels, l)
			r.colors = append(r.colors, nsColor(color))
		}
		add(title, "labelColor", gravityLeading)
		if shortcut != "" {
			add(shortcut, "secondaryLabelColor", gravityTrailing)
		}
		view.Send(sel("addSubview:"), inner)
		pinEdges(inner, view, edgeInsets{})
		area := class("NSTrackingArea").Send(sel("alloc")).Send(sel("initWithRect:options:owner:userInfo:"),
			rect{}, uint(trackingEnteredExited|trackingActiveAlways|trackingInVisibleRect), view, id(0)).Send(sel("autorelease"))
		view.Send(sel("addTrackingArea:"), area)
		menuRows.Store(view, r)
		p.rows = append(p.rows, view)
		v = adopt(view).Fill()
		fixed(view, "heightAnchor", menuRowHeight)
	})
	return v
}

// Indented is views stacked with the room on each side that puts their
// text in line with a MenuRow's title in a popover.
func (p *Page) Indented(spacing float64, views ...View) View {
	var v View
	withPool(func() {
		v = adopt(stack(stackVertical, spacing, views, edgeInsets{Left: menuRowInset, Right: menuRowInset}))
		v.fill = true
	})
	return v
}
