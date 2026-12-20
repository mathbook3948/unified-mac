package macos

import (
	"bytes"
	"errors"
	"testing"

	"github.com/ebitengine/purego/objc"
)

func TestLookUpAppFindsFinder(t *testing.T) {
	var info AppInfo
	var ok bool
	onMain(func() { info, ok = LookUpApp("com.apple.finder", 64) })
	if !ok {
		t.Fatal("Finder not found")
	}
	if info.Name != "Finder" {
		t.Errorf("name = %q, want Finder", info.Name)
	}
	if !bytes.HasPrefix(info.Icon, []byte("\x89PNG")) {
		t.Errorf("icon is not a PNG (%d bytes)", len(info.Icon))
	}
}

func TestLookUpAppMissesUnknownApps(t *testing.T) {
	var ok bool
	onMain(func() { _, ok = LookUpApp("io.github.mathbook3948.no-such-app", 64) })
	if ok {
		t.Error("found an app that does not exist")
	}
}

func TestWatchMouseStartsAndStops(t *testing.T) {
	onMain(func() {
		class("NSApplication").Send(sel("sharedApplication"))
		m := WatchMouse(func() {}, func(float64) {}, func() {})
		if len(m.monitors) != 2 {
			t.Errorf("%d monitors installed, want 2", len(m.monitors))
		}
		m.Stop()
		_ = MouseInMenuBar()
		_ = OptionKeyDown()
	})
}

func TestLookUpAppSaysWhetherItRuns(t *testing.T) {
	var info AppInfo
	onMain(func() { info, _ = LookUpApp("com.apple.finder", 32) })
	if !info.Running {
		t.Error("Finder not reported as running")
	}
}

func TestMenuBarBackdropIsAPNG(t *testing.T) {
	var png []byte
	onMain(func() { png = MenuBarBackdrop(800) })
	if png == nil {
		t.Skip("no readable desktop picture")
	}
	if string(png[1:4]) != "PNG" {
		t.Errorf("desktop picture starts with %q", png[:8])
	}
}

func TestOtherWindowsLeavesOutThisApp(t *testing.T) {
	var own uint32
	onMain(func() {
		w := class("NSWindow").Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"), rect{X: 100, Y: 100, W: 200, H: 120}, uint(1), uint(2), false)
		w.Send(sel("orderFrontRegardless"))
		own = objc.Send[uint32](w, sel("windowNumber"))
		defer w.Send(sel("close"))
		if _, ok := OtherWindows()[own]; ok {
			t.Error("listed this app's own window")
		}
	})
	if len(OtherWindows()) == 0 {
		t.Log("no other windows on screen")
	}
}

func TestMenuBarItemsOfAMissingAppFails(t *testing.T) {
	if _, err := MenuBarItems("io.example.not-running"); err == nil {
		t.Error("found items of an app that is not running")
	}
	if err := (MenuBarItem{PID: -1}).Press(); err == nil {
		t.Error("pressed an item of no process")
	}
	_ = AccessibilityAllowed(false)
}

func TestMenusTakeIconsAndSeparators(t *testing.T) {
	onMain(func() {
		withPool(func() {
			m := newMenu([]MenuItem{
				{Title: "Wi-Fi", Symbol: "wifi", OnClick: func() {}},
				{Separator: true},
				{Title: "Broken icon", Icon: []byte("not a png")},
			})
			defer m.release()
			if n := objc.Send[int](m.id, sel("numberOfItems")); n != 3 {
				t.Fatalf("%d rows", n)
			}
			if m.id.Send(sel("itemAtIndex:"), 0).Send(sel("image")) == 0 {
				t.Error("symbol row has no image")
			}
			if !objc.Send[bool](m.id.Send(sel("itemAtIndex:"), 1), sel("isSeparatorItem")) {
				t.Error("row 2 is not a separator")
			}
		})
	})
}

func TestOverlayCoversEachMenuBarAndGoesAway(t *testing.T) {
	onMain(func() {
		o := &MenuBarOverlay{}
		o.SetLook(BarLook{Colors: []RGBA{{1, 0, 0, 0.01}}})
		defer o.SetLook(BarLook{})
		if len(o.panels) == 0 || len(o.panels) != len(o.frames) {
			t.Fatalf("%d panels for %d menu bars", len(o.panels), len(o.frames))
		}
		f := o.frames[0]
		if f.H <= 0 || f.W <= 0 {
			t.Errorf("menu bar frame %+v", f)
		}
		o.SetLook(BarLook{Colors: []RGBA{{0, 0, 1, 0.01}}, Rounded: true})
		if len(o.panels) != len(o.frames) {
			t.Error("changing the look rebuilt the panels")
		}
		o.SetLook(BarLook{})
		if len(o.panels) != 0 {
			t.Error("panels left after clearing the look")
		}
	})
}

func TestMenuBarAgentIsFound(t *testing.T) {
	if menuBarAgentPID() == 0 {
		t.Skip("MenuBarAgent not running")
	}
	if _, err := DrawnMenuBarApps(); err != nil && !errors.Is(err, ErrNoAccessibility) {
		t.Errorf("reading the menu bar: %v", err)
	}
}
