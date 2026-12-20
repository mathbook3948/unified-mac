package barui

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
)

func TestLayoutBarsHoldRunningAppsBySection(t *testing.T) {
	bars := layoutBars([]appRow{
		{id: "com.b", name: "beta", running: true},
		{id: "com.a", name: "Alpha", running: true},
		{id: "com.h", name: "Hidden", running: true, section: menubar.ShowingHidden},
		{id: "com.x", name: "Stopped", running: false},
		{id: "com.o", name: "Off", running: true, off: true},
	})
	if len(bars) != 3 {
		t.Fatalf("%d bars, want 3", len(bars))
	}
	if got := bars[0].Items; len(got) != 2 || got[0].ID != "com.a" || got[1].ID != "com.b" {
		t.Errorf("visible bar = %v, want Alpha then beta", got)
	}
	if got := bars[1].Items; len(got) != 1 || got[0].ID != "com.h" {
		t.Errorf("hidden bar = %v", got)
	}
	if len(bars[2].Items) != 0 || bars[2].Count != "0개" || bars[0].Count != "2개" {
		t.Errorf("counts = %q %q", bars[0].Count, bars[2].Count)
	}
}

func TestRehideLabels(t *testing.T) {
	for s, want := range map[int]string{0: "안 함", 15: "15초 뒤", 60: "1분 뒤"} {
		if got := rehideLabel(s); got != want {
			t.Errorf("rehideLabel(%d) = %q, want %q", s, got, want)
		}
	}
}

type noHider struct{}

func (noHider) Apply([]string) ([]string, error) { return nil, nil }

func TestRegisterHotkeysReportsUnreadableShortcuts(t *testing.T) {
	st := menubar.DefaultSettings()
	st.HiddenKey = "command+§"
	st.AllKey = "control+option+shift+command+k"
	b := &Bar{sections: menubar.NewSections(noHider{}, st)}
	b.registerHotkeys()
	defer func() {
		for _, h := range b.hotkeys {
			h.Unregister()
		}
	}()
	if b.hotkeyErrs[0] == nil {
		t.Error("an unknown key gave no error")
	}
	if b.hotkeyErrs[1] != nil || len(b.hotkeys) != 1 {
		t.Errorf("valid shortcut: err %v, %d registered", b.hotkeyErrs[1], len(b.hotkeys))
	}
}

func TestSpacingLabels(t *testing.T) {
	if spacingLabel(0) != "기본" || spacingLabel(-8) != "좁게" || spacingLabel(3) != "사용자 지정 (3)" {
		t.Errorf("labels: %q %q %q", spacingLabel(0), spacingLabel(-8), spacingLabel(3))
	}
	if len(spacingOffsets) != len(spacingNames) {
		t.Error("every offset needs a name")
	}
}

func TestLayoutBarsDrawSystemItemsAsSymbols(t *testing.T) {
	bars := layoutBars([]appRow{{id: "com.apple.menuextra.wifi", name: "Wi-Fi", symbol: "wifi", running: true, section: menubar.ShowingHidden}})
	items := bars[1].Items
	if len(items) != 1 || items[0].Symbol != "wifi" {
		t.Errorf("hidden bar items %+v", items)
	}
}

func TestMenuBarClickOpenedSomething(t *testing.T) {
	before := map[uint32]int{1: 0, 2: 25}
	if openedAny(before, map[uint32]int{1: 0}) {
		t.Error("a window going away counted as opening")
	}
	if !openedAny(before, map[uint32]int{1: 0, 2: 25, 9: 101}) {
		t.Error("a new menu was missed")
	}
	if menuOpen(before) || !menuOpen(map[uint32]int{3: 101}) {
		t.Error("open menus misread")
	}
}

type hostPrefs map[string]int

func (h hostPrefs) Int(key string) (int, bool) {
	v, ok := h[key]
	return v, ok
}

func (h hostPrefs) SetInt(key string, value int, remove bool) error {
	if remove {
		delete(h, key)
	} else {
		h[key] = value
	}
	return nil
}

func TestHiddenListHasRunningItemsBySection(t *testing.T) {
	st := menubar.DefaultSettings()
	st.Hidden = []string{"com.apple.menuextra.wifi", "io.example.not-running", "com.apple.finder"}
	st.AlwaysHidden = []string{"com.apple.menuextra.sound", "com.apple.menuextra.airdrop"}
	b := &Bar{
		sections: menubar.NewSections(noHider{}, st),
		system:   menubar.NewSystemHider(hostPrefs{"Sound": 18}, menubar.NewJournal(filepath.Join(t.TempDir(), "system.json"))),
	}
	var got []string
	for _, e := range b.hiddenEntries(false) {
		got = append(got, e.id)
	}
	want := []string{"com.apple.finder", "com.apple.menuextra.wifi", "com.apple.menuextra.sound"}
	if !slices.Equal(got, want) {
		t.Errorf("entries %v, want %v", got, want)
	}
}

func TestBarLookFollowsTheSettings(t *testing.T) {
	if l := barLook(menubar.Look{}); len(l.Colors) != 0 || l.BorderWidth != 0 {
		t.Errorf("default look tints: %+v", l)
	}
	l := barLook(menubar.Look{Tint: menubar.TintGradient, Color: "#FF0000", Color2: "#0000FF", Opacity: 0.4, Border: true})
	if len(l.Colors) != 2 || l.Colors[0] != (macos.RGBA{R: 1, A: 0.4}) || l.Colors[1] != (macos.RGBA{B: 1, A: 0.4}) {
		t.Errorf("gradient colors %+v", l.Colors)
	}
	if l.BorderWidth == 0 || l.Border != (macos.RGBA{R: 1, G: 1, B: 1, A: 1}) {
		t.Errorf("border %+v", l)
	}
}

func TestStuckAppsAreSwitchedOffYetDrawn(t *testing.T) {
	allowed := map[string]bool{"com.stuck": false, "com.gone": false, "com.user-on": true, "com.not-ours": false}
	pids := map[string][]int{"com.stuck": {10}, "com.gone": {11}, "com.user-on": {12}, "com.not-ours": {13}}
	got := stuckApps(
		[]string{"com.stuck", "com.gone", "com.user-on", "com.not-ours", "com.unlisted", "com.apple.menuextra.wifi"},
		[]string{"com.stuck", "com.gone", "com.user-on", "com.unlisted", "com.apple.menuextra.wifi"},
		func(id string) (bool, bool) { on, ok := allowed[id]; return on, ok },
		func(id string) []int { return pids[id] },
		map[int]bool{10: true, 12: true, 13: true},
	)
	if !slices.Equal(got, []string{"com.stuck"}) {
		t.Errorf("stuck %v", got)
	}
}

func TestRecoveryRestartsOnceForTheSameApps(t *testing.T) {
	var r recovery
	if !r.shouldRestart([]string{"com.a"}) {
		t.Fatal("first stuck app did not restart MenuBarAgent")
	}
	if r.shouldRestart([]string{"com.a"}) {
		t.Error("restarted again for an app the last restart did not fix")
	}
	if r.shouldRestart([]string{"com.a"}) {
		t.Error("restarted for an app it gave up on")
	}
	if !r.shouldRestart([]string{"com.a", "com.b"}) {
		t.Error("a newly stuck app did not restart MenuBarAgent")
	}
	r.reset()
	if !r.shouldRestart([]string{"com.a"}) {
		t.Error("reset did not let it try com.a again")
	}
}

func TestRecoveryForgetsAnAppARestartFixed(t *testing.T) {
	var r recovery
	r.shouldRestart([]string{"com.a"})
	r.shouldRestart(nil)
	if !r.shouldRestart([]string{"com.a"}) {
		t.Error("an app stuck again after a fix did not restart MenuBarAgent")
	}
}
