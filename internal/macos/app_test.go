package macos

import (
	"slices"
	"testing"
)

func TestDoRunsOnTheMainThreadInOrder(t *testing.T) {
	var order []int
	var offMain bool
	for i := range 3 {
		Do(func() {
			order = append(order, i)
			offMain = offMain || !sendBool(class("NSThread"), "isMainThread")
		})
	}
	onMain(func() {
		loop := class("NSRunLoop").Send(sel("currentRunLoop"))
		for try := 0; len(order) < 3 && try < 40; try++ {
			loop.Send(sel("runUntilDate:"), class("NSDate").Send(sel("dateWithTimeIntervalSinceNow:"), 0.05))
		}
	})
	if !slices.Equal(order, []int{0, 1, 2}) {
		t.Errorf("Do ran %v, want [0 1 2]", order)
	}
	if offMain {
		t.Errorf("Do ran a function off the main thread")
	}
}
