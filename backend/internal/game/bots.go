package game

import (
	"math"
	"strings"
	"time"
)

// Os bots decidem só com dados públicos, com o texto das respostas e com a
// própria especialidade. Este arquivo não pode ler Company.Hidden; um teste
// garante isso.

var (
	botGood = []string{"sob controle", "pequena", "quase não", "experiente", "fila de espera", "70%", "plano detalhado", "patente", "baixa rotatividade", "risco é baixo", "saudável", "sondou"}
	botBad  = []string{"vermelho", "incêndio", "saturado", "pontual", "sou eu que faço", "não temos nada", "ainda é baixa", "metade entrou", "contas atrasadas", "de olho", "a operação para", "fogem do controle", "consome", "falta processo", "promoção"}
	botPref = []string{"divida", "margem", "concorrencia", "gestao", "crescimento", "risco", "clientes", "uso", "patente", "equipe", "valuation", "saida"}
)

// botSentiment lê as respostas do empreendedor (só o texto público).
func (s *State) botSentiment(idx int) float64 {
	v := 0.0
	for _, q := range s.Questions {
		if q.CompanyIdx != idx || q.Answer == "" {
			continue
		}
		for _, w := range botGood {
			if strings.Contains(q.Answer, w) {
				v += 0.07
			}
		}
		for _, w := range botBad {
			if strings.Contains(q.Answer, w) {
				v -= 0.09
			}
		}
	}
	return clamp(v, -0.35, 0.3)
}

// botValue é quanto o bot acha que a empresa vale.
func (s *State) botValue(pub CompanyPub, idx int, bot *Player) float64 {
	rev := math.Max(float64(pub.Revenue), 1)
	margin := float64(pub.Profit) / rev
	mp := 0.2
	switch pub.MarketPotential {
	case "Gigante":
		mp = 1
	case "Alto":
		mp = 0.75
	case "Médio":
		mp = 0.5
	}
	debtRatio := float64(pub.Debt) / (rev * 6)
	q := 0.25*clamp((margin+0.1)/0.4, 0, 1) +
		0.25*clamp(float64(pub.Growth)/25, 0, 1) +
		0.20*mp +
		0.15*(1-clamp(debtRatio, 0, 1)) +
		0.075 +
		s.botSentiment(idx)
	q = clamp(q, 0, 1)
	v := float64(pub.Valuation) * (0.45 + 1.15*q)
	if bot.Specialty == pub.Segment {
		v *= 1.12
	}
	return v
}

func botRequired(style string) float64 {
	switch style {
	case "cauteloso":
		return 1.15
	case "agressivo":
		return 0.85
	}
	return 1.0
}

// botsAct executa as ações pendentes dos bots. Devolve true se algum agiu.
func (s *State) botsAct(now time.Time, r Rand) bool {
	st := s.Room.Status
	if st == StLobby || st == StResults || st == StClosed || st == StSimulation || s.Room.PhaseStartedAt == nil {
		return false
	}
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
		case st == StSpecialty && b.Specialty == "":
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
			if len(free) == 0 {
				continue
			}
			b.Specialty = pick(r, free)
			s.log(now, "info", "🎯 %s é especialista em %s.", b.Nickname, SegLabel(b.Specialty))
			acted = true

		case (st == StPitch || st == StVerdict || st == StPortfolio) && b.AckSeq < s.Room.PhaseSeq:
			b.AckSeq = s.Room.PhaseSeq
			acted = true

		case st == StQuestions && s.turnPlayer() == b.ID:
			q := s.question(s.Room.CurrentIdx, b.ID)
			if q == nil || q.Chosen != "" || len(q.Options) == 0 {
				continue
			}
			key := q.Options[0]
		pref:
			for _, k := range botPref {
				for _, o := range q.Options {
					if o == k {
						key = k
						break pref
					}
				}
			}
			s.answer(q, b, key, now, r)
			return true // a fase mudou; a próxima ação espera o novo tempo

		case st == StAuction && s.offer(s.Room.CurrentIdx, b.ID) == nil:
			pub := s.current().Pub
			va, ask := float64(pub.Valuation), float64(pub.AskAmount)
			est := s.botValue(pub, s.Room.CurrentIdx, b) * rnd(r, 0.93, 1.07)
			vo := math.Min(est/botRequired(b.BotStyle), va*1.05)
			share := 0.5
			switch b.BotStyle {
			case "cauteloso":
				share = 0.35
			case "agressivo":
				share = 0.7
			}
			if s.Room.CurrentIdx >= len(s.Companies)-1 {
				share = 1 // última empresa: não adianta guardar dinheiro
			}
			budget := float64(b.Cash) * share
			amt := int64(math.Floor(math.Min(ask, budget)/1000) * 1000)
			if vo < va*0.6 || float64(amt) < ask*0.5 || amt < 1000 {
				s.putOffer(b, 0, 0, now)
			} else {
				s.putOffer(b, amt, roundTo(clamp(float64(amt)*100.0/vo, 1, 80), 1), now)
			}
			acted = true

		case st == StCounter && s.Room.Counter != nil && s.Room.Counter.PlayerID == b.ID:
			ct := s.Room.Counter
			est := s.botValue(s.current().Pub, s.Room.CurrentIdx, b)
			vo := float64(ct.Amount) * 100 / ct.Percent
			accept := est/botRequired(b.BotStyle)*1.05 >= vo && b.Cash >= ct.Amount
			s.respondCounter(b, accept, now)
			return true
		}
	}
	return acted
}
