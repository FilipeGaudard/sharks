// Servidor do SHARKS: API REST, WebSocket e agendador num único binário.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/eunathhan/sharks/backend/internal/httpapi"
	"github.com/eunathhan/sharks/backend/internal/realtime"
	"github.com/eunathhan/sharks/backend/internal/scheduler"
	"github.com/eunathhan/sharks/backend/internal/service"
	"github.com/eunathhan/sharks/backend/internal/store"
	"github.com/eunathhan/sharks/backend/migrations"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	if err := run(); err != nil {
		slog.Error("servidor parou", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := env("DATABASE_URL", "postgres://sharks:sharks@localhost:5432/sharks?sslmode=disable")
	st, err := store.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Migrate(ctx, migrations.FS); err != nil {
		return err
	}

	hub := realtime.NewHub()
	sv := service.New(st)
	sv.Hub = hub

	ttlHours, _ := strconv.Atoi(env("ROOM_TTL_HOURS", "24"))
	if ttlHours <= 0 {
		ttlHours = 24
	}
	sched := &scheduler.Scheduler{Rooms: st, Service: sv, Now: sv.Now, RoomTTL: time.Duration(ttlHours) * time.Hour}
	go sched.Run(ctx)

	var origins []string
	for _, o := range strings.Split(env("ALLOWED_ORIGINS", ""), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, strings.TrimRight(o, "/"))
		}
	}
	if len(origins) == 0 {
		slog.Warn("ALLOWED_ORIGINS vazio: aceitando qualquer origem. Use só em desenvolvimento.")
	}
	api := &httpapi.API{Service: sv, Hub: hub, AllowedOrigins: origins, StaticDir: os.Getenv("STATIC_DIR")}

	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           api.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	slog.Info("SHARKS no ar", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
