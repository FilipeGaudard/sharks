package game

import "math"

// ---------------------------------------------------------------------
// Simulação por caixa: 4 anos de cada empresa
//
// A cada ano: a receita cresce, sobra o lucro bruto, pagam-se despesas,
// juros e imposto, e o crescimento prende dinheiro em capital de giro.
// Empresa quebra quando o caixa acaba e ninguém empresta mais.
// ---------------------------------------------------------------------

const (
	simYears     = 4
	idleRate     = 0.06 // rendimento anual do dinheiro que o Shark deixou parado
	liquidityCut = 0.75 // participação não vendida vale 75% no patrimônio final
	taxRate      = 0.15
)

type simEvent struct {
	kind, text string
	growth     float64 // somado ao crescimento do ano
	gm         float64 // somado à margem bruta, para sempre
	cash       float64 // fração da receita que sai do caixa
}

func rollEvent(h CompanyHidden, f Fin, r Rand) *simEvent {
	if r.Float64() >= 0.40 {
		return nil
	}
	// pesos: os pontos fracos da empresa tornam os eventos ruins mais prováveis
	wClientes := 0.8 + float64(h.Concentration)/50
	wConc := 0.6 + float64(100-h.Moat)/60
	wCrise := 0.3 + 2.5*clamp(f.Debt/math.Max(f.Revenue, 1), 0, 1)
	kind := pickWeighted(r, []string{"viral", "contrato", "clientes", "concorrente", "custos", "crise"},
		[]float64{1.0, 1.2, wClientes, wConc, 1.0, wCrise})
	switch kind {
	case "viral":
		return &simEvent{kind, say(r, "A empresa viralizou nas redes!", "Um vídeo de um cliente rodou o país.", "Saiu numa reportagem de TV e os pedidos explodiram."), rnd(r, 0.20, 0.45), 0, 0}
	case "contrato":
		return &simEvent{kind, say(r, "Fechou um grande contrato!", "Entrou numa grande rede de varejo.", "Ganhou uma licitação importante."), rnd(r, 0.12, 0.28), 0, 0}
	case "clientes":
		return &simEvent{kind, say(r, "Perdeu um cliente importante.", "O maior cliente trocou de fornecedor.", "Um contrato grande não foi renovado."), -rnd(r, 0.08, 0.12+float64(h.Concentration)/250), 0, 0}
	case "concorrente":
		return &simEvent{kind, say(r, "Um concorrente forte entrou no mercado.", "Uma gigante lançou um produto parecido, mais barato.", "Um concorrente bem capitalizado abriu ao lado."), -rnd(r, 0.08, 0.20), -0.03, 0}
	case "custos":
		return &simEvent{kind, say(r, "Os custos dos insumos subiram.", "O principal fornecedor reajustou os preços.", "O frete e a matéria-prima ficaram mais caros."), 0, -rnd(r, 0.03, 0.06), 0}
	}
	return &simEvent{kind, say(r, "Aperto de caixa: fornecedores e banco cobraram juntos.", "Um cliente grande atrasou o pagamento e o caixa secou.", "Uma multa inesperada levou parte do caixa."), 0, 0, rnd(r, 0.08, 0.18)}
}

// stepYear avança um ano. Devolve os dividendos distribuídos e o crescimento realizado.
func stepYear(c *Company, f *Fin, year int, owner *Player, r Rand) (dividends, growth float64, ev *simEvent, bankrupt bool) {
	h := c.Hidden
	decay := 0.67
	if c.Pub.Stage == "ideia" {
		decay = 0.50
	}
	base := h.Real.Growth * math.Pow(decay, float64(year-1))
	growth = base*(0.4+0.6*h.Quality/1.0) + rnd(r, -0.08, 0.08)
	if owner != nil {
		// o aporte financia o crescimento, com efeito que diminui a cada ano
		growth += math.Min(0.12, 0.4*float64(c.DealAmount)/math.Max(float64(c.Pub.PreMoney), 1)) * math.Pow(0.6, float64(year-1))
		if owner.Specialty == c.Pub.Segment {
			growth += 0.05
		}
		if owner.Style == "pratico" {
			growth += 0.03
		}
	}
	ev = rollEvent(h, *f, r)
	if ev != nil {
		eff := ev.growth
		if eff < 0 && owner != nil && (owner.Specialty == c.Pub.Segment || owner.Style == "mentor") {
			eff *= 0.6 // especialista e mentor seguram parte do tombo
		}
		growth += eff
		f.GM = clamp(f.GM+ev.gm, 0.05, 0.95)
	}
	growth = math.Max(growth, -0.6)

	prev := f.Revenue
	f.Revenue = prev * (1 + growth)
	// despesas crescem menos que a receita: é assim que a margem aparece
	if growth >= 0 {
		f.Opex *= 1 + 0.6*growth
	} else {
		f.Opex *= 1 + 0.3*growth
	}
	if owner != nil && owner.Style == "duro" {
		f.Opex *= 0.98 // o negociador duro cobra eficiência
	}
	ebitda := f.Ebitda()
	interest := f.Interest()
	tax := math.Max(0, ebitda-interest) * taxRate
	wc := math.Max(0, f.Revenue-prev) * h.WC
	f.Cash += ebitda - interest - tax - wc
	if ev != nil && ev.cash > 0 {
		f.Cash -= ev.cash * f.Revenue
	}

	if f.Cash < 0 {
		// o banco empresta enquanto a dívida couber na receita; depois disso, acabou
		if need := -f.Cash; f.Debt+need <= 0.8*f.Revenue {
			f.Debt += need
			f.Cash = 0
			f.Rate = math.Min(0.35, f.Rate+0.03)
		} else {
			return 0, growth, ev, true
		}
	}
	// empresas que sobram caixa e lucro distribuem dividendos
	net := ebitda - interest - tax
	if net > 0 && f.Cash > 0.10*f.Revenue && (c.Pub.Stage == "lucrativa" || growth < 0.15) {
		dividends = math.Min(0.40*net, f.Cash-0.10*f.Revenue)
		f.Cash -= dividends
	}
	f.Growth = base * decay
	return dividends, growth, ev, false
}

// runSimulation calcula os 4 anos de todas as empresas e o resultado de cada jogador.
func (s *State) runSimulation(r Rand) {
	type flow struct{ dividends, exits, paper float64 }
	flows := map[string]*flow{}
	for _, p := range s.Players {
		flows[p.ID] = &flow{}
	}

	for _, c := range s.Companies {
		h := c.Hidden
		owner := s.Player(c.WinnerID)
		share := c.DealPercent / 100
		f := h.Real // já inclui o aporte, se houve negócio
		boost := h.Boost
		value := math.Max(equityValue(c.Pub.Segment, c.Pub.Stage, f, boost, h.Quality), 0)
		sim := &Sim{StartValue: int64(math.Round(value)), Outcome: "normal", Timeline: []YearPoint{}}
		if owner != nil {
			sim.Specialist = owner.Specialty == c.Pub.Segment
		}
		paid, exit := 0.0, 0.0

		for year := 1; year <= simYears; year++ {
			div, growth, ev, bankrupt := stepYear(c, &f, year, owner, r)
			if bankrupt {
				sim.Outcome, value = "falencia", 0
				sim.Timeline = append(sim.Timeline, YearPoint{Year: year, Revenue: int64(f.Revenue), Ebitda: int64(f.Ebitda()),
					Event: strp("falencia"), Text: strp("O caixa acabou e a empresa fechou as portas."), Change: roundTo(growth, 3)})
				break
			}
			// o prêmio de "ideia" some conforme a empresa vira um negócio de verdade
			boost = 1 + (h.Boost-1)*math.Pow(0.55, float64(year))
			value = math.Max(equityValue(c.Pub.Segment, c.Pub.Stage, f, boost, h.Quality), 0)
			pt := YearPoint{Year: year, Revenue: int64(f.Revenue), Ebitda: int64(f.Ebitda()), Cash: int64(f.Cash),
				Value: int64(math.Round(value)), Change: roundTo(growth, 3)}
			if ev != nil {
				pt.Event, pt.Text = strp(ev.kind), strp(ev.text)
			}
			if owner != nil {
				pt.Dividends = int64(math.Round(div * share))
				paid += float64(pt.Dividends)
			}
			// aquisição: um comprador paga um prêmio e a história acaba
			if value > 0 && r.Float64() < h.AcqProb {
				value *= 1 + rnd(r, 0.20, 0.60)
				pt.Value = int64(math.Round(value))
				pt.Event, pt.Text = strp("aquisicao"), strp("Uma empresa maior comprou o negócio com prêmio!")
				sim.Outcome = "aquisicao"
				sim.Timeline = append(sim.Timeline, pt)
				exit = value * share
				break
			}
			sim.Timeline = append(sim.Timeline, pt)
		}

		sim.FinalValue = int64(math.Round(value))
		if owner != nil {
			stake := int64(math.Round(value * share))
			div := int64(math.Round(paid))
			profit := stake + div - c.DealAmount
			sim.StakeValue, sim.Dividends, sim.Profit = &stake, &div, &profit
			fl := flows[owner.ID]
			fl.dividends += paid
			if sim.Outcome == "aquisicao" {
				fl.exits += exit
				if owner.Reputation < 5 {
					owner.Reputation = clamp(owner.Reputation+1, 1, 5)
				}
			} else {
				fl.paper += value * share
			}
		}
		c.Sim = sim
	}

	// resultado de cada jogador
	capital := s.Room.Settings.Capital
	compound := math.Pow(1+idleRate, simYears)
	s.Room.Game.Results = nil
	for _, p := range s.Players {
		fl := flows[p.ID]
		w := Worth{PlayerID: p.ID, Initial: capital, CashLeft: p.Cash, Invested: capital - p.Cash,
			IdleYield: int64(math.Round(float64(p.Cash) * (compound - 1))),
			Dividends: int64(math.Round(fl.dividends)), Exits: int64(math.Round(fl.exits)), Paper: int64(math.Round(fl.paper)),
			Benchmark: int64(math.Round(float64(capital) * compound))}
		w.Realized = w.CashLeft + w.IdleYield + w.Dividends + w.Exits
		w.Final = w.Realized + int64(math.Round(float64(w.Paper)*liquidityCut))
		s.Room.Game.Results = append(s.Room.Game.Results, w)
	}
}

func strp(v string) *string { return &v }
