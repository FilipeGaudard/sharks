// Package realtime mantém as conexões WebSocket e envia o estado a cada jogador.
package realtime

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type conn struct {
	ws       *websocket.Conn
	playerID string
}

type Hub struct {
	mu    sync.Mutex
	rooms map[string]map[*conn]struct{}
}

func NewHub() *Hub { return &Hub{rooms: map[string]map[*conn]struct{}{}} }

func (h *Hub) add(roomID string, c *conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[roomID] == nil {
		h.rooms[roomID] = map[*conn]struct{}{}
	}
	h.rooms[roomID][c] = struct{}{}
}

func (h *Hub) remove(roomID string, c *conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.rooms[roomID], c)
	if len(h.rooms[roomID]) == 0 {
		delete(h.rooms, roomID)
	}
}

// Count devolve o número de conexões abertas.
func (h *Hub) Count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	for _, cs := range h.rooms {
		n += len(cs)
	}
	return n
}

type message struct {
	Type  string `json:"type"`
	State any    `json:"state,omitempty"`
}

func send(c *conn, m message) {
	b, err := json.Marshal(m)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = c.ws.Write(ctx, websocket.MessageText, b)
}

// Broadcast envia a cada conexão da sala o estado visto pelo seu jogador.
func (h *Hub) Broadcast(roomID string, view func(playerID string) (any, bool)) {
	h.mu.Lock()
	conns := make([]*conn, 0, len(h.rooms[roomID]))
	for c := range h.rooms[roomID] {
		conns = append(conns, c)
	}
	h.mu.Unlock()
	for _, c := range conns {
		state, ok := view(c.playerID)
		if !ok {
			// o jogador não existe mais na sala (foi removido ao iniciar a partida)
			go c.ws.Close(websocket.StatusPolicyViolation, "sessão encerrada")
			continue
		}
		go send(c, message{Type: "state", State: state})
	}
}

// Session é o que o hub precisa saber para atender uma conexão.
type Session interface {
	Auth(ctx context.Context, token string) (playerID, roomID string, err error)
	State(ctx context.Context, roomID, token string) (any, error)
	Touch(ctx context.Context, playerID string) error
}

// Serve atende uma conexão já aceita até ela fechar.
// A primeira mensagem precisa ser {"type":"auth","token":"…"} em até 5 segundos.
func (h *Hub) Serve(ctx context.Context, ws *websocket.Conn, roomID string, sv Session) {
	defer ws.CloseNow()
	ws.SetReadLimit(4096)

	authCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	_, raw, err := ws.Read(authCtx)
	cancel()
	if err != nil {
		return
	}
	var first struct {
		Type  string `json:"type"`
		Token string `json:"token"`
	}
	if json.Unmarshal(raw, &first) != nil || first.Type != "auth" || first.Token == "" {
		ws.Close(websocket.StatusPolicyViolation, "autenticação obrigatória")
		return
	}
	playerID, tokenRoom, err := sv.Auth(ctx, first.Token)
	if err != nil || tokenRoom != roomID {
		ws.Close(websocket.StatusPolicyViolation, "sessão inválida")
		return
	}

	c := &conn{ws: ws, playerID: playerID}
	h.add(roomID, c)
	defer h.remove(roomID, c)

	if state, err := sv.State(ctx, roomID, first.Token); err == nil {
		send(c, message{Type: "state", State: state})
	}

	// presença: enquanto a conexão estiver aberta, o jogador está online
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		t := time.NewTicker(8 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				_ = sv.Touch(ctx, playerID)
				pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				err := ws.Ping(pingCtx)
				cancel()
				if err != nil {
					stop()
					return
				}
			}
		}
	}()

	// o cliente não envia mais nada; ler é o que detecta o fechamento e responde aos pings
	for {
		if _, _, err := ws.Read(ctx); err != nil {
			return
		}
	}
}
