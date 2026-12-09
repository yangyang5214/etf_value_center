//go:build ignore

package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/beer/etf_value_center/internal/danjuan"
	"github.com/beer/etf_value_center/internal/market"
)

func main() {
	c := danjuan.NewClient()
	httpClient := &http.Client{Timeout: 20 * time.Second}
	ctx := context.Background()
	list, _ := c.FetchValuations(ctx)
	for _, item := range list {
		if item.PE <= 0 {
			continue
		}
		pePoints, err := c.FetchPEHistoryPoints10Y(ctx, item.IndexCode)
		if err != nil {
			continue
		}
		peHist := make([]float64, 0, len(pePoints))
		for _, p := range pePoints {
			peHist = append(peHist, p.PE)
		}
		closes, err := market.FetchIndexDailyCloses(ctx, httpClient, item.IndexCode)
		if err != nil {
			continue
		}
		priceHist := market.AlignClosesToPE(pePoints, closes)
		if len(priceHist) != len(peHist) {
			continue
		}
		currentPrice := priceHist[len(priceHist)-1]
		sig := danjuan.DetectBottomRightTrend(peHist, priceHist, item.PE, currentPrice)
		if sig.Active {
			fmt.Printf("BOTTOM-RIGHT %s pe=%.2f price=%.2f trough_pe=%.2f\n", item.Name, item.PE, currentPrice, sig.TroughPE)
		}
	}
}
