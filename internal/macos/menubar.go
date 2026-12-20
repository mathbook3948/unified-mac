package macos

import (
	"github.com/ebitengine/purego/objc"
)

const (
	eventMaskMouseMoved   = 1 << 5
	eventMaskScrollWheel  = 1 << 22
	eventMaskLeftMouseUp  = 1 << 2
	eventMaskRightMouseUp = 1 << 4
	modifierFlagOption    = 1 << 19
	modifierFlagControl   = 1 << 18
	eventTypeRightMouseUp = 4
	eventTypeScrollWheel  = 22
	imageFilePNG          = 4
)

type point struct{ X, Y float64 }

type size struct{ W, H float64 }

type rect struct {
	Origin point
	Size   size
}

// OptionKeyDown reports whether Option is held right now.
func OptionKeyDown() bool {
	var down bool
	withPool(func() {
		down = objc.Send[uint](class("NSEvent"), sel("modifierFlags"))&modifierFlagOption != 0
	})
	return down
}

// SetAction runs fn when the item is clicked. right is true for a right
// click or a Control-click. An item with an action shows no menu.
func (s *StatusItem) SetAction(fn func(right bool)) {
	withPool(func() {
		button := s.id.Send(sel("button"))
		bindAction(button, func() {
			event := class("NSApplication").Send(sel("sharedApplication")).Send(sel("currentEvent"))
			right := event != 0 && (objc.Send[uint](event, sel("type")) == eventTypeRightMouseUp ||
				objc.Send[uint](event, sel("modifierFlags"))&modifierFlagControl != 0)
			fn(right)
		})
		button.Send(sel("sendActionOn:"), eventMaskLeftMouseUp|eventMaskRightMouseUp)
	})
}

// MouseInMenuBar reports whether the pointer is over the menu bar of the
// screen it is on.
func MouseInMenuBar() bool {
	var in bool
	withPool(func() {
		mouse := objc.Send[point](class("NSEvent"), sel("mouseLocation"))
		screens := class("NSScreen").Send(sel("screens"))
		for i := range objc.Send[uint](screens, sel("count")) {
			screen := screens.Send(sel("objectAtIndex:"), i)
			f := objc.Send[rect](screen, sel("frame"))
			if mouse.X < f.Origin.X || mouse.X >= f.Origin.X+f.Size.W {
				continue
			}
			top := f.Origin.Y + f.Size.H
			bar := top - objc.Send[rect](screen, sel("visibleFrame")).Origin.Y - objc.Send[rect](screen, sel("visibleFrame")).Size.H
			if bar <= 0 {
				bar = objc.Send[float64](class("NSStatusBar").Send(sel("systemStatusBar")), sel("thickness"))
			}
			in = mouse.Y >= top-bar && mouse.Y <= top
			return
		}
	})
	return in
}

// Monitor watches the pointer and the scroll wheel in every app, without
// any permission. Stop it with Stop.
type Monitor struct {
	monitors []id
	blocks   []objc.Block
}

// WatchMouse calls onMove whenever the pointer moves and onScroll with the
// vertical scroll distance whenever the wheel turns, in any app. Both run
// on the main thread.
func WatchMouse(onMove func(), onScroll func(dy float64)) *Monitor {
	m := &Monitor{}
	withPool(func() {
		handle := func(event id) {
			if objc.Send[uint](event, sel("type")) == eventTypeScrollWheel {
				onScroll(objc.Send[float64](event, sel("scrollingDeltaY")))
				return
			}
			onMove()
		}
		global := objc.NewBlock(func(_ objc.Block, event id) { handle(event) })
		local := objc.NewBlock(func(_ objc.Block, event id) id { handle(event); return event })
		mask := uint64(eventMaskMouseMoved | eventMaskScrollWheel)
		ns := class("NSEvent")
		m.blocks = []objc.Block{global, local}
		for _, mon := range []id{
			ns.Send(sel("addGlobalMonitorForEventsMatchingMask:handler:"), mask, global),
			ns.Send(sel("addLocalMonitorForEventsMatchingMask:handler:"), mask, local),
		} {
			if mon != 0 {
				mon.Send(sel("retain"))
				m.monitors = append(m.monitors, mon)
			}
		}
	})
	return m
}

// Stop ends the watch.
func (m *Monitor) Stop() {
	withPool(func() {
		for _, mon := range m.monitors {
			class("NSEvent").Send(sel("removeMonitor:"), mon)
			mon.Send(sel("release"))
		}
		for _, b := range m.blocks {
			b.Release()
		}
	})
	m.monitors, m.blocks = nil, nil
}

// AppInfo is how an installed app shows in Finder.
type AppInfo struct {
	Name string
	Icon []byte
}

// LookUpApp finds the app with bundleID and returns its name and a PNG of
// its icon at about px pixels. ok is false when no such app is installed.
func LookUpApp(bundleID string, px int) (info AppInfo, ok bool) {
	withPool(func() {
		ws := class("NSWorkspace").Send(sel("sharedWorkspace"))
		url := ws.Send(sel("URLForApplicationWithBundleIdentifier:"), nsString(bundleID))
		if url == 0 {
			return
		}
		path := url.Send(sel("path"))
		ok = true
		info.Name = goString(class("NSFileManager").Send(sel("defaultManager")).Send(sel("displayNameAtPath:"), path))
		if n := len(info.Name); n > 4 && info.Name[n-4:] == ".app" {
			info.Name = info.Name[:n-4]
		}
		img := ws.Send(sel("iconForFile:"), path)
		want := rect{Size: size{float64(px), float64(px)}}
		cg := img.Send(sel("CGImageForProposedRect:context:hints:"), &want, id(0), id(0))
		if cg == 0 {
			return
		}
		rep := class("NSBitmapImageRep").Send(sel("alloc")).Send(sel("initWithCGImage:"), cg).Send(sel("autorelease"))
		png := rep.Send(sel("representationUsingType:properties:"), imageFilePNG, class("NSDictionary").Send(sel("dictionary")))
		if png != 0 {
			info.Icon = goBytes(png)
		}
	})
	return info, ok
}

// BringToFront makes this app active, so a window it shows comes to the
// front even though it has no Dock icon.
func BringToFront() {
	withPool(func() {
		class("NSApplication").Send(sel("sharedApplication")).Send(sel("activateIgnoringOtherApps:"), true)
	})
}
