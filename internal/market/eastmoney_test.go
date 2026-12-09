package market

import (
	"testing"
	"time"

	"github.com/beer/etf_value_center/internal/danjuan"
)

func TestEastMoneySecID(t *testing.T) {
	if sid, ok := EastMoneySecID("SH000300"); !ok || sid != "1.000300" {
		t.Fatalf("got %s %v", sid, ok)
	}
	if sid, ok := EastMoneySecID("SZ399006"); !ok || sid != "0.399006" {
		t.Fatalf("got %s %v", sid, ok)
	}
}

func TestAlignClosesToPE(t *testing.T) {
	closes := []DailyClose{
		{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local), Close: 100},
		{Date: time.Date(2024, 1, 8, 0, 0, 0, 0, time.Local), Close: 102},
		{Date: time.Date(2024, 1, 15, 0, 0, 0, 0, time.Local), Close: 105},
	}
	pe := []danjuan.MetricPoint{
		{TS: closes[0].Date.UnixMilli(), PE: 10},
		{TS: closes[1].Date.UnixMilli(), PE: 11},
		{TS: closes[2].Date.UnixMilli(), PE: 12},
	}
	aligned := AlignClosesToPE(pe, closes)
	if len(aligned) != 3 || aligned[0] != 100 || aligned[2] != 105 {
		t.Fatalf("unexpected aligned %v", aligned)
	}
}
