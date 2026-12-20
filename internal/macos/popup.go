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
