package hidden

import (
	"testing"

	"github.com/beer/etf_value_center/internal/models"
)

func TestFilterValuations(t *testing.T) {
	items := []models.IndexValuation{
		{IndexCode: "SZ399393", Name: "国证地产"},
		{IndexCode: "SZ399975", Name: "证券公司"},
		{IndexCode: "CSIH30533", Name: "中概互联50"},
	}
	hidden := NewSet([]string{"SZ399393", "CSIH30533"})
	out := FilterValuations(items, hidden)
	if len(out) != 1 || out[0].IndexCode != "SZ399975" {
		t.Fatalf("got %#v", out)
	}
}
