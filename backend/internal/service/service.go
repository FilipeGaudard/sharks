// Package service junta as três peças de cada ação: transação com a sala
// travada, regras do pacote game e aviso aos jogadores conectados.
package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	mrand "math/rand"
	"strings"
	"sync"
	"time"

	"github.com/eunathhan/sharks/backend/internal/game"
	"github.com/eunathhan/sharks/backend/internal/store"
)

// Broadcaster envia o estado a quem está conectado. Quem implementa é o hub WebSocket.
type Broadcaster interface {
	// Broadcast chama view para cada jogador conectado na sala.
	// Se view devolver ok=false, a conexão desse jogador é encerrada.
	Broadcast(roomID string, view func(playerID string) (state any, ok bool))
}

type nopHub struct{}

func (nopHub) Broadcast(string, func(string) (any, bool)) {}

// lockedRand torna o gerador seguro para uso por várias requisições.
type lockedRand struct {
	mu sync.Mutex
	r  *mrand.Rand
}

func (l *lockedRand) Float64() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.r.Float64()
}

type Service struct {
	Store *store.Store
	Hub   Broadcaster
	Rand  game.Rand
	Now   func() time.Time
}

func New(st *store.Store) *Service {
	return &Service{
		Store: st, Hub: nopHub{},
		Rand: &lockedRand{r: mrand.New(mrand.NewSource(time.Now().UnixNano()))},
		Now:  func() time.Time { return time.Now().UTC() },
	}
}

func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

var (
	errSession = &game.Error{Code: "invalid_session", Msg: "Sessão inválida para esta sala."}
	errNoRoom  = &game.Error{Code: "room_not_found", Msg: "Sala não encontrada."}
)

type JoinResult struct {
	RoomID      string `json:"room_id"`
	Code        string `json:"code"`
	Token       string `json:"token"`
	PlayerID    string `json:"player_id"`
	Reconnected bool   `json:"reconnected"`
}

type CreateInput struct {
	Nickname   string              `json:"nickname"`
	Avatar     int                 `json:"avatar"`
	Name       string              `json:"name"`
	IsPublic   *bool               `json:"is_public"`
	MaxPlayers int                 `json:"max_players"`
	Settings   *game.SettingsInput `json:"settings"`
}

func (sv *Service) Create(ctx context.Context, in CreateInput) (*JoinResult, error) {
	now := sv.Now()
	code := ""
	for i := 0; ; i++ {
		code = game.NewCode(sv.Rand)
		used, err := sv.Store.CodeExists(ctx, code)
		if err != nil {
			return nil, err
		}
		if !used {
			break
		}
		if i > 20 {
			return nil, errors.New("não foi possível gerar um código de sala")
		}
	}
	public := in.IsPublic == nil || *in.IsPublic
	st, p, err := game.NewRoom(code, in.Name, public, in.MaxPlayers, game.CleanSettings(in.Settings), in.Nickname, in.Avatar, now)
	if err != nil {
		return nil, err
	}
	token := newToken()
	p.TokenHash = hashToken(token)

	tx, err := sv.Store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if err := sv.Store.Save(ctx, tx, st, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &JoinResult{RoomID: st.Room.ID, Code: code, Token: token, PlayerID: p.ID}, nil
}

// Join entra na sala pelo código. Com token, tenta reconectar o mesmo jogador.
func (sv *Service) Join(ctx context.Context, code, nickname string, avatar int, token string) (*JoinResult, error) {
	roomID, err := sv.Store.RoomIDByCode(ctx, strings.ToUpper(strings.TrimSpace(code)))
	if errors.Is(err, store.ErrNotFound) {
		return nil, &game.Error{Code: "room_not_found", Msg: "Sala não encontrada. Confira o código."}
	}
	if err != nil {
		return nil, err
	}
	var res *JoinResult
	err = sv.tx(ctx, roomID, func(st *game.State, now time.Time) (bool, error) {
		if st.Room.Status == game.StClosed {
			return false, &game.Error{Code: "room_closed", Msg: "Esta sala foi encerrada."}
		}
		if token != "" {
			if p := playerByHash(st, hashToken(token)); p != nil {
				ok, err := game.Rejoin(st, p, now)
				if err != nil {
					return false, err
				}
				if ok {
					res = &JoinResult{RoomID: st.Room.ID, Code: st.Room.Code, Token: token, PlayerID: p.ID, Reconnected: true}
					return true, nil
				}
			}
		}
		p, err := game.Join(st, nickname, avatar, now)
		if err != nil {
			return false, err
		}
		tk := newToken()
		p.TokenHash = hashToken(tk)
		res = &JoinResult{RoomID: st.Room.ID, Code: st.Room.Code, Token: tk, PlayerID: p.ID}
		return true, nil
	})
	return res, err
}

func playerByHash(st *game.State, hash []byte) *game.Player {
	for _, p := range st.Players {
		if string(p.TokenHash) == string(hash) {
			return p
		}
	}
	return nil
}

// tx carrega a sala com trava, roda fn e, se fn pedir, grava e avisa os conectados.
func (sv *Service) tx(ctx context.Context, roomID string, fn func(st *game.State, now time.Time) (save bool, err error)) error {
	tx, err := sv.Store.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	st, err := sv.Store.Load(ctx, tx, roomID)
	if errors.Is(err, store.ErrNotFound) {
		return errNoRoom
	}
	if err != nil {
		return err
	}
	// o relógio é lido depois da trava: assim o server_now de uma sala nunca anda para trás,
	// e o cliente pode descartar um estado que chegue fora de ordem
	now := sv.Now()
	save, err := fn(st, now)
	if err != nil {
		return err
	}
	if !save {
		return nil
	}
	for _, p := range st.Players {
		if len(p.TokenHash) == 0 { // bots não têm sessão, mas a coluna é única
			p.TokenHash = hashToken(newToken())
		}
	}
	if err := sv.Store.Save(ctx, tx, st, now); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	sv.Hub.Broadcast(roomID, func(playerID string) (any, bool) {
		if st.Player(playerID) == nil {
			return nil, false
		}
		return game.View(st, playerID, now), true
	})
	return nil
}

// Action é uma ação de jogador sobre a sala.
type Action func(st *game.State, me *game.Player, now time.Time, r game.Rand) error

// Act executa uma ação autenticada e devolve o estado visto pelo jogador.
func (sv *Service) Act(ctx context.Context, roomID, token string, action Action) (any, error) {
	var stOut *game.State
	var meID string
	var at time.Time
	err := sv.tx(ctx, roomID, func(st *game.State, now time.Time) (bool, error) {
		me := playerByHash(st, hashToken(token))
		if me == nil {
			return false, errSession
		}
		stOut, meID, at = st, me.ID, now
		if me.Kicked {
			return false, &game.Error{Code: "kicked", Msg: "Você foi removido desta sala pelo líder."}
		}
		if me.Left {
			return false, &game.Error{Code: "invalid_session", Msg: "Você saiu desta sala."}
		}
		me.LastSeen = now
		if err := action(st, me, now, sv.Rand); err != nil {
			return false, err
		}
		if st.Room.Status != game.StClosed {
			game.FixLeader(st, now)
			game.MaybeAdvance(st, now, sv.Rand)
		}
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	// a projeção é montada depois de gravar, para trazer os ids do feed
	return game.View(stOut, meID, at), nil
}

// State devolve o estado atual para um jogador e marca presença.
func (sv *Service) State(ctx context.Context, roomID, token string) (any, error) {
	var view any
	var stOut *game.State
	var meID string
	var at time.Time
	err := sv.tx(ctx, roomID, func(st *game.State, now time.Time) (bool, error) {
		me := playerByHash(st, hashToken(token))
		if me == nil {
			return false, errSession
		}
		stOut, meID, at = st, me.ID, now
		if me.Kicked || st.Room.Status == game.StClosed {
			view = game.View(st, me.ID, now)
			return false, nil
		}
		changed := game.FixLeader(st, now)
		if game.MaybeAdvance(st, now, sv.Rand) {
			changed = true
		}
		if !changed {
			// só presença: não vale travar e regravar a sala inteira
			view = game.View(st, me.ID, now)
			return false, nil
		}
		me.LastSeen = now
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	if view == nil {
		view = game.View(stOut, meID, at)
	}
	_ = sv.Store.Touch(ctx, meID, at)
	return view, nil
}

// Tick é chamado pelo agendador: deixa os bots agirem, avança fases vencidas
// e troca o líder que sumiu.
func (sv *Service) Tick(ctx context.Context, roomID string) error {
	err := sv.tx(ctx, roomID, func(st *game.State, now time.Time) (bool, error) {
		if st.Room.Status == game.StClosed {
			return false, nil
		}
		changed := game.FixLeader(st, now)
		if game.MaybeAdvance(st, now, sv.Rand) {
			changed = true
		}
		return changed, nil
	})
	if errors.Is(err, errNoRoom) {
		return nil
	}
	return err
}

// Auth devolve o jogador e a sala donos de um token.
func (sv *Service) Auth(ctx context.Context, token string) (playerID, roomID string, err error) {
	playerID, roomID, err = sv.Store.PlayerByToken(ctx, hashToken(token))
	if errors.Is(err, store.ErrNotFound) {
		return "", "", errSession
	}
	return
}

func (sv *Service) Touch(ctx context.Context, playerID string) error {
	return sv.Store.Touch(ctx, playerID, sv.Now())
}

func (sv *Service) ListPublic(ctx context.Context) ([]game.PublicRoom, error) {
	return sv.Store.ListPublic(ctx, sv.Now())
}
