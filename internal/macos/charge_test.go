package macos

import (
	"slices"
	"testing"
)

func TestSettingTheCurrentChargeLimitKeepsIt(t *testing.T) {
	var limits []int
	var before int
	var err error
	onMain(func() { limits, err = ChargeLimits() })
	if err != nil {
		t.Skipf("no native charge limit on this Mac: %v", err)
	}
	if len(limits) == 0 || limits[len(limits)-1] != NoChargeLimit {
		t.Fatalf("ChargeLimits() = %v, want a list ending at %d", limits, NoChargeLimit)
	}
	onMain(func() { before, err = ChargeLimit() })
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(limits, before) {
		t.Fatalf("ChargeLimit() = %d, not one of %v", before, limits)
	}
	var after int
	onMain(func() {
		if err = SetChargeLimit(before); err == nil {
			after, err = ChargeLimit()
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Errorf("after setting %d%%, ChargeLimit() = %d", before, after)
	}
}

func TestHasBatteryAsksIOKit(t *testing.T) {
	battery, err := hasBattery()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("built-in battery: %v", battery)
}

func TestSetChargeLimitRefusesAnUnlistedPercent(t *testing.T) {
	var err error
	onMain(func() { err = SetChargeLimit(42) })
	if err == nil {
		t.Error("SetChargeLimit(42) succeeded")
	}
}
