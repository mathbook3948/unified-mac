package barui

import (
	"maps"
	"slices"
	"testing"

	"github.com/mathbook3948/unified-mac/internal/macos"
)

func TestSnapshotsKeepTheLatestCaptureOnDisk(t *testing.T) {
	dir := t.TempDir()
	s := &snapshots{dir: dir}
	if s.get("com.example.app") != nil {
		t.Fatal("an app never captured has a snapshot")
	}
	if !s.put(map[string][]byte{"com.example.app": []byte("one")}) {
		t.Error("a new capture is not a change")
	}
	if s.put(map[string][]byte{"com.example.app": []byte("one")}) {
		t.Error("the same capture again is a change")
	}
	again := &snapshots{dir: dir}
	if got := string(again.get("com.example.app")); got != "one" {
		t.Errorf("snapshot read back = %q", got)
	}
}

func TestUnmovedDropsItemsThatMovedDuringCapture(t *testing.T) {
	before := map[string][]macos.Frame{
		"still": {{X: 794, Y: 3, W: 34, H: 24}},
		"moved": {{X: 883, Y: 3, W: 40, H: 24}},
		"gone":  {{X: 967, Y: 3, W: 24, H: 24}},
	}
	after := map[string][]macos.Frame{
		"still": {{X: 794, Y: 3, W: 34, H: 24}},
		"moved": {{X: 921, Y: 3, W: 40, H: 24}},
	}
	pngs := map[string][]byte{"still": {1}, "moved": {2}, "gone": {3}}
	got := unmovedDuringCapture(pngs, before, after)
	if len(got) != 1 || got["still"] == nil {
		t.Fatalf("unmoved kept %v, want only still", slices.Collect(maps.Keys(got)))
	}
}
