package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/beer/etf_value_center/internal/danjuan"
	"github.com/beer/etf_value_center/internal/datasync"
	"github.com/beer/etf_value_center/internal/hidden"
	"github.com/beer/etf_value_center/internal/market"
	"github.com/beer/etf_value_center/internal/models"
	"github.com/beer/etf_value_center/internal/store"
)

type Handler struct {
	store             *store.Store
	service           *datasync.Service
	danjuan           *danjuan.Client
	loc               *time.Location
	httpClient        *http.Client
	hiddenIndexCodes  []string
	hiddenIndexSource string
	hiddenIndexSet    map[string]struct{}
}

func NewHandler(st *store.Store, service *datasync.Service, client *danjuan.Client, loc *time.Location, hiddenIndexCodes []string, hiddenIndexSource string) *Handler {
	hiddenSet := hidden.NewSet(hiddenIndexCodes)
	return &Handler{
		store:             st,
		service:           service,
		danjuan:           client,
		loc:               loc,
		httpClient:        &http.Client{Timeout: 20 * time.Second},
		hiddenIndexCodes:  hiddenIndexCodes,
		hiddenIndexSource: hiddenIndexSource,
		hiddenIndexSet:    hiddenSet,
	}
}

func (h *Handler) Mount(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/meta", h.meta)
	mux.HandleFunc("GET /api/summary", h.summary)
	mux.HandleFunc("GET /api/indices", h.list)
	mux.HandleFunc("GET /api/indices/", h.indexRoutes)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) meta(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	updatedAt, _ := h.store.LatestUpdatedAt(ctx)
	count, _ := h.store.Summary(ctx)
	meta := models.SnapshotMeta{
		UpdatedAt:         updatedAt,
		Source:            "蛋卷基金指数估值中心",
		NextRefresh:       h.service.NextRefreshAt(time.Now()).Format(time.RFC3339),
		Count:             count.Total,
		HiddenIndexCodes:  h.hiddenIndexCodes,
		HiddenIndexSource: h.hiddenIndexSource,
	}
	writeJSON(w, http.StatusOK, meta)
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	summary, err := h.store.Summary(ctx)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	eva := strings.TrimSpace(r.URL.Query().Get("eva"))
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	items, err := h.store.ListValuations(ctx, eva, category, q)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	items = h.filterGlobalHidden(items)
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) indexRoutes(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/indices/"), "/")
	if rest == "" {
		writeErr(w, http.StatusBadRequest, errBadRequest("missing index code"))
		return
	}
	parts := strings.Split(rest, "/")
	code := parts[0]
	switch {
	case len(parts) == 1:
		h.detailByCode(w, r, code)
	case len(parts) == 2 && parts[1] == "pe-history":
		h.peHistory(w, r, code)
	default:
		writeErr(w, http.StatusNotFound, errBadRequest("unknown index resource"))
	}
}

func (h *Handler) detailByCode(w http.ResponseWriter, r *http.Request, code string) {
	ctx := r.Context()
	item, err := h.store.GetByCode(ctx, code)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) peHistory(w http.ResponseWriter, r *http.Request, code string) {
	ctx := r.Context()
	item, err := h.store.GetByCode(ctx, code)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	priceLabel := market.PriceSeriesLabel(code, item.Name)
	points, err := h.danjuan.FetchPEHistoryPoints10Y(ctx, code)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}

	var alignedCloses []float64
	closes, closeErr := market.FetchIndexDailyCloses(ctx, h.httpClient, code)
	if closeErr == nil {
		alignedCloses = market.AlignClosesToPE(points, closes)
		if len(alignedCloses) != len(points) {
			alignedCloses = nil
		}
	}

	out := make([]map[string]any, 0, len(points))
	for i, p := range points {
		ts := p.TS
		if ts > 1_000_000_000_000 {
			ts = ts / 1000
		}
		t := time.Unix(ts, 0).In(h.loc)
		row := map[string]any{
			"date": t.Format("2006-01-02"),
			"pe":   p.PE,
			"ts":   p.TS,
		}
		if alignedCloses != nil && alignedCloses[i] > 0 {
			row["close"] = alignedCloses[i]
		}
		out = append(out, row)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"index_code":   code,
		"period":       "10y",
		"has_close":    alignedCloses != nil,
		"price_series": priceLabel,
		"price_kind":   "index",
		"points":       out,
	})
}

func (h *Handler) filterGlobalHidden(items []models.IndexValuation) []models.IndexValuation {
	return hidden.FilterValuations(items, h.hiddenIndexSet)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}

func writeErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

type badRequestError string

func (e badRequestError) Error() string { return string(e) }

func errBadRequest(msg string) error { return badRequestError(msg) }

