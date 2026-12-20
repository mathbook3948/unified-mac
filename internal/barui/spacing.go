package barui

import (
	"log"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"

	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
)

const (
	spacingKey     = "NSStatusItemSpacing"
	paddingKey     = "NSStatusItemSelectionPadding"
	defaultSpacing = 16
	controlCenter  = "com.apple.controlcenter"
)

var spacingOffsets = []int{-12, -8, -4, 0, 4, 8}

var spacingNames = []string{"아주 좁게", "좁게", "조금 좁게", "기본", "조금 넓게", "넓게"}

func spacingOffset() int {
	v, ok := macos.HostPrefInt("", spacingKey)
	if !ok {
		return 0
	}
	return v - defaultSpacing
}

func spacingLabel(offset int) string {
	if i := slices.Index(spacingOffsets, offset); i >= 0 {
		return spacingNames[i]
	}
	return "사용자 지정 (" + strconv.Itoa(offset) + ")"
}

func writeSpacing(offset int) error {
	remove := offset == 0
	for _, key := range []string{spacingKey, paddingKey} {
		if err := macos.SetHostPrefInt("", key, defaultSpacing+offset, remove); err != nil {
			return err
		}
	}
	return nil
}

func (s *settingsWindow) runningMenuBarApps() (ids, names []string) {
	for _, r := range s.rows() {
		if r.running && !menubar.IsSystem(r.id) {
			ids = append(ids, r.id)
			names = append(names, r.name)
		}
	}
	return ids, names
}

func (s *settingsWindow) appNames(ids []string) []string {
	names := make([]string, 0, len(ids))
	rows := s.rows()
	for _, id := range ids {
		name := id
		if id == controlCenter {
			name = "제어 센터"
		} else if i := slices.IndexFunc(rows, func(r appRow) bool { return r.id == id }); i >= 0 {
			name = rows[i].name
		}
		names = append(names, name)
	}
	return names
}

func (s *settingsWindow) changeSpacing(offset int) {
	later(func() {
		ids, names := s.runningMenuBarApps()
		info := "메뉴 막대 항목의 간격은 앱이 시작할 때 정해져요. 지금 바꾸려면 메뉴 막대에 항목을 둔 앱"
		if len(names) > 0 {
			info += " " + strconv.Itoa(len(names)) + "개(" + strings.Join(names, ", ") + ")와"
		}
		info += " 제어 센터를 다시 시작해요. 저장하지 않은 작업이 있는 앱은 저장할지 물어보고, 답하지 않으면 그대로 둬요.\n\n나중에 적용하면 앱을 다음에 열 때 바뀌어요."
		answer := macos.Ask("메뉴 막대 간격을 “"+spacingLabel(offset)+"”으로 바꿀까요?", info, "다시 시작", "나중에 적용", "취소")
		if answer == 2 || answer < 0 {
			s.refresh()
			return
		}
		if err := writeSpacing(offset); err != nil {
			log.Printf("menu bar spacing: %v", err)
			s.refresh()
			return
		}
		if answer == 0 {
			macos.RelaunchApps(append(ids, controlCenter), []string{controlCenter}, func(r macos.Relaunched) {
				fyne.Do(func() {
					s.reportRelaunch(r)
					s.refresh()
				})
			})
		}
		s.refresh()
	})
}

func (s *settingsWindow) reportRelaunch(r macos.Relaunched) {
	var info []string
	if len(r.StillOpen) > 0 {
		info = append(info, "종료되지 않은 앱이 있어요: "+strings.Join(s.appNames(r.StillOpen), ", ")+". 저장할지 묻는 창이 떠 있으면 답한 뒤 앱을 직접 종료하고 다시 열어 주세요.")
	}
	if len(r.NotReopened) > 0 {
		info = append(info, "다시 열리지 않은 앱이 있어요: "+strings.Join(s.appNames(r.NotReopened), ", ")+".")
	}
	if len(info) > 0 {
		macos.Ask("일부 앱에 새 간격이 아직 적용되지 않았어요", strings.Join(info, "\n\n"), "확인")
	}
}

func (s *settingsWindow) appearance(p *macos.Page) macos.View {
	current := spacingOffset()
	options := slices.Clone(spacingNames)
	selected := slices.Index(spacingOffsets, current)
	if selected < 0 {
		options = append(options, spacingLabel(current))
		selected = len(options) - 1
	}
	views := s.lookGroup(p)
	views = append(views,
		p.Label("메뉴 막대 항목", macos.TextHeadline),
		p.Group(p.Row("항목 간격", p.PopUp(options, selected, func(i int) {
			if i < len(spacingOffsets) && spacingOffsets[i] != current {
				s.changeSpacing(spacingOffsets[i])
			}
		}))),
		p.Label("항목 사이 간격과 누를 때 강조되는 폭을 함께 바꿔요. 메뉴 막대 앱을 다시 시작해야 적용돼요.", macos.TextFootnote),
	)
	return p.VStack(8, views...)
}
