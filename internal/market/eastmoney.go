package market

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/beer/etf_value_center/internal/danjuan"
)

// DailyClose 指数交易日收盘点位。
type DailyClose struct {
	Date  time.Time
	Close float64
}

type eastmoneyKlineResp struct {
	RC   int `json:"rc"`
	Data struct {
		Klines []string `json:"klines"`
	} `json:"data"`
}

// EastMoneySecID 将蛋卷指数代码映射为东方财富 secid。
func EastMoneySecID(indexCode string) (string, bool) {
	switch {
	case strings.HasPrefix(indexCode, "SH"):
		return "1." + strings.TrimPrefix(indexCode, "SH"), true
	case strings.HasPrefix(indexCode, "SZ"):
		return "0." + strings.TrimPrefix(indexCode, "SZ"), true
	default:
		return "", false
	}
}

// FetchIndexDailyCloses 拉取指数日线收盘价（最近约 10 年）。
func FetchIndexDailyCloses(ctx context.Context, httpClient *http.Client, indexCode string) ([]DailyClose, error) {
	secid, ok := PriceSeriesSecID(indexCode)
	if !ok {
		return nil, fmt.Errorf("unsupported index code %s", indexCode)
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	url := fmt.Sprintf(
		"https://push2his.eastmoney.com/api/qt/stock/kline/get?secid=%s&fields1=f1,f2,f3,f4,f5,f6&fields2=f51,f52,f53&fqt=1&klt=101&end=20500101&lmt=3200",
		secid,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ETFValueCenter/1.0 (+https://github.com/beer/etf_value_center)")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Referer", "https://quote.eastmoney.com/")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("eastmoney status %d: %s", resp.StatusCode, string(body))
	}

	var payload eastmoneyKlineResp
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode eastmoney kline: %w", err)
	}
	if payload.RC != 0 || len(payload.Data.Klines) == 0 {
		return nil, fmt.Errorf("eastmoney rc=%d empty klines", payload.RC)
	}

	out := make([]DailyClose, 0, len(payload.Data.Klines))
	for _, row := range payload.Data.Klines {
		parts := strings.Split(row, ",")
		if len(parts) < 3 {
			continue
		}
		d, err := time.ParseInLocation("2006-01-02", parts[0], time.Local)
		if err != nil {
			continue
		}
		close, err := strconv.ParseFloat(parts[2], 64)
		if err != nil || close <= 0 {
			continue
		}
		out = append(out, DailyClose{Date: d, Close: close})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no parsed klines for %s", indexCode)
	}
	return out, nil
}

// AlignClosesToPE 按 PE 采样时间对齐指数收盘序列（取不晚于该时点的最近收盘）。
func AlignClosesToPE(pePoints []danjuan.MetricPoint, closes []DailyClose) []float64 {
	if len(pePoints) == 0 || len(closes) == 0 {
		return nil
	}
	out := make([]float64, 0, len(pePoints))
	j := 0
	for _, p := range pePoints {
		ts := time.UnixMilli(p.TS)
		for j+1 < len(closes) && !closes[j+1].Date.After(ts) {
			j++
		}
		if closes[j].Date.After(ts) && j > 0 {
			j--
		}
		if closes[j].Close <= 0 {
			return nil
		}
		out = append(out, closes[j].Close)
	}
	return out
}
