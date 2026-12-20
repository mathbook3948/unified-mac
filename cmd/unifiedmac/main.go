package main

import (
	"log"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/mathbook3948/unified-mac/internal/awake"
	"github.com/mathbook3948/unified-mac/internal/barui"
	"github.com/mathbook3948/unified-mac/internal/config"
	"github.com/mathbook3948/unified-mac/internal/keymap"
	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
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

func newBar(a fyne.App, cfg *config.Config) *barui.Bar {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("menu bar: %v", err)
	}
	journal := filepath.Join(dir, "UnifiedMac", "menubar-hidden.json")
	return barui.New(a, appID, cfg.MenuBar, cfg.AllowListAccess, journal, func(s menubar.Settings, access []byte) {
		cfg.MenuBar, cfg.AllowListAccess = s, access
		path, err := config.Path()
		if err == nil {
			err = config.Save(path, *cfg)
		}
		if err != nil {
			log.Printf("config: %v", err)
		}
	})
}

type menuBar struct {
	app   fyne.App
	icon  *macos.StatusItem
	awake *awake.Session
	bar   *barui.Bar
}

func (m *menuBar) refresh() {
	m.icon.SetMenu([]macos.MenuItem{
		{Title: "잠자기 방지", Checked: m.awake != nil, OnClick: m.toggleAwake},
		{Title: "메뉴 막대 정리…", OnClick: m.bar.OpenSettings},
		{Title: "UnifiedMac 종료", Key: "q", OnClick: m.app.Quit},
	})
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
	fyne.Do(m.refresh)
}

func main() {
	cfg := loadConfig()
	a := app.NewWithID(appID)
	m := &menuBar{app: a, bar: newBar(a, &cfg)}
	a.Lifecycle().SetOnStarted(func() {
		macos.SetAccessory()
		m.icon = macos.NewStatusItem("UnifiedMac")
		m.icon.SetSymbol("square.grid.2x2", "UnifiedMac")
		m.refresh()
		if err := keymap.Apply(cfg.Keyboards); err != nil {
			log.Print(err)
		}
		m.bar.Start()
	})
	a.Lifecycle().SetOnStopped(func() {
		if err := keymap.Clear(cfg.Keyboards); err != nil {
			log.Print(err)
		}
		m.bar.Stop()
	})
	a.Run()
}
