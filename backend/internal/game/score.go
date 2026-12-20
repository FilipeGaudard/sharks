package game

import "math"

// ---------------------------------------------------------------------
// O score: como o fundador compara as ofertas
//
//	score = fator do valor (0,80–1,20) × afinidade pessoal (0,90–1,10)
//	      × afinidade de nicho (0,90–1,10) × humor do dia (0,95–1,05)
//
// Com score 1,00 ou mais o fundador fecha; de 0,90 a 0,99, faz contraproposta.
// ---------------------------------------------------------------------

// Styles são os estilos de Shark.
var Styles = []string{"mentor", "duro", "pratico", "silencioso"}

func validStyle(s string) bool {
	for _, x := range Styles {
		if x == s {
			return true
		}
	}
	return false
}

func StyleLabel(s string) string {
	switch s {
	case "mentor":
		return "Mentor"
	case "duro":
		return "Negociador duro"
	case "pratico":
		return "Mão na massa"
	case "silencioso":
		return "Investidor silencioso"
	}
	return s
}

// styleAffinity: como cada estilo de Shark se dá com cada perfil de fundador.
var styleAffinity = map[string]map[string]float64{
	"mentor":     {"pe_no_chao": 1.00, "sonhador": 1.05, "teimoso": 0.96, "desesperado": 1.04, "vendedor": 1.00},
	"duro":       {"pe_no_chao": 1.04, "sonhador": 0.96, "teimoso": 0.94, "desesperado": 0.98, "vendedor": 1.02},
	"pratico":    {"pe_no_chao": 1.02, "sonhador": 1.02, "teimoso": 0.96, "desesperado": 1.06, "vendedor": 0.98},
	"silencioso": {"pe_no_chao": 1.00, "sonhador": 1.00, "teimoso": 1.06, "desesperado": 0.96, "vendedor": 1.04},
}

// neighbors são os segmentos vizinhos.
var neighbors = map[string][]string{
	"moda":        {"varejo"},
	"varejo":      {"moda", "alimentacao", "tecnologia"},
	"alimentacao": {"varejo"},
	"tecnologia":  {"financas", "varejo"},
	"financas":    {"tecnologia", "imobiliario"},
	"imobiliario": {"financas"},
}

// personalAffinity: perfil do fundador × estilo do Shark, mais a reputação
// e o que as perguntas mudaram.
func (s *State) personalAffinity(c *Company, p *Player) float64 {
	a := 1.0
	if row, ok := styleAffinity[p.Style]; ok {
		if v, ok := row[c.Hidden.Profile]; ok {
			a = v
		}
	}
	a += 0.02 * (p.Reputation - 3)
	a += c.Hidden.Affinity[p.ID]
	return clamp(a, 0.90, 1.10)
}

// nicheAffinity: relação entre a especialidade do Shark e o segmento da empresa.
func (s *State) nicheAffinity(c *Company, p *Player) float64 {
	// conflito de interesse: o Shark já é sócio de uma concorrente direta
	for _, o := range s.Companies {
		if o.Idx != c.Idx && o.WinnerID == p.ID && o.Pub.Product == c.Pub.Product {
			return 0.90
		}
	}
	if p.Specialty == c.Pub.Segment {
		return 1.10
	}
	for _, n := range neighbors[p.Specialty] {
		if n == c.Pub.Segment {
			return 1.03
		}
	}
	return 0.95
}

func preMoney(amount int64, percent float64) float64 {
	return float64(amount)*100/percent - float64(amount)
}

// valueFactor compara a oferta com o piso do fundador: 50% valuation,
// 25% dinheiro e 25% participação. Devolve 0 se o fundador nem considera.
func valueFactor(c *Company, floorPre float64, amount int64, percent float64) float64 {
	if amount <= 0 || percent <= 0 || floorPre <= 0 {
		return 0
	}
	ask := float64(c.Pub.AskAmount)
	floorPct := ask / (floorPre + ask) * 100 // fatia que o fundador aceita ceder pelo dinheiro pedido
	v := 0.50*(preMoney(amount, percent)/floorPre) +
		0.25*math.Min(1, float64(amount)/ask) +
		0.25*math.Min(1.2, floorPct/percent)
	if v < 0.80 {
		return 0
	}
	return math.Min(v, 1.20)
}

// bias junta os três fatores que não dependem dos termos da oferta.
func (s *State) bias(c *Company, p *Player) float64 {
	mood := c.Hidden.Mood[p.ID]
	if mood == 0 {
		mood = 1
	}
	return s.personalAffinity(c, p) * s.nicheAffinity(c, p) * mood
}

// score dá a nota do fundador para uma oferta.
func (s *State) score(c *Company, p *Player, amount int64, percent float64) float64 {
	return valueFactor(c, float64(c.Hidden.FloorPre), amount, percent) * s.bias(c, p)
}

// required é a nota mínima para fechar negócio na rodada: cai a cada rodada sem acordo.
func required(c *Company, round int) float64 {
	if round < 1 {
		round = 1
	}
	return 1.0 * (1 - c.Hidden.Drop*float64(round-1))
}

// counterTerms calcula o que o fundador pede a um Shark: o dinheiro do pedido
// (se o Shark tiver) e a menor participação que ainda fecha o negócio.
func (s *State) counterTerms(c *Company, p *Player, offerAmount int64, need float64) (int64, float64, bool) {
	amount := c.Pub.AskAmount
	if amount > p.Cash {
		amount = offerAmount
	}
	if amount <= 0 || amount > p.Cash {
		return 0, 0, false
	}
	// o score cai quando a participação sobe: busca a maior participação que ainda atinge a nota
	if s.score(c, p, amount, 1) < need {
		return 0, 0, false
	}
	lo, hi := 1.0, 80.0
	for i := 0; i < 40; i++ {
		mid := (lo + hi) / 2
		if s.score(c, p, amount, mid) >= need {
			lo = mid
		} else {
			hi = mid
		}
	}
	pct := math.Floor(lo*10) / 10
	if pct < 1 {
		return 0, 0, false
	}
	return amount, pct, true
}
