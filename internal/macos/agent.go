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

// DrawnMenuBarApps lists the processes whose items MenuBarAgent draws in
// the menu bar now. It needs Accessibility.
func DrawnMenuBarApps() (map[int]bool, error) {
	if err := loadAX(); err != nil {
		return nil, err
	}
	if !AccessibilityAllowed(false) {
		return nil, ErrNoAccessibility
	}
	pid := menuBarAgentPID()
	if pid == 0 {
		return nil, ErrNoMenuBarAgent
	}
	drawn := map[int]bool{}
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
					var owner int32
					if ax.getPID(kids.Send(sel("objectAtIndex:"), k), &owner) == 0 && int(owner) != pid {
						drawn[int(owner)] = true
					}
				}
			}
		}
	})
	return drawn, nil
}

// PIDsOf lists the running processes of bundleID.
func PIDsOf(bundleID string) []int {
	var pids []int
	withPool(func() { pids = pidsOf(bundleID) })
	return pids
}
