package macos

import (
	"sync"

	"github.com/ebitengine/purego/objc"
)

const (
	windowLevelPopUpMenu          = 101
	collectionMoveToActiveSpace   = 1 << 1
	collectionFullScreenAuxiliary = 1 << 8
	windowDidResignKey            = "NSWindowDidResignKeyNotification"
)

type point struct{ X, Y float64 }

type rect struct{ X, Y, W, H float64 }

type size struct{ W, H float64 }

var resignFns sync.Map

var notificationTarget = sync.OnceValue(func() id {
	cls, err := objc.RegisterClass("UMNotificationTarget", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: sel("resigned:"),
		Fn: func(_ id, _ objc.SEL, note id) {
			if fn, ok := resignFns.Load(note.Send(sel("object"))); ok {
				fn.(func())()
			}
		},
	}})
	if err != nil {
		panic("macos: register notification target: " + err.Error())
	}
	return id(cls).Send(sel("new"))
})

// Popup is a Fyne window shown like Maccy's popup: above other windows, on
// the current Space, at the mouse, and gone when it loses focus.
type Popup struct {
	window id
}

// NewPopup turns the NSWindow of a Fyne window into a popup. onResign runs
// on the main thread when the popup loses focus.
func NewPopup(nsWindow uintptr, onResign func()) *Popup {
	p := &Popup{window: id(nsWindow)}
	withPool(func() {
		p.window.Send(sel("setLevel:"), windowLevelPopUpMenu)
		p.window.Send(sel("setCollectionBehavior:"), uint(collectionMoveToActiveSpace|collectionFullScreenAuxiliary))
		p.window.Send(sel("setHidesOnDeactivate:"), false)
		resignFns.Store(p.window, onResign)
		class("NSNotificationCenter").Send(sel("defaultCenter")).Send(
			sel("addObserver:selector:name:object:"),
			notificationTarget(), sel("resigned:"), nsString(windowDidResignKey), p.window,
		)
	})
	return p
}

// ShowAtMouse puts the popup's top-left corner at the mouse, moved in as
// needed to stay on the screen the mouse is on, and gives it focus.
func (p *Popup) ShowAtMouse() {
	withPool(func() {
		mouse := objc.Send[point](class("NSEvent"), sel("mouseLocation"))
		frame := objc.Send[rect](p.window, sel("frame"))
		visible := screenAt(mouse)
		x := min(max(mouse.X, visible.X), visible.X+visible.W-frame.W)
		top := max(min(mouse.Y, visible.Y+visible.H), visible.Y+frame.H)
		p.window.Send(sel("setFrameTopLeftPoint:"), point{x, top})
		class("NSApplication").Send(sel("sharedApplication")).Send(sel("activateIgnoringOtherApps:"), true)
		p.window.Send(sel("makeKeyAndOrderFront:"), id(0))
	})
}

func screenAt(pt point) rect {
	screens := class("NSScreen").Send(sel("screens"))
	for i := range objc.Send[uint](screens, sel("count")) {
		screen := screens.Send(sel("objectAtIndex:"), i)
		f := objc.Send[rect](screen, sel("frame"))
		if pt.X >= f.X && pt.X <= f.X+f.W && pt.Y >= f.Y && pt.Y <= f.Y+f.H {
			return objc.Send[rect](screen, sel("visibleFrame"))
		}
	}
	return objc.Send[rect](class("NSScreen").Send(sel("mainScreen")), sel("visibleFrame"))
}

const (
	eventFlagShift  = 1 << 17
	eventFlagOption = 1 << 19
	eventFlagCmd    = 1 << 20
)

// Modifiers says which modifier keys are held.
type Modifiers struct {
	Shift, Option, Command bool
}

// CurrentModifiers returns the modifier keys held right now.
func CurrentModifiers() Modifiers {
	var flags uint
	withPool(func() { flags = objc.Send[uint](class("NSEvent"), sel("modifierFlags")) })
	return Modifiers{
		Shift:   flags&eventFlagShift != 0,
		Option:  flags&eventFlagOption != 0,
		Command: flags&eventFlagCmd != 0,
	}
}
