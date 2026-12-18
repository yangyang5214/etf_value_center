package models

import "time"

type IndexValuation struct {
	ID             int64     `json:"id"`
	IndexCode      string    `json:"index_code"`
	Name           string    `json:"name"`
	TType          string    `json:"ttype"`
	PE             float64   `json:"pe"`
	PB             float64   `json:"pb"`
	PEPercentile   float64   `json:"pe_percentile"`
	PBPercentile   float64   `json:"pb_percentile"`
	ROE            float64   `json:"roe"`
	Yeild          float64   `json:"yeild"`
	BondYeild      float64   `json:"bond_yeild"`
	EVAType        string    `json:"eva_type"`
	EVATypeInt     int       `json:"eva_type_int"`
	PBFlag         bool      `json:"pb_flag"`
	PEG            *float64  `json:"peg,omitempty"`
	PEOverHistory float64  `json:"pe_over_history"`
	PBOverHistory float64  `json:"pb_over_history"`
	DataDate      string   `json:"date"`
	SourceURL      string    `json:"url"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Summary struct {
	Total     int `json:"total"`
	Low       int `json:"low"`
	Mid       int `json:"mid"`
	High      int `json:"high"`
	WideBase  int `json:"wide_base"`
	Strategy  int `json:"strategy"`
	Industry  int `json:"industry"`
}

type SnapshotMeta struct {
	UpdatedAt         time.Time `json:"updated_at"`
	Source            string    `json:"source"`
	NextRefresh       string    `json:"next_refresh"`
	Count             int       `json:"count"`
	HiddenIndexCodes  []string  `json:"hidden_index_codes,omitempty"`
	HiddenIndexSource string    `json:"hidden_index_source,omitempty"`
}

func CategoryLabel(ttype string) string {
	switch ttype {
	case "1":
		return "宽基指数"
	case "2":
		return "策略指数"
	case "3":
		return "行业指数"
	default:
		return "其他"
	}
}

func EVATypeLabel(eva string) string {
	switch eva {
	case "low":
		return "低估"
	case "mid":
		return "适中"
	case "high":
		return "高估"
	default:
		return "未分类"
	}
}
