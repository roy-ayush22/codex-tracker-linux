package main

import "testing"

func TestCrossedThresholds(t *testing.T) {
	got := crossedThresholds(74, 91, []float64{75, 90, 95})
	if len(got) != 2 || got[0] != 75 || got[1] != 90 {
		t.Fatalf("got %v", got)
	}
	if got := crossedThresholds(91, 80, []float64{75, 90, 95}); len(got) != 0 {
		t.Fatalf("falling usage crossed thresholds: %v", got)
	}
	if got := crossedThresholds(70, 74, []float64{75, 90, 95}); len(got) != 0 {
		t.Fatalf("unexpected threshold crossing: %v", got)
	}
}
