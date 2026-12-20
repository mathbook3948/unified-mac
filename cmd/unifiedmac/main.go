package main

import (
	"errors"
	"log"
	"strconv"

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
	items := []macos.MenuItem{
		{Title: "잠자기 방지", Checked: m.awake != nil, OnClick: m.toggleAwake},
	}
	if row, ok := m.chargeRow(); ok {
		items = append(items, row)
	}
	items = append(items, macos.MenuItem{Title: "UnifiedMac 종료", Key: "q", OnClick: m.app.Quit})
	m.icon.SetMenu(items)
}

// chargeRow is the charge limit submenu, or false on a Mac that cannot
// limit charging.
func (m *menuBar) chargeRow() (macos.MenuItem, bool) {
	limits, err := macos.ChargeLimits()
	if err != nil {
		if !errors.Is(err, macos.ErrNoBattery) {
			log.Print(err)
		}
		return macos.MenuItem{}, false
	}
	current, err := macos.ChargeLimit()
	if err != nil {
		log.Print(err)
	}
	row := macos.MenuItem{Title: "충전 제한: " + chargeLabel(current)}
	for _, limit := range limits {
		row.Items = append(row.Items, macos.MenuItem{
			Title:   chargeLabel(limit),
			Checked: limit == current,
			OnClick: func() {
				if err := macos.SetChargeLimit(limit); err != nil {
					log.Print(err)
				}
				fyne.Do(m.refresh)
			},
		})
	}
	return row, true
}

func chargeLabel(limit int) string {
	if limit == macos.NoChargeLimit {
		return "끔"
	}
	return strconv.Itoa(limit) + "%"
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
