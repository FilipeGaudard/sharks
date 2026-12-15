package game

import (
	"encoding/json"
	"math"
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
	mustErr(t, AddBot(s, bia, "medio", t0, r), "not_leader")
	mustErr(t, AddBot(s, ana, "genio", t0, r), "invalid_input")

	SetReady(s, bia, true)
	if err := UpdateRoom(s, ana, nil, nil, 5, &SettingsInput{}, t0); err != nil {
		t.Fatal(err)
	}
	if bia.IsReady || !ana.IsReady {
		t.Fatal("pronto deveria ter sido zerado para quem não é líder")
	}
	for _, lv := range BotLevels {
		if err := AddBot(s, ana, lv, t0, r); err != nil {
			t.Fatal(err)
		}
	}
	mustErr(t, AddBot(s, ana, "", t0, r), "room_full")
	if err := Kick(s, ana, bia.ID, t0); err != nil {
		t.Fatal(err)
	}
	_, err = Rejoin(s, bia, t0)
	mustErr(t, err, "kicked")
	Leave(s, ana, t0)
	if s.Room.Status != StClosed {
		t.Fatalf("sala só com bots deveria fechar, está %s", s.Room.Status)
	}
}

func TestSettingsAreClamped(t *testing.T) {
	big, small := 1e12, 2.0
	st := CleanSettings(&SettingsInput{Capital: &big, Companies: &small})
	if st.Capital != 100000000 || st.Companies != 6 {
		t.Fatalf("limites errados: %+v", st)
	}
	many := 40.0
	if CleanSettings(&SettingsInput{Companies: &many}).Companies != 12 {
		t.Fatal("o máximo é 12 empresas")
	}
}

// play roda uma partida inteira: um humano que joga ao acaso e três bots, um de cada nível.
func play(t *testing.T, seed int64, st Settings, check func(s *State, me *Player, now time.Time)) *State {
	t.Helper()
	r := rand.New(rand.NewSource(seed))
	s, me := newRoom(t, r, st)
	for _, lv := range BotLevels {
		AddBot(s, me, lv, t0, r)
	}
	if err := Start(s, me, t0); err != nil {
		t.Fatal(err)
	}
	now := t0
	for step := 0; s.Room.Status != StResults; step++ {
		if step > 8000 {
			t.Fatalf("partida não terminou; parou em %s", s.Room.Status)
		}
		now = now.Add(time.Second)
		me.LastSeen = now
		g := &s.Room.Game
		switch s.Room.Status {
		case StSpecialty:
			if me.Specialty == "" {
				for _, seg := range Segments {
					if Choose(s, me, seg, "", now) == nil {
						break
					}
				}
			}
			if me.Style == "" {
				Choose(s, me, "", Styles[int(seed)%len(Styles)], now)
			}
		case StPitch, StVerdict, StPortfolio:
			Ack(s, me, s.Room.PhaseSeq)
		case StQuestions:
			if !contains(g.Passed, me.ID) {
				theme, tone := Themes[rint(r, 0, len(Themes)-1)], Tones[rint(r, 0, len(Tones)-1)]
				if r.Float64() < 0.5 || AskQuestion(s, me, theme, tone, now, r) != nil {
					PassQuestions(s, me)
				}
			}
		case StExclusive:
			if g.ExclusiveID == me.ID {
				c := s.current().Pub
				if err := PlaceOffer(s, me, "offer", minI(c.AskAmount, me.Cash), c.AskPercent*1.2, now); err != nil {
					PlaceOffer(s, me, "out", 0, 0, now)
				}
			}
		case StAuction:
			if !s.acted(me) {
				c := s.current().Pub
				switch x := r.Float64(); {
				case x < 0.25 || me.Cash < c.AskAmount:
					PlaceOffer(s, me, "out", 0, 0, now)
				case x < 0.35 && g.Round == 1:
					PlaceOffer(s, me, "wait", 0, 0, now)
				default:
					// se o fundador fez contraproposta, às vezes aceita os termos dele
					amount, percent := c.AskAmount, math.Min(80, c.AskPercent*rnd(r, 1.0, 2.2))
					if g.Reply != nil {
						for _, l := range g.Reply.Lines {
							if l.PlayerID == me.ID && l.Kind == "counter" && l.Amount <= me.Cash {
								amount, percent = l.Amount, l.Percent
							}
						}
					}
					if err := PlaceOffer(s, me, "offer", amount, percent, now); err != nil {
						t.Fatal(err)
					}
				}
			}
		case StCounter:
			if g.Counter.PlayerID == me.ID {
				RespondCounter(s, me, r.Float64() < 0.6 && me.Cash >= g.Counter.Amount, now)
			}
		}
		MaybeAdvance(s, now, r)
		if check != nil {
			check(s, me, now)
		}
	}
	return s
}

func minI(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func TestFullGames(t *testing.T) {
	const games = 1000
	var sold, total, bankrupt, acquired, twists int
	ratio := map[string]float64{}
	deals := map[string]int{}
	beat := map[string]int{}
	for seed := int64(1); seed <= games; seed++ {
		st := DefaultSettings()
		st.Companies = 6 + int(seed%7)
		s := play(t, seed, st, func(s *State, me *Player, now time.Time) {
			for _, p := range s.Players {
				if p.Cash < 0 || p.Tokens < 0 || p.Reputation < 1 || p.Reputation > 5 {
					t.Fatalf("jogador fora dos limites: %+v", p)
				}
			}
		})
		if len(s.Companies) != st.Companies {
			t.Fatalf("esperava %d empresas, veio %d", st.Companies, len(s.Companies))
		}
		spec := map[string]bool{}
		for _, p := range s.Players {
			if p.Specialty == "" || spec[p.Specialty] || p.Style == "" {
				t.Fatalf("Shark incompleto ou especialidade repetida: %+v", p)
			}
			spec[p.Specialty] = true
		}
		invested := map[string]int64{}
		for _, c := range s.Companies {
			total++
			twists += len(c.Pub.Twists)
			if c.Status == "pending" || c.Sim == nil {
				t.Fatalf("empresa %d sem desfecho ou sem simulação", c.Idx)
			}
			if len(c.Pub.Twists) > 2 || c.Pub.Rounds < 1 || c.Pub.Rounds > 3 {
				t.Fatalf("reviravoltas ou rodadas fora do limite: %d, %d", len(c.Pub.Twists), c.Pub.Rounds)
			}
			if c.Hidden.FloorPre > c.Pub.PreMoney {
				t.Fatalf("o piso (%d) não pode passar do pedido (%d)", c.Hidden.FloorPre, c.Pub.PreMoney)
			}
			asked := map[string]bool{}
			per := map[string]int{}
			for _, q := range s.Questions {
				if q.CompanyIdx != c.Idx {
					continue
				}
				if asked[q.Theme] {
					t.Fatal("tema perguntado duas vezes na mesma empresa")
				}
				asked[q.Theme] = true
				if per[q.PlayerID]++; per[q.PlayerID] > 3 {
					t.Fatal("mais de 3 perguntas de um jogador na mesma empresa")
				}
			}
			if c.Status != "sold" {
				continue
			}
			sold++
			if w := s.Player(c.WinnerID); w != nil {
				k := "humano ao acaso"
				if w.IsBot {
					k = "bot " + w.BotLevel
				}
				deals[k]++
			}
			invested[c.WinnerID] += c.DealAmount
			switch c.Sim.Outcome {
			case "falencia":
				bankrupt++
				if *c.Sim.StakeValue != 0 {
					t.Fatal("empresa falida não pode valer nada")
				}
			case "aquisicao":
				acquired++
			}
		}
		if len(s.Room.Game.Results) != len(s.Players) {
			t.Fatal("falta resultado de algum jogador")
		}
		for _, w := range s.Room.Game.Results {
			p := s.Player(w.PlayerID)
			// o caixa fecha: capital = o que sobrou + o que foi investido
			if p.Cash+invested[p.ID] != st.Capital || w.Invested != invested[p.ID] || w.CashLeft != p.Cash {
				t.Fatalf("caixa não fecha para %s: %d + %d != %d", p.Nickname, p.Cash, invested[p.ID], st.Capital)
			}
			if w.Realized != w.CashLeft+w.IdleYield+w.Dividends+w.Exits {
				t.Fatal("o realizado não bate com as parcelas")
			}
			if w.Final != w.Realized+int64(math.Round(float64(w.Paper)*liquidityCut)) {
				t.Fatal("o patrimônio final não bate com as parcelas")
			}
			// quem não investiu termina exatamente na linha do dinheiro parado
			if w.Invested == 0 && w.Final != w.Benchmark {
				t.Fatalf("sem investir, final (%d) deveria ser igual à referência (%d)", w.Final, w.Benchmark)
			}
			key := "humano ao acaso"
			if p.IsBot {
				key = "bot " + p.BotLevel
			}
			ratio[key] += float64(w.Final) / float64(w.Benchmark)
			if w.Final > w.Benchmark {
				beat[key]++
			}
		}
	}
	if sold == 0 {
		t.Fatal("nenhuma empresa foi vendida")
	}
	// o nível do bot precisa aparecer no resultado: difícil > médio > fácil
	if !(ratio["bot dificil"] > ratio["bot medio"] && ratio["bot medio"] > ratio["bot facil"]) {
		t.Errorf("os níveis de bot não se distinguem: fácil %.3f, médio %.3f, difícil %.3f",
			ratio["bot facil"]/games, ratio["bot medio"]/games, ratio["bot dificil"]/games)
	}
	t.Logf("empresas: %d | vendidas: %d (%.0f%%) | das vendidas, faliram %.0f%% e foram adquiridas %.0f%% | reviravoltas por empresa: %.2f",
		total, sold, 100*float64(sold)/float64(total), 100*float64(bankrupt)/float64(sold), 100*float64(acquired)/float64(sold), float64(twists)/float64(total))
	for _, k := range []string{"bot facil", "bot medio", "bot dificil", "humano ao acaso"} {
		t.Logf("%-16s patrimônio final / dinheiro parado: %.2f | ganhou do parado em %d de %d partidas | %.1f negócios por partida", k, ratio[k]/games, beat[k], games, float64(deals[k])/games)
	}
}

// Nenhum estado enviado ao navegador pode conter dados escondidos nem ofertas não reveladas.
func TestViewHidesSecrets(t *testing.T) {
	hidden := []string{`"profile"`, `"mgmt"`, `"moat"`, `"loyalty"`, `"quality"`, `"fair_pre"`, `"floor_pre"`, `"inflation"`,
		`"outside_min"`, `"weak"`, `"strong"`, `"mood"`, `"affinity"`, `"offended"`, `"real"`, `"queue"`, `"level"`, `"signal"`, `"shown_`, "TokenHash"}
	for seed := int64(3); seed <= 8; seed++ {
		play(t, seed, DefaultSettings(), func(s *State, me *Player, now time.Time) {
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
				for _, ov := range v.Offers {
					o := s.offer(s.Room.CurrentIdx, ov.PlayerID)
					if ov.PlayerID != me.ID && o.Round == s.Room.Game.Round && o.ShownRound < o.Round &&
						ov.Amount != nil && (*ov.Amount != o.ShownAmount || *ov.Percent != o.ShownPercent) {
						t.Fatal("oferta da rodada em andamento vazou antes da revelação")
					}
				}
			}
			if s.Room.Status != StSimulation && s.Room.Status != StResults {
				if len(v.Results) > 0 {
					t.Fatal("resultado visível antes da hora")
				}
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
}

// O score segue a fórmula combinada: quatro fatores, cada um no seu intervalo.
func TestScore(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	s, me := newRoom(t, r, DefaultSettings())
	me.Specialty, me.Style = "alimentacao", "mentor"
	c := &Company{Hidden: CompanyHidden{Profile: "sonhador", FloorPre: 1470000, Mood: map[string]float64{me.ID: 0.98},
		Affinity: map[string]float64{me.ID: 0.02}}}
	c.Pub.Segment, c.Pub.AskAmount, c.Pub.AskPercent, c.Pub.PreMoney = "alimentacao", 300000, 10, 2700000
	s.Companies = []*Company{c}

	// o exemplo do GAMEPLAY-V2: R$ 300 mil por 16%, mentor especialista, humor 0,98
	if v := valueFactor(c, 1470000, 300000, 16); math.Abs(v-1.05) > 0.005 {
		t.Fatalf("fator do valor = %.3f, esperava 1,05", v)
	}
	if a := s.personalAffinity(c, me); math.Abs(a-1.07) > 1e-9 {
		t.Fatalf("afinidade pessoal = %.3f, esperava 1,07", a)
	}
	if n := s.nicheAffinity(c, me); n != 1.10 {
		t.Fatalf("afinidade de nicho = %.2f, esperava 1,10", n)
	}
	if sc := s.score(c, me, 300000, 16); math.Abs(sc-1.21) > 0.005 {
		t.Fatalf("score = %.3f, esperava 1,21", sc)
	}
	// limites: teto de 1,20, corte abaixo de 0,80 e afinidade pessoal entre 0,90 e 1,10
	if valueFactor(c, 1470000, 300000, 5) != 1.20 {
		t.Fatal("o fator do valor não pode passar de 1,20")
	}
	if valueFactor(c, 1470000, 300000, 40) != 0 {
		t.Fatal("oferta muito abaixo do piso deveria ser desconsiderada")
	}
	c.Hidden.Affinity[me.ID] = 0.5
	me.Reputation = 5
	if s.personalAffinity(c, me) != 1.10 {
		t.Fatal("a afinidade pessoal não pode passar de 1,10")
	}
	// segmento vizinho e sem relação
	me.Specialty = "varejo"
	if s.nicheAffinity(c, me) != 1.03 {
		t.Fatal("varejo é vizinho de alimentação")
	}
	me.Specialty = "tecnologia"
	if s.nicheAffinity(c, me) != 0.95 {
		t.Fatal("tecnologia não tem relação com alimentação")
	}
	// a contraproposta é a maior fatia que ainda fecha o negócio
	me.Cash = 1000000
	amount, percent, ok := s.counterTerms(c, me, 300000, 1.0)
	if !ok || amount != 300000 || s.score(c, me, amount, percent) < 1.0 || s.score(c, me, amount, percent+0.2) >= 1.0 {
		t.Fatalf("contraproposta errada: %d por %.1f%%", amount, percent)
	}
}

// As reviravoltas mudam o fluxo: rodadas, piso, quem pode ofertar e o fim das perguntas.
func TestTwists(t *testing.T) {
	r := rand.New(rand.NewSource(5))
	setup := func(profile string) (*State, *Player, *Company) {
		s, me := newRoom(t, r, DefaultSettings())
		me.Specialty, me.Style, me.Tokens = "varejo", "duro", 9
		s.Room.Settings.Companies = 1
		genCompanies(s, r)
		c := s.Companies[0]
		c.Hidden.Profile, c.Hidden.Weak, c.Hidden.Strong, c.Hidden.OutsideMin = profile, "", "", 0
		c.Hidden.Inflation, c.Hidden.Affinity = 1, map[string]float64{}
		s.Room.Status = StQuestions
		return s, me, c
	}

	// pressão no preço de um Teimoso: ofendido, e o Shark só entra se for o único
	s, me, c := setup("teimoso")
	if err := AskQuestion(s, me, "preco", "pressao", t0, r); err != nil {
		t.Fatal(err)
	}
	if len(c.Pub.Twists) != 1 || c.Pub.Twists[0].Kind != "ofendido" || !contains(c.Hidden.Offended, me.ID) {
		t.Fatalf("esperava 'ofendido', veio %+v", c.Pub.Twists)
	}
	mustErr(t, AskQuestion(s, me, "preco", "neutro", t0, r), "topic_asked")

	// ponto fraco sob pressão: uma rodada a menos e piso menor
	s, me, c = setup("pe_no_chao")
	c.Hidden.Weak = "caixa"
	floor := c.Hidden.FloorPre
	AskQuestion(s, me, "caixa", "pressao", t0, r)
	if c.Pub.Rounds != 1 || c.Hidden.FloorPre >= floor {
		t.Fatalf("'abalado' deveria tirar uma rodada e baixar o piso: %d rodadas", c.Pub.Rounds)
	}

	// ponto forte: rodada extra
	s, me, c = setup("pe_no_chao")
	c.Hidden.Strong = "protecao"
	AskQuestion(s, me, "protecao", "neutro", t0, r)
	if c.Pub.Rounds != 3 {
		t.Fatalf("'brilhou' deveria abrir a terceira rodada, há %d", c.Pub.Rounds)
	}

	// proposta de fora: valuation mínimo público e rodada única
	s, me, c = setup("pe_no_chao")
	c.Hidden.OutsideMin = c.Hidden.FloorPre
	AskQuestion(s, me, "socios", "neutro", t0, r)
	if c.Pub.MinValuation != c.Hidden.FloorPre || c.Pub.Rounds != 1 {
		t.Fatal("'outra proposta' deveria revelar o mínimo e deixar uma rodada só")
	}

	// três perguntas de pressão: o fundador encerra a fase
	s, me, c = setup("pe_no_chao")
	bia, _ := Join(&State{Room: Room{Status: StLobby, MaxPlayers: 5}}, "Bia", 0, t0)
	bia.Style, bia.Tokens = "duro", 9
	s.Players = append(s.Players, bia)
	AskQuestion(s, me, "vendas", "pressao", t0, r)
	AskQuestion(s, me, "custos", "pressao", t0, r)
	AskQuestion(s, bia, "time", "pressao", t0, r)
	if !c.Hidden.Closed || !s.allDone(t0) {
		t.Fatal("a terceira pergunta de pressão deveria encerrar as perguntas")
	}

	// máscara: o Vendedor é desmascarado e a ficha pública passa a mostrar os números reais
	for seed := int64(0); seed < 50; seed++ {
		r = rand.New(rand.NewSource(seed))
		s, me, c = setup("vendedor")
		c.Hidden.Inflation = 1.25
		fillPub(c, declared(c.Hidden.Real, 1.25))
		before := c.Pub.Revenue
		AskQuestion(s, me, "vendas", "pressao", t0, r)
		if c.Pub.Unmasked {
			if c.Pub.Revenue >= before || me.Reputation != 3.5 {
				t.Fatal("desmascarar deveria corrigir a receita e dar meia estrela")
			}
			return
		}
	}
	t.Fatal("a máscara nunca caiu em 50 tentativas")
}

// Fichas: o tom do próprio estilo é gratuito, outro custa meia a mais, e o silencioso paga metade.
func TestQuestionCost(t *testing.T) {
	for _, tc := range []struct {
		style, tone string
		want        float64
	}{{"mentor", "acolhedor", 1}, {"mentor", "pressao", 1.5}, {"mentor", "neutro", 1}, {"silencioso", "neutro", 0.5}, {"silencioso", "pratico", 1}} {
		if got := QuestionCost(&Player{Style: tc.style}, tc.tone); got != tc.want {
			t.Fatalf("%s/%s custa %.1f, esperava %.1f", tc.style, tc.tone, got, tc.want)
		}
	}
}

// Os bots e a projeção do estado não podem ler os dados escondidos das empresas.
func TestNoHiddenAccess(t *testing.T) {
	for _, file := range []string{"bots.go", "view.go"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(src), "Hidden") {
			t.Fatalf("%s não pode usar Company.Hidden", file)
		}
	}
}

func TestBrl(t *testing.T) {
	for in, want := range map[int64]string{0: "R$ 0", 999: "R$ 999", 1000: "R$ 1.000", 1250000: "R$ 1.250.000"} {
		if got := Brl(in); got != want {
			t.Fatalf("Brl(%d) = %q, quero %q", in, got, want)
		}
	}
}
