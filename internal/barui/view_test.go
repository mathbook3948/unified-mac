package barui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/mathbook3948/unified-mac/internal/menubar"
)

type moved struct {
	id string
	to menubar.Section
}

func newTestView(t *testing.T, access bool) (*view, fyne.Window, *[]moved) {
	t.Helper()
	test.NewTempApp(t)
	w := test.NewTempWindow(t, nil)
	w.Resize(fyne.NewSize(560, 680))
	var moves []moved
	v := &view{
		rows: []appRow{
			{id: "com.a", name: "Alpha", running: true, section: menubar.ShowingHidden},
			{id: "com.b", name: "Beta", running: true},
			{id: "com.c", name: "Gamma", running: false, off: true},
		},
		settings:   menubar.DefaultSettings(),
		hasAccess:  access,
		setContent: w.SetContent,
		onMove:     func(id string, to menubar.Section) { moves = append(moves, moved{id, to}) },
		onSettings: func(menubar.Settings) {},
		onGrant:    func() {},
	}
	v.render()
	return v, w, &moves
}

func options(o fyne.CanvasObject) []*segmentOption {
	var found []*segmentOption
	var walk func(fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		if s, ok := o.(*segmentOption); ok {
			found = append(found, s)
		}
		switch c := o.(type) {
		case *fyne.Container:
			for _, child := range c.Objects {
				walk(child)
			}
		case fyne.Widget:
			for _, child := range test.WidgetRenderer(c).Objects() {
				walk(child)
			}
		}
	}
	walk(o)
	return found
}

func TestTappingASegmentMovesThatApp(t *testing.T) {
	v, _, moves := newTestView(t, true)
	opts := options(v.itemsPage())
	if len(opts) != 9 {
		t.Fatalf("%d segment options, want 3 per app", len(opts))
	}
	var alphaVisible *segmentOption
	for i, o := range opts {
		if i%3 == 0 && o.label == "보이기" && alphaVisible == nil {
			alphaVisible = o
		}
	}
	test.Tap(alphaVisible)
	if len(*moves) != 1 || (*moves)[0] != (moved{"com.a", menubar.ShowingVisible}) {
		t.Errorf("moves = %v, want Alpha to the visible section", *moves)
	}
}

func TestTappingTheSelectedSegmentDoesNothing(t *testing.T) {
	v, _, moves := newTestView(t, true)
	for _, o := range options(v.itemsPage()) {
		if o.selected {
			test.Tap(o)
		}
	}
	if len(*moves) != 0 {
		t.Errorf("tapping selected segments moved %v", *moves)
	}
}

func TestSearchKeepsMatchingAppsRunningFirst(t *testing.T) {
	v, _, _ := newTestView(t, true)
	v.query = "a"
	rows := v.visibleRows()
	if len(rows) != 3 || rows[2].name != "Gamma" {
		t.Errorf("rows = %v, want running apps before Gamma", rows)
	}
	v.query = "bet"
	if rows := v.visibleRows(); len(rows) != 1 || rows[0].id != "com.b" {
		t.Errorf("search bet = %v", rows)
	}
}

func TestEveryPageRenders(t *testing.T) {
	for _, access := range []bool{false, true} {
		v, w, _ := newTestView(t, access)
		for tab := range 2 {
			v.tab = tab
			v.render()
			if w.Canvas().Capture() == nil {
				t.Errorf("access %v tab %d rendered nothing", access, tab)
			}
		}
	}
}
