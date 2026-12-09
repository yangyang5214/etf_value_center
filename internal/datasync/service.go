package datasync

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/beer/etf_value_center/internal/danjuan"
	"github.com/beer/etf_value_center/internal/market"
	"github.com/beer/etf_value_center/internal/models"
	"github.com/beer/etf_value_center/internal/store"
)

// ErrAlreadySyncedToday 当天已成功同步过（缓存更新每日最多一次）。
var ErrAlreadySyncedToday = errors.New("already synced successfully today")

type Service struct {
	danjuan *danjuan.Client
	store   *store.Store
	loc     *time.Location
	http    *http.Client
}

func New(client *danjuan.Client, st *store.Store, loc *time.Location) *Service {
	return &Service{
		danjuan: client,
		store:   st,
		loc:     loc,
		http:    &http.Client{Timeout: 20 * time.Second},
	}
}

// SyncNow 拉取蛋卷数据并写入库；force=false 时同一自然日仅允许成功一次。
func (s *Service) SyncNow(ctx context.Context, force bool) (int, error) {
	if !force {
		done, at, err := s.store.SuccessfulSyncOnLocalDay(ctx, s.loc, time.Now())
		if err != nil {
			return 0, err
		}
		if done {
			return 0, fmt.Errorf("%w (last %s)", ErrAlreadySyncedToday, at.In(s.loc).Format("2006-01-02 15:04:05 MST"))
		}
	}

	runID, err := s.store.StartSyncRun(ctx)
	if err != nil {
		return 0, err
	}

	items, err := s.danjuan.FetchValuations(ctx)
	if err != nil {
		_ = s.store.FinishSyncRun(ctx, runID, "failed", 0, err.Error())
		return 0, err
	}
	for i := range items {
		danjuan.ApplyEVATypeFromPE(&items[i])
	}
	items = s.enrichPercentiles10Y(ctx, items)
	if err := s.store.UpsertValuations(ctx, items); err != nil {
		_ = s.store.FinishSyncRun(ctx, runID, "failed", 0, err.Error())
		return 0, err
	}
	_ = s.store.FinishSyncRun(ctx, runID, "success", len(items), "ok")
	return len(items), nil
}

func (s *Service) EnsureFreshData(ctx context.Context) {
	updatedAt, err := s.store.LatestUpdatedAt(ctx)
	if err != nil {
		log.Printf("read latest updated_at failed: %v", err)
	}
	if !updatedAt.IsZero() {
		return
	}
	count, err := s.SyncNow(ctx, true)
	if err != nil {
		log.Printf("initial sync failed: %v", err)
		return
	}
	log.Printf("initial sync completed, %d indices", count)
}

func (s *Service) enrichPercentiles10Y(ctx context.Context, items []models.IndexValuation) []models.IndexValuation {
	const workers = 6
	jobs := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				item := &items[idx]
				pePoints, err := s.danjuan.FetchPEHistoryPoints10Y(ctx, item.IndexCode)
				if err != nil {
					log.Printf("pe history %s: %v", item.IndexCode, err)
					danjuan.ApplyEVATypeFromPE(item)
					continue
				}
				peHist := metricValuesFromPE(pePoints)
				pbHist, err := s.danjuan.FetchPBHistory10Y(ctx, item.IndexCode)
				if err != nil {
					log.Printf("pb history %s: %v", item.IndexCode, err)
					danjuan.ApplyEVATypeFromPE(item)
					continue
				}
				var priceHist []float64
				closes, err := market.FetchIndexDailyCloses(ctx, s.http, item.IndexCode)
				if err != nil {
					log.Printf("index closes %s: %v", item.IndexCode, err)
				} else {
					priceHist = market.AlignClosesToPE(pePoints, closes)
					if len(priceHist) != len(peHist) {
						log.Printf("index closes %s: aligned length mismatch", item.IndexCode)
						priceHist = nil
					}
				}
				danjuan.ApplyPercentiles10Y(item, peHist, pbHist, priceHist)
			}
		}()
	}

	for i := range items {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return items
}

func (s *Service) NextRefreshAt(now time.Time) time.Time {
	now = now.In(s.loc)
	next := time.Date(now.Year(), now.Month(), now.Day(), 8, 0, 0, 0, s.loc)
	if !now.Before(next) {
		next = next.Add(24 * time.Hour)
	}
	return next
}

func metricValuesFromPE(points []danjuan.MetricPoint) []float64 {
	out := make([]float64, 0, len(points))
	for _, p := range points {
		out = append(out, p.PE)
	}
	return out
}

