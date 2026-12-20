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
