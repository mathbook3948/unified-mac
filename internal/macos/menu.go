package macos

const controlStateOn = 1

// MenuItem describes one row of a menu. A row with Items opens them as a
// submenu. Any other row without OnClick shows as disabled. A checked row
// shows a checkmark.
type MenuItem struct {
	Title   string
	Key     string
	Checked bool
	OnClick func()
	Items   []MenuItem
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
		row := class("NSMenuItem").Send(sel("alloc")).Send(
			sel("initWithTitle:action:keyEquivalent:"), nsString(it.Title), 0, nsString(it.Key),
		).Send(sel("autorelease"))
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
