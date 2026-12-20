package main

import (
	"strconv"
	"time"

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
		"q": m.app.Quit,
	})
}

func (m *menuBar) openSettings() {
	m.popover.Close()
	m.settings.Open("")
}

func awakeLabel(started, now time.Time) string {
	d := now.Sub(started)
	switch {
	case d < time.Minute:
		return "제한 없음 · 방금 켬"
	case d < time.Hour:
		return "제한 없음 · " + strconv.Itoa(int(d.Minutes())) + "분째"
	}
	h := int(d.Hours())
	return "제한 없음 · " + strconv.Itoa(h) + "시간 " + strconv.Itoa(int(d.Minutes())-h*60) + "분째"
}

func batteryTint(b macos.Battery) string {
	switch {
	case b.PluggedIn:
		return "systemGreenColor"
	case b.Percent <= 20:
		return "systemRedColor"
	}
	return "secondaryLabelColor"
}

func chargeSummary(b macos.Battery) string {
	power := powerLabel(b)
	limit, err := macos.ChargeLimit()
	if err != nil || limit == macos.NoChargeLimit {
		return power
	}
	return "충전 제한 " + chargeLabel(limit) + " · " + power
}

func (m *menuBar) dashboard(p *macos.Page) macos.View {
	awakeText := "꺼짐"
	if m.awake != nil {
		awakeText = awakeLabel(m.awake.Started, time.Now())
	}
	views := []macos.View{
		p.Line(p.Label("잠자기 방지", macos.TextHeadline), p.Switch(m.awake != nil, func(bool) { later(m.toggleAwake) })),
		p.Label(awakeText, macos.TextSecondary),
		p.Space(2),
		p.Separator(),
	}
	if b, ok := macos.BatteryState(); ok {
		marker := 0.0
		if limit, err := macos.ChargeLimit(); err == nil && limit < macos.NoChargeLimit {
			marker = float64(limit) / 100
		}
		views = append(views,
			p.Space(2),
			p.Line(p.Label("배터리", macos.TextHeadline), p.Label(strconv.Itoa(b.Percent)+"%", macos.TextSecondary)),
			p.Level(levelWidth, float64(b.Percent)/100, marker, batteryTint(b)),
			p.Label(chargeSummary(b), macos.TextSecondary),
			p.Space(2),
			p.Separator(),
		)
	}
	views = append(views,
		p.Space(2),
		p.Line(p.Label("메뉴 막대", macos.TextHeadline), p.Label("숨긴 항목 "+strconv.Itoa(m.bar.HiddenCount())+"개", macos.TextSecondary)),
		p.Space(2),
		p.Separator(),
	)
	return p.VStack(4,
		p.Indented(6, views...),
		p.MenuRow("설정…", "⌘,", m.openSettings),
		p.MenuRow("UnifiedMac 종료", "⌘Q", m.app.Quit),
	)
}
