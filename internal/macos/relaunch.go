package macos

import (
	"slices"
	"syscall"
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

// Relaunched is how RelaunchApps went. StillOpen are the apps that did not
// quit in time, such as one asking whether to save a document; they were
// left running and not reopened. NotReopened are the apps that quit but
// did not start again.
type Relaunched struct {
	StillOpen   []string
	NotReopened []string
}

// RelaunchApps quits every running app with one of bundleIDs and opens it
// again without bringing it to the front, so it picks up settings it reads
// only at launch. An app in forceQuit that does not quit within five
// seconds is forced to; any other app gets the time to ask about unsaved
// work and is left running. It returns at once and calls done, from
// another goroutine, with what did not go through.
func RelaunchApps(bundleIDs, forceQuit []string, done func(Relaunched)) {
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
		var result Relaunched
		deadline := time.Now().Add(quitWait)
		var quit []runningApp
		for _, a := range apps {
			for !terminated(a.app) && time.Now().Before(deadline) {
				time.Sleep(100 * time.Millisecond)
			}
			if !terminated(a.app) && slices.Contains(forceQuit, a.id) {
				withPool(func() { a.app.Send(sel("forceTerminate")) })
				for i := 0; i < 20 && !terminated(a.app); i++ {
					time.Sleep(100 * time.Millisecond)
				}
			}
			if terminated(a.app) {
				quit = append(quit, a)
			} else {
				result.StillOpen = append(result.StillOpen, a.id)
			}
		}
		withPool(func() {
			for _, a := range apps {
				if !slices.Contains(result.StillOpen, a.id) {
					cfg := class("NSWorkspaceOpenConfiguration").Send(sel("configuration"))
					cfg.Send(sel("setActivates:"), false)
					class("NSWorkspace").Send(sel("sharedWorkspace")).Send(sel("openApplicationAtURL:configuration:completionHandler:"), a.url, cfg, id(0))
				}
				a.app.Send(sel("release"))
				a.url.Send(sel("release"))
			}
		})
		deadline = time.Now().Add(quitWait)
		for _, a := range quit {
			for !running(a.id) && time.Now().Before(deadline) {
				time.Sleep(200 * time.Millisecond)
			}
			if !running(a.id) {
				result.NotReopened = append(result.NotReopened, a.id)
			}
		}
		if done != nil {
			done(result)
		}
	}()
}

func terminated(app id) bool {
	var t bool
	var pid int
	withPool(func() {
		t = sendBool(app, "isTerminated")
		pid = objc.Send[int](app, sel("processIdentifier"))
	})
	return t || (pid > 0 && syscall.Kill(pid, 0) == syscall.ESRCH)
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
