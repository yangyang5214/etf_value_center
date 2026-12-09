package danjuan

// PEBottomRightTrend 识别 PE 与指数点位同步自底部抬升、百分位向右侧移动。
type PEBottomRightTrend struct {
	Active   bool
	TroughPE float64
}

const (
	peBottomFocusWindow   = 200
	peBottomUndervaluePct = 0.35
	peBottomTailHold      = 3
	peBottomMinRebound    = 1.05
	peBottomMinPctRise    = 0.02
	peBottomMaxCurrentPct = 0.62
	peBottomRiseTail      = 12

	priceBottomMinRebound    = 1.04
	priceBottomMinPctRise    = 0.02
	priceBottomMaxCurrentPct = 0.78
	priceTroughNeighborhood  = 10
)

type peBottomEval struct {
	ok          bool
	troughPE    float64
	troughLocal int
	focus       []float64
}

// DetectPEBottomRightTrend 保留兼容：仅 PE 维度（不含点位确认）。
func DetectPEBottomRightTrend(peSeries []float64, currentPE float64) PEBottomRightTrend {
	return detectPEBottomRight(peSeries, currentPE)
}

// DetectBottomRightTrend 需 PE 与对齐后的指数收盘序列共同确认。
func DetectBottomRightTrend(peSeries, priceSeries []float64, currentPE, currentPrice float64) PEBottomRightTrend {
	pe := evalPEBottomRight(peSeries, currentPE)
	if !pe.ok {
		return PEBottomRightTrend{}
	}
	if len(priceSeries) != len(peSeries) || currentPrice <= 0 {
		return PEBottomRightTrend{}
	}
	if !evalPriceBottomRight(priceSeries, currentPrice, pe.troughLocal, pe.troughPE) {
		return PEBottomRightTrend{}
	}
	return PEBottomRightTrend{Active: true, TroughPE: pe.troughPE}
}

func detectPEBottomRight(peSeries []float64, currentPE float64) PEBottomRightTrend {
	pe := evalPEBottomRight(peSeries, currentPE)
	if !pe.ok {
		return PEBottomRightTrend{}
	}
	return PEBottomRightTrend{Active: true, TroughPE: pe.troughPE}
}

func evalPEBottomRight(peSeries []float64, currentPE float64) peBottomEval {
	if currentPE <= 0 || len(peSeries) < 40 {
		return peBottomEval{}
	}

	focusStart := len(peSeries) - peBottomFocusWindow
	if focusStart < 0 {
		focusStart = 0
	}
	focus := peSeries[focusStart:]

	searchEnd := len(focus) - peBottomTailHold
	if searchEnd < 8 {
		return peBottomEval{}
	}

	troughLocal := argMin(focus[:searchEnd])
	troughPE := focus[troughLocal]
	if troughPE <= 0 {
		return peBottomEval{}
	}

	troughPct := Percentile10Y(peSeries, troughPE)
	if troughPct >= peBottomUndervaluePct {
		return peBottomEval{}
	}
	if currentPE <= troughPE*peBottomMinRebound {
		return peBottomEval{}
	}

	curPct := Percentile10Y(peSeries, currentPE)
	if curPct < troughPct+peBottomMinPctRise {
		return peBottomEval{}
	}
	if curPct > peBottomMaxCurrentPct {
		return peBottomEval{}
	}

	after := focus[troughLocal:]
	if len(after) < 4 || !risingFromTrough(after, troughPE, peBottomMinRebound) {
		return peBottomEval{}
	}

	return peBottomEval{ok: true, troughPE: troughPE, troughLocal: troughLocal, focus: focus}
}

func evalPriceBottomRight(priceSeries []float64, currentPrice float64, troughLocal int, troughPE float64) bool {
	_ = troughPE
	if currentPrice <= 0 || len(priceSeries) < 40 {
		return false
	}

	focusStart := len(priceSeries) - peBottomFocusWindow
	if focusStart < 0 {
		focusStart = 0
	}
	focus := priceSeries[focusStart:]
	if troughLocal < 0 || troughLocal >= len(focus) {
		return false
	}

	if !isLocalTrough(focus, troughLocal, priceTroughNeighborhood) {
		return false
	}

	troughPrice := focus[troughLocal]
	if troughPrice <= 0 || currentPrice <= troughPrice*priceBottomMinRebound {
		return false
	}

	troughPct := Percentile10Y(priceSeries, troughPrice)
	curPct := Percentile10Y(priceSeries, currentPrice)
	if curPct < troughPct+priceBottomMinPctRise {
		return false
	}
	if curPct > priceBottomMaxCurrentPct {
		return false
	}

	after := focus[troughLocal:]
	if len(after) < 4 || !risingFromTrough(after, troughPrice, priceBottomMinRebound) {
		return false
	}
	return true
}

func isLocalTrough(focus []float64, center, radius int) bool {
	start := center - radius
	if start < 0 {
		start = 0
	}
	end := center + radius
	if end >= len(focus) {
		end = len(focus) - 1
	}
	v := focus[center]
	for i := start; i <= end; i++ {
		if focus[i] < v*0.998 {
			return false
		}
	}
	return true
}

func risingFromTrough(segment []float64, trough float64, minRebound float64) bool {
	if len(segment) < 2 {
		return false
	}
	tail := segment
	if len(tail) > peBottomRiseTail {
		tail = segment[len(segment)-peBottomRiseTail:]
	}
	above := 0
	for _, v := range tail {
		if v > trough*1.02 {
			above++
		}
	}
	if above < (len(tail)+1)/2 {
		return false
	}
	return segment[len(segment)-1] > trough*minRebound
}

func argMin(values []float64) int {
	idx := 0
	min := values[0]
	for i := 1; i < len(values); i++ {
		if values[i] < min {
			min = values[i]
			idx = i
		}
	}
	return idx
}
