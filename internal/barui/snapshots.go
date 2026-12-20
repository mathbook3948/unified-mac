package barui

import (
	"bytes"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"github.com/mathbook3948/unified-mac/internal/macos"
	"github.com/mathbook3948/unified-mac/internal/menubar"
)

const (
	captureSettle = 1500 * time.Millisecond
	captureEvery  = 30 * time.Second
)

type snapshots struct {
	dir      string
	images   map[string][]byte
	captured time.Time
	pending  *time.Timer
	holding  bool
}

func (s *snapshots) path(id string) string {
	return filepath.Join(s.dir, strings.ReplaceAll(id, string(filepath.Separator), "_")+".png")
}

func (s *snapshots) get(id string) []byte {
	if s.images == nil {
		s.images = map[string][]byte{}
	}
	if png, ok := s.images[id]; ok {
		return png
	}
	png, err := os.ReadFile(s.path(id))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("menu bar: %v", err)
	}
	s.images[id] = png
	return png
}

func (s *snapshots) put(pngs map[string][]byte) bool {
	changed := false
	for id, png := range pngs {
		if bytes.Equal(s.get(id), png) {
			continue
		}
		s.images[id] = png
		changed = true
		if err := os.MkdirAll(s.dir, 0o755); err != nil {
			log.Printf("menu bar: %v", err)
			continue
		}
		if err := os.WriteFile(s.path(id), png, 0o644); err != nil {
			log.Printf("menu bar: %v", err)
		}
	}
	return changed
}

func canCapture() bool {
	return macos.ScreenCaptureAllowed() && macos.AccessibilityAllowed(false)
}

const minCapturedItemWidth = 6

func (b *Bar) captureSoon() {
	if b.snaps.pending != nil {
		b.snaps.pending.Stop()
	}
	b.snaps.pending = time.AfterFunc(captureSettle, func() { fyne.Do(b.captureItems) })
}

func unmovedDuringCapture(pngs map[string][]byte, before, after map[string][]macos.Frame) map[string][]byte {
	kept := map[string][]byte{}
	for id, png := range pngs {
		if slices.Equal(before[id], after[id]) {
			kept[id] = png
		}
	}
	return kept
}

func (b *Bar) captureBeforeHiding(hide []string) bool {
	alreadyHidden := b.hider.Hidden()
	var hiding []string
	for _, id := range hide {
		if !slices.Contains(alreadyHidden, id) && !menubar.IsSystem(id) {
			hiding = append(hiding, id)
		}
	}
	if len(hiding) == 0 || !canCapture() {
		return false
	}
	_, list := b.apps()
	if list == nil {
		return false
	}
	hiding = slices.DeleteFunc(hiding, func(id string) bool {
		allowed, found := list.Allowed(id)
		return !found || !allowed
	})
	if len(hiding) == 0 {
		return false
	}
	drawn, err := macos.DrawnMenuBarItems()
	if err != nil {
		return false
	}
	frames := map[string][]macos.Frame{}
	for _, id := range hiding {
		if fs, ok := drawn[id]; ok {
			frames[id] = fs
		}
	}
	if len(frames) == 0 {
		return false
	}
	b.snaps.holding = true
	macos.CaptureMenuBarItems(frames, func(pngs map[string][]byte, err error) {
		after, ferr := macos.DrawnMenuBarItems()
		fyne.Do(func() {
			b.snaps.holding = false
			if err == nil && ferr == nil {
				b.snaps.put(unmovedDuringCapture(pngs, frames, after))
			}
			if _, err := b.apply(b.sections.Hiding()); err != nil {
				log.Printf("menu bar: %v", err)
			}
			b.verifySoon()
		})
	})
	return true
}

func (b *Bar) captureItems() {
	if !canCapture() {
		return
	}
	frames, err := macos.DrawnMenuBarItems()
	if err != nil {
		log.Printf("menu bar: item frames: %v", err)
		return
	}
	delete(frames, b.self)
	for id, fs := range frames {
		if !slices.ContainsFunc(fs, func(f macos.Frame) bool { return f.W >= minCapturedItemWidth }) {
			delete(frames, id)
		}
	}
	b.snaps.captured = time.Now()
	macos.CaptureMenuBarItems(frames, func(pngs map[string][]byte, err error) {
		after, ferr := macos.DrawnMenuBarItems()
		fyne.Do(func() {
			if err != nil {
				log.Printf("menu bar: %v", err)
				return
			}
			if ferr != nil {
				log.Printf("menu bar: item frames: %v", ferr)
				return
			}
			if b.snaps.put(unmovedDuringCapture(pngs, frames, after)) && b.settings != nil {
				b.settings.Refresh()
			}
		})
	})
}
