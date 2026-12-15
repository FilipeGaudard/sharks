package game

import (
	"fmt"
	"math"
	"strings"
)

// Segments são os seis segmentos de empresa e de especialidade.
var Segments = []string{"varejo", "tecnologia", "alimentacao", "imobiliario", "moda", "financas"}

func validSegment(s string) bool {
	for _, x := range Segments {
		if x == s {
			return true
		}
	}
	return false
}

func SegLabel(s string) string {
	switch s {
	case "varejo":
		return "Varejo"
	case "tecnologia":
		return "Tecnologia"
	case "alimentacao":
		return "Alimentação"
	case "imobiliario":
		return "Imobiliário"
	case "moda":
		return "Moda"
	case "financas":
		return "Finanças"
	}
	return s
}

type segData struct {
	pre, suf, prod []string
	custLo, custHi int
}

var segInfo = map[string]segData{
	"varejo": {
		pre:    []string{"Mega", "Super", "Clube", "Rede", "Mercado", "Empório", "Loja", "Casa", "Ponto", "Bazar"},
		suf:    []string{"Bairro", "Já", "Total", "Fácil", "Popular", "Express", "do Povo", "Center", "Mais", "Brasil"},
		prod:   []string{"mercadinho autônomo em condomínios", "loja de utilidades com entrega em 1 hora", "rede de minimercados de bairro", "marketplace de produtos usados", "máquina de venda automática de itens de farmácia", "loja de pet shop com assinatura de ração"},
		custLo: 800, custHi: 40000,
	},
	"tecnologia": {
		pre:    []string{"Byte", "Nuvem", "Pixel", "Quantum", "Code", "Data", "Robo", "Neo", "Giga", "Logic"},
		suf:    []string{"Lab", "Hub", "Flow", "Soft", "IA", "Stack", "Mind", "Sync", "Tech", "Ware"},
		prod:   []string{"app que agenda consultas médicas", "IA que corrige redações do ENEM", "plataforma de gestão para salões de beleza", "software de controle de frota", "robô de atendimento via WhatsApp", "sistema de ponto eletrônico por reconhecimento facial"},
		custLo: 50, custHi: 120000,
	},
	"alimentacao": {
		pre:    []string{"Sabor", "Grão", "Fit", "Brasa", "Tempero", "Doce", "Horta", "Café", "Forno", "Raiz"},
		suf:    []string{"da Vó", "Natural", "Burger", "Bowl", "Gourmet", "Express", "Mineiro", "Delivery", "& Cia", "do Sertão"},
		prod:   []string{"hambúrguer artesanal em food truck", "marmitas saudáveis por assinatura", "sorvete de frutas do cerrado", "café especial em cápsulas", "pão de queijo congelado gourmet", "cerveja artesanal sem glúten"},
		custLo: 500, custHi: 60000,
	},
	"imobiliario": {
		pre:    []string{"Casa", "Lar", "Teto", "Vila", "Prédio", "Chave", "Morar", "Terra", "Bloco", "Quadra"},
		suf:    []string{"Prime", "Smart", "Fácil", "Urbano", "Já", "Invest", "Office", "Club", "Moderno", "Lofts"},
		prod:   []string{"coliving para estudantes", "plataforma de aluguel sem fiador", "construtora de casas modulares", "gestão de imóveis para temporada", "escritórios compartilhados no interior", "reforma de apartamentos por assinatura"},
		custLo: 30, custHi: 8000,
	},
	"moda": {
		pre:    []string{"Estilo", "Trama", "Fio", "Look", "Moda", "Agulha", "Vibe", "Ponto", "Corte", "Tecido"},
		suf:    []string{"Urbano", "Brasil", "Eco", "Street", "Chic", "Atelier", "Fit", "Retrô", "Tropical", "Lab"},
		prod:   []string{"tênis feitos de garrafa PET", "aluguel de roupas de festa", "moda plus size sob medida", "camisetas com estampas da cultura nordestina", "brechó online com curadoria", "biquínis de tecido reciclado"},
		custLo: 300, custHi: 50000,
	},
	"financas": {
		pre:    []string{"Cofre", "Moeda", "Crédito", "Banco", "Conta", "Pix", "Cash", "Grana", "Lucro", "Poupa"},
		suf:    []string{"Fácil", "Seguro", "Digital", "Jovem", "Pay", "Bank", "Mais", "Livre", "Já", "Certo"},
		prod:   []string{"cartão pré-pago para adolescentes", "crédito para pequenos agricultores", "app de controle de gastos para casais", "maquininha de cartão para ambulantes", "seguro de celular por assinatura", "consórcio digital para motos"},
		custLo: 200, custHi: 90000,
	},
}

var (
	founders  = []string{"Ana", "Bruno", "Carla", "Diego", "Elisa", "Fábio", "Gabi", "Heitor", "Iara", "João", "Karina", "Lucas", "Marina", "Nando", "Olívia", "Paulo", "Rafa", "Sofia", "Tiago", "Vivi", "Wesley", "Yasmin", "Zeca", "Lia"}
	surnames  = []string{"Souza", "Lima", "Ferreira", "Rocha", "Alves", "Martins", "Barbosa", "Ribeiro", "Costa", "Nunes", "Teixeira", "Moura", "Pires", "Campos", "Duarte"}
	cities    = []string{"São Paulo", "Recife", "Curitiba", "Belo Horizonte", "Salvador", "Porto Alegre", "Manaus", "Fortaleza", "Goiânia", "Florianópolis", "Belém", "Campinas", "Natal", "Vitória", "Cuiabá"}
	starts    = []string{"na garagem de casa", "com a rescisão do antigo emprego", "vendendo para os vizinhos", "depois de uma viagem ao exterior", "com um empréstimo da família", "numa feira universitária", "durante a pandemia", "com R$ 500 e muita coragem"}
	goals     = []string{"expandir para outros estados", "contratar um time de vendas", "montar uma fábrica própria", "investir pesado em marketing", "ganhar escala nacional", "abrir novas unidades", "lançar um aplicativo próprio", "exportar para a América Latina"}
	risksAll  = []string{"Dependência de um único fornecedor", "Margens apertadas", "Concorrência de grandes redes", "Regulação do setor", "Sazonalidade nas vendas", "Fundador centraliza tudo", "Inadimplência de clientes", "Produto fácil de copiar", "Custo alto para conquistar clientes", "Alta rotatividade da equipe", "Câmbio afeta os custos", "Dívida bancária cara"}
	logoColor = []string{"#2bd97c", "#f5c542", "#3aa0ff", "#ff5d73", "#b06bff", "#ff9f43", "#23d5d5", "#e8e8e8"}
)

func genCompany(s *State, idx int, segment string, capital int64, r Rand) *Company {
	d, ok := segInfo[segment]
	if !ok {
		d = segInfo["financas"]
	}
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

	mgmt, fin, grow := rint(r, 15, 95), rint(r, 10, 95), rint(r, 10, 98)
	risk, comp := rint(r, 5, 90), rint(r, 5, 95)
	q := float64(mgmt+fin+grow+(100-risk)+(100-comp)) / 5.0
	fair := roundTo(clamp(0.40+q/100.0*1.15+rnd(r, -0.18, 0.18), 0.25, 1.9), 3)
	flex := roundTo(rnd(r, 0.70, 0.95), 3)
	acq := rint(r, 0, 60)

	ask := int64(math.Round(float64(capital)*rnd(r, 0.12, 0.42)/10000) * 10000)
	askPct := rint(r, 5, 35)
	va := float64(ask) * 100.0 / float64(askPct)
	revenue := int64(math.Round(va*rnd(r, 0.010, 0.035)/100) * 100)
	margin := clamp(float64(fin-40)/260.0+rnd(r, -0.06, 0.06), -0.25, 0.35)
	profit := int64(math.Round(float64(revenue)*margin/100) * 100)
	growthPct := int(clamp(math.Round(float64(grow)/6.0+rnd(r, -4, 4)), 0, 30))
	debt := int64(math.Round(float64(revenue)*rnd(r, 0, 7)*(1-float64(fin)/120.0)/1000) * 1000)
	customers := rint(r, d.custLo, d.custHi)
	mpScore := float64(grow) + rnd(r, -20, 20)
	mp := "Gigante"
	switch {
	case mpScore < 35:
		mp = "Baixo"
	case mpScore < 60:
		mp = "Médio"
	case mpScore < 82:
		mp = "Alto"
	}
	founder := pick(r, founders) + " " + pick(r, surnames)
	city := pick(r, cities)
	product := pick(r, d.prod)
	r1 := pick(r, risksAll)
	r2 := pick(r, risksAll)
	for r2 == r1 {
		r2 = pick(r, risksAll)
	}
	story := fmt.Sprintf("%s, de %s, criou a %s: %s. Começou %s e hoje busca um Shark para %s.",
		founder, city, name, product, pick(r, starts), pick(r, goals))

	return &Company{
		Idx: idx, Status: "pending",
		Pub: CompanyPub{
			Name: name, Segment: segment, SegmentLabel: SegLabel(segment), Founder: founder, FounderAvatar: rint(r, 0, 7),
			City: city, Product: product, Story: story, Revenue: revenue, Profit: profit, Customers: customers,
			Growth: growthPct, Debt: debt, Risks: []string{r1, r2}, MarketPotential: mp, AskAmount: ask, AskPercent: askPct,
			Valuation: int64(math.Round(va)), LogoColor: pick(r, logoColor), LogoSeed: rint(r, 1, 999999),
		},
		Hidden: CompanyHidden{Mgmt: mgmt, Fin: fin, Grow: grow, Risk: risk, Comp: comp, Quality: roundTo(q, 1), Fair: fair, Flex: flex, Acq: acq},
	}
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
// Perguntas
// ---------------------------------------------------------------------

var questionKeys = []string{"margem", "divida", "concorrencia", "gestao", "crescimento", "risco", "clientes", "valuation", "uso", "patente", "equipe", "saida"}

func QuestionText(k string) string {
	switch k {
	case "margem":
		return "Qual é a sua margem de lucro de verdade?"
	case "divida":
		return "Como vocês vão pagar essas dívidas?"
	case "concorrencia":
		return "Quem são seus concorrentes e por que você ganha deles?"
	case "gestao":
		return "Quem toca o dia a dia da empresa?"
	case "crescimento":
		return "Esse crescimento é sustentável?"
	case "risco":
		return "Qual é o maior risco do seu negócio?"
	case "clientes":
		return "Seus clientes voltam a comprar?"
	case "valuation":
		return "Por que sua empresa vale tudo isso?"
	case "uso":
		return "O que exatamente você vai fazer com o dinheiro?"
	case "patente":
		return "Vocês têm algo que ninguém consegue copiar?"
	case "equipe":
		return "Como é a sua equipe hoje?"
	case "saida":
		return "Alguém já quis comprar a sua empresa?"
	}
	return k
}

func tier3(v float64, good, mid, bad string) string {
	switch {
	case v >= 66:
		return good
	case v >= 38:
		return mid
	}
	return bad
}

// questionAnswer é a única função que transforma atributos escondidos em texto público.
func questionAnswer(c *Company, k string, r Rand) string {
	h, p := c.Hidden, c.Pub
	switch k {
	case "margem":
		mg := 0.0
		if p.Revenue > 0 {
			mg = math.Round(float64(p.Profit) * 100 / float64(p.Revenue))
		}
		return fmt.Sprintf("Hoje a margem está em %d%%. ", int(mg)) + tier3(float64(h.Fin),
			"E os custos estão sob controle: negociamos bem com fornecedores.",
			"Dá para melhorar, mas ainda pagamos caro em alguns insumos.",
			"Confesso que alguns meses fecham no vermelho... os custos fogem do controle.")
	case "divida":
		return tier3(float64(h.Fin),
			"A dívida é pequena e já está renegociada com juros baixos. Caixa saudável.",
			"Temos parcelas em dia, mas a dívida consome parte do caixa todo mês.",
			"Sendo honesto... parte do investimento iria para apagar incêndio com o banco.")
	case "concorrencia":
		return tier3(float64(100-h.Comp),
			"Quase não temos concorrentes diretos. Chegamos primeiro nesse nicho.",
			"Tem concorrência, sim, mas nosso atendimento faz a diferença.",
			"Os grandes do mercado estão de olho e já lançaram algo parecido...")
	case "gestao":
		return tier3(float64(h.Mgmt),
			"Temos um time de gestão experiente, com metas e indicadores semanais.",
			"Eu e meu sócio dividimos tudo. Funciona, mas falta processo.",
			"Sou eu que faço tudo: vendas, financeiro, entrega... não sobra tempo.")
	case "crescimento":
		return tier3(float64(h.Grow),
			"Sim! A demanda está reprimida, temos fila de espera de clientes.",
			"Crescemos bem, mas parte veio de uma promoção que não vai se repetir.",
			"O crescimento recente foi pontual. O mercado está meio saturado.")
	case "risco":
		return tier3(float64(100-h.Risk),
			"O risco é baixo: operação simples, vários fornecedores, contratos longos.",
			"Nosso risco é: "+strings.ToLower(p.Risks[0])+". Estamos trabalhando nisso.",
			"Se algo der errado com "+strings.ToLower(p.Risks[1])+", a operação para.")
	case "clientes":
		return tier3(float64(h.Mgmt+h.Grow)/2,
			"Muito! Mais de 70% dos clientes compram de novo todo mês.",
			"Cerca de metade volta. Estamos criando um programa de fidelidade.",
			"A recompra ainda é baixa, a maioria compra uma vez só.")
	case "valuation":
		if h.Flex < 0.8 {
			return "Esse valor é uma referência. Estou aberto a negociar se o Shark certo aparecer."
		}
		return "Fiz as contas com um consultor. Não vou entregar minha empresa barato."
	case "uso":
		return tier3(float64(h.Mgmt+h.Grow)/2,
			"Tenho um plano detalhado: 40% em marketing, 30% em produção e 30% em equipe.",
			"Quero investir em marketing e ver o que funciona.",
			"Ainda estou pensando... primeiro preciso pagar umas contas atrasadas.")
	case "patente":
		return tier3(float64(100-h.Comp),
			"Temos patente registrada e uma marca forte. Copiar não é fácil.",
			"Nosso segredo é o processo, mas não temos patente ainda.",
			"Não temos nada protegido. Qualquer um pode fazer igual.")
	case "equipe":
		return tier3(float64(h.Mgmt),
			fmt.Sprintf("Somos %d pessoas, com baixa rotatividade e muito engajadas.", rint(r, 18, 60)),
			fmt.Sprintf("Somos %d pessoas. Contratar gente boa está difícil.", rint(r, 6, 20)),
			fmt.Sprintf("Somos %d pessoas, mas metade entrou este mês.", rint(r, 2, 8)))
	case "saida":
		if h.Acq >= 35 {
			return "Sim, uma empresa grande do setor já sondou a gente. Recusamos... por enquanto."
		}
		return "Ainda não. Nosso foco é crescer primeiro."
	}
	return "Boa pergunta, Shark!"
}
