package game

import (
	"math"
	"sort"
	"time"
)

// ---------------------------------------------------------------------
// Abertura de fases
// ---------------------------------------------------------------------

func (s *State) openPitch(now time.Time) {
	s.Room.Counter, s.Room.Verdict = nil, nil
	s.Room.QuestionTurn = 0
	// o primeiro a perguntar muda a cada empresa
	ps := s.active()
	key := func(p *Player) int { return ((p.Seat-s.Room.CurrentIdx)%10 + 10) % 10 }
	sort.SliceStable(ps, func(i, j int) bool { return key(ps[i]) < key(ps[j]) })
	s.Room.QuestionOrder = []string{}
	for _, p := range ps {
		s.Room.QuestionOrder = append(s.Room.QuestionOrder, p.ID)
	}
	c := s.current().Pub
	s.log(now, "pitch", "🎤 %s entra no tanque com a %s (%s).", c.Founder, c.Name, c.SegmentLabel)
	s.setPhase(StPitch, s.Room.Settings.PitchTime, now)
}

func (s *State) openAuction(now time.Time) {
	s.log(now, "auction", "💰 Leilão aberto! Façam suas ofertas.")
	s.setPhase(StAuction, s.Room.Settings.AuctionTime, now)
}

func (s *State) openQuestionTurn(now time.Time, r Rand) {
	// pula jogadores que já saíram
	var pid string
	for {
		pid = s.turnPlayer()
		if pid == "" {
			s.openAuction(now)
			return
		}
		if p := s.Player(pid); p != nil && p.Active() {
			break
		}
		s.Room.QuestionTurn++
	}
	used := map[string]bool{}
	for _, q := range s.Questions {
		if q.CompanyIdx == s.Room.CurrentIdx && q.Chosen != "" {
			used[q.Chosen] = true
		}
	}
	var free []string
	for _, k := range questionKeys {
		if !used[k] {
			free = append(free, k)
		}
	}
	opts := shuffled(r, free)
	if len(opts) > 3 {
		opts = opts[:3]
	}
	if s.question(s.Room.CurrentIdx, pid) == nil {
		s.Questions = append(s.Questions, &Question{CompanyIdx: s.Room.CurrentIdx, PlayerID: pid, Turn: s.Room.QuestionTurn, Options: opts})
	}
	s.setPhase(StQuestions, s.Room.Settings.QuestionTime, now)
}

// ---------------------------------------------------------------------
// Leilão
// ---------------------------------------------------------------------

// closeDeal fecha um negócio. Confere o saldo de novo no momento do fechamento.
func (s *State) closeDeal(p *Player, amount int64, percent float64, note string, now time.Time) bool {
	if p == nil || p.Cash < amount || !p.Active() {
		return false
	}
	c := s.current()
	p.Cash -= amount
	c.Status, c.WinnerID, c.DealAmount, c.DealPercent = "sold", p.ID, amount, percent
	s.Room.Verdict = &Verdict{Result: "deal", PlayerID: p.ID, Nickname: p.Nickname, Amount: amount, Percent: percent, Note: note}
	s.log(now, "deal", "🤝 NEGÓCIO FECHADO! %s investe %s por %s%% da %s.", p.Nickname, Brl(amount), pct(percent), c.Pub.Name)
	return true
}

func (s *State) noDeal(note string, now time.Time) {
	c := s.current()
	c.Status = "unsold"
	s.Room.Verdict = &Verdict{Result: "none", Note: note}
	s.log(now, "nodeal", "🚪 %s sai do tanque sem acordo. %s", c.Pub.Name, note)
}

// resolveAuction: o empreendedor avalia as ofertas recebidas.
func (s *State) resolveAuction(now time.Time) {
	c := s.current()
	va, ask, flex := float64(c.Pub.Valuation), float64(c.Pub.AskAmount), c.Hidden.Flex

	nOffers := 0
	type cand struct {
		o   *Offer
		p   *Player
		eff float64
	}
	var cands []cand
	for _, o := range s.Offers {
		if o.CompanyIdx != c.Idx || o.Amount <= 0 {
			continue
		}
		nOffers++
		p := s.Player(o.PlayerID)
		if p == nil || !p.Active() || p.Cash < o.Amount {
			continue
		}
		// valuation efetivo: o especialista do segmento vale +15%
		eff := float64(o.Amount) * 100.0 / o.Percent
		if p.Specialty == c.Pub.Segment {
			eff *= 1.15
		}
		cands = append(cands, cand{o, p, eff})
	}
	if nOffers == 0 {
		s.noDeal("Nenhum Shark fez oferta.", now)
		s.setPhase(StVerdict, 10, now)
		return
	}
	if len(cands) == 0 {
		s.noDeal("As ofertas não cabiam no saldo dos Sharks.", now)
		s.setPhase(StVerdict, 10, now)
		return
	}
	sort.SliceStable(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		if a.eff != b.eff {
			return a.eff > b.eff
		}
		if a.o.Amount != b.o.Amount {
			return a.o.Amount > b.o.Amount
		}
		return a.o.UpdatedAt.Before(b.o.UpdatedAt)
	})
	best := cands[0]

	if best.eff >= flex*va && float64(best.o.Amount) >= ask*0.5 {
		s.closeDeal(best.p, best.o.Amount, best.o.Percent, c.Pub.Founder+" aceitou a oferta de "+best.p.Nickname+".", now)
		s.setPhase(StVerdict, 10, now)
		return
	}

	if best.eff >= 0.55*va {
		// contraproposta: mais dinheiro (se o Shark tiver) e/ou menos participação
		cAmount := int64(math.Ceil(ask*0.5/1000) * 1000)
		if best.o.Amount > cAmount {
			cAmount = best.o.Amount
		}
		if cAmount > best.p.Cash {
			cAmount = best.o.Amount
		}
		target := va * (flex + 1) / 2
		cPct := roundTo(clamp(float64(cAmount)*100.0/target, 1, best.o.Percent), 1)
		s.Room.Counter = &Counter{PlayerID: best.p.ID, Nickname: best.p.Nickname, OfferAmount: best.o.Amount,
			OfferPercent: best.o.Percent, Amount: cAmount, Percent: cPct}
		s.log(now, "counter", "🔁 %s faz uma contraproposta a %s: %s por %s%%.", c.Pub.Founder, best.p.Nickname, Brl(cAmount), pct(cPct))
		secs := s.Room.Settings.AuctionTime / 2
		if secs < 20 {
			secs = 20
		}
		s.setPhase(StCounter, secs, now)
		return
	}

	s.noDeal(c.Pub.Founder+" achou as ofertas baixas demais.", now)
	s.setPhase(StVerdict, 10, now)
}

// ---------------------------------------------------------------------
// Simulação
// ---------------------------------------------------------------------

func strp(v string) *string { return &v }

// runSimulation calcula os 4 trimestres de todas as empresas de uma vez.
func (s *State) runSimulation(r Rand) {
	for _, c := range s.Companies {
		h := c.Hidden
		va := float64(c.Pub.Valuation)
		v0 := va * h.Fair
		v := v0
		spec := false
		if w := s.Player(c.WinnerID); w != nil {
			spec = w.Specialty == c.Pub.Segment
		}
		outcome := "normal"
		timeline := []SimPoint{}
		for qt := 1; qt <= 4; qt++ {
			base := (h.Quality-50)/450.0 + rnd(r, -0.06, 0.06)
			if spec {
				base += 0.04
			}
			var ev, txt string
			eff := 0.0
			if r.Float64() < float64(h.Acq)/450.0 {
				ev, eff, txt = "aquisicao", rnd(r, 0.3, 1.0), "Proposta de aquisição aceita! Uma gigante comprou a empresa."
			} else if r.Float64() < 0.42 {
				roll := r.Float64()
				crise := 0.40 + float64(100-h.Fin)/600.0
				switch {
				case roll < 0.13:
					ev, eff, txt = "viral", rnd(r, 0.25, 0.6), "A empresa viralizou nas redes!"
				case roll < 0.26:
					ev, eff, txt = "clientes", -rnd(r, 0.10, 0.25), "Perda de clientes importantes."
				case roll < 0.40:
					ev, eff, txt = "contrato", rnd(r, 0.15, 0.35), "Fechou um grande contrato!"
				case roll < crise:
					ev, eff, txt = "crise", -rnd(r, 0.20, 0.45), "Crise financeira no caixa."
				case roll < 0.62:
					ev, eff, txt = "expansao", rnd(r, 0.10, 0.30)*float64(h.Grow)/60.0, "Expansão para novas cidades."
				case roll < 0.62+float64(h.Comp)/400.0:
					ev, eff, txt = "concorrente", -rnd(r, 0.10, 0.30), "Um concorrente forte entrou no mercado."
				default:
					ev, eff, txt = "custos", -rnd(r, 0.05, 0.15), "Aumento de custos dos insumos."
				}
				if spec && eff < 0 {
					eff *= 0.6
					txt += " (o Shark especialista segurou o impacto)"
				}
				if spec && eff > 0 {
					eff *= 1.1
				}
			}
			v *= 1 + base + eff
			if v < va*0.08 {
				v, outcome = 0, "falencia"
				timeline = append(timeline, SimPoint{Q: qt, Value: 0, Event: strp("falencia"), Text: strp("A empresa quebrou e fechou as portas."), Change: -1})
				break
			}
			pt := SimPoint{Q: qt, Value: int64(math.Round(v)), Change: roundTo(base+eff, 3)}
			if ev != "" {
				pt.Event, pt.Text = strp(ev), strp(txt)
			}
			timeline = append(timeline, pt)
			if ev == "aquisicao" {
				outcome = "aquisicao"
				break
			}
		}
		sim := &Sim{StartValue: int64(math.Round(v0)), FinalValue: int64(math.Round(v)), Timeline: timeline, Outcome: outcome, Specialist: spec}
		if c.WinnerID != "" {
			stake := int64(math.Round(v * c.DealPercent / 100.0))
			profit := stake - c.DealAmount
			sim.StakeValue, sim.Profit = &stake, &profit
		}
		c.Sim = sim
	}
}

// ---------------------------------------------------------------------
// Máquina de fases
// ---------------------------------------------------------------------

// advance encerra a fase atual. É chamado quando o prazo vence ou todos agiram.
func (s *State) advance(now time.Time, r Rand) {
	switch s.Room.Status {
	case StSpecialty:
		// quem não escolheu recebe uma especialidade livre ao acaso
		for _, p := range s.active() {
			if p.Specialty != "" {
				continue
			}
			taken := map[string]bool{}
			for _, o := range s.active() {
				taken[o.Specialty] = true
			}
			var free []string
			for _, seg := range Segments {
				if !taken[seg] {
					free = append(free, seg)
				}
			}
			if len(free) > 0 {
				p.Specialty = pick(r, free)
			}
		}
		genCompanies(s, r)
		s.Room.CurrentIdx = 0
		s.log(now, "info", "🦈 Os Sharks estão prontos. Que comecem os pitches!")
		s.openPitch(now)
	case StPitch:
		s.openQuestionTurn(now, r)
	case StQuestions:
		// tempo esgotado: o jogador perde a vez
		s.Room.QuestionTurn++
		s.openQuestionTurn(now, r)
	case StAuction:
		s.resolveAuction(now)
	case StCounter:
		s.log(now, "nodeal", "O tempo da contraproposta acabou.")
		s.noDeal("A contraproposta não foi respondida a tempo.", now)
		s.setPhase(StVerdict, 10, now)
	case StVerdict:
		if s.Room.CurrentIdx+1 >= len(s.Companies) {
			s.log(now, "info", "📊 Fim dos pitches! Confiram as carteiras.")
			s.setPhase(StPortfolio, 45, now)
		} else {
			s.Room.CurrentIdx++
			s.openPitch(now)
		}
	case StPortfolio:
		s.runSimulation(r)
		s.log(now, "info", "📈 O mercado está rodando... 4 trimestres de simulação.")
		s.setPhase(StSimulation, simSeconds(s.Room.Settings), now)
	case StSimulation:
		s.log(now, "info", "🏆 Resultado final!")
		s.setPhase(StResults, 0, now)
	}
}

// allDone diz se todos já fizeram o que a fase espera. Quem está offline não trava a mesa.
func (s *State) allDone(now time.Time) bool {
	switch s.Room.Status {
	case StSpecialty:
		for _, p := range s.active() {
			if p.Specialty == "" {
				return false
			}
		}
		return true
	case StPitch, StVerdict, StPortfolio:
		for _, p := range s.active() {
			if Online(p, now) && p.AckSeq < s.Room.PhaseSeq {
				return false
			}
		}
		return true
	case StAuction:
		for _, p := range s.active() {
			if Online(p, now) && s.offer(s.Room.CurrentIdx, p.ID) == nil {
				return false
			}
		}
		return true
	}
	return false
}

// MaybeAdvance deixa os bots agirem e avança as fases vencidas.
// Devolve true se algo mudou.
func MaybeAdvance(s *State, now time.Time, r Rand) bool {
	moved := false
	for i := 0; i < 16; i++ {
		if s.botsAct(now, r) {
			moved = true
		}
		st := s.Room.Status
		if st == StLobby || st == StResults || st == StClosed {
			break
		}
		due := s.Room.PhaseDeadline != nil && !now.Before(*s.Room.PhaseDeadline)
		if !due && !s.allDone(now) {
			break
		}
		s.advance(now, r)
		moved = true
	}
	return moved
}

// ---------------------------------------------------------------------
// Ações dos jogadores durante a partida
// ---------------------------------------------------------------------

func ChooseSpecialty(s *State, me *Player, specialty string, now time.Time) error {
	if s.Room.Status != StSpecialty {
		return fail("wrong_phase", "Não é hora de escolher especialidade.")
	}
	if !validSegment(specialty) {
		return fail("invalid_input", "Especialidade inválida.")
	}
	if me.Specialty != "" {
		return fail("wrong_phase", "Você já escolheu sua especialidade.")
	}
	for _, p := range s.Players {
		if p.ID != me.ID && p.Specialty == specialty {
			return fail("specialty_taken", "Outro Shark já escolheu essa especialidade.")
		}
	}
	me.Specialty = specialty
	s.log(now, "info", "🎯 %s é especialista em %s.", me.Nickname, SegLabel(specialty))
	return nil
}

// Ack confirma que o jogador viu a fase (pitch, veredito ou carteiras).
func Ack(s *State, me *Player, seq int) error {
	st := s.Room.Status
	if seq == s.Room.PhaseSeq && (st == StPitch || st == StVerdict || st == StPortfolio) {
		me.AckSeq = s.Room.PhaseSeq
	}
	return nil
}

func AskQuestion(s *State, me *Player, key string, now time.Time, r Rand) error {
	if s.Room.Status != StQuestions {
		return fail("wrong_phase", "Não é hora de perguntas.")
	}
	if s.turnPlayer() != me.ID {
		return fail("not_your_turn", "Não é a sua vez de perguntar.")
	}
	q := s.question(s.Room.CurrentIdx, me.ID)
	if q == nil {
		return fail("invalid_input", "Pergunta inválida.")
	}
	if q.Chosen != "" {
		return fail("wrong_phase", "Você já fez sua pergunta para esta empresa.")
	}
	ok := false
	for _, o := range q.Options {
		if o == key {
			ok = true
		}
	}
	if !ok {
		return fail("invalid_input", "Pergunta inválida.")
	}
	s.answer(q, me, key, now, r)
	return nil
}

// answer registra a pergunta e a resposta e passa a vez.
func (s *State) answer(q *Question, who *Player, key string, now time.Time, r Rand) {
	c := s.current()
	q.Chosen = key
	q.Answer = questionAnswer(c, key, r)
	t := now
	q.AskedAt = &t
	s.log(now, "question", "❓ %s: \"%s\"", who.Nickname, QuestionText(key))
	s.log(now, "answer", "💬 %s: \"%s\"", c.Pub.Founder, q.Answer)
	s.Room.QuestionTurn++
	s.openQuestionTurn(now, r)
}

// PlaceOffer registra a oferta. amount = 0 significa "estou fora".
func PlaceOffer(s *State, me *Player, amount int64, percent float64, now time.Time) error {
	if s.Room.Status != StAuction {
		return fail("wrong_phase", "O leilão não está aberto.")
	}
	if amount < 0 {
		return fail("invalid_input", "Valor inválido.")
	}
	if amount > 0 {
		if amount > me.Cash {
			return fail("insufficient_cash", "Saldo insuficiente: você tem %s.", Brl(me.Cash))
		}
		if amount < 1000 {
			return fail("invalid_input", "A oferta mínima é R$ 1.000.")
		}
		if math.IsNaN(percent) || percent < 1 || percent > 80 {
			return fail("invalid_input", "A participação deve ficar entre 1%% e 80%%.")
		}
		percent = roundTo(percent, 1)
	} else {
		percent = 0
	}
	s.putOffer(me, amount, percent, now)
	return nil
}

func (s *State) putOffer(p *Player, amount int64, percent float64, now time.Time) {
	if o := s.offer(s.Room.CurrentIdx, p.ID); o != nil {
		o.Amount, o.Percent, o.UpdatedAt = amount, percent, now
	} else {
		s.Offers = append(s.Offers, &Offer{CompanyIdx: s.Room.CurrentIdx, PlayerID: p.ID, Amount: amount, Percent: percent, UpdatedAt: now})
	}
	switch {
	case amount == 0:
		s.log(now, "pass", "🙅 %s está fora.", p.Nickname)
	case s.Room.Settings.SecretBids:
		s.log(now, "offer", "✉️ %s enviou uma proposta secreta.", p.Nickname)
	default:
		s.log(now, "offer", "💵 %s oferece %s por %s%%.", p.Nickname, Brl(amount), pct(percent))
	}
}

func RespondCounter(s *State, me *Player, accept bool, now time.Time) error {
	if s.Room.Status != StCounter || s.Room.Counter == nil {
		return fail("wrong_phase", "Não há contraproposta aberta.")
	}
	if s.Room.Counter.PlayerID != me.ID {
		return fail("not_your_turn", "A contraproposta não é para você.")
	}
	if accept && me.Cash < s.Room.Counter.Amount {
		return fail("insufficient_cash", "Saldo insuficiente para aceitar.")
	}
	s.respondCounter(me, accept, now)
	return nil
}

func (s *State) respondCounter(p *Player, accept bool, now time.Time) {
	ct := s.Room.Counter
	ok := accept && s.closeDeal(p, ct.Amount, ct.Percent, p.Nickname+" aceitou a contraproposta.", now)
	if !ok {
		s.log(now, "nodeal", "❌ %s recusou a contraproposta.", p.Nickname)
		s.noDeal(p.Nickname+" recusou a contraproposta.", now)
	}
	s.setPhase(StVerdict, 10, now)
}
