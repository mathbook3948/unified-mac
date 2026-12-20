package macos

// MenuItem describes one row of a menu. A separator ignores the other fields.
type MenuItem struct {
	Title     string
	Key       string
	Checked   bool
	Disabled  bool
	Separator bool
	OnClick   func()
	Submenu   []MenuItem
}

// Menu is an NSMenu whose rows call Go functions.
type Menu struct {
	ID   ID
	tags []int
}

// NewMenu builds an NSMenu from items.
func NewMenu(items []MenuItem) *Menu {
	m := &Menu{}
	m.ID = m.build(items)
	m.ID.Send(Sel("retain"))
	return m
}

func (m *Menu) build(items []MenuItem) ID {
	menu := Class("NSMenu").Send(Sel("alloc")).Send(Sel("init")).Send(Sel("autorelease"))
	menu.Send(Sel("setAutoenablesItems:"), false)
	for _, it := range items {
		if it.Separator {
			menu.Send(Sel("addItem:"), Class("NSMenuItem").Send(Sel("separatorItem")))
			continue
		}
		row := Class("NSMenuItem").Send(Sel("alloc")).Send(
			Sel("initWithTitle:action:keyEquivalent:"), String(it.Title), 0, String(it.Key),
		).Send(Sel("autorelease"))
		if it.OnClick != nil {
			m.tags = append(m.tags, bindAction(row, it.OnClick))
		}
		if it.Checked {
			row.Send(Sel("setState:"), 1)
		}
		row.Send(Sel("setEnabled:"), !it.Disabled)
		if len(it.Submenu) > 0 {
			row.Send(Sel("setSubmenu:"), m.build(it.Submenu))
		}
		menu.Send(Sel("addItem:"), row)
	}
	return menu
}

// Release frees the menu and its Go callbacks.
func (m *Menu) Release() {
	for _, tag := range m.tags {
		unbindAction(tag)
	}
	m.tags = nil
	m.ID.Send(Sel("release"))
}
