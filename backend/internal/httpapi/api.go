// Package httpapi expõe a API REST e o WebSocket.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/eunathhan/sharks/backend/internal/game"
	"github.com/eunathhan/sharks/backend/internal/realtime"
	"github.com/eunathhan/sharks/backend/internal/service"
)

type API struct {
	Service        *service.Service
	Hub            *realtime.Hub
	AllowedOrigins []string // vazio ou "*" = qualquer origem (só para desenvolvimento)
	StaticDir      string   // se preenchido, o servidor também entrega o frontend
}

func (a *API) anyOrigin() bool {
	return len(a.AllowedOrigins) == 0 || (len(a.AllowedOrigins) == 1 && a.AllowedOrigins[0] == "*")
}

func (a *API) originAllowed(origin string) bool {
	if a.anyOrigin() {
		return true
	}
	for _, o := range a.AllowedOrigins {
		if strings.EqualFold(o, origin) {
			return true
		}
	}
	return false
}

// Handler monta as rotas.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /api/rooms/public", a.listPublic)
	mux.HandleFunc("POST /api/rooms", a.create)
	mux.HandleFunc("POST /api/rooms/join", a.join)
	mux.HandleFunc("GET /api/rooms/{id}/state", a.state)
	mux.HandleFunc("GET /api/rooms/{id}/ws", a.ws)
	mux.HandleFunc("PATCH /api/rooms/{id}", a.updateRoom)
	mux.HandleFunc("DELETE /api/rooms/{id}/bots/{playerId}", a.removeBot)

	// ações simples: corpo pequeno, uma função de regra
	act := func(route string, fn func(r *http.Request) (service.Action, error)) {
		mux.HandleFunc("POST /api/rooms/{id}/"+route, func(w http.ResponseWriter, r *http.Request) {
			action, err := fn(r)
			if err != nil {
				writeErr(w, err)
				return
			}
			a.act(w, r, action)
		})
	}
	act("ready", func(r *http.Request) (service.Action, error) {
		var b struct{ Ready bool }
		err := body(r, &b)
		return func(s *game.State, me *game.Player, _ time.Time, _ game.Rand) error {
			return game.SetReady(s, me, b.Ready)
		}, err
	})
	act("kick", func(r *http.Request) (service.Action, error) {
		var b struct {
			PlayerID string `json:"player_id"`
		}
		err := body(r, &b)
		return func(s *game.State, me *game.Player, now time.Time, _ game.Rand) error {
			return game.Kick(s, me, b.PlayerID, now)
		}, err
	})
	act("bots", func(r *http.Request) (service.Action, error) {
		var b struct{ Level string }
		err := body(r, &b)
		return func(s *game.State, me *game.Player, now time.Time, rd game.Rand) error {
			return game.AddBot(s, me, b.Level, now, rd)
		}, err
	})
	act("start", func(r *http.Request) (service.Action, error) {
		return func(s *game.State, me *game.Player, now time.Time, _ game.Rand) error { return game.Start(s, me, now) }, nil
	})
	act("specialty", func(r *http.Request) (service.Action, error) {
		var b struct{ Specialty, Style string }
		err := body(r, &b)
		return func(s *game.State, me *game.Player, now time.Time, _ game.Rand) error {
			return game.Choose(s, me, b.Specialty, b.Style, now)
		}, err
	})
	act("ack", func(r *http.Request) (service.Action, error) {
		var b struct {
			Seq int `json:"seq"`
		}
		err := body(r, &b)
		return func(s *game.State, me *game.Player, _ time.Time, _ game.Rand) error { return game.Ack(s, me, b.Seq) }, err
	})
	act("question", func(r *http.Request) (service.Action, error) {
		var b struct{ Theme, Tone string }
		err := body(r, &b)
		return func(s *game.State, me *game.Player, now time.Time, rd game.Rand) error {
			return game.AskQuestion(s, me, b.Theme, b.Tone, now, rd)
		}, err
	})
	act("questions/done", func(r *http.Request) (service.Action, error) {
		return func(s *game.State, me *game.Player, _ time.Time, _ game.Rand) error { return game.PassQuestions(s, me) }, nil
	})
	act("offer", func(r *http.Request) (service.Action, error) {
		var b struct {
			Action  string
			Amount  float64
			Percent float64
		}
		err := body(r, &b)
		return func(s *game.State, me *game.Player, now time.Time, _ game.Rand) error {
			return game.PlaceOffer(s, me, b.Action, int64(b.Amount), b.Percent, now)
		}, err
	})
	act("counter", func(r *http.Request) (service.Action, error) {
		var b struct{ Accept bool }
		err := body(r, &b)
		return func(s *game.State, me *game.Player, now time.Time, _ game.Rand) error {
			return game.RespondCounter(s, me, b.Accept, now)
		}, err
	})
	act("play-again", func(r *http.Request) (service.Action, error) {
		return func(s *game.State, me *game.Player, now time.Time, _ game.Rand) error {
			return game.PlayAgain(s, me, now)
		}, nil
	})
	act("leave", func(r *http.Request) (service.Action, error) {
		return func(s *game.State, me *game.Player, now time.Time, _ game.Rand) error { return game.Leave(s, me, now) }, nil
	})
	act("close", func(r *http.Request) (service.Action, error) {
		return func(s *game.State, me *game.Player, now time.Time, _ game.Rand) error { return game.Close(s, me, now) }, nil
	})

	if a.StaticDir != "" {
		mux.Handle("/", spa(a.StaticDir))
	}
	return a.recoverer(a.cors(mux))
}

// ---------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.Service.Store.Pool.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "connections": a.Hub.Count()})
}

func (a *API) listPublic(w http.ResponseWriter, r *http.Request) {
	rooms, err := a.Service.ListPublic(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rooms)
}

func (a *API) create(w http.ResponseWriter, r *http.Request) {
	var in service.CreateInput
	if err := body(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	res, err := a.Service.Create(r.Context(), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) join(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code     string
		Nickname string
		Avatar   int
		Token    string
	}
	if err := body(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	res, err := a.Service.Join(r.Context(), in.Code, in.Nickname, in.Avatar, in.Token)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *API) state(w http.ResponseWriter, r *http.Request) {
	view, err := a.Service.State(r.Context(), r.PathValue("id"), bearer(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (a *API) act(w http.ResponseWriter, r *http.Request, action service.Action) {
	view, err := a.Service.Act(r.Context(), r.PathValue("id"), bearer(r), action)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (a *API) updateRoom(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Name       *string             `json:"name"`
		IsPublic   *bool               `json:"is_public"`
		MaxPlayers int                 `json:"max_players"`
		Settings   *game.SettingsInput `json:"settings"`
	}
	if err := body(r, &b); err != nil {
		writeErr(w, err)
		return
	}
	a.act(w, r, func(s *game.State, me *game.Player, now time.Time, _ game.Rand) error {
		return game.UpdateRoom(s, me, b.Name, b.IsPublic, b.MaxPlayers, b.Settings, now)
	})
}

func (a *API) removeBot(w http.ResponseWriter, r *http.Request) {
	target := r.PathValue("playerId")
	a.act(w, r, func(s *game.State, me *game.Player, now time.Time, _ game.Rand) error {
		return game.RemoveBot(s, me, target, now)
	})
}

func (a *API) ws(w http.ResponseWriter, r *http.Request) {
	opts := &websocket.AcceptOptions{}
	if a.anyOrigin() {
		opts.InsecureSkipVerify = true
	} else {
		for _, o := range a.AllowedOrigins {
			if u, err := url.Parse(o); err == nil && u.Host != "" {
				opts.OriginPatterns = append(opts.OriginPatterns, u.Host)
			}
		}
	}
	conn, err := websocket.Accept(w, r, opts)
	if err != nil {
		return
	}
	a.Hub.Serve(r.Context(), conn, r.PathValue("id"), a.Service)
}

// ---------------------------------------------------------------------
// Apoio
// ---------------------------------------------------------------------

func bearer(r *http.Request) string {
	return strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
}

var errBody = &game.Error{Code: "invalid_input", Msg: "Pedido inválido."}

// body lê o JSON do pedido, com limite de 16 KB. Corpo vazio é aceito.
func body(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 16<<10))
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return errBody
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

var statusByCode = map[string]int{
	"invalid_input": 400, "invalid_session": 401, "not_leader": 403, "kicked": 403, "room_not_found": 404,
}

// writeErr devolve erros de regra com código e mensagem; o resto vira 500 sem detalhes.
func writeErr(w http.ResponseWriter, err error) {
	var ge *game.Error
	if errors.As(err, &ge) {
		status, ok := statusByCode[ge.Code]
		if !ok {
			status = http.StatusConflict
		}
		writeJSON(w, status, map[string]any{"error": map[string]string{"code": ge.Code, "message": ge.Msg}})
		return
	}
	slog.Error("erro interno", "err", err)
	writeJSON(w, http.StatusInternalServerError, map[string]any{"error": map[string]string{"code": "internal", "message": "Erro no servidor. Tente de novo."}})
}

func (a *API) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && a.originAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				slog.Error("pânico", "path", r.URL.Path, "err", v)
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": map[string]string{"code": "internal", "message": "Erro no servidor. Tente de novo."}})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// spa entrega os arquivos do frontend; rota desconhecida cai no index.html.
func spa(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		p := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if info, err := os.Stat(p); err != nil || info.IsDir() && r.URL.Path != "/" {
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
}
