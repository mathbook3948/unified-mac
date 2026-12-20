// Package settingsui is the app's one settings window. Each feature adds
// its panes, and the window lists them in a sidebar.
package settingsui

import "github.com/mathbook3948/unified-mac/internal/macos"

const (
	width  = 780
	height = 540
)

// Pane is one page of the settings window. Build makes its contents each
// time the page is shown.
type Pane struct {
	ID string
	macos.SidebarPane
	Build func(p *macos.Page) macos.View
}

// Window is the settings window. Every pane is added before the first
// Open.
type Window struct {
	panes  []Pane
	native *macos.SettingsWindow
}

// Add puts panes at the end of the sidebar.
func (w *Window) Add(panes ...Pane) {
	w.panes = append(w.panes, panes...)
}

// Open shows the window at the pane with id, or at the pane it showed last
// when id is "".
func (w *Window) Open(id string) {
	if w.native == nil {
		sidebar := make([]macos.SidebarPane, len(w.panes))
		for i, p := range w.panes {
			sidebar[i] = p.SidebarPane
		}
		w.native = macos.NewSettingsWindow(width, height, sidebar, w.show)
	}
	pane := w.native.Selected()
	if i := w.index(id); i >= 0 {
		pane = i
	}
	w.show(pane)
	w.native.Show()
}

// Refresh builds the page shown again, so it shows what changed
// elsewhere. It does nothing before the first Open.
func (w *Window) Refresh() {
	if w.native != nil {
		w.show(w.native.Selected())
	}
}

func (w *Window) index(id string) int {
	for i, p := range w.panes {
		if p.ID == id {
			return i
		}
	}
	return -1
}

func (w *Window) show(pane int) {
	p := macos.NewPage()
	w.native.SetPage(pane, p, w.panes[pane].Build(p))
}
