package macos

// MenuItem describes one row of a menu. A row without OnClick shows as
// disabled.
type MenuItem struct {
	Title   string
	Key     string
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
