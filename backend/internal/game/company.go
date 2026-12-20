package game

import (
	"fmt"
	"math"
)

// ---------------------------------------------------------------------
// Economia dos segmentos e valuation
// ---------------------------------------------------------------------

// segEcon descreve a economia de um segmento. São números de calibragem do
// jogo, escolhidos para parecer plausíveis; não são dados de mercado.
type segEcon struct {
	gmLo, gmHi float64 // margem bruta
	wc         float64 // capital de giro: parte do crescimento da receita que fica presa
	mLo, mHi   float64 // múltiplo de receita
	eLo, eHi   float64 // múltiplo de EBITDA
}

var econ = map[string]segEcon{
	"tecnologia":  {0.65, 0.85, 0.02, 2.5, 7.0, 10, 18},
	"financas":    {0.40, 0.70, 0.08, 2.0, 5.0, 8, 14},
	"moda":        {0.45, 0.65, 0.18, 0.8, 2.2, 5, 9},
	"alimentacao": {0.35, 0.60, 0.10, 0.8, 2.0, 5, 9},
	"imobiliario": {0.25, 0.45, 0.25, 1.0, 3.0, 6, 10},
	"varejo":      {0.20, 0.40, 0.15, 0.4, 1.2, 4, 7},
}

func stageLabel(s string) string {
	switch s {
	case "ideia":
		return "Ideia"
	case "tracao":
		return "Tração"
	case "crescimento":
		return "Crescimento"
	case "lucrativa":
		return "Lucrativa"
	case "apuros":
		return "Em apuros"
	}
	return s
}

// revMultiple é o múltiplo de receita que o mercado paga: sobe com o
// crescimento e com a margem bruta, dentro da faixa do segmento.
func revMultiple(seg string, growth, gm, boost float64) float64 {
	e := econ[seg]
	gmPos := 0.5
	if e.gmHi > e.gmLo {
		gmPos = clamp((gm-e.gmLo)/(e.gmHi-e.gmLo), 0, 1)
	}
	score := clamp(0.6*clamp(growth/0.6, 0, 1)+0.4*gmPos, 0, 1)
	return (e.mLo + (e.mHi-e.mLo)*score) * boost
}

// enterpriseValue é o valor da operação. Empresas lucrativas valem um
// múltiplo do lucro operacional; as demais, um múltiplo da receita.
func enterpriseValue(seg, stage string, f Fin, boost float64) float64 {
	if stage == "lucrativa" {
		e := econ[seg]
		gmPos := clamp((f.GM-e.gmLo)/(e.gmHi-e.gmLo), 0, 1)
		mult := e.eLo + (e.eHi-e.eLo)*clamp(0.5*gmPos+0.5*clamp(f.Growth/0.15, 0, 1), 0, 1)
		return math.Max(mult*f.Ebitda(), 0.3*e.mLo*f.Revenue)
	}
	return revMultiple(seg, f.Growth, f.GM, boost) * f.Revenue
}

// equityValue é o valor dos sócios: valor da operação menos a dívida líquida.
func equityValue(seg, stage string, f Fin, boost, quality float64) float64 {
	return enterpriseValue(seg, stage, f, boost)*quality - (f.Debt - f.Cash)
}

// declared devolve os números como o fundador os apresenta.
// O Vendedor infla a receita; o custo fixo é o mesmo, então o lucro sobe junto.
func declared(real Fin, inflation float64) Fin {
	d := real
	d.Revenue = real.Revenue * inflation
	return d
}

func pickWeighted(r Rand, items []string, weights []float64) string {
	total := 0.0
	for _, w := range weights {
		total += w
	}
	x := r.Float64() * total
	for i, w := range weights {
		if x < w {
			return items[i]
		}
		x -= w
	}
	return items[len(items)-1]
}

// fillPub escreve na ficha pública os números financeiros e o pedido.
func fillPub(c *Company, f Fin) {
	p := &c.Pub
	p.Revenue = int64(math.Round(f.Revenue/1000) * 1000)
	p.GrossMargin = int(math.Round(f.GM * 100))
	p.Ebitda = int64(math.Round(f.Ebitda()/1000) * 1000)
	p.NetIncome = int64(math.Round(f.Net()/1000) * 1000)
	p.Growth = int(math.Round(f.Growth * 100))
	p.Cash = int64(math.Round(f.Cash/1000) * 1000)
	p.Debt = int64(math.Round(f.Debt/1000) * 1000)
	p.Runway = -1
	if burn := -(f.Ebitda() - f.Interest()); burn > 0 {
		p.Runway = int(math.Round(f.Cash / burn * 12))
	}
	p.Valuation = int64(math.Round(float64(p.AskAmount) * 100 / p.AskPercent))
	p.PreMoney = p.Valuation - p.AskAmount

	// múltiplo pedido e selo de preço, comparados com a faixa pública do segmento
	e := econ[p.Segment]
	ev := float64(p.PreMoney) + f.Debt - f.Cash
	switch {
	case p.Stage == "ideia":
		p.MultipleKind, p.PriceTag = "receita", "aposta"
		p.MultipleLo, p.MultipleHi = e.mLo, e.mHi
		p.Multiple = roundTo(ev/math.Max(f.Revenue, 1), 1)
	case p.Stage == "lucrativa" && f.Ebitda() > 0:
		p.MultipleKind = "lucro"
		p.MultipleLo, p.MultipleHi = e.eLo, e.eHi
		p.Multiple = roundTo(ev/f.Ebitda(), 1)
		p.PriceTag = priceTag(p.Multiple, e.eLo, e.eHi)
	default:
		p.MultipleKind = "receita"
		p.MultipleLo, p.MultipleHi = e.mLo, e.mHi
		p.Multiple = roundTo(ev/math.Max(f.Revenue, 1), 1)
		p.PriceTag = priceTag(p.Multiple, e.mLo, e.mHi)
	}
}

func priceTag(m, lo, hi float64) string {
	switch {
	case m < lo+0.25*(hi-lo):
		return "pechincha"
	case m <= hi:
		return "justo"
	case m <= hi*1.6:
		return "salgado"
	}
	return "delirante"
}

// ---------------------------------------------------------------------
// Geração
// ---------------------------------------------------------------------

func genCompany(s *State, idx int, segment string, capital int64, r Rand) *Company {
	d, ok := segInfo[segment]
	if !ok {
		segment = "financas"
		d = segInfo[segment]
	}
	e := econ[segment]
	name := ""
	for tries := 0; ; tries++ {
		name = pick(r, d.pre) + " " + pick(r, d.suf)
		dup := false
		for _, c := range s.Companies {
			if c.Pub.Name == name {
				dup = true
			}
		}
		if !dup || tries > 15 {
			break
		}
	}

	stage := pickWeighted(r, []string{"ideia", "tracao", "crescimento", "lucrativa", "apuros"}, []float64{12, 28, 25, 20, 15})
	gm := rnd(r, e.gmLo, e.gmHi)
	var growth, em float64 // crescimento anual e margem EBITDA
	boost := 1.0
	switch stage {
	case "ideia":
		growth, em, boost = rnd(r, 0.60, 1.50), rnd(r, -0.60, -0.20), 2.5
	case "tracao":
		growth, em = rnd(r, 0.25, 0.60), rnd(r, -0.15, 0.08)
	case "crescimento":
		growth, em = rnd(r, 0.15, 0.40), rnd(r, -0.25, 0.05)
	case "lucrativa":
		growth, em = rnd(r, 0.02, 0.10), rnd(r, 0.10, math.Max(0.12, math.Min(0.25, gm-0.08)))
	default: // apuros
		growth, em = rnd(r, -0.10, 0.10), rnd(r, -0.10, 0.06)
	}

	mgmt, moat, loyalty := rint(r, 10, 95), rint(r, 10, 95), rint(r, 10, 95)
	quality := 0.75 + 0.5*float64(mgmt+moat+loyalty)/300.0

	// o pedido vem primeiro, para caber no bolso dos Sharks; a empresa é dimensionada a partir dele
	ask := int64(math.Max(20000, math.Round(float64(capital)*rnd(r, 0.08, 0.32)/10000)*10000))
	targetEV := float64(ask)/rnd(r, 0.07, 0.28) - float64(ask)

	f := Fin{GM: gm, Growth: growth, Revenue: 1}
	f.Opex = gm - em
	unit := enterpriseValue(segment, stage, f, boost) * quality // valor por R$ 1 de receita
	f.Revenue = math.Max(20000, math.Round(targetEV/unit/1000)*1000)
	f.Opex = f.Revenue * (gm - em)
	ev := enterpriseValue(segment, stage, f, boost) * quality

	if stage == "apuros" {
		f.Debt, f.Rate = ev*rnd(r, 0.30, 0.55), rnd(r, 0.20, 0.30)
	} else {
		f.Rate = rnd(r, 0.14, 0.22)
		if r.Float64() < 0.5 {
			f.Debt = ev * rnd(r, 0.03, 0.15)
		}
	}
	if burn := -(f.Ebitda() - f.Interest()); burn > 0 {
		months := rnd(r, 5, 14)
		switch stage {
		case "apuros":
			months = rnd(r, 2, 6)
		case "ideia":
			months = rnd(r, 3, 9)
		}
		f.Cash = burn * months / 12
	} else {
		f.Cash = f.Revenue * rnd(r, 0.03, 0.12)
	}
	fair := math.Max(equityValue(segment, stage, f, boost, quality), 0.15*ev)
	runway := 99.0
	if burn := -(f.Ebitda() - f.Interest()); burn > 0 {
		runway = f.Cash / burn * 12
	}

	// o fundador
	profile := pickWeighted(r, []string{"pe_no_chao", "sonhador", "teimoso", "vendedor", "desesperado"}, []float64{30, 25, 17, 18, 10})
	if stage == "apuros" && r.Float64() < 0.55 {
		profile = "desesperado"
	}
	if profile == "desesperado" && runway > 8 {
		profile = "pe_no_chao"
	}
	var optimism, floorK, drop float64
	inflation := 1.0
	switch profile {
	case "pe_no_chao":
		optimism, floorK, drop = rnd(r, 0.95, 1.15), rnd(r, 0.90, 1.00), 0.05
	case "sonhador":
		optimism, floorK, drop = rnd(r, 1.8, 3.0), rnd(r, 0.85, 1.05), 0.10
	case "teimoso":
		optimism, floorK, drop = rnd(r, 1.3, 1.8), rnd(r, 1.00, 1.15), 0
	case "desesperado":
		optimism, floorK, drop = rnd(r, 0.9, 1.4), rnd(r, 0.60, 0.80), 0.05
	default: // vendedor: o pedido parece razoável porque os números estão inflados
		optimism, floorK, drop = rnd(r, 1.0, 1.25), rnd(r, 0.85, 1.00), 0.05
		inflation = rnd(r, 1.10, 1.30)
	}
	floor := fair * floorK
	if runway < 6 && profile != "teimoso" {
		floor *= 1 - 0.30*(6-runway)/6
	}
	shown := declared(f, inflation)
	askPre := math.Max(equityValue(segment, stage, shown, boost, quality), fair) * optimism
	askPct := clamp(math.Round(float64(ask)/(askPre+float64(ask))*200)/2, 3, 45)
	askPre = float64(ask)*100/askPct - float64(ask)
	floor = math.Min(floor, askPre*0.97)

	h := CompanyHidden{
		Profile: profile, Mgmt: mgmt, Moat: moat, Loyalty: loyalty, Concentration: rint(r, 5, 70),
		Quality: roundTo(quality, 3), Real: f, Inflation: roundTo(inflation, 3), WC: e.wc, Boost: boost,
		FairPre: int64(math.Round(fair)), FloorPre: int64(math.Round(floor)), Drop: drop,
		AcqProb: 0.015 + 0.05*float64(moat)/100,
		Mood:    map[string]float64{}, Affinity: map[string]float64{},
	}
	if r.Float64() < 0.15 {
		h.OutsideMin = int64(math.Round(math.Min(floor*rnd(r, 0.95, 1.08), askPre)))
	}
	// ponto fraco e ponto forte: os temas em que uma pergunta muda o jogo
	switch {
	case f.Debt > 0.35*f.Revenue:
		h.Weak = "caixa"
	case h.Concentration > 45:
		h.Weak = "clientes"
	case moat < 35:
		h.Weak = "protecao"
	case mgmt < 35:
		h.Weak = "time"
	}
	switch {
	case moat > 68 && h.Weak != "protecao":
		h.Strong = "protecao"
	case loyalty > 68 && h.Weak != "clientes":
		h.Strong = "clientes"
	case mgmt > 68 && h.Weak != "time":
		h.Strong = "time"
	case growth > 0.45:
		h.Strong = "vendas"
	}
	for _, p := range s.active() {
		h.Mood[p.ID] = roundTo(rnd(r, 0.95, 1.05), 3)
	}

	founder := pick(r, founders) + " " + pick(r, surnames)
	city := pick(r, cities)
	product := pick(r, d.prod)
	c := &Company{Idx: idx, Status: "pending", Hidden: h}
	c.Pub = CompanyPub{
		Name: name, Segment: segment, SegmentLabel: SegLabel(segment), Founder: founder, FounderAvatar: rint(r, 0, 7),
		City: city, Product: product, Stage: stage, StageLabel: stageLabel(stage),
		Story: fmt.Sprintf("%s, de %s, criou a %s: %s. Começou %s e hoje busca um Shark para %s.",
			founder, city, name, product, pick(r, starts), pick(r, goals)),
		AskAmount: ask, AskPercent: askPct, LogoColor: pick(r, logoColor), LogoSeed: rint(r, 1, 999999),
		Rounds: 2, Twists: []Twist{},
	}
	fillPub(c, shown)
	c.Pub.Pitch = pitchText(c, r)
	return c
}

// genCompanies sorteia as empresas da partida.
// Garante variedade: cada segmento aparece antes de repetir.
func genCompanies(s *State, r Rand) {
	n := s.Room.Settings.Companies
	s.Companies = nil
	chosen := shuffled(r, Segments)
	for len(chosen) < n {
		chosen = append(chosen, shuffled(r, Segments)...)
	}
	chosen = shuffled(r, chosen[:n])
	for i := 0; i < n; i++ {
		s.Companies = append(s.Companies, genCompany(s, i, chosen[i], s.Room.Settings.Capital, r))
	}
}

// ---------------------------------------------------------------------
// O pitch
// ---------------------------------------------------------------------

// pitchOpen e pitchClose: cada perfil de fundador tem o seu jeito de abrir e
// de fechar o pitch. É a primeira pista que o jogador recebe sobre com quem está lidando.
var pitchOpen = map[string][]string{
	"pe_no_chao":  {"Boa noite, Sharks. Trouxe os números na ponta do lápis.", "Olá, Sharks. Vou direto ao que interessa.", "Sharks, obrigado pelo tempo. Serei objetivo."},
	"sonhador":    {"Sharks, eu trouxe o futuro!", "Sharks, preparem-se: isto vai mudar o mundo.", "Olá, Sharks! Imaginem um país inteiro usando o que eu criei."},
	"teimoso":     {"Sharks, eu sei exatamente o que tenho nas mãos.", "Boa noite. Construí isto sozinho e sei quanto vale.", "Sharks, não vim pedir favor. Vim oferecer um negócio."},
	"desesperado": {"Sharks, vocês são a minha última parada.", "Boa noite, Sharks. Eu preciso muito desta chance.", "Sharks, obrigado por me receberem. De verdade."},
	"vendedor":    {"Sharks, preparem os talões de cheque!", "Sharks, vocês nunca viram números como os meus.", "Boa noite, Sharks! Hoje alguém aqui vai fazer o negócio da vida."},
}

var pitchClose = map[string][]string{
	"pe_no_chao":  {"Os números estão na ficha. Perguntem o que quiserem.", "É um pedido justo por um negócio sólido.", "Quem quer analisar comigo?"},
	"sonhador":    {"Quem vem construir essa história comigo?", "Daqui a cinco anos todos vão lembrar deste dia.", "Vamos fazer história juntos?"},
	"teimoso":     {"O preço está dado. Quem entende de negócio, entra.", "Não estou aqui para regatear.", "Quem enxergar o valor, fale agora."},
	"desesperado": {"Qualquer um de vocês faria toda a diferença.", "Estou aberto a ouvir o que vocês tiverem a dizer.", "Me ajudem a não deixar isto morrer."},
	"vendedor":    {"Essa é a chance de vocês. Quem vai ser o primeiro?", "Quem piscar, perde!", "Só tenho espaço para um Shark. Quem vai ser?"},
}

var pitchSales = map[string][]string{
	"ideia":       {"Ainda estamos começando a vender, mas o mercado é enorme.", "O produto está quase pronto e já tenho os primeiros interessados."},
	"tracao":      {"As vendas começaram e não param de subir.", "Estamos no começo, mas cada mês é melhor que o anterior."},
	"crescimento": {"Já temos uma operação de verdade e crescemos todo ano.", "O negócio provou que funciona. Agora é escala."},
	"lucrativa":   {"É uma empresa madura, que dá lucro todo mês.", "A operação se paga há anos e distribui resultado."},
	"apuros":      {"O negócio é bom, mas as dívidas estão apertando.", "Temos clientes e temos história. O que falta é fôlego."},
}

func pitchText(c *Company, r Rand) string {
	p := c.Pub
	return fmt.Sprintf("%s Meu nome é %s e esta é a %s: %s. %s Estou pedindo %s por %s%% da empresa. %s",
		say(r, pitchOpen[c.Hidden.Profile]...), p.Founder, p.Name, p.Product, say(r, pitchSales[p.Stage]...),
		Brl(p.AskAmount), pct(p.AskPercent), say(r, pitchClose[c.Hidden.Profile]...))
}
