package settingsui

import "testing"

func TestIndexFindsPanesByID(t *testing.T) {
	var w Window
	w.Add(Pane{ID: "general"}, Pane{ID: "battery"})
	if got := w.index("battery"); got != 1 {
		t.Errorf("index of battery = %d, want 1", got)
	}
	if got := w.index(""); got != -1 {
		t.Errorf("index of \"\" = %d, want -1", got)
	}
}
