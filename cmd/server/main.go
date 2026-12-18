package main

import (
	"context"
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/beer/etf_value_center/internal/api"
	"github.com/beer/etf_value_center/internal/config"
	"github.com/beer/etf_value_center/internal/danjuan"
	"github.com/beer/etf_value_center/internal/datasync"
	"github.com/beer/etf_value_center/internal/email"
	"github.com/beer/etf_value_center/internal/notify"
	"github.com/beer/etf_value_center/internal/scheduler"
	"github.com/beer/etf_value_center/internal/store"
)

//go:embed all:web
var webFS embed.FS

func main() {
	addr := flag.String("addr", ":8087", "http listen address")
	dbPath := flag.String("db", "data/etf_value_center.db", "sqlite database path")
	tz := flag.String("tz", "Asia/Shanghai", "timezone for daily refresh")
	emailCfgPath := flag.String("email-config", email.DefaultConfigPath(), "smtp config json path (~/.email on server)")
	publicURL := flag.String("public-url", "https://etf.fittools.cc", "public site URL for verify/unsubscribe links in email")
	hiddenCodesPath := flag.String("hidden-codes", "data/hidden_index_codes.txt", "path to line-based default hidden index codes")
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

	client := danjuan.NewClient()
	syncService := datasync.New(client, st, loc)
	syncService.EnsureFreshData(context.Background())

	var mailer *email.Mailer
	if cfg, err := email.LoadConfig(*emailCfgPath); err != nil {
		log.Printf("email disabled: %v", err)
	} else {
		mailer = email.NewMailer(cfg)
		log.Printf("email enabled: from=%s via %s:%d", cfg.From, cfg.SMTPHost, cfg.SMTPPort)
	}

	hiddenCodes, err := config.LoadHiddenIndexCodes(*hiddenCodesPath)
	if err != nil {
		log.Fatalf("load hidden index codes: %v", err)
	}
	if len(hiddenCodes) > 0 {
		log.Printf("default hidden indices: %d from %s", len(hiddenCodes), *hiddenCodesPath)
	}

	weekly := notify.NewWeekly(st, mailer, *publicURL, loc, hiddenCodes)
	subscribe := api.NewSubscribeService(st, weekly, mailer, loc)

	cron := scheduler.New(syncService, weekly, loc)
	if err := cron.Start(); err != nil {
		log.Fatalf("start scheduler: %v", err)
	}

	handler := api.NewHandler(st, syncService, client, loc, hiddenCodes, *hiddenCodesPath)
	mux := http.NewServeMux()
	subscribe.Mount(mux)
	handler.Mount(mux)

	webRoot, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatalf("web fs: %v", err)
	}
	fileServer := http.FileServer(http.FS(webRoot))
	mux.Handle("GET /", fileServer)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           withMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("server listening on http://localhost%s", *addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	cronCtx := cron.Stop()
	<-cronCtx.Done()
}

func withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
