package macos

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const (
	windowListOnScreen      = 1
	windowListNoDesktop     = 16
	minShownWindowSide      = 4.0
	minShownWindowAlpha     = 0.05
	windowServerProcessName = "Window Server"
	statusWindowLevel       = 25
)

var windowListCopy func(option uint32, relativeTo uint32) id

var loadWindowList = sync.OnceValue(func() error {
	lib, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		return err
	}
	purego.RegisterLibFunc(&windowListCopy, lib, "CGWindowListCopyWindowInfo")
	return nil
})

// PopUpMenuLevel is the window level of open menus.
const PopUpMenuLevel = 101

// OtherWindows maps the numbers of the windows other apps show on screen
// to their levels, leaving out ones too small or faint to see. It needs no
// permission. Comparing it before and after a click tells whether the
// click opened a menu, popover or window.
func OtherWindows() map[uint32]int {
	windows := map[uint32]int{}
	withPool(func() {
		self := objc.Send[int](class("NSProcessInfo").Send(sel("processInfo")), sel("processIdentifier"))
		eachWindow(func(w shownWindow) bool {
			if w.pid != self && w.owner != windowServerProcessName && w.alpha >= minShownWindowAlpha &&
				w.bounds.W >= minShownWindowSide && w.bounds.H >= minShownWindowSide {
				windows[w.number] = w.level
			}
			return true
		})
	})
	return windows
}

// MouseOnMenuBarItem reports whether the pointer is over an item in the
// menu bar, one of this app's own included, rather than over its empty
// part.
func MouseOnMenuBarItem() bool {
	var on bool
	withPool(func() {
		mouse := objc.Send[point](class("NSEvent"), sel("mouseLocation"))
		primary := objc.Send[rect](class("NSScreen").Send(sel("screens")).Send(sel("firstObject")), sel("frame"))
		x, y := mouse.X, primary.H-mouse.Y
		eachWindow(func(w shownWindow) bool {
			b := w.bounds
			on = w.level == statusWindowLevel && x >= b.X && x < b.X+b.W && y >= b.Y && y < b.Y+b.H
			return !on
		})
	})
	return on
}

type shownWindow struct {
	number uint32
	level  int
	pid    int
	owner  string
	alpha  float64
	bounds rect
}

func eachWindow(fn func(shownWindow) bool) {
	if loadWindowList() != nil {
		return
	}
	list := windowListCopy(windowListOnScreen|windowListNoDesktop, 0)
	if list == 0 {
		return
	}
	defer list.Send(sel("release"))
	for i := range objc.Send[uint](list, sel("count")) {
		w := list.Send(sel("objectAtIndex:"), i)
		get := func(d id, key string) id { return d.Send(sel("objectForKey:"), nsString(key)) }
		float := func(d id, key string) float64 { return objc.Send[float64](get(d, key), sel("doubleValue")) }
		alpha := 1.0
		if a := get(w, "kCGWindowAlpha"); a != 0 {
			alpha = objc.Send[float64](a, sel("doubleValue"))
		}
		b := get(w, "kCGWindowBounds")
		if !fn(shownWindow{
			number: objc.Send[uint32](get(w, "kCGWindowNumber"), sel("unsignedIntValue")),
			level:  objc.Send[int](get(w, "kCGWindowLayer"), sel("intValue")),
			pid:    objc.Send[int](get(w, "kCGWindowOwnerPID"), sel("intValue")),
			owner:  goString(get(w, "kCGWindowOwnerName")),
			alpha:  alpha,
			bounds: rect{X: float(b, "X"), Y: float(b, "Y"), W: float(b, "Width"), H: float(b, "Height")},
		}) {
			return
		}
	}
}
