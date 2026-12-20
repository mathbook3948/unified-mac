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

func (s *settingsWindow) changeSpacing(offset int) {
	later(func() {
		ids, names := s.runningMenuBarApps()
		info := "메뉴 막대 항목의 간격은 앱이 시작할 때 정해져요. 지금 바꾸려면 메뉴 막대에 항목을 둔 앱"
		if len(names) > 0 {
			info += " " + strconv.Itoa(len(names)) + "개(" + strings.Join(names, ", ") + ")와"
		}
		info += " 제어 센터를 다시 시작해요. 저장하지 않은 작업이 있으면 먼저 저장하세요.\n\n나중에 적용하면 앱을 다음에 열 때 바뀌어요."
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
			macos.RelaunchApps(append(ids, controlCenter), func(failed []string) {
				if len(failed) > 0 {
					log.Printf("menu bar spacing: could not reopen %v", failed)
				}
				fyne.Do(s.refresh)
			})
		}
		s.refresh()
	})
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
