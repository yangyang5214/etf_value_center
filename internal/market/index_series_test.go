package market

import "testing"

func TestPriceSeriesSZ399006(t *testing.T) {
	secid, ok := PriceSeriesSecID("SZ399006")
	if !ok || secid != "0.399006" {
		t.Fatalf("secid got %s %v", secid, ok)
	}
	if lab := PriceSeriesLabel("SZ399006", "创业板"); lab != "创业板指" {
		t.Fatalf("label got %q", lab)
	}
}
