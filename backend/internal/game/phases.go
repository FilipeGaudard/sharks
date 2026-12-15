package game

import (
	"math"
	"sort"
	"time"
)

// Fases de uma partida:
//
//	lobby → specialty → [ pitch → questions → (exclusive) → auction ⟲ → (counter) → verdict ] × N
//	      → portfolio → simulation → results

// ---------------------------------------------------------------------
// Abertura de fases
// ---------------------------------------------------------------------

func (s *State) openPitch(now time.Time) {
	s.Room.Game = GameData{Results: s.Room.Game.Results}
	c := s.current().Pub
	s.log(now, "pitch", "🎤 %s entra no tanque com a %s (%s, %s).", c.Founder, c.Name, c.SegmentLabel, c.StageLabel)
	s.setPhase(StPitch, s.Room.Settings.PitchTime, now)
}

func (s *State) openQuestions(now time.Time) {
	s.Room.Game.Passed = nil
	s.setPhase(StQuestions, s.Room.Settings.QuestionTime, now)
}

func (s *State) openAuction(now time.Time) {
	s.Room.Game.Round = 1
	s.Room.Game.Reply = nil
	n := s.current().Pub.Rounds
	if n == 1 {
		s.log(now, "auction", "💰 Negociação aberta! Rodada única: façam sua melhor oferta.")
	} else {
		s.log(now, "auction", "💰 Negociação aberta! Serão até %d rodadas.", n)
	}
	s.setPhase(StAuction, s.Room.Settings.AuctionTime, now)
}

// roundSeconds: a abertura usa o tempo configurado; as rodadas seguintes são mais curtas.
func (s *State) roundSeconds(round int) int {
	t := s.Room.Settings.AuctionTime
	switch round {
	case 1:
		return t
	case 2:
		return int(math.Max(15, float64(t)*2/3))
	}
	return int(math.Max(12, float64(t)/2))
}

// ---------------------------------------------------------------------
// Negócio
// ---------------------------------------------------------------------

// closeDeal fecha um negócio. O dinheiro sai do Shark e entra no caixa da empresa.
func (s *State) closeDeal(p *Player, amount int64, percent float64, note string, now time.Time) bool {
	if p == nil || p.Cash < amount || !p.Active() {
		return false
	}
	c := s.current()
	p.Cash -= amount
	c.Hidden.Real.Cash += float64(amount)
	c.Status, c.WinnerID, c.DealAmount, c.DealPercent = "sold", p.ID, amount, percent
	s.Room.Game.Verdict = &Verdict{Result: "deal", PlayerID: p.ID, Nickname: p.Nickname, Amount: amount, Percent: percent, Note: note}
	s.Room.Game.Counter, s.Room.Game.Queue = nil, nil
	s.log(now, "deal", "🤝 NEGÓCIO FECHADO! %s investe %s por %s%% da %s.", p.Nickname, Brl(amount), pct(percent), c.Pub.Name)
	s.reveal()
	s.setPhase(StVerdict, 10, now)
	return true
}

func (s *State) noDeal(note string, now time.Time) {
	c := s.current()
	c.Status = "unsold"
	s.Room.Game.Verdict = &Verdict{Result: "none", Note: note}
	s.Room.Game.Counter, s.Room.Game.Queue = nil, nil
	s.log(now, "nodeal", "🚪 %s sai do tanque sem acordo. %s", c.Pub.Name, note)
	s.reveal()
	s.setPhase(StVerdict, 10, now)
}

// reveal mostra à mesa os termos atuais de todas as ofertas da empresa no palco.
func (s *State) reveal() {
	for _, o := range s.Offers {
		if o.CompanyIdx == s.Room.CurrentIdx {
			o.ShownAmount, o.ShownPercent, o.ShownRound = o.Amount, o.Percent, s.Room.Game.Round
		}
	}
}

type candidate struct {
	o     *Offer
	p     *Player
	score float64
}

// candidates devolve as ofertas que o fundador considera, da melhor para a pior.
func (s *State) candidates() (list []candidate, blocked []ReplyLine) {
	c := s.current()
	var offended []candidate
	for _, o := range s.Offers {
		if o.CompanyIdx != c.Idx || o.Out || o.Amount <= 0 {
			continue
		}
		p := s.Player(o.PlayerID)
		if p == nil || !p.Active() || p.Cash < o.Amount {
			continue
		}
		if c.Pub.MinValuation > 0 && preMoney(o.Amount, o.Percent) < float64(c.Pub.MinValuation) {
			blocked = append(blocked, ReplyLine{PlayerID: p.ID, Kind: "min"})
			continue
		}
		cd := candidate{o, p, s.score(c, p, o.Amount, o.Percent)}
		if contains(c.Hidden.Offended, p.ID) {
			offended = append(offended, cd)
			continue
		}
		list = append(list, cd)
	}
	// o fundador ofendido só fala com esse Shark se ele for o único interessado
	if len(list) == 0 {
		list = offended
	} else {
		for _, cd := range offended {
			blocked = append(blocked, ReplyLine{PlayerID: cd.p.ID, Kind: "blocked"})
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.score != b.score {
			return a.score > b.score
		}
		if a.o.Amount != b.o.Amount {
			return a.o.Amount > b.o.Amount
		}
		return a.o.UpdatedAt.Before(b.o.UpdatedAt)
	})
	return list, blocked
}

// resolveRound: o fundador reage às ofertas da rodada.
func (s *State) resolveRound(now time.Time) {
	c := s.current()
	g := &s.Room.Game
	round := g.Round
	need := required(c, round)
	list, blocked := s.candidates()
	s.reveal()

	if len(list) > 0 && list[0].score >= need {
		best := list[0]
		s.closeDeal(best.p, best.o.Amount, best.o.Percent, c.Pub.Founder+" aceitou a oferta de "+best.p.Nickname+".", now)
		return
	}

	// quem ainda está na mesa?
	alive := 0
	for _, p := range s.active() {
		if o := s.offer(c.Idx, p.ID); o == nil || !o.Out {
			alive++
		}
	}
	if alive == 0 {
		s.noDeal("Todos os Sharks saíram.", now)
		return
	}

	last := round >= c.Pub.Rounds
	// contrapropostas: às duas melhores ofertas que chegaram perto
	nextNeed := need
	if !last {
		nextNeed = required(c, round+1)
	}
	reply := &Reply{Round: round, Lines: blocked}
	var queue []Counter
	for i, cd := range list {
		if i < 2 && cd.score >= need-0.10 {
			if amount, percent, ok := s.counterTerms(c, cd.p, cd.o.Amount, nextNeed); ok {
				reply.Lines = append(reply.Lines, ReplyLine{PlayerID: cd.p.ID, Kind: "counter", Amount: amount, Percent: percent})
				queue = append(queue, Counter{PlayerID: cd.p.ID, Nickname: cd.p.Nickname, Amount: amount, Percent: percent})
				continue
			}
		}
		reply.Lines = append(reply.Lines, ReplyLine{PlayerID: cd.p.ID, Kind: "low"})
	}
	g.Reply = reply

	if !last {
		for _, l := range reply.Lines {
			if l.Kind == "counter" {
				s.log(now, "counter", "🔁 %s para %s: \"Fecho por %s em troca de %s%%.\"", c.Pub.Founder, s.Player(l.PlayerID).Nickname, Brl(l.Amount), pct(l.Percent))
			}
		}
		if len(queue) == 0 {
			s.log(now, "info", "🙅 %s achou as ofertas baixas. Nova rodada!", c.Pub.Founder)
		}
		g.Round++
		s.setPhase(StAuction, s.roundSeconds(g.Round), now)
		return
	}

	// última rodada: contraproposta final ao melhor; se ele recusar, o fundador consulta o segundo
	if len(queue) == 0 {
		if len(list) == 0 {
			s.noDeal("Nenhuma oferta válida na mesa.", now)
		} else {
			s.noDeal(c.Pub.Founder+" achou as ofertas baixas demais.", now)
		}
		return
	}
	s.openCounter(queue, now)
}

func (s *State) openCounter(queue []Counter, now time.Time) {
	c := s.current()
	g := &s.Room.Game
	g.Counter, g.Queue = &queue[0], queue[1:]
	s.log(now, "counter", "🔁 Contraproposta final de %s a %s: %s por %s%%.", c.Pub.Founder, g.Counter.Nickname, Brl(g.Counter.Amount), pct(g.Counter.Percent))
	s.setPhase(StCounter, 20, now)
}

// respondCounter resolve a contraproposta final. Recusar custa reputação.
func (s *State) respondCounter(p *Player, accept bool, now time.Time) {
	g := &s.Room.Game
	ct := g.Counter
	if accept && s.closeDeal(p, ct.Amount, ct.Percent, p.Nickname+" aceitou a contraproposta.", now) {
		return
	}
	p.Reputation = clamp(p.Reputation-0.5, 1, 5)
	s.log(now, "nodeal", "❌ %s recusou a contraproposta e perdeu meia estrela de reputação.", p.Nickname)
	if len(g.Queue) > 0 {
		s.openCounter(g.Queue, now)
		return
	}
	s.noDeal(p.Nickname+" recusou a contraproposta.", now)
}

// ---------------------------------------------------------------------
// Máquina de fases
// ---------------------------------------------------------------------

// advance encerra a fase atual. É chamado quando o prazo vence ou todos agiram.
func (s *State) advance(now time.Time, r Rand) {
	g := &s.Room.Game
	switch s.Room.Status {
	case StSpecialty:
		// quem não escolheu recebe especialidade e estilo ao acaso
		for _, p := range s.active() {
			if p.Specialty == "" {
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
			if p.Style == "" {
				p.Style = pick(r, Styles)
			}
			p.Tokens = math.Ceil(1.5 * float64(s.Room.Settings.Companies))
		}
		genCompanies(s, r)
		s.Room.CurrentIdx = 0
		s.log(now, "info", "🦈 Os Sharks estão prontos. Que comecem os pitches!")
		s.openPitch(now)
	case StPitch:
		s.openQuestions(now)
	case StQuestions:
		if p := s.Player(g.ExclusiveID); p != nil && p.Active() {
			s.setPhase(StExclusive, 20, now)
		} else {
			s.openAuction(now)
		}
	case StExclusive:
		if p := s.Player(g.ExclusiveID); p != nil {
			s.log(now, "info", "⌛ %s não fez a oferta exclusiva.", p.Nickname)
		}
		s.openAuction(now)
	case StAuction:
		s.resolveRound(now)
	case StCounter:
		if p := s.Player(g.Counter.PlayerID); p != nil {
			s.respondCounter(p, false, now)
		} else {
			s.noDeal("A contraproposta não foi respondida.", now)
		}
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
		s.log(now, "info", "📈 O tempo passa... 4 anos de mercado.")
		s.setPhase(StSimulation, simSeconds(s.Room.Settings), now)
	case StSimulation:
		s.log(now, "info", "🏆 Resultado final!")
		s.setPhase(StResults, 0, now)
	}
}

// acted diz se o jogador já agiu nesta rodada da negociação.
func (s *State) acted(p *Player) bool {
	o := s.offer(s.Room.CurrentIdx, p.ID)
	return o != nil && (o.Out || o.Round == s.Room.Game.Round)
}

// allDone diz se todos já fizeram o que a fase espera. Quem está offline não trava a mesa.
func (s *State) allDone(now time.Time) bool {
	switch s.Room.Status {
	case StSpecialty:
		for _, p := range s.active() {
			if p.Specialty == "" || p.Style == "" {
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
	case StQuestions:
		if s.current().Hidden.Closed {
			return true
		}
		for _, p := range s.active() {
			if Online(p, now) && !contains(s.Room.Game.Passed, p.ID) {
				return false
			}
		}
		return true
	case StAuction:
		for _, p := range s.active() {
			if Online(p, now) && !s.acted(p) {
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

// Choose define a especialidade e o estilo do Shark. Cada um pode vir em uma chamada.
func Choose(s *State, me *Player, specialty, style string, now time.Time) error {
	if s.Room.Status != StSpecialty {
		return fail("wrong_phase", "Não é hora de montar seu Shark.")
	}
	if specialty != "" {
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
	}
	if style != "" {
		if !validStyle(style) {
			return fail("invalid_input", "Estilo inválido.")
		}
		if me.Style != "" {
			return fail("wrong_phase", "Você já escolheu seu estilo.")
		}
		me.Style = style
		s.log(now, "info", "🦈 %s joga como %s.", me.Nickname, StyleLabel(style))
	}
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

func checkTerms(me *Player, amount int64, percent float64) (float64, error) {
	if amount > me.Cash {
		return 0, fail("insufficient_cash", "Saldo insuficiente: você tem %s.", Brl(me.Cash))
	}
	if amount < 1000 {
		return 0, fail("invalid_input", "A oferta mínima é R$ 1.000.")
	}
	if math.IsNaN(percent) || percent < 1 || percent > 80 {
		return 0, fail("invalid_input", "A participação deve ficar entre 1%% e 80%%.")
	}
	return roundTo(percent, 1), nil
}

// PlaceOffer é a jogada de uma rodada: "offer", "wait" (só na abertura, uma vez) ou "out".
// Na fase exclusiva, só o Shark escolhido pode ofertar, e o fundador responde na hora.
func PlaceOffer(s *State, me *Player, action string, amount int64, percent float64, now time.Time) error {
	c := s.current()
	g := &s.Room.Game
	if s.Room.Status == StExclusive {
		if g.ExclusiveID != me.ID {
			return fail("not_your_turn", "A oferta exclusiva é de outro Shark.")
		}
		if action != "offer" {
			s.log(now, "info", "%s abriu mão da oferta exclusiva.", me.Nickname)
			s.openAuction(now)
			return nil
		}
		percent, err := checkTerms(me, amount, percent)
		if err != nil {
			return err
		}
		s.exclusiveOffer(c, me, amount, percent, now)
		return nil
	}
	if s.Room.Status != StAuction {
		return fail("wrong_phase", "A negociação não está aberta.")
	}
	o := s.offer(c.Idx, me.ID)
	if o != nil && o.Out {
		return fail("already_out", "Você já saiu desta negociação.")
	}
	if o == nil {
		o = &Offer{CompanyIdx: c.Idx, PlayerID: me.ID}
		s.Offers = append(s.Offers, o)
	}
	switch action {
	case "offer":
		p, err := checkTerms(me, amount, percent)
		if err != nil {
			return err
		}
		o.Amount, o.Percent = amount, p
		s.log(now, "offer", "✉️ %s fez uma oferta.", me.Nickname)
	case "wait":
		if g.Round != 1 || o.Waited {
			return fail("wrong_phase", "Só dá para esperar na rodada de abertura.")
		}
		o.Waited = true
		s.log(now, "pass", "⏳ %s prefere esperar para ver.", me.Nickname)
	case "keep":
		if o.Amount <= 0 {
			return fail("invalid_input", "Você ainda não tem oferta para manter.")
		}
		s.log(now, "offer", "✋ %s manteve a oferta.", me.Nickname)
	case "out":
		o.Out = true
		s.log(now, "pass", "🙅 %s está fora.", me.Nickname)
	default:
		return fail("invalid_input", "Jogada inválida.")
	}
	o.Round, o.UpdatedAt = g.Round, now
	return nil
}

func (s *State) exclusiveOffer(c *Company, p *Player, amount int64, percent float64, now time.Time) {
	s.Offers = append(s.Offers, &Offer{CompanyIdx: c.Idx, PlayerID: p.ID, Amount: amount, Percent: percent, UpdatedAt: now})
	if s.score(c, p, amount, percent) >= 1.0 && !contains(c.Hidden.Offended, p.ID) &&
		(c.Pub.MinValuation == 0 || preMoney(amount, percent) >= float64(c.Pub.MinValuation)) {
		s.closeDeal(p, amount, percent, c.Pub.Founder+" aceitou a oferta exclusiva de "+p.Nickname+".", now)
		return
	}
	s.log(now, "info", "🤔 %s ouviu a oferta exclusiva de %s, mas quer ver o que os outros oferecem.", c.Pub.Founder, p.Nickname)
	s.openAuction(now)
}

func RespondCounter(s *State, me *Player, accept bool, now time.Time) error {
	g := &s.Room.Game
	if s.Room.Status != StCounter || g.Counter == nil {
		return fail("wrong_phase", "Não há contraproposta aberta.")
	}
	if g.Counter.PlayerID != me.ID {
		return fail("not_your_turn", "A contraproposta não é para você.")
	}
	if accept && me.Cash < g.Counter.Amount {
		return fail("insufficient_cash", "Saldo insuficiente para aceitar.")
	}
	s.respondCounter(me, accept, now)
	return nil
}
