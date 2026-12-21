package macos

import (
	"bytes"
	"image/png"

	"github.com/ebitengine/purego/objc"
)

const variableLength = -1.0

// StatusItem is one item in the menu bar.
type StatusItem struct {
	id id
}

var statusItems []*StatusItem

// NewStatusItem adds an item to the menu bar. macOS keeps its position
// across launches under autosaveName.
func NewStatusItem(autosaveName string) *StatusItem {
	s := &StatusItem{}
	withPool(func() {
		bar := class("NSStatusBar").Send(sel("systemStatusBar"))
		s.id = bar.Send(sel("statusItemWithLength:"), variableLength)
		s.id.Send(sel("retain"))
		s.id.Send(sel("setAutosaveName:"), nsString(autosaveName))
	})
	statusItems = append(statusItems, s)
	return s
}

// MouseOnOwnStatusItem reports whether the pointer is over an item this
// app put in the menu bar, as AppKit places it. A click there goes to the
// item, not to an empty part of the menu bar.
func MouseOnOwnStatusItem() bool {
	var on bool
	withPool(func() {
		mouse := objc.Send[point](class("NSEvent"), sel("mouseLocation"))
		for _, s := range statusItems {
			f := objc.Send[rect](s.id.Send(sel("button")).Send(sel("window")), sel("frame"))
			if mouse.X >= f.X && mouse.X < f.X+f.W && mouse.Y >= f.Y && mouse.Y <= f.Y+f.H {
				on = true
				return
			}
		}
	})
	return on
}

// SetImage shows a PNG drawn at 2x as the item's icon, in the menu bar's
// text color.
func (s *StatusItem) SetImage(data []byte, description string) error {
	px, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return err
	}
	withPool(func() {
		img := imageFromPNG(data)
		img.Send(sel("setSize:"), size{float64(px.Width) / 2, float64(px.Height) / 2})
		img.Send(sel("setTemplate:"), true)
		img.Send(sel("setAccessibilityDescription:"), nsString(description))
		s.id.Send(sel("button")).Send(sel("setImage:"), img)
	})
	return nil
}
