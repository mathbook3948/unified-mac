package macos

import (
	"os"
	"runtime"
	"testing"

	"github.com/ebitengine/purego/objc"
)

func init() {
	runtime.LockOSThread()
}

var mainThread = make(chan func())

func TestMain(m *testing.M) {
	exit := make(chan int)
	go func() { exit <- m.Run() }()
	for {
		select {
		case fn := <-mainThread:
			fn()
		case code := <-exit:
			os.Exit(code)
		}
	}
}

func onMain(fn func()) {
	done := make(chan struct{})
	mainThread <- func() {
		defer close(done)
		withPool(fn)
	}
	<-done
}

func retainCount(obj id) uint {
	return objc.Send[uint](obj, sel("retainCount"))
}

func TestStringRoundTrip(t *testing.T) {
	onMain(func() {
		for _, s := range []string{"", "UnifiedMac", "한/영 전환", "emoji 🔋"} {
			if got := goString(nsString(s)); got != s {
				t.Errorf("goString(nsString(%q)) = %q", s, got)
			}
		}
	})
}

func TestMenuRowsAreOwnedOnlyByTheMenu(t *testing.T) {
	var m *menu
	onMain(func() {
		m = newMenu([]MenuItem{{Title: "행", OnClick: func() {}}, {Title: "정보"}})
	})
	defer onMain(m.release)

	for i := range 2 {
		var row id
		var got uint
		onMain(func() { row = m.id.Send(sel("itemAtIndex:"), i) })
		onMain(func() { got = retainCount(row) })
		if got != 1 {
			t.Errorf("row %d retainCount = %d after the pool drained, want 1", i, got)
		}
	}
}

func TestRowWithoutActionIsDisabled(t *testing.T) {
	onMain(func() {
		m := newMenu([]MenuItem{{Title: "행", OnClick: func() {}}, {Title: "정보"}})
		defer m.release()
		for i, want := range []bool{true, false} {
			row := m.id.Send(sel("itemAtIndex:"), i)
			if got := objc.Send[bool](row, sel("isEnabled")); got != want {
				t.Errorf("row %d isEnabled = %v, want %v", i, got, want)
			}
		}
	})
}

func TestCheckedRowShowsOnState(t *testing.T) {
	onMain(func() {
		m := newMenu([]MenuItem{{Title: "켬", Checked: true, OnClick: func() {}}, {Title: "끔", OnClick: func() {}}})
		defer m.release()
		for i, want := range []int{controlStateOn, 0} {
			row := m.id.Send(sel("itemAtIndex:"), i)
			if got := objc.Send[int](row, sel("state")); got != want {
				t.Errorf("row %d state = %d, want %d", i, got, want)
			}
		}
	})
}

func TestPerformingRowCallsOnClick(t *testing.T) {
	clicked := 0
	onMain(func() {
		class("NSApplication").Send(sel("sharedApplication"))
		m := newMenu([]MenuItem{{Title: "행", OnClick: func() { clicked++ }}})
		defer m.release()
		m.id.Send(sel("performActionForItemAtIndex:"), 0)
	})
	if clicked != 1 {
		t.Errorf("OnClick ran %d times, want 1", clicked)
	}
}

func TestSubmenuRowIsEnabledAndRunsItsRows(t *testing.T) {
	clicked := 0
	onMain(func() {
		class("NSApplication").Send(sel("sharedApplication"))
		m := newMenu([]MenuItem{{Title: "충전 제한", Items: []MenuItem{
			{Title: "80%", Checked: true, OnClick: func() { clicked++ }},
		}}})
		row := m.id.Send(sel("itemAtIndex:"), 0)
		if !objc.Send[bool](row, sel("isEnabled")) {
			t.Error("submenu row is disabled")
		}
		sub := row.Send(sel("submenu"))
		if sub == 0 {
			t.Fatal("row has no submenu")
		}
		if got := objc.Send[int](sub.Send(sel("itemAtIndex:"), 0), sel("state")); got != controlStateOn {
			t.Errorf("submenu row state = %d, want on", got)
		}
		sub.Send(sel("performActionForItemAtIndex:"), 0)
		m.release()
		if len(actions.fns) != 0 {
			t.Errorf("%d actions still bound after release", len(actions.fns))
		}
	})
	if clicked != 1 {
		t.Errorf("submenu OnClick ran %d times, want 1", clicked)
	}
}
