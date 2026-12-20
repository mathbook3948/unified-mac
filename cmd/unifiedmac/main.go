package main

import (
	_ "embed"
	"log"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/mathbook3948/unified-mac/internal/awake"
	"github.com/mathbook3948/unified-mac/internal/barui"
	"github.com/mathbook3948/unified-mac/internal/clipboard"
	"github.com/mathbook3948/unified-mac/internal/clipui"
	"github.com/mathbook3948/unified-mac/internal/config"
	"github.com/mathbook3948/unified-mac/internal/keymap"
	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
	"github.com/mathbook3948/unified-mac/internal/settingsui"
)

const appID = "io.github.mathbook3948.unifiedmac"

func loadConfig() config.Config {
	path, err := config.Path()
	if err != nil {
		log.Printf("config: %v; using defaults", err)
		return config.Default()
	}
	c, err := config.Load(path)
	if err != nil {
		log.Printf("config %s: %v; using defaults", path, err)
		return config.Default()
	}
	return c
}

func saveConfig(cfg config.Config) {
	path, err := config.Path()
	if err == nil {
		err = config.Save(path, cfg)
	}
	if err != nil {
		log.Printf("config: %v", err)
	}
}

func newBar(a fyne.App, cfg *config.Config) *barui.Bar {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("menu bar: %v", err)
	}
	journal := filepath.Join(dir, "UnifiedMac", "menubar-hidden.json")
	return barui.New(a, appID, cfg.MenuBar, cfg.AllowListAccess, journal, func(s menubar.Settings, access []byte) {
		cfg.MenuBar, cfg.AllowListAccess = s, access
		saveConfig(*cfg)
	})
}

func clipboardStore() clipboard.Store {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("clipboard: %v", err)
	}
	return clipboard.Store{Dir: filepath.Join(dir, "UnifiedMac", "clipboard")}
}

type menuBar struct {
	app      fyne.App
	cfg      *config.Config
	icon     *macos.StatusItem
	awake    *awake.Session
	bar      *barui.Bar
	settings *settingsui.Window
	popover  *macos.Popover
	shown    dashboardViews
}

func (m *menuBar) refresh() {
	if m.popover.Shown() {
		m.shown.update(m.awake)
	}
}

func (m *menuBar) toggleAwake() {
	if m.awake != nil {
		if err := m.awake.Stop(); err != nil {
			log.Print(err)
			return
		}
		m.awake = nil
	} else {
		s, err := awake.Start()
		if err != nil {
			log.Print(err)
			return
		}
		m.awake = s
	}
	fyne.Do(func() {
		m.refresh()
		m.settings.Refresh()
	})
}

//go:embed icon/MenuBarIcon.png
var menuBarIcon []byte

func main() {
	cfg := loadConfig()
	a := app.NewWithID(appID)
	clip, err := clipui.New(a, cfg.Clipboard, clipboardStore())
	if err != nil {
		log.Fatalf("clipboard: %v", err)
	}
	m := &menuBar{app: a, cfg: &cfg, bar: newBar(a, &cfg), settings: &settingsui.Window{}}
	clip.OnSettings = func() { m.settings.Open(clipui.PaneID) }
	m.settings.Add(m.generalPane(), clip.Pane(m.settings, func(s clipboard.Settings) {
		cfg.Clipboard = s
		saveConfig(cfg)
	}), m.batteryPane(), m.keyboardPane())
	m.settings.Add(m.bar.Panes(m.settings)...)
	a.Lifecycle().SetOnStarted(func() {
		macos.SetAccessory()
		m.icon = macos.NewStatusItem("UnifiedMac")
		m.icon.SetImage(menuBarIcon, 22, 16, "UnifiedMac")
		m.popover = macos.NewPopover()
		m.icon.SetAction(func(bool) { m.toggleDashboard() })
		if err := keymap.Apply(cfg.Keyboards); err != nil {
			log.Print(err)
		}
		if err := clip.Start(); err != nil {
			log.Printf("clipboard: %v", err)
		}
		m.bar.Start()
	})
	a.Lifecycle().SetOnStopped(func() {
		if err := keymap.Clear(cfg.Keyboards); err != nil {
			log.Print(err)
		}
		clip.Stop()
		m.bar.Stop()
	})
	a.Run()
}
