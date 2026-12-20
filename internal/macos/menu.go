package macos

const (
	controlStateOn = 1
	menuIconSize   = 16.0
)

// MenuItem describes one row of a menu. A row with Items opens them as a
// submenu. Any other row without OnClick shows as disabled. A checked row
// shows a checkmark. Icon, a PNG, or Symbol, an SF Symbol, shows before
// the title. A row with Separator is a line.
type MenuItem struct {
	Title     string
	Key       string
	Checked   bool
	OnClick   func()
	Items     []MenuItem
	Icon      []byte
	Symbol    string
	Separator bool
}

type menu struct {
	id   id
	tags []int
}

func newMenu(items []MenuItem) *menu {
	m := &menu{}
	m.id = m.fill(items)
	return m
}

func (m *menu) fill(items []MenuItem) id {
	nsMenu := class("NSMenu").Send(sel("alloc")).Send(sel("init"))
	nsMenu.Send(sel("setAutoenablesItems:"), false)
	for _, it := range items {
		if it.Separator {
			nsMenu.Send(sel("addItem:"), class("NSMenuItem").Send(sel("separatorItem")))
			continue
		}
		row := class("NSMenuItem").Send(sel("alloc")).Send(
			sel("initWithTitle:action:keyEquivalent:"), nsString(it.Title), 0, nsString(it.Key),
		).Send(sel("autorelease"))
		if img := menuIcon(it); img != 0 {
			row.Send(sel("setImage:"), img)
		}
		if it.OnClick != nil {
			m.tags = append(m.tags, bindAction(row, it.OnClick))
		}
		if len(it.Items) > 0 {
			sub := m.fill(it.Items)
			row.Send(sel("setSubmenu:"), sub)
			sub.Send(sel("release"))
		}
		row.Send(sel("setEnabled:"), it.OnClick != nil || len(it.Items) > 0)
		if it.Checked {
			row.Send(sel("setState:"), controlStateOn)
		}
		nsMenu.Send(sel("addItem:"), row)
	}
	return nsMenu
}

func (m *menu) release() {
	for _, tag := range m.tags {
		unbindAction(tag)
	}
	m.id.Send(sel("release"))
}

func menuIcon(it MenuItem) id {
	img := imageFromPNG(it.Icon)
	if it.Symbol != "" {
		img = symbol(it.Symbol, 13)
	}
	if img == 0 {
		return 0
	}
	if it.Icon != nil && it.Symbol == "" {
		img.Send(sel("setSize:"), size{menuIconSize, menuIconSize})
	}
	return img
}
