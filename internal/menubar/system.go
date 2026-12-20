package menubar

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// SystemItem is a menu bar item macOS draws itself. Each has its own
// preference in com.apple.controlcenter for this Mac, the one behind its
// switch in System Settings › Menu Bar. Default says whether the item can
// show when its key is missing.
type SystemItem struct {
	ID      string
	Key     string
	Name    string
	Symbol  string
	Default bool
}

// SystemHidden is the value that hides a system item. 2 shows it when
// active, 18 always shows it, and a missing key means its default.
const SystemHidden = 8

const systemPrefix = "com.apple.menuextra."

// SystemItems are the items that can be hidden this way, as measured by
// Chest on macOS 27. The clock and Control Center have no switch.
var SystemItems = []SystemItem{
	{"com.apple.menuextra.wifi", "WiFi", "Wi-Fi", "wifi", true},
	{"com.apple.menuextra.bluetooth", "Bluetooth", "Bluetooth", "bluetooth", false},
	{"com.apple.menuextra.airdrop", "AirDrop", "AirDrop", "airdrop", false},
	{"com.apple.menuextra.focusmode", "FocusModes", "집중 모드", "moon.fill", true},
	{"com.apple.menuextra.screen-mirroring", "ScreenMirroring", "화면 미러링", "rectangle.on.rectangle", true},
	{"com.apple.menuextra.display", "Display", "디스플레이", "sun.max.fill", true},
	{"com.apple.menuextra.sound", "Sound", "사운드", "speaker.wave.2.fill", true},
	{"com.apple.menuextra.now-playing", "NowPlaying", "지금 재생 중", "play.fill", true},
	{"com.apple.menuextra.user", "UserSwitcher", "빠른 사용자 전환", "person.crop.circle", false},
	{"com.apple.menuextra.timer", "Timer", "타이머", "timer", false},
	{"com.apple.menuextra.TimeMachine", "TimeMachine", "Time Machine", "clock.arrow.circlepath", false},
	{"com.apple.menuextra.vpn", "VPN", "VPN", "network.badge.shield.half.filled", false},
}

// IsSystem says whether id names a system item rather than an app.
func IsSystem(id string) bool {
	return strings.HasPrefix(id, systemPrefix)
}

func systemItem(id string) (SystemItem, bool) {
	i := slices.IndexFunc(SystemItems, func(s SystemItem) bool { return s.ID == id })
	if i < 0 {
		return SystemItem{}, false
	}
	return SystemItems[i], true
}

// HostPrefs reads and writes integer keys of com.apple.controlcenter for
// this Mac.
type HostPrefs interface {
	Int(key string) (int, bool)
	SetInt(key string, value int, remove bool) error
}

// SystemHider hides system items by setting their keys to SystemHidden,
// and shows them by putting back the value it replaced. It keeps those
// values in a journal file, so a crash is undone at the next launch and an
// item the user hid in System Settings is never shown.
type SystemHider struct {
	prefs   HostPrefs
	journal string
	saved   map[string]*int
	loaded  bool
}

// NewSystemHider keeps its journal at journalPath.
func NewSystemHider(prefs HostPrefs, journalPath string) *SystemHider {
	return &SystemHider{prefs: prefs, journal: journalPath, saved: map[string]*int{}}
}

// Apply hides exactly the system items in hide and shows every one it hid
// before that is not in hide. IDs that are not system items are ignored.
// It saves an item's old value in the journal before hiding it, and drops
// the value only after the item is shown again, so a crash between the
// two never leaves an item hidden with nothing to restore it from.
func (h *SystemHider) Apply(hide []string) ([]string, error) {
	if err := h.load(); err != nil {
		return nil, err
	}
	var toHide []SystemItem
	for _, id := range hide {
		item, ok := systemItem(id)
		if !ok {
			continue
		}
		v, found := h.prefs.Int(item.Key)
		if found && v == SystemHidden {
			continue
		}
		if _, ours := h.saved[id]; !ours {
			if found {
				h.saved[id] = &v
			} else {
				h.saved[id] = nil
			}
		}
		toHide = append(toHide, item)
	}
	if len(toHide) > 0 {
		if err := h.save(); err != nil {
			return nil, err
		}
	}
	var errs []error
	for _, item := range toHide {
		if err := h.prefs.SetInt(item.Key, SystemHidden, false); err != nil {
			errs = append(errs, err)
		}
	}
	for id, old := range h.saved {
		if slices.Contains(hide, id) {
			continue
		}
		item, ok := systemItem(id)
		if !ok {
			delete(h.saved, id)
			continue
		}
		if v, found := h.prefs.Int(item.Key); found && v == SystemHidden {
			var err error
			if old == nil {
				err = h.prefs.SetInt(item.Key, 0, true)
			} else {
				err = h.prefs.SetInt(item.Key, *old, false)
			}
			if err != nil {
				errs = append(errs, err)
				continue
			}
		}
		delete(h.saved, id)
	}
	errs = append(errs, h.save())
	return nil, errors.Join(errs...)
}

// Hidden lists the system items this SystemHider has hidden, sorted.
func (h *SystemHider) Hidden() []string {
	ids := make([]string, 0, len(h.saved))
	for id := range h.saved {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// Present lists the system items that are in the menu bar or can show
// there when active, plus those this SystemHider hid. Items the user
// switched off in System Settings are left out.
func (h *SystemHider) Present() []SystemItem {
	if err := h.load(); err != nil {
		return nil
	}
	var items []SystemItem
	for _, item := range SystemItems {
		v, found := h.prefs.Int(item.Key)
		_, ours := h.saved[item.ID]
		switch {
		case ours, found && v != SystemHidden, !found && item.Default:
			items = append(items, item)
		}
	}
	return items
}

func (h *SystemHider) load() error {
	if h.loaded {
		return nil
	}
	data, err := os.ReadFile(h.journal)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err == nil {
		var saved map[string]*int
		if err := json.Unmarshal(data, &saved); err != nil {
			return err
		}
		for id, v := range saved {
			h.saved[id] = v
		}
	}
	h.loaded = true
	return nil
}

func (h *SystemHider) save() error {
	data, err := json.Marshal(h.saved)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(h.journal), 0o755); err != nil {
		return err
	}
	tmp := h.journal + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, h.journal)
}

// Split hides apps with Apps and system items with System.
type Split struct {
	Apps   *Hider
	System *SystemHider
}

// Apply hides exactly the apps and system items in hide. System items are
// applied even when the app list cannot be read.
func (s Split) Apply(hide []string) ([]string, error) {
	var apps, system []string
	for _, id := range hide {
		if IsSystem(id) {
			system = append(system, id)
		} else {
			apps = append(apps, id)
		}
	}
	_, sysErr := s.System.Apply(system)
	unlisted, err := s.Apps.Apply(apps)
	return unlisted, errors.Join(err, sysErr)
}
