package game

import (
	"encoding/json"
	"math/rand"
	"os"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func newRoom(t *testing.T, r Rand, st Settings) (*State, *Player) {
	t.Helper()
	s, leader, err := NewRoom(NewCode(r), "Tanque de teste", true, 5, st, "Ana", 1, t0)
	if err != nil {
		t.Fatal(err)
	}
	return s, leader
}

func mustErr(t *testing.T, err error, code string) {
	t.Helper()
	e, ok := err.(*Error)
	if !ok || e.Code != code {
		t.Fatalf("esperava erro %q, veio %v", code, err)
	}
}

func TestLobbyRules(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	s, ana := newRoom(t, r, DefaultSettings())

	_, err := Join(s, "ana", 0, t0)
	mustErr(t, err, "nickname_taken")
	_, err = Join(s, "x", 0, t0)
	mustErr(t, err, "invalid_input")

	bia, _ := Join(s, "Bia", 2, t0)
	mustErr(t, Start(s, bia, t0), "not_leader")
	mustErr(t, Start(s, ana, t0), "not_enough_players")
	mustErr(t, Kick(s, bia, ana.ID, t0), "not_leader")
	mustErr(t, AddBot(s, bia, t0, r), "not_leader")

	// mudar a regra tira o "pronto" de todo mundo, menos do líder
	SetReady(s, bia, true)
	if err := UpdateRoom(s, ana, nil, nil, 5, &SettingsInput{}, t0); err != nil {
		t.Fatal(err)
	}
	if bia.IsReady || !ana.IsReady {
		t.Fatal("pronto deveria ter sido zerado para quem não é líder")
	}

	for i := 0; i < 3; i++ {
		if err := AddBot(s, ana, t0, r); err != nil {
			t.Fatal(err)
		}
	}
	mustErr(t, AddBot(s, ana, t0, r), "room_full")
	_, err = Join(s, "Caio", 0, t0)
	mustErr(t, err, "room_full")

	// expulso não volta
	if err := Kick(s, ana, bia.ID, t0); err != nil {
		t.Fatal(err)
	}
	_, err = Rejoin(s, bia, t0)
	mustErr(t, err, "kicked")

	// líder sai: a liderança nunca vai para um bot; sem humanos, a sala fecha
	Leave(s, ana, t0)
	if s.Room.Status != StClosed {
		t.Fatalf("sala só com bots deveria fechar, está %s", s.Room.Status)
	}
}

func TestSettingsAreClamped(t *testing.T) {
	big, neg := 1e12, -5.0
	speed := "turbo"
	st := CleanSettings(&SettingsInput{Capital: &big, Companies: &neg, SimSpeed: &speed})
	if st.Capital != 100000000 || st.Companies != 3 || st.SimSpeed != "normal" || st.PitchTime != 45 {
		t.Fatalf("limites errados: %+v", st)
	}
}

// play roda uma partida inteira. O humano escolhe ao acaso; os bots jogam sozinhos.
func play(t *testing.T, seed int64, st Settings, check func(s *State, me *Player, now time.Time)) *State {
	t.Helper()
	r := rand.New(rand.NewSource(seed))
	s, me := newRoom(t, r, st)
	for i := 0; i < 3; i++ {
		AddBot(s, me, t0, r)
	}
	if err := Start(s, me, t0); err != nil {
		t.Fatal(err)
	}
	now := t0
	for step := 0; s.Room.Status != StResults; step++ {
		if step > 5000 {
			t.Fatalf("partida não terminou; parou em %s", s.Room.Status)
		}
		now = now.Add(time.Second)
		me.LastSeen = now
		switch s.Room.Status {
		case StSpecialty:
			if me.Specialty == "" {
				for _, seg := range Segments {
					if ChooseSpecialty(s, me, seg, now) == nil {
						break
					}
				}
			}
		case StPitch, StVerdict, StPortfolio:
			Ack(s, me, s.Room.PhaseSeq)
		case StQuestions:
			if q := s.question(s.Room.CurrentIdx, me.ID); q != nil && q.Chosen == "" && s.turnPlayer() == me.ID && r.Float64() < 0.8 {
				if err := AskQuestion(s, me, q.Options[0], now, r); err != nil {
					t.Fatal(err)
				}
			}
		case StAuction:
			if s.offer(s.Room.CurrentIdx, me.ID) == nil {
				c := s.current().Pub
				amt := c.AskAmount
				if amt > me.Cash || r.Float64() < 0.3 {
					amt = 0
				}
				if err := PlaceOffer(s, me, amt, float64(c.AskPercent)*rnd(r, 0.9, 1.6), now); err != nil {
					t.Fatal(err)
				}
			}
		case StCounter:
			if s.Room.Counter.PlayerID == me.ID {
				RespondCounter(s, me, r.Float64() < 0.5 && me.Cash >= s.Room.Counter.Amount, now)
			}
		}
		MaybeAdvance(s, now, r)
		if check != nil {
			check(s, me, now)
		}
	}
	return s
}

func TestFullGames(t *testing.T) {
	sold := 0
	for seed := int64(1); seed <= 40; seed++ {
		st := DefaultSettings()
		st.SecretBids = seed%2 == 0
		s := play(t, seed, st, func(s *State, me *Player, now time.Time) {
			for _, p := range s.Players {
				if p.Cash < 0 {
					t.Fatalf("saldo negativo: %s %d", p.Nickname, p.Cash)
				}
			}
		})
		if len(s.Companies) != st.Companies {
			t.Fatalf("esperava %d empresas, veio %d", st.Companies, len(s.Companies))
		}
		spec := map[string]bool{}
		for _, p := range s.Players {
			if p.Specialty == "" || spec[p.Specialty] {
				t.Fatalf("especialidade vazia ou repetida: %q", p.Specialty)
			}
			spec[p.Specialty] = true
		}
		// o dinheiro que saiu dos jogadores é exatamente o que foi investido
		invested := map[string]int64{}
		for _, c := range s.Companies {
			if c.Status == "pending" || c.Sim == nil {
				t.Fatalf("empresa %d sem desfecho ou sem simulação", c.Idx)
			}
			if c.Status == "sold" {
				sold++
				invested[c.WinnerID] += c.DealAmount
				if c.Sim.StakeValue == nil {
					t.Fatal("empresa vendida sem valor da participação")
				}
			}
			// uma pergunta por Shark por empresa
			seen := map[string]bool{}
			for _, q := range s.Questions {
				if q.CompanyIdx == c.Idx {
					if seen[q.PlayerID] {
						t.Fatal("jogador perguntou duas vezes na mesma empresa")
					}
					seen[q.PlayerID] = true
				}
			}
		}
		for _, p := range s.Players {
			if p.Cash+invested[p.ID] != st.Capital {
				t.Fatalf("caixa não fecha para %s: %d + %d != %d", p.Nickname, p.Cash, invested[p.ID], st.Capital)
			}
		}
	}
	if sold == 0 {
		t.Fatal("nenhuma empresa foi vendida em 40 partidas")
	}
	t.Logf("empresas vendidas: %d de %d", sold, 40*8)
}

// Nenhum estado enviado ao navegador pode conter atributos escondidos,
// nem propostas alheias durante um leilão secreto.
func TestViewHidesSecrets(t *testing.T) {
	hidden := []string{`"mgmt"`, `"fin"`, `"grow"`, `"comp"`, `"quality"`, `"fair"`, `"flex"`, `"acq"`, `"risk"`, "TokenHash", "token"}
	st := DefaultSettings()
	play(t, 7, st, func(s *State, me *Player, now time.Time) {
		for _, p := range s.Players {
			raw, err := json.Marshal(View(s, p.ID, now))
			if err != nil {
				t.Fatal(err)
			}
			for _, h := range hidden {
				if strings.Contains(string(raw), h) {
					t.Fatalf("o estado de %s contém %s na fase %s", p.Nickname, h, s.Room.Status)
				}
			}
		}
		v := View(s, me.ID, now)
		if s.Room.Status == StAuction {
			for _, o := range v.Offers {
				if o.PlayerID != me.ID && (o.Amount != nil || o.Percent != nil) {
					t.Fatal("proposta secreta de outro jogador vazou durante o leilão")
				}
			}
		}
		if s.Room.Status != StSimulation && s.Room.Status != StResults {
			for _, c := range v.Companies {
				if c.Sim != nil {
					t.Fatal("simulação visível antes da hora")
				}
			}
		}
		late := s.Room.Status == StPortfolio || s.Room.Status == StSimulation || s.Room.Status == StResults
		if !late && len(v.Companies) > s.Room.CurrentIdx+1 {
			t.Fatal("empresa futura visível antes do pitch")
		}
	})
}

func TestOfferRules(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	s, me := newRoom(t, r, DefaultSettings())
	for i := 0; i < 3; i++ {
		AddBot(s, me, t0, r)
	}
	Start(s, me, t0)
	mustErr(t, PlaceOffer(s, me, 1000, 10, t0), "wrong_phase")
	now := t0
	for s.Room.Status != StAuction {
		now = now.Add(time.Second)
		me.LastSeen = now
		if s.Room.Status == StSpecialty && me.Specialty == "" {
			for _, seg := range Segments {
				if ChooseSpecialty(s, me, seg, now) == nil {
					break
				}
			}
		}
		Ack(s, me, s.Room.PhaseSeq)
		MaybeAdvance(s, now, r)
	}
	mustErr(t, PlaceOffer(s, me, me.Cash+1, 10, now), "insufficient_cash")
	mustErr(t, PlaceOffer(s, me, 500, 10, now), "invalid_input")
	mustErr(t, PlaceOffer(s, me, 5000, 81, now), "invalid_input")
	mustErr(t, PlaceOffer(s, me, 5000, 0.5, now), "invalid_input")
	if err := PlaceOffer(s, me, 0, 0, now); err != nil {
		t.Fatal(err)
	}
}

// O cérebro dos bots não pode ler os dados escondidos das empresas.
func TestBotsDoNotReadHidden(t *testing.T) {
	src, err := os.ReadFile("bots.go")
	if err != nil {
		t.Fatal(err)
	}
	code := strings.ReplaceAll(string(src), "Company.Hidden", "")
	if strings.Contains(code, "Hidden") {
		t.Fatal("bots.go não pode usar Company.Hidden")
	}
	view, _ := os.ReadFile("view.go")
	if strings.Contains(strings.ReplaceAll(string(view), "Company.Hidden", ""), "Hidden") {
		t.Fatal("view.go não pode usar Company.Hidden")
	}
}

func TestBrl(t *testing.T) {
	for in, want := range map[int64]string{0: "R$ 0", 999: "R$ 999", 1000: "R$ 1.000", 1250000: "R$ 1.250.000"} {
		if got := Brl(in); got != want {
			t.Fatalf("Brl(%d) = %q, quero %q", in, got, want)
		}
	}
}
