package barui

import "testing"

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
