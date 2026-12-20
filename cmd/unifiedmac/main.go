package main

import (
	"log"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2/app"

	"github.com/mathbook3948/unified-mac/internal/clipboard"
	"github.com/mathbook3948/unified-mac/internal/clipui"
	"github.com/mathbook3948/unified-mac/internal/config"
	"github.com/mathbook3948/unified-mac/internal/keymap"
	"github.com/mathbook3948/unified-mac/internal/macos"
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

func clipboardStore() clipboard.Store {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("clipboard: %v", err)
	}
	return clipboard.Store{Dir: filepath.Join(dir, "UnifiedMac", "clipboard")}
}

func main() {
	cfg := loadConfig()
	a := app.NewWithID(appID)
	clip, err := clipui.New(a, cfg.Clipboard, clipboardStore())
	if err != nil {
		log.Fatalf("clipboard: %v", err)
	}
	a.Lifecycle().SetOnStarted(func() {
		macos.SetAccessory()
		icon := macos.NewStatusItem("UnifiedMac")
		icon.SetSymbol("square.grid.2x2", "UnifiedMac")
		icon.SetMenu([]macos.MenuItem{
			{Title: "클립보드 기록", OnClick: clip.Open},
			{Title: "UnifiedMac 종료", Key: "q", OnClick: a.Quit},
		})
		if err := keymap.Apply(cfg.Keyboards); err != nil {
			log.Print(err)
		}
		if err := clip.Start(); err != nil {
			log.Printf("clipboard: %v", err)
		}
	})
	a.Lifecycle().SetOnStopped(func() {
		if err := keymap.Clear(cfg.Keyboards); err != nil {
			log.Print(err)
		}
		clip.Stop()
	})
	a.Run()
}
