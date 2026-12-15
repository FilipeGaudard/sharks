package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/eunathhan/sharks/backend/internal/realtime"
	"github.com/eunathhan/sharks/backend/internal/service"
	"github.com/eunathhan/sharks/backend/internal/store"
	"github.com/eunathhan/sharks/backend/migrations"
)

// Estes testes usam um Postgres de verdade. Sem TEST_DATABASE_URL eles são pulados.
//
//	docker compose up -d db
//	TEST_DATABASE_URL=postgres://sharks:sharks@localhost:5432/sharks?sslmode=disable go test ./...

type env struct {
	t   *testing.T
	srv *httptest.Server
	sv  *service.Service
	mu  sync.Mutex
	now time.Time
}

func setup(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL não definido")
	}
	ctx := context.Background()
	st, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(ctx, migrations.FS); err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, now: time.Now().UTC().Truncate(time.Millisecond)}
	hub := realtime.NewHub()
	e.sv = service.New(st)
	e.sv.Hub = hub
	e.sv.Now = func() time.Time { e.mu.Lock(); defer e.mu.Unlock(); return e.now }
	e.srv = httptest.NewServer((&API{Service: e.sv, Hub: hub}).Handler())
	t.Cleanup(func() { e.srv.Close(); st.Close() })
	return e
}

func (e *env) advance(d time.Duration) { e.mu.Lock(); e.now = e.now.Add(d); e.mu.Unlock() }

type state struct {
	Kicked bool `json:"kicked"`
	Room   struct {
		ID, Code, Status string
		PhaseSeq         int      `json:"phase_seq"`
		CurrentIdx       int      `json:"current_idx"`
		Round            int      `json:"round"`
		Passed           []string `json:"passed"`
		ExclusiveID      string   `json:"exclusive_id"`
		Counter          *struct {
			PlayerID string `json:"player_id"`
		} `json:"counter"`
		Reply *struct {
			Lines []struct {
				PlayerID string `json:"player_id"`
				Kind     string
				Amount   int64
				Percent  float64
			}
		} `json:"reply"`
	} `json:"room"`
	Me      string `json:"me"`
	Players []struct {
		ID, Nickname string
		Cash         int64
		Tokens       float64
		IsBot        bool `json:"is_bot"`
		Specialty    *string
		Style        *string
	} `json:"players"`
	Companies []struct {
		Idx        int
		AskAmount  int64   `json:"ask_amount"`
		AskPercent float64 `json:"ask_percent"`
		Status     string
		Sim        json.RawMessage
	} `json:"companies"`
	Questions []struct {
		CompanyIdx int    `json:"company_idx"`
		PlayerID   string `json:"player_id"`
		Answer     string
	} `json:"questions"`
	Offers []struct {
		PlayerID string `json:"player_id"`
		Acted    bool
		Out      bool
	} `json:"offers"`
	Results []struct {
		PlayerID string `json:"player_id"`
		Final    int64
	} `json:"results"`
	Feed []struct{ ID int64 } `json:"feed"`
}

// call faz um pedido e devolve o status, o corpo cru e o código de erro, se houver.
func (e *env) call(method, path, token string, in any, out any) (int, string) {
	e.t.Helper()
	var rd *bytes.Reader
	if in != nil {
		b, _ := json.Marshal(in)
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, rd)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var raw json.RawMessage
	json.NewDecoder(res.Body).Decode(&raw)
	if res.StatusCode != 200 {
		var er struct{ Error struct{ Code string } }
		json.Unmarshal(raw, &er)
		return res.StatusCode, er.Error.Code
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			e.t.Fatalf("%s %s: %v\n%s", method, path, err, raw)
		}
	}
	return 200, string(raw)
}

func (e *env) ok(method, path, token string, in any, out any) string {
	e.t.Helper()
	status, raw := e.call(method, path, token, in, out)
	if status != 200 {
		e.t.Fatalf("%s %s: status %d (%s)", method, path, status, raw)
	}
	return raw
}

func (e *env) fails(method, path, token string, in any, status int, code string) {
	e.t.Helper()
	gotStatus, gotCode := e.call(method, path, token, in, nil)
	if gotStatus != status || gotCode != code {
		e.t.Fatalf("%s %s: esperava %d %s, veio %d %s", method, path, status, code, gotStatus, gotCode)
	}
}

func TestRoomsAndLobby(t *testing.T) {
	e := setup(t)
	var a, b service.JoinResult
	e.ok("POST", "/api/rooms", "", map[string]any{"nickname": "Ana", "avatar": 1, "name": "Sala privada", "is_public": false, "max_players": 4}, &a)
	if len(a.Code) != 6 || a.Token == "" {
		t.Fatalf("resposta de criação incompleta: %+v", a)
	}
	room := "/api/rooms/" + a.RoomID

	// sala privada não aparece na lista; pública aparece
	var pub service.JoinResult
	e.ok("POST", "/api/rooms", "", map[string]any{"nickname": "Zeca", "name": "Sala pública", "max_players": 5}, &pub)
	list := e.ok("GET", "/api/rooms/public", "", nil, nil)
	if strings.Contains(list, a.Code) || !strings.Contains(list, pub.Code) {
		t.Fatalf("lista pública errada: %s", list)
	}

	e.fails("POST", "/api/rooms/join", "", map[string]any{"code": "ZZZZZZ", "nickname": "Bia"}, 404, "room_not_found")
	e.fails("POST", "/api/rooms/join", "", map[string]any{"code": a.Code, "nickname": "ana"}, 409, "nickname_taken")
	e.ok("POST", "/api/rooms/join", "", map[string]any{"code": strings.ToLower(a.Code), "nickname": "Bia", "avatar": 2}, &b)

	// token falso, token de outra sala e ação de líder por quem não é líder
	e.fails("GET", room+"/state", "falso", nil, 401, "invalid_session")
	e.fails("GET", room+"/state", pub.Token, nil, 401, "invalid_session")
	e.fails("POST", room+"/start", b.Token, nil, 403, "not_leader")
	e.fails("POST", room+"/start", a.Token, nil, 409, "not_enough_players")

	// reconexão devolve o mesmo jogador
	var again service.JoinResult
	e.ok("POST", "/api/rooms/join", "", map[string]any{"code": a.Code, "nickname": "Outra", "token": b.Token}, &again)
	if !again.Reconnected || again.PlayerID != b.PlayerID {
		t.Fatalf("reconexão não devolveu o mesmo jogador: %+v", again)
	}

	// bots, sala cheia e expulsão
	var st state
	e.ok("POST", room+"/bots", a.Token, nil, nil)
	e.ok("POST", room+"/bots", a.Token, nil, &st)
	e.fails("POST", room+"/bots", a.Token, nil, 409, "room_full")
	e.fails("POST", "/api/rooms/join", "", map[string]any{"code": a.Code, "nickname": "Caio"}, 409, "room_full")
	botID := ""
	for _, p := range st.Players {
		if p.IsBot {
			botID = p.ID
		}
	}
	e.ok("DELETE", room+"/bots/"+botID, a.Token, nil, &st)
	if len(st.Players) != 3 {
		t.Fatalf("esperava 3 jogadores depois de remover o bot, há %d", len(st.Players))
	}
	e.ok("POST", room+"/kick", a.Token, map[string]any{"player_id": b.PlayerID}, nil)
	var kicked state
	e.ok("GET", room+"/state", b.Token, nil, &kicked)
	if !kicked.Kicked {
		t.Fatal("jogador expulso deveria receber kicked=true")
	}
	e.fails("POST", room+"/ready", b.Token, map[string]any{"ready": true}, 403, "kicked")

	// configurações são limitadas no servidor
	raw := e.ok("PATCH", room, a.Token, map[string]any{"max_players": 5, "settings": map[string]any{"capital": 5, "companies": 99}}, nil)
	if !strings.Contains(raw, `"capital":100000`) || !strings.Contains(raw, `"companies":12`) {
		t.Fatalf("limites não aplicados: %s", raw)
	}
}

// Partida inteira pela API: 1 humano e 3 bots, com o relógio controlado pelo teste.
// O WebSocket precisa entregar o estado a cada mudança.
func TestFullGameOverHTTP(t *testing.T) {
	e := setup(t)
	var a service.JoinResult
	e.ok("POST", "/api/rooms", "", map[string]any{"nickname": "Ana", "name": "Partida", "max_players": 4,
		"settings": map[string]any{"companies": 6}}, &a)
	room := "/api/rooms/" + a.RoomID

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(e.srv.URL, "http")+room+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	ws.SetReadLimit(1 << 20)
	ws.Write(ctx, websocket.MessageText, []byte(`{"type":"auth","token":"`+a.Token+`"}`))
	pushed := make(chan string, 4000)
	go func() {
		for {
			_, raw, err := ws.Read(ctx)
			if err != nil {
				return
			}
			var m struct {
				Type  string
				State struct{ Room struct{ Status string } }
			}
			json.Unmarshal(raw, &m)
			for _, secret := range []string{`"floor_pre"`, `"fair_pre"`, `"profile"`, `"mood"`, `"queue"`} {
				if strings.Contains(string(raw), secret) {
					t.Errorf("o WebSocket enviou o dado escondido %s", secret)
				}
			}
			pushed <- m.State.Room.Status
		}
	}()
	select {
	case <-pushed:
	case <-time.After(3 * time.Second):
		t.Fatal("o WebSocket não enviou o estado inicial")
	}

	for _, level := range []string{"facil", "medio", "dificil"} {
		e.ok("POST", room+"/bots", a.Token, map[string]any{"level": level}, nil)
	}
	var st state
	e.ok("POST", room+"/start", a.Token, nil, &st)
	e.fails("POST", "/api/rooms/join", "", map[string]any{"code": a.Code, "nickname": "Tarde"}, 409, "game_started")
	e.fails("POST", room+"/offer", a.Token, map[string]any{"action": "offer", "amount": 1000, "percent": 10}, 409, "wrong_phase")

	asked := map[int]bool{}
	for step := 0; st.Room.Status != "results"; step++ {
		if step > 3000 {
			t.Fatalf("a partida não terminou; parou em %s", st.Room.Status)
		}
		e.advance(time.Second)
		var me struct {
			Cash   int64
			Tokens float64
			Ready  bool
		}
		for _, p := range st.Players {
			if p.ID == st.Me {
				me.Cash, me.Tokens, me.Ready = p.Cash, p.Tokens, p.Specialty != nil && p.Style != nil
			}
		}
		switch st.Room.Status {
		case "specialty":
			if !me.Ready {
				for _, seg := range []string{"varejo", "tecnologia", "alimentacao", "imobiliario", "moda", "financas"} {
					if status, _ := e.call("POST", room+"/specialty", a.Token, map[string]any{"specialty": seg}, &st); status == 200 {
						break
					}
				}
				e.fails("POST", room+"/specialty", a.Token, map[string]any{"style": "palhaço"}, 400, "invalid_input")
				e.ok("POST", room+"/specialty", a.Token, map[string]any{"style": "mentor"}, &st)
			}
		case "pitch", "verdict", "portfolio":
			e.ok("POST", room+"/ack", a.Token, map[string]any{"seq": st.Room.PhaseSeq}, &st)
		case "questions":
			passed := false
			for _, id := range st.Room.Passed {
				passed = passed || id == st.Me
			}
			if !passed {
				if !asked[st.Room.CurrentIdx] {
					asked[st.Room.CurrentIdx] = true
					before := me.Tokens
					// o tema pode já ter sido perguntado por um bot; nesse caso a ficha não é gasta
					if status, _ := e.call("POST", room+"/question", a.Token, map[string]any{"theme": "uso", "tone": "acolhedor"}, &st); status == 200 {
						for _, p := range st.Players {
							if p.ID == st.Me && p.Tokens != before-1 {
								t.Fatalf("a pergunta no tom do estilo deveria custar 1 ficha: %.1f → %.1f", before, p.Tokens)
							}
						}
					}
				}
				e.ok("POST", room+"/questions/done", a.Token, nil, &st)
			}
		case "exclusive":
			if st.Room.ExclusiveID == st.Me {
				c := st.Companies[len(st.Companies)-1]
				if status, _ := e.call("POST", room+"/offer", a.Token, map[string]any{"action": "offer", "amount": c.AskAmount, "percent": c.AskPercent * 1.3}, &st); status != 200 {
					e.ok("POST", room+"/offer", a.Token, map[string]any{"action": "out"}, &st)
				}
			}
		case "auction":
			acted := false
			for _, o := range st.Offers {
				if o.PlayerID == st.Me && (o.Acted || o.Out) {
					acted = true
				}
			}
			if !acted {
				c := st.Companies[len(st.Companies)-1]
				body := map[string]any{"action": "offer", "amount": c.AskAmount, "percent": c.AskPercent * 1.5}
				if st.Room.Reply != nil {
					for _, l := range st.Room.Reply.Lines {
						if l.PlayerID == st.Me && l.Kind == "counter" {
							body = map[string]any{"action": "offer", "amount": l.Amount, "percent": l.Percent}
						}
					}
				}
				if me.Cash < c.AskAmount {
					body = map[string]any{"action": "out"}
				} else {
					e.fails("POST", room+"/offer", a.Token, map[string]any{"action": "offer", "amount": 999999999, "percent": 10}, 409, "insufficient_cash")
				}
				e.ok("POST", room+"/offer", a.Token, body, &st)
			}
		case "counter":
			if st.Room.Counter != nil && st.Room.Counter.PlayerID == st.Me {
				e.ok("POST", room+"/counter", a.Token, map[string]any{"accept": true}, &st)
			}
		}
		// o agendador faz os bots jogarem e as fases avançarem
		if err := e.sv.Tick(ctx, a.RoomID); err != nil {
			t.Fatal(err)
		}
		e.ok("GET", room+"/state", a.Token, nil, &st)
		for _, f := range st.Feed {
			if f.ID == 0 {
				t.Fatal("mensagem do feed sem id")
			}
		}
		for _, p := range st.Players {
			if p.Cash < 0 {
				t.Fatal("saldo negativo")
			}
		}
	}

	if len(st.Companies) != 6 || len(st.Results) != 4 {
		t.Fatalf("resultado incompleto: %d empresas, %d jogadores", len(st.Companies), len(st.Results))
	}
	for _, c := range st.Companies {
		if len(c.Sim) == 0 || string(c.Sim) == "null" {
			t.Fatal("empresa sem simulação no resultado")
		}
	}
	if len(st.Questions) == 0 {
		t.Fatal("ninguém fez pergunta na partida inteira")
	}
	statuses := map[string]bool{}
	for len(pushed) > 0 {
		statuses[<-pushed] = true
	}
	for _, want := range []string{"specialty", "pitch", "questions", "auction", "verdict", "portfolio", "simulation", "results"} {
		if !statuses[want] {
			t.Fatalf("o WebSocket não enviou a fase %s (enviou %v)", want, statuses)
		}
	}

	// jogar de novo volta ao lobby e apaga a partida
	e.ok("POST", room+"/play-again", a.Token, nil, &st)
	if st.Room.Status != "lobby" || len(st.Companies) != 0 || len(st.Results) != 0 {
		t.Fatalf("jogar de novo não limpou a sala: %s, %d empresas", st.Room.Status, len(st.Companies))
	}

	// o último humano sai: a sala fecha
	e.ok("POST", room+"/leave", a.Token, nil, nil)
	e.fails("POST", "/api/rooms/join", "", map[string]any{"code": a.Code, "nickname": "Novo"}, 409, "room_closed")
}
