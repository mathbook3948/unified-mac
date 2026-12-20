// Package barui puts menu bar hiding on screen: the toggle icon, showing on
// hover and scroll, and the window that sorts apps into sections.
package barui

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
	"github.com/mathbook3948/unified-mac/internal/settingsui"
)

const (
	reapplyEvery = 5 * time.Second
	hoverDelay   = 300 * time.Millisecond
	leaveDelay   = time.Second
	clickSettle  = 400 * time.Millisecond
)

// AllowListDomain is Control Center's app list file, without ".plist".
func AllowListDomain() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library/Group Containers/group.com.apple.controlcenter/Library/Preferences/group.com.apple.controlcenter")
}

type prefStore struct{ domain string }

func (s prefStore) Read() ([]byte, error) { return macos.PrefData(s.domain, menubar.AllowListKey) }

func (s prefStore) Write(data []byte) error {
	return macos.SetPrefData(s.domain, menubar.AllowListKey, data)
}

// Saver keeps the settings and the access grant between launches.
type Saver func(settings menubar.Settings, access []byte)

// Bar is menu bar hiding with its icon and settings window.
type Bar struct {
	app        fyne.App
	self       string
	store      prefStore
	hider      *menubar.Hider
	system     *menubar.SystemHider
	sections   *menubar.Sections
	access     []byte
	save       Saver
	icon       *macos.StatusItem
	monitor    *macos.Monitor
	ticker     *time.Ticker
	settings   *settingsui.Window
	hovered    bool
	pending    *time.Timer
	hotkeys    []*macos.Hotkey
	hotkeyErrs map[int]error
	appInfo    map[string]macos.AppInfo
	overlay    macos.MenuBarOverlay
	verifying  *time.Timer
	restarted  time.Time
	recovery   recovery
	snaps      snapshots
	strip      macos.HiddenBar
}

// New prepares menu bar hiding. self is this app's bundle ID, which is
// never hidden. journal is where it remembers what it hid; the system
// items it hid go in a file beside it.
func New(a fyne.App, self string, settings menubar.Settings, access []byte, journal string, save Saver) *Bar {
	store := prefStore{domain: AllowListDomain()}
	hider := menubar.NewHider(store, journal)
	system := menubar.NewSystemHider(controlCenterPrefs{}, strings.TrimSuffix(journal, ".json")+"-system.json")
	b := &Bar{app: a, self: self, store: store, hider: hider, system: system, access: access, save: save}
	b.snaps.dir = filepath.Join(filepath.Dir(journal), "menubar-items")
	b.sections = menubar.NewSections(b, settings)
	b.sections.Schedule = func(d time.Duration, fn func()) func() {
		t := time.AfterFunc(d, func() { fyne.Do(fn) })
		return func() { t.Stop() }
	}
	b.sections.OnChange = func(menubar.Section) {
		b.refreshIcon()
		b.verifySoon()
		b.captureSoon()
	}
	b.sections.OnError = func(err error) { log.Printf("menu bar: %v", err) }
	return b
}

// HasAccess reports whether the app list can be read.
func (b *Bar) HasAccess() bool {
	_, err := b.store.Read()
	return err == nil
}

// Start adds the icon and hides what the settings hide. It must run on the
// main thread.
func (b *Bar) Start() {
	if len(b.access) > 0 {
		if err := macos.OpenBookmark(b.access); err != nil {
			log.Printf("menu bar: renew access: %v", err)
		}
	}
	b.icon = macos.NewStatusItem("UnifiedMacSections")
	b.icon.SetAction(b.clicked)
	b.monitor = macos.WatchMouse(b.mouseMoved, b.scrolled, b.menuBarClicked)
	b.sections.Apply()
	b.refreshIcon()
	b.registerHotkeys()
	b.captureSoon()
	b.overlay.SetLook(barLook(b.sections.Settings().Look))
	b.ticker = time.NewTicker(reapplyEvery)
	go func() {
		for range b.ticker.C {
			fyne.Do(b.reapply)
		}
	}()
}

// Stop shows everything it hid. It must run on the main thread.
func (b *Bar) Stop() {
	if b.ticker != nil {
		b.ticker.Stop()
	}
	if b.monitor != nil {
		b.monitor.Stop()
	}
	if _, err := b.Apply(nil); err != nil {
		log.Printf("menu bar: show all: %v", err)
	}
}

func (b *Bar) reapply() {
	b.overlay.Refresh()
	if b.sections.Showing() != menubar.ShowingAll {
		b.sections.Apply()
	}
}

func (b *Bar) refreshIcon() {
	if b.icon == nil {
		return
	}
	if b.sections.Showing() == menubar.ShowingVisible {
		b.icon.SetSymbol("chevron.left", "숨긴 항목 보기")
	} else {
		b.icon.SetSymbol("chevron.right", "숨기기")
	}
}

func (b *Bar) clicked(right bool) {
	if right {
		b.openList()
		return
	}
	b.hovered = false
	b.toggleStrip(macos.OptionKeyDown())
}

// ShowHidden opens or closes the strip of hidden items, as clicking the
// icon does.
func (b *Bar) ShowHidden() {
	b.toggleStrip(false)
}

func (b *Bar) mouseMoved() {
	if !b.sections.Settings().ShowOnHover {
		return
	}
	in := macos.MouseInMenuBar()
	showing := b.sections.Showing() != menubar.ShowingVisible
	switch {
	case in && !showing:
		b.after(hoverDelay, func() {
			if macos.MouseInMenuBar() && b.sections.Showing() == menubar.ShowingVisible {
				b.hovered = true
				b.sections.Show(menubar.ShowingHidden)
			}
		})
	case !in && showing && b.hovered:
		b.after(leaveDelay, func() {
			if b.hovered && !macos.MouseInMenuBar() {
				b.hovered = false
				b.sections.Hide()
			}
		})
	default:
		b.cancelPending()
	}
}

func (b *Bar) scrolled(dy float64) {
	if !b.sections.Settings().ShowOnScroll || dy == 0 || !macos.MouseInMenuBar() {
		return
	}
	if dy > 0 && b.sections.Showing() == menubar.ShowingVisible {
		b.sections.Show(menubar.ShowingHidden)
	} else if dy < 0 && b.sections.Showing() != menubar.ShowingVisible {
		b.sections.Hide()
	}
}

func (b *Bar) menuBarClicked() {
	if !b.sections.Settings().ShowOnClick || !macos.MouseInMenuBar() {
		return
	}
	before := macos.OtherWindows()
	if menuOpen(before) {
		return
	}
	wasOpen := b.strip.Shown() || b.strip.JustClosed()
	time.AfterFunc(clickSettle, func() {
		fyne.Do(func() {
			switch {
			case wasOpen:
				b.strip.Close()
			case !openedAny(before, macos.OtherWindows()):
				b.showStrip(false)
			}
		})
	})
}

func menuOpen(windows map[uint32]int) bool {
	for _, level := range windows {
		if level == macos.PopUpMenuLevel {
			return true
		}
	}
	return false
}

func openedAny(before, after map[uint32]int) bool {
	for w := range after {
		if _, ok := before[w]; !ok {
			return true
		}
	}
	return false
}

func (b *Bar) after(d time.Duration, fn func()) {
	if b.pending != nil {
		return
	}
	b.pending = time.AfterFunc(d, func() {
		fyne.Do(func() {
			b.pending = nil
			fn()
		})
	})
}

func (b *Bar) cancelPending() {
	if b.pending != nil {
		b.pending.Stop()
		b.pending = nil
	}
}

// GrantAccess asks the user to pick Control Center's app list file, and
// reports whether the list can be read now.
func (b *Bar) GrantAccess() bool {
	bookmark, ok := macos.PickFile(AllowListDomain()+".plist",
		"메뉴 막대 항목을 숨기려면 “group.com.apple.controlcenter.plist”를 선택하세요. UnifiedMac은 이 파일 하나에만 접근해요. 시스템 설정 › 메뉴 막대 › 메뉴 막대에 허용 스위치와 같은 곳이에요.",
		"허용")
	if !ok {
		return false
	}
	if bookmark != nil {
		b.access = bookmark
	}
	b.save(b.sections.Settings(), b.access)
	b.sections.Apply()
	return b.HasAccess()
}

func (b *Bar) setSettings(s menubar.Settings) {
	old := b.sections.Settings()
	b.sections.SetSettings(s)
	b.recovery.reset()
	b.save(s, b.access)
	if old.HiddenKey != s.HiddenKey || old.AllKey != s.AllKey || old.ListKey != s.ListKey {
		b.registerHotkeys()
	}
	if old.Look != s.Look {
		b.overlay.SetLook(barLook(s.Look))
	}
}

func (b *Bar) apps() ([]string, *menubar.AllowList) {
	data, err := b.store.Read()
	if err != nil {
		return nil, nil
	}
	list, err := menubar.ParseAllowList(data)
	if err != nil {
		log.Printf("menu bar: %v", err)
		return nil, nil
	}
	var ids []string
	for _, id := range list.Apps() {
		if id != b.self {
			ids = append(ids, id)
		}
	}
	return ids, list
}

// Apply hides exactly the apps and Apple items in hide. Without access to
// the app list it hides only the Apple items, which need no access.
func (b *Bar) Apply(hide []string) ([]string, error) {
	if b.snaps.holding || b.captureBeforeHiding(hide) {
		return nil, nil
	}
	return b.apply(hide)
}

func (b *Bar) apply(hide []string) ([]string, error) {
	if !b.HasAccess() {
		return b.system.Apply(hide)
	}
	return menubar.Split{Apps: b.hider, System: b.system}.Apply(hide)
}

type controlCenterPrefs struct{}

func (controlCenterPrefs) Int(key string) (int, bool) {
	return macos.HostPrefInt(controlCenter, key)
}

func (controlCenterPrefs) SetInt(key string, value int, remove bool) error {
	return macos.SetHostPrefInt(controlCenter, key, value, remove)
}
