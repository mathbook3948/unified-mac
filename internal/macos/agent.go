package macos

import (
	"errors"
	"syscall"

	"github.com/ebitengine/purego/objc"
)

const menuBarAgentID = "com.apple.MenuBarAgent"

// ErrNoMenuBarAgent means MenuBarAgent is not running.
var ErrNoMenuBarAgent = errors.New("MenuBarAgent not running")

func menuBarAgentPID() int {
	var pid int
	withPool(func() {
		if pids := pidsOf(menuBarAgentID); len(pids) > 0 {
			pid = pids[0]
		}
	})
	return pid
}

// RestartMenuBarAgent quits MenuBarAgent, which launchd starts again at
// once. The menu bar blinks, and MenuBarAgent reads its app list afresh.
func RestartMenuBarAgent() error {
	pid := menuBarAgentPID()
	if pid == 0 {
		return ErrNoMenuBarAgent
	}
	return syscall.Kill(pid, syscall.SIGTERM)
}

func eachDrawnItem(fn func(owner int, element id)) error {
	if err := loadAX(); err != nil {
		return err
	}
	if !AccessibilityAllowed(false) {
		return ErrNoAccessibility
	}
	pid := menuBarAgentPID()
	if pid == 0 {
		return ErrNoMenuBarAgent
	}
	withPool(func() {
		agent := ax.createApplication(int32(pid)).Send(sel("autorelease"))
		ax.setTimeout(agent, axTimeoutSeconds)
		windows := axAttribute(agent, "AXWindows")
		if windows == 0 {
			return
		}
		for i := range objc.Send[uint](windows, sel("count")) {
			slots := axAttribute(windows.Send(sel("objectAtIndex:"), i), "AXChildren")
			if slots == 0 {
				continue
			}
			for j := range objc.Send[uint](slots, sel("count")) {
				kids := axAttribute(slots.Send(sel("objectAtIndex:"), j), "AXChildren")
				if kids == 0 {
					continue
				}
				for k := range objc.Send[uint](kids, sel("count")) {
					kid := kids.Send(sel("objectAtIndex:"), k)
					var owner int32
					if ax.getPID(kid, &owner) == 0 && int(owner) != pid {
						fn(int(owner), kid)
					}
				}
			}
		}
	})
	return nil
}

// DrawnMenuBarApps lists the processes whose items MenuBarAgent draws in
// the menu bar now. It needs Accessibility.
func DrawnMenuBarApps() (map[int]bool, error) {
	drawn := map[int]bool{}
	err := eachDrawnItem(func(owner int, _ id) { drawn[owner] = true })
	return drawn, err
}

// DrawnMenuBarItems maps the bundle ID of each app MenuBarAgent draws
// items for to where those items are on screen. Hidden items have no frame
// and are left out. It needs Accessibility.
func DrawnMenuBarItems() (map[string][]Frame, error) {
	frames := map[string][]Frame{}
	err := eachDrawnItem(func(owner int, element id) {
		app := class("NSRunningApplication").Send(sel("runningApplicationWithProcessIdentifier:"), owner)
		if app == 0 {
			return
		}
		f := axFrame(element)
		if bid := goString(app.Send(sel("bundleIdentifier"))); bid != "" && !f.empty() {
			frames[bid] = append(frames[bid], f)
		}
	})
	return frames, err
}

// PIDsOf lists the running processes of bundleID.
func PIDsOf(bundleID string) []int {
	var pids []int
	withPool(func() { pids = pidsOf(bundleID) })
	return pids
}
