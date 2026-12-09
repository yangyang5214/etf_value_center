package danjuan

import "testing"

func sampleRecoverySeries(base float64, tail []float64) ([]float64, []float64) {
	full := make([]float64, 260)
	price := make([]float64, 260)
	for i := range full {
		full[i] = base
		price[i] = base * 10
	}
	for i, v := range tail {
		idx := len(full) - len(tail) + i
		full[idx] = v
		price[idx] = v * 10
	}
	return full, price
}

func TestDetectPEBottomRightTrend(t *testing.T) {
	full, _ := sampleRecoverySeries(20, []float64{18, 16, 14, 12, 10, 10.2, 11, 12.5, 13.2, 13.8})

	got := DetectPEBottomRightTrend(full, 13.5)
	if !got.Active {
		t.Fatal("expected bottom-right trend")
	}
	if got.TroughPE < 9.5 || got.TroughPE > 10.5 {
		t.Fatalf("unexpected trough %.2f", got.TroughPE)
	}

	if DetectPEBottomRightTrend(full, 10.1).Active {
		t.Fatal("still at bottom should not trigger")
	}

	flat := append(make([]float64, 120), 12, 12, 12, 12)
	if DetectPEBottomRightTrend(flat, 12).Active {
		t.Fatal("flat series should not trigger")
	}
}

func TestDetectBottomRightTrend_requiresPrice(t *testing.T) {
	full, price := sampleRecoverySeries(20, []float64{18, 16, 14, 12, 10, 10.2, 11, 12.5, 13.2, 13.8})
	currentPE := 13.5
	currentPrice := price[len(price)-1] * 0.98

	got := DetectBottomRightTrend(full, price, currentPE, currentPrice)
	if !got.Active {
		t.Fatal("expected combined bottom-right trend")
	}

	if DetectBottomRightTrend(full, nil, currentPE, currentPrice).Active {
		t.Fatal("missing price should not trigger")
	}

	flatPrice := make([]float64, len(full))
	copy(flatPrice, price)
	for i := len(flatPrice) - 20; i < len(flatPrice); i++ {
		flatPrice[i] = flatPrice[len(flatPrice)-21]
	}
	if DetectBottomRightTrend(full, flatPrice, currentPE, flatPrice[len(flatPrice)-1]).Active {
		t.Fatal("flat price should not trigger")
	}
}

func TestDetectBottomRightTrend_breakoutNotRequired(t *testing.T) {
	full, price := sampleRecoverySeries(20, []float64{18, 16, 14, 12, 11, 10.5, 11, 11.5, 12, 12.2})
	currentPE := 12.2
	currentPrice := price[len(price)-1]

	got := DetectBottomRightTrend(full, price, currentPE, currentPrice)
	if !got.Active {
		t.Fatal("rising from bottom without breaking prior high should trigger")
	}
}
