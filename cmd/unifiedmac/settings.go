package main

import (
	"errors"
	"log"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"

	"github.com/mathbook3948/unified-mac/internal/keymap"
	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/settingsui"
)

func later(fn func()) {
	go fyne.Do(fn)
}

func allowed(p *macos.Page) macos.View {
	return p.HStack(4, p.Symbol("checkmark.circle.fill", 13, "systemGreenColor"), p.Label("허용됨", macos.TextSecondary))
}

func (m *menuBar) generalPane() settingsui.Pane {
	return settingsui.Pane{
		ID:          "general",
		SidebarPane: macos.SidebarPane{Title: "일반", Subtitle: "잠자기 방지와 권한", Symbol: "gearshape"},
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
			later(func() {
				m.bar.GrantAccess()
				m.settings.Refresh()
			})
		})
	}
	return p.VStack(8,
		p.Label("잠자기 방지", macos.TextHeadline),
		p.Group(p.Row("잠자기 방지", p.Switch(m.awake != nil, func(bool) { later(m.toggleAwake) }))),
		p.Label("켜 두면 끌 때까지 시간 제한 없이 Mac과 디스플레이가 잠들지 않아요. 메뉴 막대 아이콘에서도 켜고 끌 수 있어요.", macos.TextFootnote),
		p.Space(12),
		p.Label("권한", macos.TextHeadline),
		p.Group(
			p.Row(macos.ControlPermission, accessibility),
			p.Row("화면 기록", screen),
			p.Row("Control Center 설정 파일", controlCenter),
		),
		p.Label(macos.ControlPermission+"(예전 이름 손쉬운 사용)는 클립보드 기록에서 바로 붙여넣기, 숨긴 메뉴 막대 항목을 숨긴 채로 열기, 숨기기가 안 먹힐 때 알아서 고치기에 써요. 허용… 을 누르면 열리는 시스템 설정 목록에서 + 를 누르고 최근 요청의 UnifiedMac을 골라요. 화면 기록은 이 권한과 함께 메뉴 막대 항목을 실제 모양 그대로 보여 주는 데만 써요. 메뉴 막대만 찍고, 잘라 낸 항목 모양만 저장해요. 허용한 뒤 이 창을 다시 열면 반영돼요. Control Center 설정 파일은 앱의 메뉴 막대 항목을 숨기는 데 써요.", macos.TextFootnote),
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
			later(func() {
				if err := macos.SetChargeLimit(limits[i]); err != nil {
					log.Print(err)
				}
				m.settings.Refresh()
			})
		}))),
		p.Label("정한 값에 닿으면 전원이 연결돼 있어도 충전을 멈춰요. macOS가 기억해서 UnifiedMac을 꺼도 유지돼요.", macos.TextFootnote),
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
			later(func() { m.setKeyboardOn(i, on) })
		}))}
		for _, r := range kb.Remaps {
			rows = append(rows, p.Row(r.From.Label(), p.Label("→ "+remapLabel(r), macos.TextSecondary)))
		}
		views = append(views, p.Label(keyboardName(kb), macos.TextHeadline), p.Group(rows...), p.Space(12))
	}
	if len(views) == 0 {
		views = append(views, p.Label("바꾸는 키가 없어요.", macos.TextSecondary))
	}
	return p.VStack(8, append(views,
		p.Label("F19는 이 Mac에서 입력 소스(한/영)를 바꾸는 키예요. Karabiner가 켜져 있으면 키보드를 Karabiner가 잡고 있어서 적용되지 않아요. 외장 키보드는 설정 파일 config.json의 keyboards에 더해요.", macos.TextFootnote),
	)...)
}
