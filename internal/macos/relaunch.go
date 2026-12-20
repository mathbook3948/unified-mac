package macos

import (
	"time"

	"github.com/ebitengine/purego/objc"
)

const (
	quitWait     = 5 * time.Second
	alertFirst   = 1000
	alertWarning = 0
)

type runningApp struct {
	app id
	url id
	id  string
}

// RelaunchApps quits every running app with one of bundleIDs and opens it
// again without bringing it to the front, so it picks up settings it reads
// only at launch. An app that does not quit within five seconds is forced
// to. It returns at once and calls done, from another goroutine, with the
// bundle IDs it could not open again.
func RelaunchApps(bundleIDs []string, done func(failed []string)) {
	var apps []runningApp
	withPool(func() {
		for _, bid := range bundleIDs {
			list := class("NSRunningApplication").Send(sel("runningApplicationsWithBundleIdentifier:"), nsString(bid))
			for i := range objc.Send[uint](list, sel("count")) {
				app := list.Send(sel("objectAtIndex:"), i)
				url := app.Send(sel("bundleURL"))
				if url == 0 {
					continue
				}
				app.Send(sel("retain"))
				url.Send(sel("retain"))
				apps = append(apps, runningApp{app: app, url: url, id: bid})
				app.Send(sel("terminate"))
			}
		}
	})
	go func() {
		deadline := time.Now().Add(quitWait)
		for _, a := range apps {
			for !terminated(a.app) && time.Now().Before(deadline) {
				time.Sleep(100 * time.Millisecond)
			}
			if !terminated(a.app) {
				withPool(func() { a.app.Send(sel("forceTerminate")) })
				for i := 0; i < 20 && !terminated(a.app); i++ {
					time.Sleep(100 * time.Millisecond)
				}
			}
		}
		var failed []string
		for _, a := range apps {
			withPool(func() {
				cfg := class("NSWorkspaceOpenConfiguration").Send(sel("configuration"))
				cfg.Send(sel("setActivates:"), false)
				class("NSWorkspace").Send(sel("sharedWorkspace")).Send(sel("openApplicationAtURL:configuration:completionHandler:"), a.url, cfg, id(0))
				a.app.Send(sel("release"))
				a.url.Send(sel("release"))
			})
		}
		deadline = time.Now().Add(quitWait)
		for _, a := range apps {
			for !running(a.id) && time.Now().Before(deadline) {
				time.Sleep(200 * time.Millisecond)
			}
			if !running(a.id) {
				failed = append(failed, a.id)
			}
		}
		if done != nil {
			done(failed)
		}
	}()
}

func terminated(app id) bool {
	var t bool
	withPool(func() { t = sendBool(app, "isTerminated") })
	return t
}

func running(bundleID string) bool {
	var n uint
	withPool(func() {
		n = objc.Send[uint](class("NSRunningApplication").Send(sel("runningApplicationsWithBundleIdentifier:"), nsString(bundleID)), sel("count"))
	})
	return n > 0
}

// Ask shows a warning alert with message, info and buttons, the first of
// which is the default, and returns the index of the button pressed.
func Ask(message, info string, buttons ...string) int {
	answer := -1
	withPool(func() {
		class("NSApplication").Send(sel("sharedApplication")).Send(sel("activateIgnoringOtherApps:"), true)
		alert := class("NSAlert").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
		alert.Send(sel("setAlertStyle:"), alertWarning)
		alert.Send(sel("setMessageText:"), nsString(message))
		alert.Send(sel("setInformativeText:"), nsString(info))
		for _, b := range buttons {
			alert.Send(sel("addButtonWithTitle:"), nsString(b))
		}
		answer = objc.Send[int](alert, sel("runModal")) - alertFirst
	})
	return answer
}
