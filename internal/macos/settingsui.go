package macos

import (
	"sync"

	"github.com/ebitengine/purego/objc"
)

const (
	controlStateOn            = 1
	windowTitled              = 1
	windowClosable            = 1 << 1
	windowMiniaturizable      = 1 << 2
	windowResizable           = 1 << 3
	windowFullSizeContentView = 1 << 15
	backingStoreBuffered      = 2
	stackHorizontal           = 0
	stackVertical             = 1
	attributeLeading          = 5
	attributeCenterY          = 10
	gravityLeading            = 1
	gravityTrailing           = 3
	tableStyleSourceList      = 3
	toolbarStyleUnified       = 3
	boxCustom                 = 4
	boxSeparator              = 2
	lineBreakByWordWrapping   = 0
	bezelRounded              = 1
	keyEquivalentReturn       = "\r"
	hugPriorityHigh           = 750
)

type edgeInsets struct{ Top, Left, Bottom, Right float64 }

// View is an AppKit view made by a Page, owned by whatever it is put into.
type View struct {
	id   id
	fill bool
}

// TextStyle is how a label looks.
type TextStyle int

// The label styles a settings page uses.
const (
	TextBody TextStyle = iota
	TextSecondary
	TextHeadline
	TextCaption
	TextCaptionSecondary
	TextFootnote
)

// Page builds the contents of one settings pane. Its controls stay live
// until the window shows another page.
type Page struct {
	tags      []int
	bars      []*layoutBars
	rows      []id
	recording func()
}

// NewPage starts an empty page.
func NewPage() *Page { return &Page{} }

func (p *Page) bind(control id, fn func()) {
	p.tags = append(p.tags, bindAction(control, fn))
}

func (p *Page) release() {
	if p.recording != nil {
		p.recording()
	}
	for _, t := range p.tags {
		unbindAction(t)
	}
	for _, b := range p.bars {
		b.forget()
	}
	for _, r := range p.rows {
		menuRows.Delete(r)
	}
}

func noAutoresize(v id) id {
	v.Send(sel("setTranslatesAutoresizingMaskIntoConstraints:"), false)
	return v
}

func activate(c id) {
	c.Send(sel("setActive:"), true)
}

func equal(a id, anchor string, b id, other string, constant float64) {
	activate(a.Send(sel(anchor)).Send(sel("constraintEqualToAnchor:constant:"), b.Send(sel(other)), constant))
}

func fixed(v id, anchor string, value float64) {
	activate(v.Send(sel(anchor)).Send(sel("constraintEqualToConstant:"), value))
}

func pinEdges(child, parent id, in edgeInsets) {
	equal(child, "leadingAnchor", parent, "leadingAnchor", in.Left)
	equal(child, "trailingAnchor", parent, "trailingAnchor", -in.Right)
	equal(child, "topAnchor", parent, "topAnchor", in.Top)
	equal(child, "bottomAnchor", parent, "bottomAnchor", -in.Bottom)
}

func font(size, weight float64) id {
	return class("NSFont").Send(sel("systemFontOfSize:weight:"), size, weight)
}

func nsColor(name string) id {
	return class("NSColor").Send(sel(name))
}

func symbol(name string, pointSize float64) id {
	img := class("NSImage").Send(sel("imageWithSystemSymbolName:accessibilityDescription:"), nsString(name), id(0))
	if img == 0 {
		return 0
	}
	cfg := class("NSImageSymbolConfiguration").Send(sel("configurationWithPointSize:weight:"), pointSize, 0.0)
	return img.Send(sel("imageWithSymbolConfiguration:"), cfg)
}

func imageFromPNG(data []byte) id {
	if len(data) == 0 {
		return 0
	}
	return class("NSImage").Send(sel("alloc")).Send(sel("initWithData:"), nsData(data)).Send(sel("autorelease"))
}

func adopt(v id) View {
	v.Send(sel("retain"))
	return View{id: noAutoresize(v)}
}

// SetOn turns a Switch on or off without running what it runs when clicked.
func (v View) SetOn(on bool) {
	state := 0
	if on {
		state = controlStateOn
	}
	withPool(func() { v.id.Send(sel("setState:"), state) })
}

// Fill makes v as wide as the stack it is put in.
func (v View) Fill() View {
	v.fill = true
	return v
}

// Label is a line of text, or wrapping text for TextFootnote.
func (p *Page) Label(text string, style TextStyle) View {
	var v View
	withPool(func() {
		var tf id
		if style == TextFootnote {
			tf = class("NSTextField").Send(sel("wrappingLabelWithString:"), nsString(text))
		} else {
			tf = class("NSTextField").Send(sel("labelWithString:"), nsString(text))
		}
		switch style {
		case TextBody:
			tf.Send(sel("setFont:"), font(13, 0))
		case TextSecondary:
			tf.Send(sel("setFont:"), font(13, 0))
			tf.Send(sel("setTextColor:"), nsColor("secondaryLabelColor"))
		case TextHeadline:
			tf.Send(sel("setFont:"), font(13, 0.4))
		case TextCaption:
			tf.Send(sel("setFont:"), font(11, 0.3))
		case TextCaptionSecondary:
			tf.Send(sel("setFont:"), font(11, 0))
			tf.Send(sel("setTextColor:"), nsColor("secondaryLabelColor"))
		case TextFootnote:
			tf.Send(sel("setFont:"), font(11, 0))
			tf.Send(sel("setTextColor:"), nsColor("secondaryLabelColor"))
		}
		v = adopt(tf)
		if style == TextFootnote {
			v.fill = true
		}
	})
	return v
}

// Symbol is an SF Symbol tinted with the given NSColor class method name,
// such as "systemOrangeColor".
func (p *Page) Symbol(name string, pointSize float64, tint string) View {
	var v View
	withPool(func() {
		iv := class("NSImageView").Send(sel("imageViewWithImage:"), symbol(name, pointSize))
		if tint != "" {
			iv.Send(sel("setContentTintColor:"), nsColor(tint))
		}
		v = adopt(iv)
	})
	return v
}

func stack(orientation int, spacing float64, views []View, in edgeInsets) id {
	s := class("NSStackView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
	noAutoresize(s)
	s.Send(sel("setOrientation:"), orientation)
	s.Send(sel("setSpacing:"), spacing)
	s.Send(sel("setEdgeInsets:"), in)
	if orientation == stackVertical {
		s.Send(sel("setAlignment:"), attributeLeading)
	} else {
		s.Send(sel("setAlignment:"), attributeCenterY)
		s.Send(sel("setHuggingPriority:forOrientation:"), float32(hugPriorityHigh), stackHorizontal)
	}
	for _, v := range views {
		s.Send(sel("addArrangedSubview:"), v.id)
		if v.fill && orientation == stackVertical {
			equal(v.id, "leadingAnchor", s, "leadingAnchor", in.Left)
			equal(v.id, "trailingAnchor", s, "trailingAnchor", -in.Right)
		}
		v.id.Send(sel("release"))
	}
	return s
}

// VStack puts views under each other, leading-aligned.
func (p *Page) VStack(spacing float64, views ...View) View {
	var v View
	withPool(func() { v = adopt(stack(stackVertical, spacing, views, edgeInsets{})) })
	return v
}

// HStack puts views side by side, centered vertically.
func (p *Page) HStack(spacing float64, views ...View) View {
	var v View
	withPool(func() { v = adopt(stack(stackHorizontal, spacing, views, edgeInsets{})) })
	return v
}

// Space is empty room of the given height.
func (p *Page) Space(height float64) View {
	var v View
	withPool(func() {
		s := class("NSView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		v = adopt(s)
		fixed(s, "heightAnchor", height)
		fixed(s, "widthAnchor", 1)
	})
	return v
}

// Group is a rounded box of rows with separators between them, as in
// System Settings.
func (p *Page) Group(rows ...View) View {
	var v View
	withPool(func() {
		box := class("NSBox").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		box.Send(sel("setBoxType:"), boxCustom)
		box.Send(sel("setTitlePosition:"), 0)
		box.Send(sel("setCornerRadius:"), 10.0)
		box.Send(sel("setBorderWidth:"), 0.5)
		box.Send(sel("setBorderColor:"), nsColor("separatorColor"))
		box.Send(sel("setFillColor:"), nsColor("quaternarySystemFillColor"))
		box.Send(sel("setContentViewMargins:"), point{})
		var views []View
		for i, r := range rows {
			if i > 0 {
				sep := class("NSBox").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
				sep.Send(sel("setBoxType:"), boxSeparator)
				views = append(views, adopt(sep).Fill())
			}
			r.fill = true
			views = append(views, r)
		}
		inner := stack(stackVertical, 0, views, edgeInsets{})
		content := box.Send(sel("contentView"))
		content.Send(sel("addSubview:"), inner)
		pinEdges(inner, content, edgeInsets{})
		v = adopt(box)
		v.fill = true
	})
	return v
}

// Row is one line of a Group: a title on the left and trailing on the
// right.
func (p *Page) Row(title string, trailing View) View {
	label := p.Label(title, TextBody)
	var v View
	withPool(func() {
		row := class("NSStackView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		noAutoresize(row)
		row.Send(sel("setOrientation:"), stackHorizontal)
		row.Send(sel("setAlignment:"), attributeCenterY)
		row.Send(sel("setEdgeInsets:"), edgeInsets{Top: 8, Left: 12, Bottom: 8, Right: 12})
		row.Send(sel("addView:inGravity:"), label.id, gravityLeading)
		row.Send(sel("addView:inGravity:"), trailing.id, gravityTrailing)
		label.id.Send(sel("release"))
		trailing.id.Send(sel("release"))
		activate(row.Send(sel("heightAnchor")).Send(sel("constraintGreaterThanOrEqualToConstant:"), 40.0))
		v = adopt(row)
	})
	return v
}

// Switch is an on/off switch.
func (p *Page) Switch(on bool, changed func(on bool)) View {
	var v View
	withPool(func() {
		sw := class("NSSwitch").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		sw.Send(sel("setControlSize:"), 1)
		if on {
			sw.Send(sel("setState:"), controlStateOn)
		}
		p.bind(sw, func() { changed(objc.Send[int](sw, sel("state")) == controlStateOn) })
		v = adopt(sw)
	})
	return v
}

// ColorWell picks a color, given and reported as red, green and blue from
// 0 to 1. changed runs as the color changes in the color panel.
func (p *Page) ColorWell(c RGBA, changed func(RGBA)) View {
	var v View
	withPool(func() {
		w := class("NSColorWell").Send(sel("colorWellWithStyle:"), 1)
		w.Send(sel("setColor:"), class("NSColor").Send(sel("colorWithSRGBRed:green:blue:alpha:"), c.R, c.G, c.B, 1.0))
		p.bind(w, func() {
			srgb := w.Send(sel("color")).Send(sel("colorUsingColorSpace:"), class("NSColorSpace").Send(sel("sRGBColorSpace")))
			if srgb == 0 {
				return
			}
			changed(RGBA{
				R: objc.Send[float64](srgb, sel("redComponent")),
				G: objc.Send[float64](srgb, sel("greenComponent")),
				B: objc.Send[float64](srgb, sel("blueComponent")),
				A: 1,
			})
		})
		v = adopt(w)
		fixed(w, "widthAnchor", colorWellWidth)
	})
	return v
}

// Slider picks a value from lo to hi. changed runs while it is dragged.
func (p *Page) Slider(value, lo, hi float64, changed func(float64)) View {
	var v View
	withPool(func() {
		sl := class("NSSlider").Send(sel("sliderWithValue:minValue:maxValue:target:action:"), value, lo, hi, id(0), objc.SEL(0))
		sl.Send(sel("setControlSize:"), 1)
		p.bind(sl, func() { changed(objc.Send[float64](sl, sel("doubleValue"))) })
		v = adopt(sl)
		fixed(sl, "widthAnchor", sliderWidth)
	})
	return v
}

// PopUp is a pop-up button choosing one of options.
func (p *Page) PopUp(options []string, selected int, changed func(index int)) View {
	var v View
	withPool(func() {
		b := class("NSPopUpButton").Send(sel("alloc")).Send(sel("initWithFrame:pullsDown:"), rect{}, false).Send(sel("autorelease"))
		for _, o := range options {
			b.Send(sel("addItemWithTitle:"), nsString(o))
		}
		b.Send(sel("selectItemAtIndex:"), selected)
		p.bind(b, func() { changed(objc.Send[int](b, sel("indexOfSelectedItem"))) })
		v = adopt(b)
	})
	return v
}

// Button is a push button. A prominent one is the default button.
func (p *Page) Button(title string, prominent bool, pressed func()) View {
	var v View
	withPool(func() {
		b := class("NSButton").Send(sel("buttonWithTitle:target:action:"), nsString(title), id(0), objc.SEL(0))
		b.Send(sel("setBezelStyle:"), bezelRounded)
		if prominent {
			b.Send(sel("setKeyEquivalent:"), nsString(keyEquivalentReturn))
		}
		p.bind(b, pressed)
		v = adopt(b)
	})
	return v
}

// SidebarPane is one entry of a settings window's sidebar.
type SidebarPane struct {
	Title    string
	Subtitle string
	Symbol   string
}

// SettingsWindow is a window with a sidebar of panes and a scrolling
// detail area, like System Settings.
type SettingsWindow struct {
	window   id
	table    id
	scroll   id
	panes    []SidebarPane
	selected int
	page     *Page
	onSelect func(int)
}

var sidebars sync.Map

var sidebarSource = sync.OnceValue(func() objc.Class {
	lookup := func(tv id) *SettingsWindow {
		w, _ := sidebars.Load(tv)
		s, _ := w.(*SettingsWindow)
		return s
	}
	cls, err := objc.RegisterClass("UMSettingsSidebar", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{
			Cmd: sel("numberOfRowsInTableView:"),
			Fn: func(_ id, _ objc.SEL, tv id) int {
				if w := lookup(tv); w != nil {
					return len(w.panes)
				}
				return 0
			},
		},
		{
			Cmd: sel("tableView:viewForTableColumn:row:"),
			Fn: func(_ id, _ objc.SEL, tv id, _ id, row int) id {
				w := lookup(tv)
				if w == nil || row < 0 || row >= len(w.panes) {
					return 0
				}
				return sidebarCell(w.panes[row])
			},
		},
		{
			Cmd: sel("tableViewSelectionDidChange:"),
			Fn: func(_ id, _ objc.SEL, note id) {
				w := lookup(note.Send(sel("object")))
				if w == nil {
					return
				}
				row := objc.Send[int](w.table, sel("selectedRow"))
				if row < 0 || row == w.selected {
					return
				}
				w.selected = row
				if w.onSelect != nil {
					w.onSelect(row)
				}
			},
		},
	})
	if err != nil {
		panic("macos: register sidebar: " + err.Error())
	}
	return cls
})

var flippedView = sync.OnceValue(func() objc.Class {
	cls, err := objc.RegisterClass("UMFlippedView", objc.GetClass("NSView"), nil, nil, []objc.MethodDef{{
		Cmd: sel("isFlipped"),
		Fn:  func(_ id, _ objc.SEL) bool { return true },
	}})
	if err != nil {
		panic("macos: register flipped view: " + err.Error())
	}
	return cls
})

func sidebarCell(pane SidebarPane) id {
	cell := class("NSTableCellView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
	icon := noAutoresize(class("NSImageView").Send(sel("imageViewWithImage:"), symbol(pane.Symbol, 14)))
	icon.Send(sel("setContentTintColor:"), nsColor("controlAccentColor"))
	text := noAutoresize(class("NSTextField").Send(sel("labelWithString:"), nsString(pane.Title)))
	text.Send(sel("setFont:"), font(13, 0))
	cell.Send(sel("addSubview:"), icon)
	cell.Send(sel("addSubview:"), text)
	cell.Send(sel("setImageView:"), icon)
	cell.Send(sel("setTextField:"), text)
	equal(icon, "leadingAnchor", cell, "leadingAnchor", 6)
	equal(icon, "centerYAnchor", cell, "centerYAnchor", 0)
	fixed(icon, "widthAnchor", 20)
	equal(text, "leadingAnchor", icon, "trailingAnchor", 6)
	equal(text, "centerYAnchor", cell, "centerYAnchor", 0)
	return cell
}

func viewController(view id) id {
	vc := class("NSViewController").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
	vc.Send(sel("setView:"), view)
	return vc
}

// NewSettingsWindow makes a hidden window with panes in its sidebar.
// onSelect runs when the user picks a pane; it should call SetPage.
func NewSettingsWindow(width, height float64, panes []SidebarPane, onSelect func(int)) *SettingsWindow {
	w := &SettingsWindow{panes: panes, onSelect: onSelect}
	withPool(func() {
		table := class("NSTableView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		col := class("NSTableColumn").Send(sel("alloc")).Send(sel("initWithIdentifier:"), nsString("pane")).Send(sel("autorelease"))
		table.Send(sel("addTableColumn:"), col)
		table.Send(sel("setHeaderView:"), id(0))
		table.Send(sel("setStyle:"), tableStyleSourceList)
		table.Send(sel("setRowHeight:"), 28.0)
		table.Send(sel("setBackgroundColor:"), nsColor("clearColor"))
		source := id(sidebarSource()).Send(sel("new"))
		table.Send(sel("setDataSource:"), source)
		table.Send(sel("setDelegate:"), source)
		w.table = table
		sidebars.Store(table, w)
		sideScroll := class("NSScrollView").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		sideScroll.Send(sel("setDocumentView:"), table)
		sideScroll.Send(sel("setDrawsBackground:"), false)
		sideScroll.Send(sel("setHasVerticalScroller:"), false)
		sideScroll.Send(sel("setAutomaticallyAdjustsContentInsets:"), true)

		w.scroll = class("NSScrollView").Send(sel("alloc")).Send(sel("init"))
		w.scroll.Send(sel("setHasVerticalScroller:"), true)
		w.scroll.Send(sel("setAutohidesScrollers:"), true)
		w.scroll.Send(sel("setDrawsBackground:"), false)

		split := class("NSSplitViewController").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		side := class("NSSplitViewItem").Send(sel("sidebarWithViewController:"), viewController(sideScroll))
		side.Send(sel("setMinimumThickness:"), 180.0)
		side.Send(sel("setMaximumThickness:"), 240.0)
		side.Send(sel("setCanCollapse:"), false)
		detail := class("NSSplitViewItem").Send(sel("splitViewItemWithViewController:"), viewController(w.scroll))
		split.Send(sel("addSplitViewItem:"), side)
		split.Send(sel("addSplitViewItem:"), detail)

		style := windowTitled | windowClosable | windowMiniaturizable | windowResizable | windowFullSizeContentView
		w.window = class("NSWindow").Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			rect{W: width, H: height}, uint(style), uint(backingStoreBuffered), true)
		w.window.Send(sel("setReleasedWhenClosed:"), false)
		w.window.Send(sel("setContentViewController:"), split)
		w.window.Send(sel("setContentMinSize:"), point{640, 420})
		w.window.Send(sel("setContentSize:"), point{width, height})
		toolbar := class("NSToolbar").Send(sel("alloc")).Send(sel("initWithIdentifier:"), nsString("UMSettings")).Send(sel("autorelease"))
		w.window.Send(sel("setToolbar:"), toolbar)
		w.window.Send(sel("setToolbarStyle:"), toolbarStyleUnified)
		w.window.Send(sel("center"))
		table.Send(sel("reloadData"))
		table.Send(sel("selectRowIndexes:byExtendingSelection:"), class("NSIndexSet").Send(sel("indexSetWithIndex:"), uint(0)), false)
	})
	return w
}

// SetPage shows root in the detail area under the pane's title and
// subtitle, and drops the controls of the page it replaces.
func (w *SettingsWindow) SetPage(pane int, p *Page, root View) {
	withPool(func() {
		if w.page != nil {
			w.page.release()
		}
		w.page = p
		if pane != w.selected {
			w.selected = pane
			w.table.Send(sel("selectRowIndexes:byExtendingSelection:"), class("NSIndexSet").Send(sel("indexSetWithIndex:"), uint(pane)), false)
		}
		info := w.panes[pane]
		w.window.Send(sel("setTitle:"), nsString(info.Title))
		w.window.Send(sel("setSubtitle:"), nsString(info.Subtitle))

		doc := id(flippedView()).Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		noAutoresize(doc)
		doc.Send(sel("addSubview:"), root.id)
		root.id.Send(sel("release"))
		pinTop := edgeInsets{Top: 20, Left: 24, Bottom: 24, Right: 24}
		equal(root.id, "leadingAnchor", doc, "leadingAnchor", pinTop.Left)
		equal(root.id, "trailingAnchor", doc, "trailingAnchor", -pinTop.Right)
		equal(root.id, "topAnchor", doc, "topAnchor", pinTop.Top)
		activate(doc.Send(sel("bottomAnchor")).Send(sel("constraintGreaterThanOrEqualToAnchor:constant:"), root.id.Send(sel("bottomAnchor")), pinTop.Bottom))
		w.scroll.Send(sel("setDocumentView:"), doc)
		clip := w.scroll.Send(sel("contentView"))
		equal(doc, "leadingAnchor", clip, "leadingAnchor", 0)
		equal(doc, "trailingAnchor", clip, "trailingAnchor", 0)
		equal(doc, "topAnchor", clip, "topAnchor", 0)
	})
}

// Show brings the window to the front.
func (w *SettingsWindow) Show() {
	withPool(func() {
		class("NSApplication").Send(sel("sharedApplication")).Send(sel("activateIgnoringOtherApps:"), true)
		w.window.Send(sel("makeKeyAndOrderFront:"), id(0))
	})
}

// Visible reports whether the window is on screen.
func (w *SettingsWindow) Visible() bool {
	var on bool
	withPool(func() { on = sendBool(w.window, "isVisible") })
	return on
}

// Selected is the pane shown.
func (w *SettingsWindow) Selected() int { return w.selected }

// Inset puts room around v.
func (p *Page) Inset(v View, top, left, bottom, right float64) View {
	var out View
	withPool(func() {
		out = adopt(stack(stackVertical, 0, []View{v}, edgeInsets{Top: top, Left: left, Bottom: bottom, Right: right}))
		out.fill = v.fill
	})
	return out
}

const (
	eventMaskKeyDown = 1 << 10
	colorWellWidth   = 44.0
	sliderWidth      = 160.0
	keyCodeEscape    = 53
	keyCodeDelete    = 51
)

// ShortcutRecorder is a button that shows a shortcut and records a new one
// when clicked: the next key press with Command, Option or Control becomes
// the shortcut, Delete clears it and Escape keeps the old one. A key press
// in another window, another recorder starting, or the window showing
// another page stops recording and keeps the old shortcut. changed gets
// the shortcut in the form ParseShortcut reads, or "" when cleared.
func (p *Page) ShortcutRecorder(current, empty, prompt string, changed func(string)) View {
	var v View
	withPool(func() {
		title := empty
		if current != "" {
			title = ShortcutLabel(current)
		}
		b := class("NSButton").Send(sel("buttonWithTitle:target:action:"), nsString(title), id(0), objc.SEL(0))
		b.Send(sel("setBezelStyle:"), bezelRounded)
		activate(b.Send(sel("widthAnchor")).Send(sel("constraintGreaterThanOrEqualToConstant:"), 120.0))
		var monitor id
		stop := func(label string) {
			class("NSEvent").Send(sel("removeMonitor:"), monitor)
			monitor.Send(sel("release"))
			monitor = 0
			p.recording = nil
			b.Send(sel("setTitle:"), nsString(label))
		}
		p.bind(b, func() {
			if monitor != 0 {
				return
			}
			if p.recording != nil {
				p.recording()
			}
			b.Send(sel("setTitle:"), nsString(prompt))
			block := objc.NewBlock(func(_ objc.Block, event id) id {
				if event.Send(sel("window")) != b.Send(sel("window")) {
					stop(title)
					return event
				}
				code := objc.Send[uint16](event, sel("keyCode"))
				flags := objc.Send[uint](event, sel("modifierFlags"))
				switch {
				case code == keyCodeEscape:
					stop(title)
				case code == keyCodeDelete:
					title = empty
					stop(title)
					changed("")
				default:
					s, ok := ShortcutFromKey(uint32(code), flags)
					if !ok {
						return 0
					}
					title = ShortcutLabel(s)
					stop(title)
					changed(s)
				}
				return 0
			})
			monitor = class("NSEvent").Send(sel("addLocalMonitorForEventsMatchingMask:handler:"), uint64(eventMaskKeyDown), block)
			monitor.Send(sel("retain"))
			p.recording = func() { stop(title) }
		})
		v = adopt(b)
	})
	return v
}
