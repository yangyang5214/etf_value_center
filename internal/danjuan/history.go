package danjuan

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const historyPeriod10Y = "all" // 蛋卷详情页「近10年」

type historyResponse struct {
	ResultCode int `json:"result_code"`
	Data       struct {
		IndexEVAPEGrowths  []MetricPoint `json:"index_eva_pe_growths"`
		IndexEVAPBGrowths  []MetricPoint `json:"index_eva_pb_growths"`
		IndexEVAROEGrowths []MetricPoint `json:"index_eva_roe_growths"`
	} `json:"data"`
}

type MetricPoint struct {
	PE  float64 `json:"pe"`
	PB  float64 `json:"pb"`
	ROE float64 `json:"roe"`
	TS  int64   `json:"ts"`
}

func (c *Client) FetchPEHistory10Y(ctx context.Context, indexCode string) ([]float64, error) {
	return c.fetchMetricHistory(ctx, indexCode, "pe")
}

func (c *Client) FetchPBHistory10Y(ctx context.Context, indexCode string) ([]float64, error) {
	return c.fetchMetricHistory(ctx, indexCode, "pb")
}

func (c *Client) fetchMetricHistory(ctx context.Context, indexCode, metric string) ([]float64, error) {
	url := fmt.Sprintf("https://danjuanfunds.com/djapi/index_eva/%s_history/%s?day=%s", metric, indexCode, historyPeriod10Y)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ETFValueCenter/1.0 (+https://github.com/beer/etf_value_center)")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Referer", fmt.Sprintf("https://danjuanfunds.com/dj-valuation-table-detail/%s", indexCode))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("danjuan history status %d: %s", resp.StatusCode, string(body))
	}

	var payload historyResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode history: %w", err)
	}
	if payload.ResultCode != 0 {
		return nil, fmt.Errorf("danjuan history result_code=%d", payload.ResultCode)
	}

	var points []MetricPoint
	switch metric {
	case "pe":
		points = payload.Data.IndexEVAPEGrowths
	case "pb":
		points = payload.Data.IndexEVAPBGrowths
	default:
		return nil, fmt.Errorf("unsupported metric %s", metric)
	}

	out := make([]float64, 0, len(points))
	for _, p := range points {
		var v float64
		switch metric {
		case "pe":
			v = p.PE
		case "pb":
			v = p.PB
		}
		out = append(out, v)
	}
	return out, nil
}

func (c *Client) FetchPEHistoryPoints10Y(ctx context.Context, indexCode string) ([]MetricPoint, error) {
	return c.fetchMetricHistoryPoints(ctx, indexCode, "pe")
}

func (c *Client) fetchMetricHistoryPoints(ctx context.Context, indexCode, metric string) ([]MetricPoint, error) {
	url := fmt.Sprintf("https://danjuanfunds.com/djapi/index_eva/%s_history/%s?day=%s", metric, indexCode, historyPeriod10Y)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ETFValueCenter/1.0 (+https://github.com/beer/etf_value_center)")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Referer", fmt.Sprintf("https://danjuanfunds.com/dj-valuation-table-detail/%s", indexCode))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("danjuan history status %d: %s", resp.StatusCode, string(body))
	}

	var payload historyResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode history: %w", err)
	}
	if payload.ResultCode != 0 {
		return nil, fmt.Errorf("danjuan history result_code=%d", payload.ResultCode)
	}

	switch metric {
	case "pe":
		return payload.Data.IndexEVAPEGrowths, nil
	case "pb":
		return payload.Data.IndexEVAPBGrowths, nil
	default:
		return nil, fmt.Errorf("unsupported metric %s", metric)
	}
}

