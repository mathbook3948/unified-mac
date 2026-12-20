package macos

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// ErrNoAccessibility means this app is not allowed to use Accessibility.
var ErrNoAccessibility = errors.New("accessibility not allowed")

// ErrNoMenuBarItem means the app shows no menu bar item over Accessibility.
var ErrNoMenuBarItem = errors.New("no menu bar item")

const axTimeoutSeconds = 1.0

var ax struct {
	createApplication func(pid int32) id
	copyAttribute     func(element id, attribute id, value *id) int32
	performAction     func(element id, action id) int32
	setTimeout        func(element id, seconds float32) int32
	trusted           func(options id) bool
	getPID            func(element id, pid *int32) int32
	valueGet          func(value id, kind int32, out unsafe.Pointer) bool
	promptKey         id
}

var loadAX = sync.OnceValue(func() error {
	lib, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		return err
	}
	purego.RegisterLibFunc(&ax.createApplication, lib, "AXUIElementCreateApplication")
	purego.RegisterLibFunc(&ax.copyAttribute, lib, "AXUIElementCopyAttributeValue")
	purego.RegisterLibFunc(&ax.performAction, lib, "AXUIElementPerformAction")
	purego.RegisterLibFunc(&ax.setTimeout, lib, "AXUIElementSetMessagingTimeout")
	purego.RegisterLibFunc(&ax.trusted, lib, "AXIsProcessTrustedWithOptions")
	purego.RegisterLibFunc(&ax.getPID, lib, "AXUIElementGetPid")
	purego.RegisterLibFunc(&ax.valueGet, lib, "AXValueGetValue")
	sym, err := purego.Dlsym(lib, "kAXTrustedCheckOptionPrompt")
	if err != nil {
		return err
	}
	ax.promptKey = **(**id)(unsafe.Pointer(&sym))
	return nil
})

// ControlPermission is what System Settings calls the Accessibility
// permission for apps that are not assistive tools, from macOS 27.3: the
// Privacy and Security list it is in.
const ControlPermission = "시스템 및 앱 보호 기능 오버라이드"

// AskAccessibility asks for Accessibility and opens the list in System
// Settings where the user allows it. From macOS 27.3 macOS shows no prompt
// and only lists the app under Recently Requested, behind the list's +
// button.
func AskAccessibility() {
	AccessibilityAllowed(true)
	OpenPrivacySettings("Privacy_Accessibility")
}

// AccessibilityAllowed reports whether this app may use Accessibility.
// With ask set, macOS asks the user to allow it if not.
func AccessibilityAllowed(ask bool) bool {
	if loadAX() != nil {
		return false
	}
	var ok bool
	withPool(func() {
		opts := class("NSDictionary").Send(sel("dictionaryWithObject:forKey:"), class("NSNumber").Send(sel("numberWithBool:"), ask), ax.promptKey)
		ok = ax.trusted(opts)
	})
	return ok
}

// MenuBarItem is one menu bar item of a running app, found over
// Accessibility. Index is its place among the app's items.
type MenuBarItem struct {
	PID   int
	Index int
	Title string
}

func axAttribute(element id, name string) id {
	var v id
	if ax.copyAttribute(element, nsString(name), &v) != 0 {
		return 0
	}
	return v.Send(sel("autorelease"))
}

const (
	axValuePoint = 1
	axValueSize  = 2
)

func axFrame(element id) Frame {
	var p point
	var s size
	if v := axAttribute(element, "AXPosition"); v != 0 {
		ax.valueGet(v, axValuePoint, unsafe.Pointer(&p))
	}
	if v := axAttribute(element, "AXSize"); v != 0 {
		ax.valueGet(v, axValueSize, unsafe.Pointer(&s))
	}
	return Frame{X: p.X, Y: p.Y, W: s.W, H: s.H}
}

func extras(pid int) (id, error) {
	if err := loadAX(); err != nil {
		return 0, err
	}
	if !AccessibilityAllowed(false) {
		return 0, ErrNoAccessibility
	}
	app := ax.createApplication(int32(pid)).Send(sel("autorelease"))
	ax.setTimeout(app, axTimeoutSeconds)
	bar := axAttribute(app, "AXExtrasMenuBar")
	if bar == 0 {
		return 0, ErrNoMenuBarItem
	}
	kids := axAttribute(bar, "AXChildren")
	if kids == 0 || objc.Send[uint](kids, sel("count")) == 0 {
		return 0, ErrNoMenuBarItem
	}
	return kids, nil
}

// MenuBarItems lists the menu bar items of every running app with
// bundleID, hidden ones included.
func MenuBarItems(bundleID string) ([]MenuBarItem, error) {
	var items []MenuBarItem
	var err error
	withPool(func() {
		for _, pid := range pidsOf(bundleID) {
			kids, e := extras(pid)
			if e != nil {
				err = e
				continue
			}
			for i := range objc.Send[uint](kids, sel("count")) {
				el := kids.Send(sel("objectAtIndex:"), i)
				title := goString(axAttribute(el, "AXTitle"))
				if title == "" {
					title = goString(axAttribute(el, "AXDescription"))
				}
				items = append(items, MenuBarItem{PID: pid, Index: int(i), Title: title})
			}
		}
	})
	if len(items) > 0 {
		return items, nil
	}
	if err == nil {
		err = ErrNoMenuBarItem
	}
	return nil, err
}

// Press clicks the item over Accessibility. A hidden item opens its menu
// or popover where it was last drawn, without coming back to the menu bar.
func (m MenuBarItem) Press() error {
	var err error
	withPool(func() {
		kids, e := extras(m.PID)
		if e != nil {
			err = e
			return
		}
		if uint(m.Index) >= objc.Send[uint](kids, sel("count")) {
			err = ErrNoMenuBarItem
			return
		}
		if code := ax.performAction(kids.Send(sel("objectAtIndex:"), uint(m.Index)), nsString("AXPress")); code != 0 {
			err = fmt.Errorf("press menu bar item: AXError %d", code)
		}
	})
	return err
}

func pidsOf(bundleID string) []int {
	var pids []int
	list := class("NSRunningApplication").Send(sel("runningApplicationsWithBundleIdentifier:"), nsString(bundleID))
	for i := range objc.Send[uint](list, sel("count")) {
		pids = append(pids, objc.Send[int](list.Send(sel("objectAtIndex:"), i), sel("processIdentifier")))
	}
	return pids
}
