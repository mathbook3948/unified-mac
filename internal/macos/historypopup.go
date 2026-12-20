package macos

import (
	"strings"
	"sync"

	"github.com/ebitengine/purego/objc"
)

const (
	historyWidth        = 450.0
	historyMaxHeight    = 800.0
	historyRadius       = 10.0
	historyEdge         = 5.0
	historyTextInset    = 10.0
	historyRowHeight    = 22.0
	historyImageHeight  = 40.0
	historyImagePad     = 3.0
	historyRowRadius    = 5.0
	historyTitleFont    = 13.0
	historyMaterial     = 6
	historyTruncateTail = 4
	historyNoFocusRing  = 1
	historyGravityTop   = 1
	historyFlagsMask    = 1 << 12
	historyKeyDownType  = 10
	historyFillWidth    = 7
)

var historyKeyNames = map[uint16]string{126: "up", 125: "down", 36: "return", 76: "return", 53: "escape", 51: "delete"}

// HistoryRow is one row of a HistoryPopup: Title on one line, or Image, a
// PNG, in its place, with Shortcut on the right. ID tells rows apart
// between calls to SetRows.
type HistoryRow struct {
	ID       string
	Title    string
	Image    []byte
	Shortcut string
}

// Key is a key typed in a HistoryPopup. Name is "up", "down", "return",
// "escape", "delete" or the character the key types without modifiers.
type Key struct {
	Name string
	Modifiers
}

// HistoryPopup is the clipboard history as Maccy shows it: a search field
// over a list of rows and a footer of commands, at the mouse, gone when it
// loses focus. Typing goes to the search field; set the On fields before
// the first Show.
type HistoryPopup struct {
	OnSearch func(text string)
	OnKey    func(Key) bool
	OnPick   func(row int)
	OnHover  func(row int)
	OnOption func(down bool)
	OnClose  func()

	panel, search, scroll, list, footer id
	listHeight                          id
	rows                                []*historyRow
	cache                               map[string]*historyRow
	footerRows                          []*historyRow
	selected                            int
	monitor                             id
	monitorBlock                        objc.Block
}

type historyRow struct {
	view, title, shortcut id
	height                float64
	hover, pressed        func()
}

var historyRows sync.Map

var historyRowClass = sync.OnceValue(func() objc.Class {
	handle := func(fn func(*historyRow)) func(id, objc.SEL, id) {
		return func(self id, _ objc.SEL, _ id) {
			if r, ok := historyRows.Load(self); ok {
				fn(r.(*historyRow))
			}
		}
	}
	cls, err := objc.RegisterClass("UMHistoryRow", objc.GetClass("NSView"), nil, nil, []objc.MethodDef{
		{Cmd: sel("mouseEntered:"), Fn: handle(func(r *historyRow) { r.hover() })},
		{Cmd: sel("mouseDown:"), Fn: handle(func(*historyRow) {})},
		{Cmd: sel("mouseUp:"), Fn: handle(func(r *historyRow) { r.pressed() })},
		{Cmd: sel("acceptsFirstMouse:"), Fn: func(_ id, _ objc.SEL, _ id) bool { return true }},
	})
	if err != nil {
		panic("macos: register history row: " + err.Error())
	}
	return cls
})

var keyPanelClass = sync.OnceValue(func() objc.Class {
	cls, err := objc.RegisterClass("UMKeyPanel", objc.GetClass("NSPanel"), nil, nil, []objc.MethodDef{
		{Cmd: sel("canBecomeKeyWindow"), Fn: func(_ id, _ objc.SEL) bool { return true }},
		{Cmd: sel("canBecomeMainWindow"), Fn: func(_ id, _ objc.SEL) bool { return false }},
	})
	if err != nil {
		panic("macos: register key panel: " + err.Error())
	}
	return cls
})

func (r *historyRow) highlight(on bool) {
	var bg id
	text, key := nsColor("labelColor"), nsColor("secondaryLabelColor")
	if on {
		bg = historyCGColor("selectedContentBackgroundColor")
		text = nsColor("alternateSelectedControlTextColor")
		key = text
	}
	r.view.Send(sel("layer")).Send(sel("setBackgroundColor:"), bg)
	if r.title != 0 {
		r.title.Send(sel("setTextColor:"), text)
	}
	r.shortcut.Send(sel("setTextColor:"), key)
}

func historyCGColor(name string) id { return nsColor(name).Send(sel("CGColor")) }

func newHistoryRow(row HistoryRow, hover, pressed func()) *historyRow {
	view := id(historyRowClass()).Send(sel("alloc")).Send(sel("init"))
	noAutoresize(view)
	view.Send(sel("setWantsLayer:"), true)
	view.Send(sel("layer")).Send(sel("setCornerRadius:"), historyRowRadius)
	r := &historyRow{view: view, height: historyRowHeight, hover: hover, pressed: pressed}

	var lead id
	if img := imageFromPNG(row.Image); img != 0 {
		sz := objc.Send[size](img, sel("size"))
		h := min(historyImageHeight, sz.H)
		w := min(sz.W*h/max(sz.H, 1), historyWidth-4*historyTextInset)
		lead = noAutoresize(class("NSImageView").Send(sel("imageViewWithImage:"), img))
		lead.Send(sel("setImageScaling:"), 3)
		fixed(lead, "widthAnchor", w)
		fixed(lead, "heightAnchor", h)
		r.height = max(historyRowHeight, h+2*historyImagePad)
	} else {
		lead = noAutoresize(class("NSTextField").Send(sel("labelWithString:"), nsString(row.Title)))
		lead.Send(sel("setFont:"), font(historyTitleFont, 0))
		lead.Send(sel("setLineBreakMode:"), historyTruncateTail)
		lead.Send(sel("setMaximumNumberOfLines:"), 1)
		lead.Send(sel("setContentCompressionResistancePriority:forOrientation:"), float32(250), 0)
		r.title = lead
	}
	r.shortcut = noAutoresize(class("NSTextField").Send(sel("labelWithString:"), nsString(row.Shortcut)))
	r.shortcut.Send(sel("setFont:"), font(historyTitleFont, 0))
	r.shortcut.Send(sel("setContentCompressionResistancePriority:forOrientation:"), float32(1000), 0)
	view.Send(sel("addSubview:"), lead)
	view.Send(sel("addSubview:"), r.shortcut)
	equal(lead, "leadingAnchor", view, "leadingAnchor", historyEdge)
	equal(lead, "centerYAnchor", view, "centerYAnchor", 0)
	equal(r.shortcut, "trailingAnchor", view, "trailingAnchor", -historyEdge)
	equal(r.shortcut, "centerYAnchor", view, "centerYAnchor", 0)
	lead.Send(sel("trailingAnchor")).Send(sel("constraintLessThanOrEqualToAnchor:constant:"), r.shortcut.Send(sel("leadingAnchor")), -historyTextInset).Send(sel("setActive:"), true)
	fixed(view, "heightAnchor", r.height)
	area := class("NSTrackingArea").Send(sel("alloc")).Send(sel("initWithRect:options:owner:userInfo:"),
		rect{}, uint(trackingEnteredExited|trackingActiveAlways|trackingInVisibleRect), view, id(0)).Send(sel("autorelease"))
	view.Send(sel("addTrackingArea:"), area)
	historyRows.Store(view, r)
	r.highlight(false)
	return r
}

func (r *historyRow) release() {
	historyRows.Delete(r.view)
	r.view.Send(sel("release"))
}

func (p *HistoryPopup) build() {
	p.cache = map[string]*historyRow{}
	p.panel = id(keyPanelClass()).Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"),
		rect{W: historyWidth, H: 300}, uint(windowStyleBorderless|windowStyleNonactivating), uint(backingBuffered), false)
	p.panel.Send(sel("setReleasedWhenClosed:"), false)
	p.panel.Send(sel("setOpaque:"), false)
	p.panel.Send(sel("setBackgroundColor:"), class("NSColor").Send(sel("clearColor")))
	p.panel.Send(sel("setHasShadow:"), true)
	p.panel.Send(sel("setHidesOnDeactivate:"), false)
	p.panel.Send(sel("setLevel:"), windowLevelPopUpMenu)
	p.panel.Send(sel("setCollectionBehavior:"), uint(collectionMoveToActiveSpace|collectionFullScreenAuxiliary))

	effect := class("NSVisualEffectView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
	effect.Send(sel("setMaterial:"), historyMaterial)
	effect.Send(sel("setBlendingMode:"), 0)
	effect.Send(sel("setState:"), 1)
	effect.Send(sel("setWantsLayer:"), true)
	effect.Send(sel("layer")).Send(sel("setCornerRadius:"), historyRadius)
	effect.Send(sel("layer")).Send(sel("setMasksToBounds:"), true)
	p.panel.Send(sel("setContentView:"), effect)

	p.search = noAutoresize(class("NSSearchField").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease")))
	p.search.Send(sel("setPlaceholderString:"), nsString("검색"))
	p.search.Send(sel("setFont:"), font(historyTitleFont, 0))
	p.search.Send(sel("setFocusRingType:"), historyNoFocusRing)
	p.search.Send(sel("setSendsSearchStringImmediately:"), true)
	bindAction(p.search, func() {
		if p.OnSearch != nil {
			p.OnSearch(goString(p.search.Send(sel("stringValue"))))
		}
	})

	doc := noAutoresize(id(flippedView()).Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease")))
	p.list = noAutoresize(stack(stackVertical, 0, nil, edgeInsets{}))
	p.list.Send(sel("setAlignment:"), historyFillWidth)
	doc.Send(sel("addSubview:"), p.list)
	pinEdges(p.list, doc, edgeInsets{})
	p.scroll = noAutoresize(class("NSScrollView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease")))
	p.scroll.Send(sel("setDrawsBackground:"), false)
	p.scroll.Send(sel("setHasVerticalScroller:"), true)
	p.scroll.Send(sel("setAutohidesScrollers:"), true)
	p.scroll.Send(sel("setDocumentView:"), doc)
	clip := p.scroll.Send(sel("contentView"))
	equal(doc, "leadingAnchor", clip, "leadingAnchor", 0)
	equal(doc, "trailingAnchor", clip, "trailingAnchor", 0)
	equal(doc, "topAnchor", clip, "topAnchor", 0)
	p.listHeight = p.scroll.Send(sel("heightAnchor")).Send(sel("constraintEqualToConstant:"), historyRowHeight)
	p.listHeight.Send(sel("setActive:"), true)

	line := noAutoresize(class("NSBox").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease")))
	line.Send(sel("setBoxType:"), 2)
	p.footer = noAutoresize(stack(stackVertical, 0, nil, edgeInsets{}))
	p.footer.Send(sel("setAlignment:"), historyFillWidth)

	for _, v := range []id{p.search, p.scroll, line, p.footer} {
		effect.Send(sel("addSubview:"), v)
	}
	equal(p.search, "topAnchor", effect, "topAnchor", historyTextInset)
	equal(p.search, "leadingAnchor", effect, "leadingAnchor", historyTextInset)
	equal(p.search, "trailingAnchor", effect, "trailingAnchor", -historyTextInset)
	equal(p.scroll, "topAnchor", p.search, "bottomAnchor", historyEdge+2)
	equal(p.scroll, "leadingAnchor", effect, "leadingAnchor", historyEdge)
	equal(p.scroll, "trailingAnchor", effect, "trailingAnchor", -historyEdge)
	equal(line, "topAnchor", p.scroll, "bottomAnchor", historyEdge)
	equal(line, "leadingAnchor", effect, "leadingAnchor", historyTextInset)
	equal(line, "trailingAnchor", effect, "trailingAnchor", -historyTextInset)
	equal(p.footer, "topAnchor", line, "bottomAnchor", historyEdge)
	equal(p.footer, "leadingAnchor", effect, "leadingAnchor", historyEdge)
	equal(p.footer, "trailingAnchor", effect, "trailingAnchor", -historyEdge)
	equal(p.footer, "bottomAnchor", effect, "bottomAnchor", -historyEdge)
	fixed(effect, "widthAnchor", historyWidth)

	resignFns.Store(p.panel, func() { p.closed() })
	class("NSNotificationCenter").Send(sel("defaultCenter")).Send(
		sel("addObserver:selector:name:object:"),
		notificationTarget(), sel("resigned:"), nsString(windowDidResignKey), p.panel,
	)
}

// SetRows puts rows in the list, in order. complete says rows are every
// row there is, so rows kept for others can go.
func (p *HistoryPopup) SetRows(rows []HistoryRow, complete bool) {
	withPool(func() {
		if p.panel == 0 {
			p.build()
		}
		keep := map[string]bool{}
		views := class("NSMutableArray").Send(sel("array"))
		p.rows = p.rows[:0]
		total := 0.0
		for i, row := range rows {
			r, ok := p.cache[row.ID]
			if !ok {
				r = newHistoryRow(row, func() { p.hovered(i) }, func() { p.picked(i) })
				p.cache[row.ID] = r
			}
			r.hover, r.pressed = func() { p.hovered(i) }, func() { p.picked(i) }
			r.shortcut.Send(sel("setStringValue:"), nsString(row.Shortcut))
			r.highlight(false)
			keep[row.ID] = true
			views.Send(sel("addObject:"), r.view)
			p.rows = append(p.rows, r)
			total += r.height
		}
		if complete {
			for key, r := range p.cache {
				if !keep[key] {
					r.release()
					delete(p.cache, key)
				}
			}
		}
		p.list.Send(sel("setViews:inGravity:"), views, historyGravityTop)
		p.selected = -1
		p.fit(total)
	})
}

// SetFooter puts rows under the list. pressed runs with the row clicked.
func (p *HistoryPopup) SetFooter(rows []HistoryRow, pressed func(int)) {
	withPool(func() {
		if p.panel == 0 {
			p.build()
		}
		for _, r := range p.footerRows {
			r.release()
		}
		p.footerRows = nil
		views := class("NSMutableArray").Send(sel("array"))
		for i, row := range rows {
			var r *historyRow
			r = newHistoryRow(row, func() { p.hoverFooter(r) }, func() { pressed(i) })
			views.Send(sel("addObject:"), r.view)
			p.footerRows = append(p.footerRows, r)
		}
		p.footer.Send(sel("setViews:inGravity:"), views, historyGravityTop)
	})
}

func (p *HistoryPopup) fit(listHeight float64) {
	visible := screenAt(objc.Send[point](class("NSEvent"), sel("mouseLocation")))
	others := 2*historyTextInset + 22 + 4*historyEdge + 2 + float64(len(p.footerRows))*historyRowHeight + 2
	h := max(min(listHeight, min(historyMaxHeight, visible.H-20)-others), historyRowHeight)
	p.listHeight.Send(sel("setConstant:"), h)
	content := p.panel.Send(sel("contentView"))
	content.Send(sel("layoutSubtreeIfNeeded"))
	fit := objc.Send[size](content, sel("fittingSize"))
	frame := objc.Send[rect](p.panel, sel("frame"))
	top := frame.Y + frame.H
	p.panel.Send(sel("setFrame:display:"), rect{X: frame.X, Y: top - fit.H, W: historyWidth, H: fit.H}, true)
}

func (p *HistoryPopup) hovered(i int) {
	if p.OnHover != nil {
		p.OnHover(i)
	}
}

func (p *HistoryPopup) picked(i int) {
	if p.OnPick != nil {
		p.OnPick(i)
	}
}

func (p *HistoryPopup) hoverFooter(r *historyRow) {
	withPool(func() {
		p.highlightRow(-1)
		for _, f := range p.footerRows {
			f.highlight(f == r)
		}
	})
}

// Select highlights row i and scrolls it into view.
func (p *HistoryPopup) Select(i int) {
	withPool(func() {
		for _, f := range p.footerRows {
			f.highlight(false)
		}
		p.highlightRow(i)
		if i >= 0 && i < len(p.rows) {
			v := p.rows[i].view
			v.Send(sel("scrollRectToVisible:"), objc.Send[rect](v, sel("bounds")))
		}
	})
}

func (p *HistoryPopup) highlightRow(i int) {
	if p.selected >= 0 && p.selected < len(p.rows) {
		p.rows[p.selected].highlight(false)
	}
	p.selected = i
	if i >= 0 && i < len(p.rows) {
		p.rows[i].highlight(true)
	}
}

// SetFooterTitle changes the title of footer row i.
func (p *HistoryPopup) SetFooterTitle(i int, title, shortcut string) {
	withPool(func() {
		if i < len(p.footerRows) {
			p.footerRows[i].title.Send(sel("setStringValue:"), nsString(title))
			p.footerRows[i].shortcut.Send(sel("setStringValue:"), nsString(shortcut))
		}
	})
}

// ClearSearch empties the search field.
func (p *HistoryPopup) ClearSearch() {
	withPool(func() {
		if p.panel == 0 {
			p.build()
		}
		p.search.Send(sel("setStringValue:"), nsString(""))
	})
}

// ShowAtMouse opens the popup with its top-left corner at the mouse, moved
// in as needed to stay on the screen, and puts the cursor in the search
// field.
func (p *HistoryPopup) ShowAtMouse() {
	withPool(func() {
		if p.panel == 0 {
			p.build()
		}
		mouse := objc.Send[point](class("NSEvent"), sel("mouseLocation"))
		frame := objc.Send[rect](p.panel, sel("frame"))
		visible := screenAt(mouse)
		x := min(max(mouse.X, visible.X), visible.X+visible.W-frame.W)
		top := max(min(mouse.Y, visible.Y+visible.H), visible.Y+frame.H)
		p.panel.Send(sel("setFrameTopLeftPoint:"), point{x, top})
		p.panel.Send(sel("makeKeyAndOrderFront:"), id(0))
		p.panel.Send(sel("makeFirstResponder:"), p.search)
		p.watchKeys()
	})
}

// Shown reports whether the popup is open.
func (p *HistoryPopup) Shown() bool {
	var on bool
	withPool(func() { on = p.panel != 0 && sendBool(p.panel, "isVisible") })
	return on
}

func (p *HistoryPopup) watchKeys() {
	if p.monitor != 0 {
		return
	}
	block := objc.NewBlock(func(_ objc.Block, event id) id {
		if event.Send(sel("window")) != p.panel {
			return event
		}
		flags := objc.Send[uint](event, sel("modifierFlags"))
		mods := Modifiers{Shift: flags&eventFlagShift != 0, Option: flags&eventFlagOption != 0, Command: flags&eventFlagCmd != 0}
		if objc.Send[uint](event, sel("type")) != historyKeyDownType {
			if p.OnOption != nil {
				p.OnOption(mods.Option)
			}
			return event
		}
		if editor := p.panel.Send(sel("fieldEditor:forObject:"), false, p.search); editor != 0 && sendBool(editor, "hasMarkedText") {
			return event
		}
		name, ok := historyKeyNames[objc.Send[uint16](event, sel("keyCode"))]
		if !ok {
			name = strings.ToLower(goString(event.Send(sel("charactersIgnoringModifiers"))))
		}
		if p.OnKey != nil && p.OnKey(Key{Name: name, Modifiers: mods}) {
			return 0
		}
		if mods.Option && !mods.Command {
			return 0
		}
		return event
	})
	p.monitorBlock = block
	p.monitor = class("NSEvent").Send(sel("addLocalMonitorForEventsMatchingMask:handler:"), uint64(eventMaskKeyDown|historyFlagsMask), block)
	p.monitor.Send(sel("retain"))
}

// Close takes the popup off screen.
func (p *HistoryPopup) Close() {
	withPool(func() {
		if p.panel != 0 && sendBool(p.panel, "isVisible") {
			p.panel.Send(sel("orderOut:"), id(0))
		}
		p.stopWatching()
	})
}

func (p *HistoryPopup) stopWatching() {
	if p.monitor != 0 {
		class("NSEvent").Send(sel("removeMonitor:"), p.monitor)
		p.monitor.Send(sel("release"))
		p.monitor = 0
		p.monitorBlock.Release()
	}
}

func (p *HistoryPopup) closed() {
	p.Close()
	if p.OnClose != nil {
		p.OnClose()
	}
}
