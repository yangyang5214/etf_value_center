package danjuan

import "github.com/beer/etf_value_center/internal/models"

// Percentile10Y 计算当前值在近10年（或全部可用）历史序列中的百分位：
// 低于当前值的样本占比，与蛋卷「PE/PB 百分位」口径一致。
func Percentile10Y(history []float64, current float64) float64 {
	if len(history) == 0 {
		return 0
	}
	less := 0
	for _, v := range history {
		if v < current {
			less++
		}
	}
	return float64(less) / float64(len(history))
}

// ClassifyEVA 仅按 PE 百分位划分三色估值（不使用蛋卷返回的 eva_type，也不使用 PB）。
func ClassifyEVA(pePct float64) (string, int) {
	switch {
	case pePct < 0.3:
		return "low", 0
	case pePct > 0.7:
		return "high", 2
	default:
		return "mid", 1
	}
}

// ApplyEVATypeFromPE 根据当前记录上的 PE 百分位写入估值档位。
func ApplyEVATypeFromPE(item *models.IndexValuation) {
	eva, evaInt := ClassifyEVA(item.PEPercentile)
	item.EVAType = eva
	item.EVATypeInt = evaInt
}

func ApplyPercentiles10Y(item *models.IndexValuation, peHist, pbHist, priceHist []float64) {
	pePct := Percentile10Y(peHist, item.PE)
	pbPct := Percentile10Y(pbHist, item.PB)

	item.PEPercentile = pePct
	item.PBPercentile = pbPct
	item.PEOverHistory = 1 - pePct
	item.PBOverHistory = 1 - pbPct

	ApplyEVATypeFromPE(item)

	currentPrice := 0.0
	if len(priceHist) > 0 {
		currentPrice = priceHist[len(priceHist)-1]
	}
	signal := DetectBottomRightTrend(peHist, priceHist, item.PE, currentPrice)
	item.PEUpliftSignal = signal.Active
	if signal.Active {
		item.PEPriorHigh = signal.TroughPE
	} else {
		item.PEPriorHigh = 0
	}
}

