package main

import (
	"strconv"

	"github.com/mathbook3948/unified-mac/internal/awake"
	"github.com/mathbook3948/unified-mac/internal/macos"
)

const levelWidth = 252.0

func (m *menuBar) toggleDashboard() {
	if m.popover.Shown() {
		m.popover.Close()
		return
	}
	if m.popover.JustClosed() {
		return
	}
	m.showDashboard()
}

func (m *menuBar) showDashboard() {
	p := macos.NewPage()
	m.popover.Show(m.icon, p, m.dashboard(p), map[string]func(){
		",": m.openSettings,
		"q": macos.Quit,
	})
}

func (m *menuBar) openSettings() {
	m.popover.Close()
	m.settings.Open("")
}

type dashboardViews struct{ awakeSwitch macos.View }

func (d dashboardViews) update(s *awake.Session) { d.awakeSwitch.SetOn(s != nil) }

func batteryTint(b macos.Battery) string {
	switch {
	case b.PluggedIn:
		return "systemGreenColor"
	case b.Percent <= 20:
		return "systemRedColor"
	}
	return "secondaryLabelColor"
}

func powerSymbol(b macos.Battery) string {
	switch {
	case b.Charging:
		return "bolt.fill"
	case b.PluggedIn:
		return "powerplug.fill"
	}
	return ""
}

func (m *menuBar) dashboard(p *macos.Page) macos.View {
	m.shown = dashboardViews{awakeSwitch: p.Switch(m.awake != nil, func(bool) { macos.Do(m.toggleAwake) })}
	views := []macos.View{
		p.Line(p.Label("잠자기 방지", macos.TextHeadline), m.shown.awakeSwitch),
		p.Space(2),
		p.Separator(),
	}
	if b, ok := macos.BatteryState(); ok {
		marker := 0.0
		if limit, err := macos.ChargeLimit(); err == nil && limit < macos.NoChargeLimit {
			marker = float64(limit) / 100
		}
		percent := []macos.View{p.Label(strconv.Itoa(b.Percent)+"%", macos.TextSecondary)}
		if name := powerSymbol(b); name != "" {
			percent = append([]macos.View{p.Symbol(name, 11, "secondaryLabelColor")}, percent...)
		}
		views = append(views,
			p.Space(2),
			p.Line(p.Label("배터리", macos.TextHeadline), p.HStack(4, percent...)),
			p.Level(levelWidth, float64(b.Percent)/100, marker, batteryTint(b)),
			p.Space(2),
			p.Separator(),
		)
	}
	return p.VStack(4,
		p.Indented(6, views...),
		p.MenuRow("설정…", "⌘,", m.openSettings),
		p.MenuRow("UnifiedMac 종료", "⌘Q", macos.Quit),
	)
}
