package barui

import (
	"log"
	"slices"
	"time"

	"fyne.io/fyne/v2"

	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
)

const (
	verifyAfter  = 1500 * time.Millisecond
	restartEvery = 30 * time.Second
)

type allowedFunc func(id string) (allowed, found bool)

func stuckApps(hiding, switchedOff []string, allowed allowedFunc, pids func(string) []int, drawn map[int]bool) []string {
	var stuck []string
	for _, id := range hiding {
		if menubar.IsSystem(id) || !slices.Contains(switchedOff, id) {
			continue
		}
		if on, found := allowed(id); !found || on {
			continue
		}
		if slices.ContainsFunc(pids(id), func(pid int) bool { return drawn[pid] }) {
			stuck = append(stuck, id)
		}
	}
	return stuck
}

type recovery struct {
	tried  []string
	gaveUp []string
}

func (r *recovery) shouldRestart(stuck []string) bool {
	var fresh []string
	for _, id := range stuck {
		switch {
		case slices.Contains(r.gaveUp, id):
		case slices.Contains(r.tried, id):
			r.gaveUp = append(r.gaveUp, id)
		default:
			fresh = append(fresh, id)
		}
	}
	r.tried = fresh
	return len(fresh) > 0
}

func (r *recovery) reset() {
	*r = recovery{}
}

func (b *Bar) verifySoon() {
	if b.verifying != nil || time.Since(b.restarted) < restartEvery {
		return
	}
	b.verifying = time.AfterFunc(verifyAfter, func() {
		fyne.Do(func() {
			b.verifying = nil
			b.verifyHidden()
		})
	})
}

func (b *Bar) verifyHidden() {
	if b.sections.Showing() == menubar.ShowingAll || time.Since(b.restarted) < restartEvery {
		return
	}
	drawn, err := macos.DrawnMenuBarApps()
	if err != nil {
		return
	}
	_, list := b.apps()
	if list == nil {
		return
	}
	stuck := stuckApps(b.sections.Hiding(), b.hider.Hidden(), list.Allowed, macos.PIDsOf, drawn)
	gaveUp := len(b.recovery.gaveUp)
	restart := b.recovery.shouldRestart(stuck)
	if len(b.recovery.gaveUp) > gaveUp {
		log.Printf("menu bar: %v still drawn after restarting MenuBarAgent; not restarting for them again", b.recovery.gaveUp[gaveUp:])
	}
	if !restart {
		return
	}
	log.Printf("menu bar: %v still drawn while switched off; restarting MenuBarAgent", b.recovery.tried)
	b.restartAgent()
}

func (b *Bar) refreshAgent() {
	b.recovery.reset()
	b.restartAgent()
}

func (b *Bar) restartAgent() {
	b.restarted = time.Now()
	if err := macos.RestartMenuBarAgent(); err != nil {
		log.Printf("menu bar: restart MenuBarAgent: %v", err)
	}
}
