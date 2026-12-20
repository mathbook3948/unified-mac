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
	w.Resize(fyne.NewSize(780, 560))
	var moves []moved
	v := &view{
		rows: []appRow{
			{id: "com.a", name: "Alpha", running: true, section: menubar.ShowingHidden},
			{id: "com.b", name: "Beta", running: true},
			{id: "com.c", name: "Gamma", running: false},
			{id: "com.d", name: "Delta", running: true, off: true},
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

func items(v *view) map[string]*barItem {
	found := map[string]*barItem{}
	var walk func(fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		if i, ok := o.(*barItem); ok {
			found[i.row.id] = i
		}
		if c, ok := o.(*fyne.Container); ok {
			for _, child := range c.Objects {
				walk(child)
			}
		}
	}
	for _, s := range v.board.strips {
		walk(s.box)
	}
	return found
}

func TestBarsShowOnlyRunningAppsInTheirSection(t *testing.T) {
	v, _, _ := newTestView(t, true)
	got := items(v)
	if len(got) != 2 || got["com.a"] == nil || got["com.b"] == nil {
		t.Fatalf("bar items = %v, want Alpha and Beta", got)
	}
	if got["com.a"].strip.section.id != menubar.ShowingHidden || got["com.b"].strip.section.id != menubar.ShowingVisible {
		t.Error("items are in the wrong bars")
	}
}

func TestDraggingAnItemOntoAnotherBarMovesIt(t *testing.T) {
	v, _, moves := newTestView(t, true)
	beta := items(v)["com.b"]
	always := v.board.strips[2].frame
	d := fyne.CurrentApp().Driver()
	at := d.AbsolutePositionForObject(always).AddXY(always.Size().Width/2, always.Size().Height/2)
	beta.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{AbsolutePosition: d.AbsolutePositionForObject(beta)}})
	beta.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{AbsolutePosition: at}})
	if v.board.target != v.board.strips[2] {
		t.Error("the always hidden bar is not marked as the drop target")
	}
	beta.DragEnd()
	if len(*moves) != 1 || (*moves)[0] != (moved{"com.b", menubar.ShowingAll}) {
		t.Errorf("moves = %v, want Beta to always hidden", *moves)
	}
}

func TestDroppingAnItemOnItsOwnBarDoesNothing(t *testing.T) {
	v, _, moves := newTestView(t, true)
	alpha := items(v)["com.a"]
	alpha.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{AbsolutePosition: fyne.CurrentApp().Driver().AbsolutePositionForObject(alpha)}})
	alpha.DragEnd()
	if len(*moves) != 0 {
		t.Errorf("moves = %v", *moves)
	}
}

func TestEveryPaneRenders(t *testing.T) {
	for _, access := range []bool{false, true} {
		v, w, _ := newTestView(t, access)
		for p := range panes {
			v.pane = p
			v.render()
			if w.Canvas().Capture() == nil {
				t.Errorf("access %v pane %d rendered nothing", access, p)
			}
		}
	}
}

func TestDecodePNGOfNothingIsNil(t *testing.T) {
	if decodePNG(nil) != nil || decodePNG([]byte("not a png")) != nil {
		t.Error("decoded an image from no PNG")
	}
}
