package game

import (
	"math"
	"time"
)

// Os bots decidem como um analista: usam a ficha pública, o texto e o tom das
// respostas e a própria especialidade. Este arquivo não pode ler os dados
// escondidos das empresas; um teste garante isso.
//
// Três níveis: o fácil erra muito a avaliação e não reage; o médio melhora a
// oferta e reserva dinheiro para a própria especialidade; o difícil lê o tom
// das respostas, cobre ofertas até o limite e planeja o orçamento.

func botNoise(level string) float64 {
	switch level {
	case "facil":
		return 0.25
	case "dificil":
		return 0.08
	}
	return 0.15
}

// botMargin: quanto o temperamento exige de desconto sobre o valor estimado.
func botMargin(style string) float64 {
	switch style {
	case "cauteloso":
		return 1.15
	case "agressivo":
		return 0.87
	}
	return 1.0
}

// botEstimate é o valor justo dos sócios (antes do aporte) que o bot enxerga
// na ficha pública. Um número inflado engana o bot, como enganaria um humano.
func botEstimate(pub CompanyPub) float64 {
	f := Fin{Revenue: float64(pub.Revenue), GM: float64(pub.GrossMargin) / 100, Cash: float64(pub.Cash),
		Debt: float64(pub.Debt), Growth: float64(pub.Growth) / 100}
	f.Opex = f.Revenue*f.GM - float64(pub.Ebitda)
	boost := 1.0
	if pub.Stage == "ideia" {
		boost = 2.0 // aposta: o bot paga prêmio, mas menos que o mercado
	}
	return math.Max(enterpriseValue(pub.Segment, pub.Stage, f, boost)-(f.Debt-f.Cash), 0.1*float64(pub.PreMoney))
}

// botView é a leitura que um bot faz de uma empresa.
type botView struct {
	est      float64 // quanto acha que a empresa vale (pré-aporte)
	maxPre   float64 // o máximo que topa pagar
	floor    float64 // palpite do piso do fundador
	affinity float64 // palpite da própria afinidade (pessoal × nicho)
}

// botSeed é um número fixo entre 0 e 1 para cada par de bot e empresa.
func botSeed(b *Player, pub CompanyPub) float64 {
	return float64((len(b.ID)*31+int(b.ID[0])*17+int(b.ID[len(b.ID)-1])*7+pub.LogoSeed)%1000) / 1000
}

func (s *State) botRead(c *Company, b *Player) botView {
	pub := c.Pub
	// o erro de avaliação é fixo por bot e por empresa, para ele não mudar de ideia a cada rodada
	seed := botSeed(b, pub)
	noise := 1 + (seed*2-1)*botNoise(b.BotLevel)
	v := botView{est: botEstimate(pub) * noise}
	ask := float64(pub.PreMoney)
	switch b.BotLevel {
	case "facil":
		// o fácil acredita no fundador: mistura a própria conta com o valor pedido
		v.est = 0.7*v.est + 0.3*ask
	default:
		// quem ouve as respostas corrige a conta: gestão, proteção e clientes mudam o valor da empresa.
		// As respostas são públicas, então valem as perguntas de todos os Sharks.
		weight := map[string]float64{"medio": 0.03, "dificil": 0.06}[b.BotLevel]
		for _, q := range s.Questions {
			if q.CompanyIdx == c.Idx {
				v.est *= 1 + weight*float64(q.Signal)
			}
		}
		// o difícil desconfia de sinais de perigo que a ficha mostra
		if b.BotLevel == "dificil" {
			if pub.Runway >= 0 && pub.Runway < 6 {
				v.est *= 0.90 // caixa no fim: risco de quebrar
			}
			if pub.Stage == "ideia" {
				v.est *= 0.90 // aposta sem vendas
			}
		}
	}
	// o difícil exige margem de segurança; o fácil se empolga e paga a mais
	v.maxPre = v.est / botMargin(b.BotStyle) * map[string]float64{"facil": 1.05, "medio": 0.96, "dificil": 0.92}[b.BotLevel]
	if b.Specialty == pub.Segment {
		v.maxPre *= 1.08 // confia mais no que conhece
	}
	v.floor = clamp(v.est*0.95, ask*0.45, ask)
	if pub.MinValuation > 0 {
		v.floor = math.Max(v.floor, float64(pub.MinValuation))
	}
	v.affinity = s.nicheAffinity(c, b) * (1 + 0.02*(b.Reputation-3))
	// quem lê o tom das respostas ajusta o palpite da afinidade pessoal
	if b.BotLevel != "facil" {
		for _, q := range s.Questions {
			if q.CompanyIdx == c.Idx && q.PlayerID == b.ID {
				switch q.Level {
				case "alta":
					v.affinity *= 1.06
				case "baixa":
					v.affinity *= 0.95
				}
				break
			}
		}
	}
	return v
}

// botBudget: quanto do caixa o bot aceita pôr nesta empresa.
func (s *State) botBudget(c *Company, b *Player) float64 {
	left := len(s.Companies) - c.Idx // empresas que faltam, contando esta
	mine := b.Specialty == c.Pub.Segment
	cash := float64(b.Cash)
	if left <= 1 {
		return cash
	}
	switch b.BotLevel {
	case "facil":
		return cash * 0.7 // não planeja: põe quase tudo no que aparecer primeiro
	case "dificil":
		share := 1.6 / float64(left)
		if mine {
			share = 0.8
		}
		return cash * clamp(share, 0.25, 0.8)
	}
	if mine {
		return cash * 0.8
	}
	return cash * 0.45
}

// botTerms escolhe a oferta: o dinheiro pedido (ou o que o orçamento der) e a
// participação que o bot acha suficiente para fechar, sem passar do seu limite.
func (s *State) botTerms(c *Company, b *Player, need float64) (amount int64, percent float64, ok bool) {
	// o fácil age por impulso: uma em cada três empresas simplesmente não chama a atenção dele
	if b.BotLevel == "facil" && math.Mod(botSeed(b, c.Pub)*7, 1) < 0.35 {
		return 0, 0, false
	}
	v := s.botRead(c, b)
	ask := float64(c.Pub.AskAmount)
	amount = int64(math.Floor(math.Min(ask, s.botBudget(c, b))/1000) * 1000)
	if float64(amount) < 0.6*ask || amount < 1000 {
		return 0, 0, false // sem o dinheiro que o fundador precisa, não há conversa
	}
	// a menor fatia que ainda vale a pena para o bot
	minPct := float64(amount) / (v.maxPre + float64(amount)) * 100
	if minPct > 80 {
		return 0, 0, false
	}
	// a maior fatia que o bot acha que o fundador ainda aceita
	target := need
	if b.BotLevel != "facil" {
		target = need / v.affinity
	}
	want := minPct
	lo, hi := 1.0, 80.0
	if valueFactor(c, v.floor, amount, lo) >= target {
		for i := 0; i < 30; i++ {
			mid := (lo + hi) / 2
			if valueFactor(c, v.floor, amount, mid) >= target {
				lo = mid
			} else {
				hi = mid
			}
		}
		want = math.Max(lo, minPct)
	}
	if b.BotLevel == "facil" {
		// o fácil não negocia: oferece a fatia que o fundador pediu, se ainda achar que vale
		want = math.Max(minPct, math.Min(want, c.Pub.AskPercent*1.1))
	}
	return amount, roundTo(clamp(want, 1, 80), 1), true
}

// botAccepts diz se uma contraproposta vale a pena para o bot.
func (s *State) botAccepts(c *Company, b *Player, amount int64, percent float64) bool {
	if b.Cash < amount {
		return false
	}
	return preMoney(amount, percent) <= s.botRead(c, b).maxPre*1.03
}

// botQuestion escolhe tema e tom, ou devolve "" para não perguntar.
func (s *State) botQuestion(c *Company, b *Player, r Rand) (theme, tone string) {
	asked := s.questionsBy(c.Idx, b.ID)
	limit := map[string]int{"facil": 1, "medio": 1, "dificil": 2}[b.BotLevel]
	if asked >= limit {
		return "", ""
	}
	if b.BotLevel == "facil" && r.Float64() < 0.6 {
		return "", ""
	}
	// guarda fichas para as empresas da própria especialidade
	left := float64(len(s.Companies) - c.Idx)
	if b.Specialty != c.Pub.Segment && b.Tokens < left && b.BotLevel != "facil" {
		return "", ""
	}
	pub := c.Pub
	var order []string
	switch b.BotLevel {
	case "facil":
		order = shuffled(r, Themes)
	default:
		// vai no ponto fraco que a ficha deixa ver
		if pub.Debt > pub.Revenue/3 || (pub.Runway >= 0 && pub.Runway < 8) {
			order = append(order, "caixa")
		}
		if pub.PriceTag == "salgado" || pub.PriceTag == "delirante" {
			order = append(order, "preco")
		}
		// depois, os temas que dizem se a empresa é boa de verdade
		order = append(order, "clientes", "protecao", "time", "vendas", "socios", "custos", "uso")
	}
	tone = styleTone(b.Style)
	for _, t := range order {
		if s.themeAsked(c.Idx, t) {
			continue
		}
		tn := tone
		// o difícil não pressiona no preço: sabe que isso ofende
		if b.BotLevel == "dificil" && t == "preco" && tn == "pressao" {
			tn = "neutro"
		}
		if b.Tokens >= QuestionCost(b, tn) {
			return t, tn
		}
	}
	return "", ""
}

// botsAct executa as ações pendentes dos bots. Devolve true se algum agiu.
func (s *State) botsAct(now time.Time, r Rand) bool {
	st := s.Room.Status
	if st == StLobby || st == StResults || st == StClosed || st == StSimulation || s.Room.PhaseStartedAt == nil {
		return false
	}
	g := &s.Room.Game
	elapsed := now.Sub(*s.Room.PhaseStartedAt).Seconds()
	acted := false

	for _, b := range s.active() {
		if !b.IsBot {
			continue
		}
		delay := float64(2 + ((b.Seat*7 + s.Room.PhaseSeq) % 3))
		if elapsed < delay {
			continue
		}
		switch {
		case st == StSpecialty && (b.Specialty == "" || b.Style == ""):
			if b.Specialty == "" {
				taken := map[string]bool{}
				for _, p := range s.Players {
					taken[p.Specialty] = true
				}
				var free []string
				for _, seg := range Segments {
					if !taken[seg] {
						free = append(free, seg)
					}
				}
				if len(free) > 0 {
					b.Specialty = pick(r, free)
				}
			}
			b.Style = pick(r, Styles)
			s.log(now, "info", "🎯 %s é especialista em %s e joga como %s.", b.Nickname, SegLabel(b.Specialty), StyleLabel(b.Style))
			acted = true

		case (st == StPitch || st == StVerdict || st == StPortfolio) && b.AckSeq < s.Room.PhaseSeq:
			b.AckSeq = s.Room.PhaseSeq
			acted = true

		case st == StQuestions && !contains(g.Passed, b.ID):
			c := s.current()
			// um bot pergunta por vez, com um intervalo, para a mesa conseguir ler
			if theme, tone := s.botQuestion(c, b, r); theme != "" {
				last := *s.Room.PhaseStartedAt
				for _, q := range s.Questions {
					if q.CompanyIdx == c.Idx && q.AskedAt.After(last) {
						last = q.AskedAt
					}
				}
				if now.Sub(last).Seconds() < delay {
					continue
				}
				s.ask(c, b, theme, tone, now, r)
				return true
			}
			g.Passed = append(g.Passed, b.ID)
			acted = true

		case st == StExclusive && g.ExclusiveID == b.ID:
			c := s.current()
			if amount, percent, ok := s.botTerms(c, b, 1.0); ok {
				s.log(now, "offer", "✉️ %s fez a oferta exclusiva.", b.Nickname)
				s.exclusiveOffer(c, b, amount, percent, now)
			} else {
				s.log(now, "info", "%s abriu mão da oferta exclusiva.", b.Nickname)
				s.openAuction(now)
			}
			return true

		case st == StAuction && !s.acted(b):
			s.botBid(b, now)
			acted = true

		case st == StCounter && g.Counter != nil && g.Counter.PlayerID == b.ID:
			s.respondCounter(b, s.botAccepts(s.current(), b, g.Counter.Amount, g.Counter.Percent), now)
			return true
		}
	}
	return acted
}

// botBid é a jogada do bot em uma rodada da negociação.
func (s *State) botBid(b *Player, now time.Time) {
	c := s.current()
	g := &s.Room.Game
	o := s.offer(c.Idx, b.ID)
	if o == nil {
		o = &Offer{CompanyIdx: c.Idx, PlayerID: b.ID}
		s.Offers = append(s.Offers, o)
	}
	o.Round, o.UpdatedAt = g.Round, now
	out := func() {
		o.Out = true
		s.log(now, "pass", "🙅 %s está fora.", b.Nickname)
	}
	bid := func(amount int64, percent float64) {
		o.Amount, o.Percent = amount, percent
		s.log(now, "offer", "✉️ %s fez uma oferta.", b.Nickname)
	}

	// o fundador respondeu à oferta anterior?
	if g.Reply != nil && g.Round > 1 {
		for _, l := range g.Reply.Lines {
			if l.PlayerID != b.ID {
				continue
			}
			switch {
			case l.Kind == "counter" && s.botAccepts(c, b, l.Amount, l.Percent):
				bid(l.Amount, l.Percent) // aceita os termos do fundador
				return
			case l.Kind == "blocked" || l.Kind == "min" && b.BotLevel != "dificil":
				out()
				return
			case b.BotLevel == "facil":
				if l.Kind == "low" {
					out() // o fácil desiste na primeira recusa
				} else {
					s.log(now, "offer", "✋ %s manteve a oferta.", b.Nickname)
				}
				return
			}
		}
	}

	// o bot não conhece o fundador: supõe que a exigência cai 5% por rodada
	need := 1 - 0.05*float64(g.Round-1)
	amount, percent, ok := s.botTerms(c, b, need*botCushion(b.BotLevel))
	if !ok {
		out()
		return
	}
	// o difícil cobre a melhor oferta revelada, até o seu limite
	if b.BotLevel == "dificil" && g.Round > 1 {
		v := s.botRead(c, b)
		minPct := float64(amount) / (v.maxPre + float64(amount)) * 100
		for _, other := range s.Offers {
			if other.CompanyIdx == c.Idx && other.PlayerID != b.ID && !other.Out && other.ShownAmount > 0 {
				if beat := other.ShownPercent - 0.5; beat < percent && beat >= minPct {
					percent = roundTo(beat, 1)
				}
			}
		}
	}
	// o médio melhora a oferta uma vez, se ainda couber no seu limite
	if b.BotLevel == "medio" && g.Round == 2 && o.Amount > 0 {
		v := s.botRead(c, b)
		minPct := float64(amount) / (v.maxPre + float64(amount)) * 100
		percent = roundTo(math.Max(minPct, math.Min(percent, o.Percent*0.9)), 1)
	}
	if o.Amount == amount && o.Percent == percent {
		s.log(now, "offer", "✋ %s manteve a oferta.", b.Nickname)
		return
	}
	bid(amount, percent)
}

// botCushion: o bot mira um pouco acima da nota mínima, porque não conhece o humor do dia.
func botCushion(level string) float64 {
	if level == "dificil" {
		return 1.03
	}
	return 1.0
}
