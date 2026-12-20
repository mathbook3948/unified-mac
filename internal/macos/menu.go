package macos

const controlStateOn = 1

// MenuItem describes one row of a menu. A row without OnClick shows as
// disabled. A checked row shows a checkmark.
type MenuItem struct {
	Title   string
	Key     string
	Checked bool
	OnClick func()
}

type menu struct {
	id   id
	tags []int
}

func newMenu(items []MenuItem) *menu {
	m := &menu{id: class("NSMenu").Send(sel("alloc")).Send(sel("init"))}
	m.id.Send(sel("setAutoenablesItems:"), false)
	for _, it := range items {
		row := class("NSMenuItem").Send(sel("alloc")).Send(
			sel("initWithTitle:action:keyEquivalent:"), nsString(it.Title), 0, nsString(it.Key),
		).Send(sel("autorelease"))
		if it.OnClick != nil {
			m.tags = append(m.tags, bindAction(row, it.OnClick))
		}
		row.Send(sel("setEnabled:"), it.OnClick != nil)
		if it.Checked {
			row.Send(sel("setState:"), controlStateOn)
		}
		m.id.Send(sel("addItem:"), row)
	}
	return m
}

func (m *menu) release() {
	for _, tag := range m.tags {
		unbindAction(tag)
	}
	m.id.Send(sel("release"))
}
