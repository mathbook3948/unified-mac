package macos

import "testing"

func TestUnionLeavesOutHiddenItems(t *testing.T) {
	got := union([]Frame{{}, {X: 826, Y: 3, W: 28, H: 24}, {}, {X: 852, Y: 3, W: 33, H: 24}})
	want := Frame{X: 826, Y: 3, W: 59, H: 24}
	if got != want {
		t.Fatalf("union = %v, want %v", got, want)
	}
	if got := union([]Frame{{}, {}}); !got.empty() {
		t.Fatalf("union of hidden items = %v, want empty", got)
	}
}
