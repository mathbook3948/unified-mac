package main

import (
	"testing"
	"time"
)

func TestAwakeLabelCountsTimeOn(t *testing.T) {
	start := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	for d, want := range map[time.Duration]string{
		20 * time.Second:                "제한 없음 · 방금 켬",
		12 * time.Minute:                "제한 없음 · 12분째",
		72*time.Minute + 30*time.Second: "제한 없음 · 1시간 12분째",
	} {
		if got := awakeLabel(start, start.Add(d)); got != want {
			t.Errorf("after %v: %q, want %q", d, got, want)
		}
	}
}
