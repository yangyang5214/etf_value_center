//go:build ignore

package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/beer/etf_value_center/internal/danjuan"
	"github.com/beer/etf_value_center/internal/datasync"
	"github.com/beer/etf_value_center/internal/store"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	st, err := store.Open("data/etf_value_center.db")
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	client := danjuan.NewClient()
	svc := datasync.New(client, st, time.Local)
	if _, err := svc.SyncNow(ctx, true); err != nil {
		log.Fatal(err)
	}

	item, err := st.GetByCode(ctx, "SZ399975")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("证券公司 PE%%=%.4f PB%%=%.4f eva=%s\n", item.PEPercentile, item.PBPercentile, item.EVAType)
}

