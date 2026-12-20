package macos

import (
	"bytes"
	"testing"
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
		m := WatchMouse(func() {}, func(float64) {})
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
