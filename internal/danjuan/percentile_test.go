package danjuan

import "testing"

func TestPercentile10Y(t *testing.T) {
	hist := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if got := Percentile10Y(hist, 5.5); got != 0.5 {
		t.Fatalf("want 0.5 got %v", got)
	}
	if got := Percentile10Y(hist, 1); got != 0 {
		t.Fatalf("want 0 got %v", got)
	}
}

func TestClassifyEVA(t *testing.T) {
	if eva, _ := ClassifyEVA(0.2); eva != "low" {
		t.Fatal("expected low")
	}
	if eva, _ := ClassifyEVA(0.8); eva != "high" {
		t.Fatal("expected high")
	}
	if eva, _ := ClassifyEVA(0.5); eva != "mid" {
		t.Fatal("expected mid")
	}
}

