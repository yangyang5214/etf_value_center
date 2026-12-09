package danjuan

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/beer/etf_value_center/internal/models"
)

const listEndpoint = "https://danjuanfunds.com/djapi/index_eva/dj"

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 20 * time.Second},
	}
}

type apiListResponse struct {
	ResultCode int `json:"result_code"`
	Data       struct {
		Items []rawItem `json:"items"`
	} `json:"data"`
}

type rawItem struct {
	ID            int64    `json:"id"`
	IndexCode     string   `json:"index_code"`
	Name          string   `json:"name"`
	TType         string   `json:"ttype"`
	PE            float64  `json:"pe"`
	PB            float64  `json:"pb"`
	PEPercentile  float64  `json:"pe_percentile"`
	PBPercentile  float64  `json:"pb_percentile"`
	ROE           float64  `json:"roe"`
	Yeild         float64  `json:"yeild"`
	BondYeild     float64  `json:"bond_yeild"`
	EVAType       string   `json:"eva_type"`
	EVATypeInt    int      `json:"eva_type_int"`
	PBFlag        bool     `json:"pb_flag"`
	PEG           *float64 `json:"peg"`
	PEOverHistory float64  `json:"pe_over_history"`
	PBOverHistory float64  `json:"pb_over_history"`
	Date          string   `json:"date"`
	URL           string   `json:"url"`
	UpdatedAt     int64    `json:"updated_at"`
}

func (c *Client) FetchValuations(ctx context.Context) ([]models.IndexValuation, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, listEndpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ETFValueCenter/1.0 (+https://github.com/beer/etf_value_center)")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("danjuan api status %d: %s", resp.StatusCode, string(body))
	}

	var payload apiListResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode danjuan response: %w", err)
	}
	if payload.ResultCode != 0 {
		return nil, fmt.Errorf("danjuan result_code=%d", payload.ResultCode)
	}

	now := time.Now().UTC()
	out := make([]models.IndexValuation, 0, len(payload.Data.Items))
	for _, item := range payload.Data.Items {
		updated := now
		if item.UpdatedAt > 0 {
			updated = time.UnixMilli(item.UpdatedAt).UTC()
		}
		out = append(out, models.IndexValuation{
			ID:            item.ID,
			IndexCode:     item.IndexCode,
			Name:          item.Name,
			TType:         item.TType,
			PE:            item.PE,
			PB:            item.PB,
			PEPercentile:  item.PEPercentile,
			PBPercentile:  item.PBPercentile,
			ROE:           item.ROE,
			Yeild:         item.Yeild,
			BondYeild:     item.BondYeild,
			EVAType:       item.EVAType,
			EVATypeInt:    item.EVATypeInt,
			PBFlag:        item.PBFlag,
			PEG:           item.PEG,
			PEOverHistory: item.PEOverHistory,
			PBOverHistory: item.PBOverHistory,
			DataDate:      item.Date,
			SourceURL:     item.URL,
			UpdatedAt:     updated,
		})
	}
	return out, nil
}
