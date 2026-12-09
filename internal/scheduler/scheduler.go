package scheduler

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/beer/etf_value_center/internal/datasync"

	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	cron    *cron.Cron
	service *datasync.Service
	loc     *time.Location
}

func New(service *datasync.Service, loc *time.Location) *Scheduler {
	return &Scheduler{
		cron:    cron.New(cron.WithLocation(loc), cron.WithSeconds()),
		service: service,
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
