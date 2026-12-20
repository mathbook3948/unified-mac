package barui

import (
	"bytes"
	"image"
	"image/png"
	"slices"

	"fyne.io/fyne/v2"

	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
)

type settingsWindow struct {
	bar    *Bar
	window fyne.Window
	view   *view
	icons  map[string]macos.AppInfo
}

// OpenSettings shows the window that sorts apps into sections.
func (b *Bar) OpenSettings() {
	if b.window == nil {
		w := b.app.NewWindow("메뉴 막대 정리")
		w.SetCloseIntercept(w.Hide)
		w.Resize(fyne.NewSize(780, 560))
		s := &settingsWindow{bar: b, window: w, icons: map[string]macos.AppInfo{}}
		s.view = &view{
			wallpaper:  decodePNG(macos.MenuBarBackdrop(800)),
			setContent: w.SetContent,
			onGrant: func() {
				if b.grantAccess() {
					s.rebuild()
				}
			},
			onMove: func(id string, to menubar.Section) {
				b.setSettings(b.sections.Settings().Move(id, to))
				s.rebuild()
			},
			onSettings: func(st menubar.Settings) {
				b.setSettings(st)
			},
		}
		b.window = s
	}
	b.window.rebuild()
	macos.BringToFront()
	b.window.window.Show()
	b.window.window.RequestFocus()
}

func (s *settingsWindow) rebuild() {
	v := s.view
	v.hasAccess = s.bar.HasAccess()
	v.settings = s.bar.sections.Settings()
	v.rows = s.rows()
	v.render()
}

func (s *settingsWindow) rows() []appRow {
	ids, list := s.bar.apps()
	if list == nil {
		return nil
	}
	hiddenByUs := s.bar.hider.Hidden()
	settings := s.bar.sections.Settings()
	rows := make([]appRow, 0, len(ids))
	for _, id := range ids {
		info, ok := s.icons[id]
		if !ok || !info.Running {
			info, ok = macos.LookUpApp(id, 64)
			if !ok {
				info.Name = id
			}
			s.icons[id] = info
		}
		allowed, _ := list.Allowed(id)
		rows = append(rows, appRow{
			id:      id,
			name:    info.Name,
			icon:    info.Icon,
			running: info.Running,
			off:     !allowed && !slices.Contains(hiddenByUs, id),
			section: settings.SectionOf(id),
		})
	}
	return rows
}

func decodePNG(data []byte) image.Image {
	if len(data) == 0 {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return img
}
