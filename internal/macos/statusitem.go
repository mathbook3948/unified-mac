package macos

const variableLength = -1.0

// StatusItem is one item in the menu bar.
type StatusItem struct {
	id   ID
	menu *Menu
}

// NewStatusItem adds an item to the menu bar. macOS keeps its position
// across launches under autosaveName.
func NewStatusItem(autosaveName string) *StatusItem {
	bar := Class("NSStatusBar").Send(Sel("systemStatusBar"))
	id := bar.Send(Sel("statusItemWithLength:"), variableLength)
	id.Send(Sel("retain"))
	id.Send(Sel("setAutosaveName:"), String(autosaveName))
	return &StatusItem{id: id}
}

// SetSymbol shows an SF Symbol as the item's icon.
func (s *StatusItem) SetSymbol(name, description string) {
	img := Class("NSImage").Send(Sel("imageWithSystemSymbolName:accessibilityDescription:"), String(name), String(description))
	img.Send(Sel("setTemplate:"), true)
	s.id.Send(Sel("button")).Send(Sel("setImage:"), img)
}

// SetMenu opens items when the item is clicked.
func (s *StatusItem) SetMenu(items []MenuItem) {
	if s.menu != nil {
		s.menu.Release()
	}
	s.menu = NewMenu(items)
	s.id.Send(Sel("setMenu:"), s.menu.ID)
}
