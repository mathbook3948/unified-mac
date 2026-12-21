package macos

import (
	"strings"
	"time"

	"github.com/ebitengine/purego/objc"
)

const (
	eventMaskMouseMoved   = 1 << 5
	eventMaskLeftMouseDn  = 1 << 1
	eventTypeLeftMouseDn  = 1
	eventMaskScrollWheel  = 1 << 22
	eventMaskLeftMouseUp  = 1 << 2
	eventMaskRightMouseUp = 1 << 4
	modifierFlagOption    = 1 << 19
	modifierFlagControl   = 1 << 18
	eventTypeRightMouseUp = 4
	eventTypeScrollWheel  = 22
	imageFilePNG          = 4
	compositingCopy       = 1
)

// OptionKeyDown reports whether Option is held right now.
func OptionKeyDown() bool {
	var down bool
	withPool(func() {
		down = objc.Send[uint](class("NSEvent"), sel("modifierFlags"))&modifierFlagOption != 0
	})
	return down
}

var statusItemPressedAt time.Time

// StatusItemPressedSince reports whether one of this app's menu bar items
// was clicked at or after t.
func StatusItemPressedSince(t time.Time) bool { return !statusItemPressedAt.Before(t) }

// SetAction runs fn when the item is clicked. right is true for a right
// click or a Control-click. An item with an action shows no menu.
func (s *StatusItem) SetAction(fn func(right bool)) {
	withPool(func() {
		button := s.id.Send(sel("button"))
		bindAction(button, func() {
			statusItemPressedAt = time.Now()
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
			if mouse.X < f.X || mouse.X >= f.X+f.W {
				continue
			}
			top := f.Y + f.H
			bar := top - objc.Send[rect](screen, sel("visibleFrame")).Y - objc.Send[rect](screen, sel("visibleFrame")).H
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
// vertical scroll distance whenever the wheel turns, in any app. onClick
// hears left clicks in other apps, the menu bar included, but not in this
// one. All run on the main thread. A nil onMove or onScroll leaves those
// events unwatched, so the app is not woken by every move of the pointer.
func WatchMouse(onMove func(), onScroll func(dy float64), onClick func()) *Monitor {
	m := &Monitor{}
	withPool(func() {
		handle := func(event id) {
			switch objc.Send[uint](event, sel("type")) {
			case eventTypeScrollWheel:
				onScroll(objc.Send[float64](event, sel("scrollingDeltaY")))
			case eventTypeLeftMouseDn:
				onClick()
			default:
				onMove()
			}
		}
		global := objc.NewBlock(func(_ objc.Block, event id) { handle(event) })
		local := objc.NewBlock(func(_ objc.Block, event id) id { handle(event); return event })
		var mask uint64
		if onMove != nil {
			mask |= eventMaskMouseMoved
		}
		if onScroll != nil {
			mask |= eventMaskScrollWheel
		}
		ns := class("NSEvent")
		m.blocks = []objc.Block{global, local}
		mons := []id{ns.Send(sel("addGlobalMonitorForEventsMatchingMask:handler:"), mask|eventMaskLeftMouseDn, global)}
		if mask != 0 {
			mons = append(mons, ns.Send(sel("addLocalMonitorForEventsMatchingMask:handler:"), mask, local))
		}
		for _, mon := range mons {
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

// AppRunning reports whether an app with bundleID is running now.
func AppRunning(bundleID string) bool {
	var running bool
	withPool(func() {
		apps := class("NSRunningApplication").Send(sel("runningApplicationsWithBundleIdentifier:"), nsString(bundleID))
		running = objc.Send[uint](apps, sel("count")) > 0
	})
	return running
}

// AppInfo is how an app shows in Finder or, for a helper that is not in a
// folder macOS indexes, how it shows while running.
type AppInfo struct {
	Name    string
	Icon    []byte
	Running bool
}

// LookUpApp finds the app with bundleID, installed or running, and returns
// its name and a PNG of its icon at about px pixels. ok is false when it is
// neither.
func LookUpApp(bundleID string, px int) (info AppInfo, ok bool) {
	withPool(func() {
		ws := class("NSWorkspace").Send(sel("sharedWorkspace"))
		running := class("NSRunningApplication").Send(sel("runningApplicationsWithBundleIdentifier:"), nsString(bundleID))
		var app id
		if objc.Send[uint](running, sel("count")) > 0 {
			app = running.Send(sel("objectAtIndex:"), 0)
			info.Running = true
		}
		var img id
		if url := ws.Send(sel("URLForApplicationWithBundleIdentifier:"), nsString(bundleID)); url != 0 {
			path := url.Send(sel("path"))
			info.Name = strings.TrimSuffix(goString(class("NSFileManager").Send(sel("defaultManager")).Send(sel("displayNameAtPath:"), path)), ".app")
			img = ws.Send(sel("iconForFile:"), path)
		} else if app != 0 {
			if name := app.Send(sel("localizedName")); name != 0 {
				info.Name = goString(name)
			}
			img = app.Send(sel("icon"))
		}
		if info.Name == "" {
			return
		}
		ok = true
		info.Icon = pngOf(img, px)
	})
	return info, ok
}

func pngOf(img id, px int) []byte {
	return pngSized(img, float64(px), float64(px))
}

func pngSized(img id, w, h float64) []byte {
	if img == 0 {
		return nil
	}
	want := rect{W: w, H: h}
	cg := img.Send(sel("CGImageForProposedRect:context:hints:"), &want, id(0), id(0))
	if cg == 0 {
		return nil
	}
	rep := class("NSBitmapImageRep").Send(sel("alloc")).Send(sel("initWithCGImage:"), cg).Send(sel("autorelease"))
	png := rep.Send(sel("representationUsingType:properties:"), imageFilePNG, class("NSDictionary").Send(sel("dictionary")))
	if png == 0 {
		return nil
	}
	return goBytes(png)
}

// BringToFront makes this app active, so a window it shows comes to the
// front even though it has no Dock icon.
func BringToFront() {
	withPool(func() {
		class("NSApplication").Send(sel("sharedApplication")).Send(sel("activateIgnoringOtherApps:"), true)
	})
}

// MenuBarBackdrop returns a PNG of the top band of the main screen's
// desktop picture, where the menu bar sits, width pixels wide and a
// sixteenth as tall, or nil when the picture cannot be read.
func MenuBarBackdrop(width int) []byte {
	var out []byte
	withPool(func() {
		screen := class("NSScreen").Send(sel("mainScreen"))
		if screen == 0 {
			return
		}
		url := class("NSWorkspace").Send(sel("sharedWorkspace")).Send(sel("desktopImageURLForScreen:"), screen)
		if url == 0 {
			return
		}
		img := class("NSImage").Send(sel("alloc")).Send(sel("initWithContentsOfURL:"), url).Send(sel("autorelease"))
		if img == 0 {
			return
		}
		src := objc.Send[point](img, sel("size"))
		if src.X <= 0 || src.Y <= 0 {
			return
		}
		w, h := float64(width), float64(width)/16
		band := src.X / 16
		small := class("NSImage").Send(sel("alloc")).Send(sel("initWithSize:"), point{w, h}).Send(sel("autorelease"))
		small.Send(sel("lockFocus"))
		img.Send(sel("drawInRect:fromRect:operation:fraction:"), rect{W: w, H: h}, rect{Y: src.Y - band, W: src.X, H: band}, compositingCopy, 1.0)
		small.Send(sel("unlockFocus"))
		out = pngSized(small, w, h)
	})
	return out
}
