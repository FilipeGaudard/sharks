// Package scheduler é o relógio do servidor. Ele substitui o antigo
// "algum cliente pede o estado quando o prazo vence": fases avançam e bots
// jogam mesmo que ninguém esteja com a página aberta.
package scheduler

import (
	"context"
	"log/slog"
	"time"
)

type Rooms interface {
	DueRooms(ctx context.Context, now time.Time) ([]string, error)
	LiveRooms(ctx context.Context, now time.Time) ([]string, error)
	DeleteStale(ctx context.Context, now time.Time, ttl time.Duration) (int64, error)
}

type Ticker interface {
	Tick(ctx context.Context, roomID string) error
}

type Scheduler struct {
	Rooms   Rooms
	Service Ticker
	Now     func() time.Time
	RoomTTL time.Duration
}

// Run roda até o contexto ser cancelado.
func (s *Scheduler) Run(ctx context.Context) {
	fast := time.NewTicker(500 * time.Millisecond) // prazos e bots
	slow := time.NewTicker(5 * time.Second)        // líder que sumiu, jogador que ficou offline
	clean := time.NewTicker(time.Hour)             // salas abandonadas
	defer fast.Stop()
	defer slow.Stop()
	defer clean.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-fast.C:
			s.tick(ctx, s.Rooms.DueRooms)
		case <-slow.C:
			s.tick(ctx, s.Rooms.LiveRooms)
		case <-clean.C:
			if n, err := s.Rooms.DeleteStale(ctx, s.Now(), s.RoomTTL); err != nil {
				slog.Error("limpeza de salas", "err", err)
			} else if n > 0 {
				slog.Info("salas antigas apagadas", "n", n)
			}
		}
	}
}

func (s *Scheduler) tick(ctx context.Context, list func(context.Context, time.Time) ([]string, error)) {
	ids, err := list(ctx, s.Now())
	if err != nil {
		if ctx.Err() == nil {
			slog.Error("agendador: listar salas", "err", err)
		}
		return
	}
	for _, id := range ids {
		if err := s.Service.Tick(ctx, id); err != nil && ctx.Err() == nil {
			slog.Error("agendador: avançar sala", "room", id, "err", err)
		}
	}
}
