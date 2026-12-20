package macos

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const (
	keyCodeV                     = 9
	eventFlagCommand             = 0x100000
	eventSourceCombinedSession   = 0
	eventTapAnnotatedSession     = 2
	accessibilityPromptOptionKey = "AXTrustedCheckOptionPrompt"
)

var quartz struct {
	newSource   func(state int32) uintptr
	newKeyEvent func(source uintptr, key uint16, down bool) uintptr
	setFlags    func(event uintptr, flags uint64)
	post        func(tap uint32, event uintptr)
	release     func(cf uintptr)
	trusted     func(options id) bool
}

var loadQuartz = sync.OnceFunc(func() {
	cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		panic("macos: load CoreGraphics: " + err.Error())
	}
	as, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		panic("macos: load ApplicationServices: " + err.Error())
	}
	purego.RegisterLibFunc(&quartz.newSource, cg, "CGEventSourceCreate")
	purego.RegisterLibFunc(&quartz.newKeyEvent, cg, "CGEventCreateKeyboardEvent")
	purego.RegisterLibFunc(&quartz.setFlags, cg, "CGEventSetFlags")
	purego.RegisterLibFunc(&quartz.post, cg, "CGEventPost")
	purego.RegisterLibFunc(&quartz.release, cg, "CFRelease")
	purego.RegisterLibFunc(&quartz.trusted, as, "AXIsProcessTrustedWithOptions")
})

// AccessibilityTrusted reports whether the app may press keys in other apps.
// With prompt, macOS shows its dialog asking the owner to allow it.
func AccessibilityTrusted(prompt bool) bool {
	loadQuartz()
	var ok bool
	withPool(func() {
		options := class("NSDictionary").Send(sel("dictionaryWithObject:forKey:"),
			class("NSNumber").Send(sel("numberWithBool:"), prompt), nsString(accessibilityPromptOptionKey))
		ok = quartz.trusted(options)
	})
	return ok
}

// PostPaste presses Command-V in the frontmost app. It does nothing without
// the Accessibility permission.
func PostPaste() {
	loadQuartz()
	source := quartz.newSource(eventSourceCombinedSession)
	defer quartz.release(source)
	for _, down := range []bool{true, false} {
		event := quartz.newKeyEvent(source, keyCodeV, down)
		quartz.setFlags(event, eventFlagCommand)
		quartz.post(eventTapAnnotatedSession, event)
		quartz.release(event)
	}
}

// RunningApp is another app that is running.
type RunningApp struct {
	id id
}

// FrontmostApp returns the app the owner is using now, or nil.
func FrontmostApp() *RunningApp {
	var app *RunningApp
	withPool(func() {
		front := class("NSWorkspace").Send(sel("sharedWorkspace")).Send(sel("frontmostApplication"))
		if front != 0 {
			app = &RunningApp{id: front.Send(sel("retain"))}
		}
	})
	return app
}

// BundleID returns the app's bundle identifier.
func (a *RunningApp) BundleID() string {
	var s string
	withPool(func() { s = goString(a.id.Send(sel("bundleIdentifier"))) })
	return s
}

// Activate brings the app back to the front.
func (a *RunningApp) Activate() {
	withPool(func() { objc.Send[bool](a.id, sel("activateWithOptions:"), uint(0)) })
}

// Release lets go of the app.
func (a *RunningApp) Release() {
	withPool(func() { a.id.Send(sel("release")) })
}
