package main

import (
	"errors"
	"log"
	"slices"
	"strconv"

	"github.com/mathbook3948/unified-mac/internal/keymap"
	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/settingsui"
)

func allowed(p *macos.Page) macos.View {
	return p.HStack(4, p.Symbol("checkmark.circle.fill", 13, "systemGreenColor"), p.Label("허용됨", macos.TextSecondary))
}

func (m *menuBar) generalPane() settingsui.Pane {
	return settingsui.Pane{
		ID:          "general",
		SidebarPane: macos.SidebarPane{Title: "일반", Subtitle: "자동 실행, 잠자기 방지, 권한", Symbol: "gearshape"},
		Build:       m.general,
	}
}

func (m *menuBar) general(p *macos.Page) macos.View {
	accessibility := allowed(p)
	if !macos.AccessibilityAllowed(false) {
		accessibility = p.Button("허용…", false, macos.AskAccessibility)
	}
	screen := allowed(p)
	if !macos.ScreenCaptureAllowed() {
		screen = p.Button("허용…", false, func() {
			macos.AskScreenCapture()
			macos.OpenPrivacySettings("Privacy_ScreenCapture")
		})
	}
	controlCenter := allowed(p)
	if !m.bar.HasAccess() {
		controlCenter = p.Button("파일 선택…", false, func() {
			macos.Do(func() {
				m.bar.GrantAccess()
				m.settings.Refresh()
			})
		})
	}
	login := macos.LoginItemStatus()
	openAtLogin := p.Switch(login != macos.LoginItemOff, func(on bool) {
		macos.Do(func() {
			if err := macos.SetOpensAtLogin(on); err != nil {
				log.Print(err)
			}
			m.settings.Refresh()
		})
	})
	if login == macos.LoginItemNeedsApproval {
		openAtLogin = p.HStack(8, p.Button("승인…", false, macos.OpenLoginItemsSettings), openAtLogin)
	}
	return p.VStack(8,
		p.Label("자동 실행", macos.TextHeadline),
		p.Group(p.Row("로그인할 때 열기", openAtLogin)),
		p.Space(12),
		p.Label("잠자기 방지", macos.TextHeadline),
		p.Group(p.Row("잠자기 방지", p.Switch(m.awake != nil, func(bool) { macos.Do(m.toggleAwake) }))),
		p.Space(12),
		p.Label("권한", macos.TextHeadline),
		p.Group(
			p.Row(macos.ControlPermission, accessibility),
			p.Row("화면 기록", screen),
			p.Row("Control Center 설정 파일", controlCenter),
		),
	)
}

func (m *menuBar) batteryPane() settingsui.Pane {
	return settingsui.Pane{
		ID:          "battery",
		SidebarPane: macos.SidebarPane{Title: "배터리", Subtitle: "충전 제한", Symbol: "battery.75percent"},
		Build:       m.battery,
	}
}

func chargeLabel(limit int) string {
	if limit == macos.NoChargeLimit {
		return "끔"
	}
	return strconv.Itoa(limit) + "%"
}

func powerLabel(b macos.Battery) string {
	switch {
	case b.Charging:
		return "충전 중"
	case b.PluggedIn:
		return "전원 연결됨, 충전 안 함"
	}
	return "배터리 사용 중"
}

func (m *menuBar) battery(p *macos.Page) macos.View {
	b, ok := macos.BatteryState()
	limits, err := macos.ChargeLimits()
	if !ok || errors.Is(err, macos.ErrNoBattery) {
		return p.VStack(8, p.Label("이 Mac에는 내장 배터리가 없어요.", macos.TextSecondary))
	}
	views := []macos.View{
		p.Label("지금", macos.TextHeadline),
		p.Group(
			p.Row("배터리", p.Label(strconv.Itoa(b.Percent)+"%", macos.TextSecondary)),
			p.Row("전원", p.Label(powerLabel(b), macos.TextSecondary)),
		),
		p.Space(12),
		p.Label("충전 제한", macos.TextHeadline),
	}
	if err != nil {
		log.Print(err)
		return p.VStack(8, append(views, p.Label("충전 제한을 읽지 못했어요: "+err.Error(), macos.TextFootnote))...)
	}
	current, err := macos.ChargeLimit()
	if err != nil {
		log.Print(err)
	}
	labels := make([]string, len(limits))
	for i, l := range limits {
		labels[i] = chargeLabel(l)
	}
	selected := max(slices.Index(limits, current), 0)
	views = append(views,
		p.Group(p.Row("여기까지만 충전", p.PopUp(labels, selected, func(i int) {
			macos.Do(func() {
				if err := macos.SetChargeLimit(limits[i]); err != nil {
					log.Print(err)
				}
				m.settings.Refresh()
			})
		}))),
	)
	return p.VStack(8, views...)
}

func (m *menuBar) keyboardPane() settingsui.Pane {
	return settingsui.Pane{
		ID:          "keyboard",
		SidebarPane: macos.SidebarPane{Title: "키보드", Subtitle: "키 바꾸기", Symbol: "keyboard"},
		Build:       m.keyboard,
	}
}

func keyboardName(kb keymap.Keyboard) string {
	if kb.VendorID == keymap.BuiltIn.VendorID && kb.ProductID == keymap.BuiltIn.ProductID {
		return "내장 키보드"
	}
	return kb.Name
}

func remapLabel(r keymap.Remap) string {
	if r.To == "f19" {
		return "F19 (한/영 전환)"
	}
	return r.To.Label()
}

func (m *menuBar) setKeyboardOn(i int, on bool) {
	m.cfg.Keyboards[i].Off = !on
	if err := keymap.Apply(m.cfg.Keyboards[i : i+1]); err != nil {
		log.Print(err)
	}
	saveConfig(*m.cfg)
	m.settings.Refresh()
}

func (m *menuBar) keyboard(p *macos.Page) macos.View {
	var views []macos.View
	for i, kb := range m.cfg.Keyboards {
		rows := []macos.View{p.Row("키 바꾸기", p.Switch(!kb.Off, func(on bool) {
			macos.Do(func() { m.setKeyboardOn(i, on) })
		}))}
		for _, r := range kb.Remaps {
			rows = append(rows, p.Row(r.From.Label(), p.Label("→ "+remapLabel(r), macos.TextSecondary)))
		}
		views = append(views, p.Label(keyboardName(kb), macos.TextHeadline), p.Group(rows...), p.Space(12))
	}
	if len(views) == 0 {
		views = append(views, p.Label("바꾸는 키가 없어요.", macos.TextSecondary))
	}
	return p.VStack(8, views...)
}
