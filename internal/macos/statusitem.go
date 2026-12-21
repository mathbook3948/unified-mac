package macos

import (
	"bytes"
	"image/png"
)

const variableLength = -1.0

// StatusItem is one item in the menu bar.
type StatusItem struct {
	id id
}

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
	return s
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
