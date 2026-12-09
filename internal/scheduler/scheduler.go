package scheduler

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/beer/etf_value_center/internal/datasync"
	"github.com/beer/etf_value_center/internal/notify"

	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	cron    *cron.Cron
	service *datasync.Service
	weekly  *notify.Weekly
	loc     *time.Location
}

func New(service *datasync.Service, weekly *notify.Weekly, loc *time.Location) *Scheduler {
	return &Scheduler{
		cron:    cron.New(cron.WithLocation(loc), cron.WithSeconds()),
		service: service,
		weekly:  weekly,
		loc:     loc,
	}
}

func (s *Scheduler) Start() error {
	_, err := s.cron.AddFunc("0 0 8 * * *", func() {
		s.runJob("scheduled 08:00 refresh")
	})
	if err != nil {
		return err
	}
	if s.weekly != nil {
		_, err = s.cron.AddFunc("0 0 9 * * 5", func() {
			s.runWeeklyDigest()
		})
		if err != nil {
			return err
		}
	}
	s.cron.Start()
	return nil
}

func (s *Scheduler) Stop() context.Context {
	return s.cron.Stop()
}

func (s *Scheduler) runJob(reason string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	log.Printf("sync start: %s", reason)
	count, err := s.service.SyncNow(ctx, false)
	if err != nil {
		if errors.Is(err, datasync.ErrAlreadySyncedToday) {
			log.Printf("sync skipped: %v", err)
			return
		}
		log.Printf("sync failed: %v", err)
		return
	}
	log.Printf("sync done: %d indices", count)
}

func (s *Scheduler) runWeeklyDigest() {
	if s.weekly == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	log.Printf("weekly digest start: Friday 09:00")
	s.weekly.SendFridayDigest(ctx)
}
