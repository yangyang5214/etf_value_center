package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/beer/etf_value_center/internal/danjuan"
	"github.com/beer/etf_value_center/internal/datasync"
	"github.com/beer/etf_value_center/internal/store"
)

func main() {
	dbPath := flag.String("db", "data/etf_value_center.db", "sqlite database path")
	tz := flag.String("tz", "Asia/Shanghai", "timezone for daily sync window")
	timeout := flag.Duration("timeout", 10*time.Minute, "max sync duration")
	force := flag.Bool("force", false, "ignore once-per-day limit")
	flag.Parse()

	loc, err := time.LoadLocation(*tz)
	if err != nil {
		log.Fatalf("load timezone: %v", err)
	}

	if err := os.MkdirAll("data", 0o755); err != nil {
		log.Fatalf("create data dir: %v", err)
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	client := danjuan.NewClient()
	svc := datasync.New(client, st, loc)
	count, err := svc.SyncNow(ctx, *force)
	if err != nil {
		if errors.Is(err, datasync.ErrAlreadySyncedToday) {
			fmt.Printf("sync skipped: %v\n", err)
			return
		}
		log.Fatalf("sync failed: %v", err)
	}

	fmt.Printf("sync ok: %d indices (10y PE/PB percentiles)\n", count)
}

