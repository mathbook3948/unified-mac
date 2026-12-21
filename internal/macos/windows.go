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
	if loadWindowList() != nil {
		return windows
	}
	withPool(func() {
		list := windowListCopy(windowListOnScreen|windowListNoDesktop, 0)
		if list == 0 {
			return
		}
		defer list.Send(sel("release"))
		self := objc.Send[int](class("NSProcessInfo").Send(sel("processInfo")), sel("processIdentifier"))
		num := func(w id, key string) id { return w.Send(sel("objectForKey:"), nsString(key)) }
		for i := range objc.Send[uint](list, sel("count")) {
			w := list.Send(sel("objectAtIndex:"), i)
			if objc.Send[int](num(w, "kCGWindowOwnerPID"), sel("intValue")) == self {
				continue
			}
			if goString(num(w, "kCGWindowOwnerName")) == windowServerProcessName {
				continue
			}
			if a := num(w, "kCGWindowAlpha"); a != 0 && objc.Send[float64](a, sel("doubleValue")) < minShownWindowAlpha {
				continue
			}
			b := num(w, "kCGWindowBounds")
			if objc.Send[float64](b.Send(sel("objectForKey:"), nsString("Width")), sel("doubleValue")) < minShownWindowSide ||
				objc.Send[float64](b.Send(sel("objectForKey:"), nsString("Height")), sel("doubleValue")) < minShownWindowSide {
				continue
			}
			windows[objc.Send[uint32](num(w, "kCGWindowNumber"), sel("unsignedIntValue"))] = objc.Send[int](num(w, "kCGWindowLayer"), sel("intValue"))
		}
	})
	return windows
}
