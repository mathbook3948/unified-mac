package menubar

import (
	"reflect"
	"testing"
	"time"
)

type recorder struct{ calls [][]string }

func (r *recorder) Apply(hide []string) ([]string, error) {
	r.calls = append(r.calls, hide)
	return nil, nil
}

func (r *recorder) last() []string { return r.calls[len(r.calls)-1] }

type fakeClock struct {
	after   time.Duration
	pending func()
}

func (c *fakeClock) schedule(d time.Duration, fn func()) func() {
	c.after, c.pending = d, fn
	return func() { c.pending = nil }
}

func (c *fakeClock) fire() {
	fn := c.pending
	c.pending = nil
	fn()
}

func newSections(settings Settings) (*Sections, *recorder, *fakeClock) {
	r, c := &recorder{}, &fakeClock{}
	s := NewSections(r, settings)
	s.Schedule = c.schedule
	return s, r, c
}

var twoSections = Settings{Hidden: []string{"com.h"}, AlwaysHidden: []string{"com.a"}, RehideAfter: 15}

func TestSectionsHideWhatEachStateShould(t *testing.T) {
	s, r, _ := newSections(twoSections)
	cases := []struct {
		do   func()
		want []string
	}{
		{s.Apply, []string{"com.a", "com.h"}},
		{func() { s.Toggle(false) }, []string{"com.a"}},
		{func() { s.Toggle(false) }, []string{"com.a", "com.h"}},
		{func() { s.Toggle(true) }, nil},
		{s.Hide, []string{"com.a", "com.h"}},
	}
	for i, tc := range cases {
		tc.do()
		if got := r.last(); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("step %d hid %v, want %v", i, got, tc.want)
		}
	}
}

func TestShownItemsHideAgainAfterTheDelay(t *testing.T) {
	s, r, c := newSections(twoSections)
	s.Show(ShowingHidden)
	if c.after != 15*time.Second || c.pending == nil {
		t.Fatalf("rehide scheduled after %v", c.after)
	}
	c.fire()
	if s.Showing() != ShowingVisible || !reflect.DeepEqual(r.last(), []string{"com.a", "com.h"}) {
		t.Errorf("after the delay: showing %v, hid %v", s.Showing(), r.last())
	}
}

func TestHidingByHandCancelsTheTimer(t *testing.T) {
	s, _, c := newSections(twoSections)
	s.Show(ShowingHidden)
	s.Hide()
	if c.pending != nil {
		t.Error("timer still pending after Hide")
	}
}

func TestNoRehideWhenTurnedOff(t *testing.T) {
	settings := twoSections
	settings.RehideAfter = 0
	s, _, c := newSections(settings)
	s.Show(ShowingHidden)
	if c.pending != nil {
		t.Error("rehide scheduled with RehideAfter 0")
	}
}

func TestMoveKeepsAnAppInOneSection(t *testing.T) {
	st := Settings{}.Move("com.x", ShowingHidden).Move("com.x", ShowingAll)
	if st.SectionOf("com.x") != ShowingAll || len(st.Hidden) != 0 {
		t.Errorf("after moving to always-hidden: %+v", st)
	}
	st = st.Move("com.x", ShowingVisible)
	if st.SectionOf("com.x") != ShowingVisible || len(st.AlwaysHidden) != 0 {
		t.Errorf("after moving to visible: %+v", st)
	}
}

func TestReapplyWritesWithoutTellingOnChange(t *testing.T) {
	s, r, _ := newSections(twoSections)
	changes := 0
	s.OnChange = func(Section) { changes++ }
	s.Reapply()
	if got := r.last(); !reflect.DeepEqual(got, []string{"com.a", "com.h"}) {
		t.Errorf("Reapply hid %v", got)
	}
	if changes != 0 {
		t.Errorf("Reapply told OnChange %d times", changes)
	}
	s.Toggle(false)
	if changes != 1 {
		t.Errorf("Toggle told OnChange %d times, want 1", changes)
	}
}
