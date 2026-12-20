package macos

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
)

const relaunchProbe = "io.github.mathbook3948.unifiedmac.relaunch-probe"

func probeApp(t *testing.T) string {
	t.Helper()
	app := filepath.Join(t.TempDir(), "RelaunchProbe.app")
	if err := os.MkdirAll(filepath.Join(app, "Contents/MacOS"), 0o755); err != nil {
		t.Fatal(err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>` + relaunchProbe + `</string>
<key>CFBundleExecutable</key><string>probe</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>LSUIElement</key><true/>
</dict></plist>`
	os.WriteFile(filepath.Join(app, "Contents/Info.plist"), []byte(plist), 0o644)
	os.WriteFile(filepath.Join(app, "Contents/MacOS/probe"), []byte("#!/bin/sh\nsleep 60\n"), 0o755)
	return app
}

func probePIDs() []int {
	var pids []int
	onMain(func() {
		list := class("NSRunningApplication").Send(sel("runningApplicationsWithBundleIdentifier:"), nsString(relaunchProbe))
		for i := range objc.Send[uint](list, sel("count")) {
			pids = append(pids, objc.Send[int](list.Send(sel("objectAtIndex:"), i), sel("processIdentifier")))
		}
	})
	return pids
}

func TestRelaunchAppsStartsANewProcess(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("opens an app")
	}
	app := probeApp(t)
	if err := exec.Command("open", "-g", app).Run(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec.Command("pkill", "-f", filepath.Join(app, "Contents/MacOS/probe")).Run() })
	var before []int
	for i := 0; i < 50 && len(before) == 0; i++ {
		time.Sleep(100 * time.Millisecond)
		before = probePIDs()
	}
	if len(before) == 0 {
		t.Fatal("probe app did not start")
	}
	result := make(chan Relaunched, 1)
	onMain(func() {
		RelaunchApps([]string{relaunchProbe}, []string{relaunchProbe}, func(r Relaunched) { result <- r })
	})
	select {
	case r := <-result:
		if len(r.StillOpen) != 0 || len(r.NotReopened) != 0 {
			t.Fatalf("relaunch = %+v", r)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("relaunch never finished")
	}
	after := probePIDs()
	if len(after) != 1 || after[0] == before[0] {
		t.Errorf("pids before %v, after %v", before, after)
	}
}

func TestRelaunchAppsLeavesAnAppThatWillNotQuit(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("opens an app")
	}
	app := probeApp(t)
	if err := exec.Command("open", "-g", app).Run(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec.Command("pkill", "-f", filepath.Join(app, "Contents/MacOS/probe")).Run() })
	var before []int
	for i := 0; i < 50 && len(before) == 0; i++ {
		time.Sleep(100 * time.Millisecond)
		before = probePIDs()
	}
	if len(before) == 0 {
		t.Fatal("probe app did not start")
	}
	result := make(chan Relaunched, 1)
	onMain(func() { RelaunchApps([]string{relaunchProbe}, nil, func(r Relaunched) { result <- r }) })
	select {
	case r := <-result:
		if len(r.StillOpen) != 1 || r.StillOpen[0] != relaunchProbe {
			t.Fatalf("relaunch = %+v, want the probe still open", r)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("relaunch never finished")
	}
	if after := probePIDs(); len(after) != 1 || after[0] != before[0] {
		t.Errorf("pids before %v, after %v", before, after)
	}
}
