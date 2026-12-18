package hidden

import "github.com/beer/etf_value_center/internal/models"

// NewSet builds a lookup set from index codes (e.g. from data/hidden_index_codes.txt).
func NewSet(codes []string) map[string]struct{} {
	s := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		s[code] = struct{}{}
	}
	return s
}

// FilterValuations drops indices whose IndexCode is in hidden.
func FilterValuations(items []models.IndexValuation, hidden map[string]struct{}) []models.IndexValuation {
	if len(hidden) == 0 {
		return items
	}
	out := make([]models.IndexValuation, 0, len(items))
	for _, item := range items {
		if _, skip := hidden[item.IndexCode]; skip {
			continue
		}
		out = append(out, item)
	}
	return out
}
