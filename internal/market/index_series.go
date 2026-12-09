package market

import "strings"

// indexPriceSecID 行情序列：一律用「指数」收盘，不用挂钩 ETF 基金。
// 键：蛋卷 index_code；值：东方财富 secid。
var indexPriceSecID = map[string]string{
	"SZ399006": "0.399006", // 创业板指（创业板指数）
}

// indexPriceLabel 图表/接口展示名。
var indexPriceLabel = map[string]string{
	"SZ399006": "创业板指",
}

// PriceSeriesSecID 返回用于拉取走势的东方财富 secid。
func PriceSeriesSecID(indexCode string) (string, bool) {
	if secid, ok := indexPriceSecID[indexCode]; ok {
		return secid, true
	}
	return EastMoneySecID(indexCode)
}

// PriceSeriesLabel 走势序列名称（指数名，非 ETF）。
func PriceSeriesLabel(indexCode, indexName string) string {
	if label, ok := indexPriceLabel[indexCode]; ok {
		return label
	}
	name := strings.TrimSpace(indexName)
	if name == "" {
		return "指数"
	}
	if strings.HasSuffix(name, "指数") {
		return name
	}
	return name
}
