package macos

import "testing"

func TestBatteryStateIsAPercent(t *testing.T) {
	b, ok := BatteryState()
	if !ok {
		t.Skip("no built-in battery")
	}
	if b.Percent < 0 || b.Percent > 100 {
		t.Errorf("battery at %d%%", b.Percent)
	}
	if b.Charging && !b.PluggedIn {
		t.Error("charging while unplugged")
	}
	t.Logf("%+v", b)
}
