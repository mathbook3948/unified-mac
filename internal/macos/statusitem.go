package macos

const variableLength = -1.0

// StatusItem is one item in the menu bar.
type StatusItem struct {
	id   id
	menu *menu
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

// SetSymbol shows an SF Symbol as the item's icon.
func (s *StatusItem) SetSymbol(name, description string) {
	withPool(func() {
		img := class("NSImage").Send(sel("imageWithSystemSymbolName:accessibilityDescription:"), nsString(name), nsString(description))
		img.Send(sel("setTemplate:"), true)
		s.id.Send(sel("button")).Send(sel("setImage:"), img)
	})
}

// SetMenu opens items when the item is clicked.
func (s *StatusItem) SetMenu(items []MenuItem) {
	withPool(func() {
		if s.menu != nil {
			s.menu.release()
		}
		s.menu = newMenu(items)
		s.id.Send(sel("setMenu:"), s.menu.id)
	})
}
