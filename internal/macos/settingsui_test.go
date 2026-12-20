package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"
)

func sampleBars() []LayoutBar {
	return []LayoutBar{
		{Title: "보이는 항목", Count: "1개", Hint: "여기로 끌어 오면 보여요.", Move: "보이는 항목으로", Items: []BarItem{{ID: "com.apple.finder", Name: "Finder"}}},
		{Title: "숨긴 항목", Count: "0개", Hint: "여기로 끌어 오면 숨겨요.", Move: "숨긴 항목으로"},
	}
}

func TestSettingsWindowShowsPagesAndDropsOldControls(t *testing.T) {
	onMain(func() {
		var picked []int
		w := NewSettingsWindow(700, 480, []SidebarPane{{Title: "A", Symbol: "gearshape"}, {Title: "B", Symbol: "menubar.rectangle"}}, func(i int) { picked = append(picked, i) })
		p := NewPage()
		p.Switch(true, func(bool) {}).id.Send(sel("release"))
		root := p.VStack(8, p.Label("x", TextHeadline), p.Group(p.Row("y", p.PopUp([]string{"a", "b"}, 1, func(int) {}))))
		w.SetPage(1, p, root)
		if w.Selected() != 1 || goString(w.window.Send(sel("title"))) != "B" {
			t.Errorf("selected %d, title %q", w.Selected(), goString(w.window.Send(sel("title"))))
		}
		if objc.Send[int](w.table, sel("selectedRow")) != 1 {
			t.Error("sidebar does not show the page's pane")
		}
		tags := len(p.tags)
		q := NewPage()
		w.SetPage(0, q, q.LayoutBars(sampleBars(), nil, func(string, int) {}))
		actions.Lock()
		for _, tag := range p.tags {
			if actions.fns[tag] != nil {
				t.Error("an old page's control still has its action")
			}
		}
		actions.Unlock()
		if tags != 2 {
			t.Errorf("first page bound %d controls, want 2", tags)
		}
		if len(picked) != 0 {
			t.Errorf("SetPage reported a user pick: %v", picked)
		}
	})
}

func TestLayoutBarsFindTheBarAndItemUnderAPoint(t *testing.T) {
	onMain(func() {
		w := NewSettingsWindow(700, 480, []SidebarPane{{Title: "A", Symbol: "gearshape"}}, nil)
		p := NewPage()
		w.SetPage(0, p, p.LayoutBars(sampleBars(), nil, func(string, int) {}))
		w.window.Send(sel("layoutIfNeeded"))
		w.window.Send(sel("displayIfNeeded"))
		g := p.bars[0]
		item := g.bars[0].items[0].view
		center := objc.Send[point](item, sel("convertPoint:toView:"), point{15, 10}, id(0))
		if g.barAt(center) != g.bars[0] {
			t.Fatal("the point over Finder is not in the first bar")
		}
		if got := g.bars[0].itemAt(center); got == nil || got.item.ID != "com.apple.finder" {
			t.Errorf("item under the point = %v", got)
		}
		hidden := g.bars[1].view
		inHidden := objc.Send[point](hidden, sel("convertPoint:toView:"), point{20, 20}, id(0))
		if g.barAt(inHidden) != g.bars[1] {
			t.Error("the point in the second bar is not found there")
		}
		var moved []string
		g.onMove = func(id string, to int) { moved = append(moved, id) }
		g.press, g.from, g.dragging = &g.bars[0].items[0], g.bars[0], true
		g.target = g.bars[1]
		g.mouseUp(g.bars[0], 0)
		if len(moved) != 1 || moved[0] != "com.apple.finder" {
			t.Errorf("drop moved %v", moved)
		}
	})
}

func TestShowingAnotherPageStopsRecordingAShortcut(t *testing.T) {
	onMain(func() {
		w := NewSettingsWindow(700, 480, []SidebarPane{{Title: "A", Symbol: "gearshape"}, {Title: "B", Symbol: "menubar.rectangle"}}, func(int) {})
		p := NewPage()
		recorder := p.ShortcutRecorder("option+command+h", "기록하려면 클릭", "키를 누르세요…", func(string) {})
		w.SetPage(0, p, p.Group(p.Row("단축키", recorder)))
		recorder.id.Send(sel("performClick:"), id(0))
		if p.recording == nil {
			t.Fatal("clicking the recorder did not start recording")
		}
		recorder.id.Send(sel("retain"))
		q := NewPage()
		w.SetPage(1, q, q.Label("x", TextBody))
		if p.recording != nil {
			t.Error("the old page is still recording after SetPage")
		}
		if got := goString(recorder.id.Send(sel("title"))); got != ShortcutLabel("option+command+h") {
			t.Errorf("recorder title = %q, want the old shortcut", got)
		}
		recorder.id.Send(sel("release"))
	})
}
