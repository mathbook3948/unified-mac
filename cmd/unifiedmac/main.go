package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/mathbook3948/unified-mac/internal/awake"
	"github.com/mathbook3948/unified-mac/internal/macos"
)

const appID = "io.github.mathbook3948.unifiedmac"

type menuBar struct {
	app   fyne.App
	icon  *macos.StatusItem
	awake *awake.Session
}

func (m *menuBar) refresh() {
	m.icon.SetMenu([]macos.MenuItem{
		{Title: "잠자기 방지", Checked: m.awake != nil, OnClick: m.toggleAwake},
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
	a := app.NewWithID(appID)
	m := &menuBar{app: a}
	a.Lifecycle().SetOnStarted(func() {
		macos.SetAccessory()
		m.icon = macos.NewStatusItem("UnifiedMac")
		m.icon.SetSymbol("square.grid.2x2", "UnifiedMac")
		m.refresh()
	})
	a.Run()
}
