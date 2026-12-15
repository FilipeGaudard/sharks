package game

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// ---------------------------------------------------------------------
// Perguntas: revelam um dado, mexem na afinidade de quem perguntou e podem
// causar uma reviravolta que muda o resto da rodada.
// ---------------------------------------------------------------------

var Themes = []string{"vendas", "custos", "clientes", "caixa", "protecao", "time", "uso", "socios", "preco"}
var Tones = []string{"acolhedor", "pressao", "pratico", "neutro"}

func ThemeLabel(t string) string {
	switch t {
	case "vendas":
		return "Vendas"
	case "custos":
		return "Custos"
	case "clientes":
		return "Clientes"
	case "caixa":
		return "Caixa e dívida"
	case "protecao":
		return "Proteção"
	case "time":
		return "Time"
	case "uso":
		return "Uso do dinheiro"
	case "socios":
		return "Sócios"
	case "preco":
		return "Preço"
	}
	return t
}

func themeQuestion(theme, tone string) string {
	q := map[string]string{
		"vendas":   "Como estão as vendas?",
		"custos":   "Quanto custa fazer o que você vende?",
		"clientes": "Quem compra de você, e eles voltam?",
		"caixa":    "Como está o caixa e a dívida?",
		"protecao": "O que impede alguém de copiar você?",
		"time":     "Quem toca o negócio no dia a dia?",
		"uso":      "O que você vai fazer com o dinheiro?",
		"socios":   "Quem mais é sócio ou está de olho na empresa?",
		"preco":    "Por que a empresa vale o que você pede?",
	}[theme]
	switch tone {
	case "acolhedor":
		return "Fica à vontade. " + q
	case "pressao":
		return "Sem rodeio. " + q
	case "pratico":
		return "Na prática: " + q
	}
	return q
}

// styleTone é o tom que cada estilo usa sem pagar a mais.
func styleTone(style string) string {
	switch style {
	case "mentor":
		return "acolhedor"
	case "duro":
		return "pressao"
	case "pratico":
		return "pratico"
	}
	return "neutro"
}

// QuestionCost: 1 ficha; meia para o Investidor silencioso; mais meia por usar o tom de outro estilo.
func QuestionCost(p *Player, tone string) float64 {
	cost := 1.0
	if p.Style == "silencioso" {
		cost = 0.5
	}
	if tone != "neutro" && tone != styleTone(p.Style) {
		cost += 0.5
	}
	return cost
}

// toneFit: quanto cada tom agrada a cada perfil de fundador.
var toneFit = map[string]map[string]float64{
	"acolhedor": {"pe_no_chao": 0.01, "sonhador": 0.03, "teimoso": 0.01, "desesperado": 0.03, "vendedor": 0.02},
	"pressao":   {"pe_no_chao": 0.02, "sonhador": -0.03, "teimoso": -0.03, "desesperado": -0.01, "vendedor": -0.02},
	"pratico":   {"pe_no_chao": 0.02, "sonhador": 0.01, "teimoso": -0.02, "desesperado": 0.03, "vendedor": -0.01},
	"neutro":    {"teimoso": 0.01},
}

// tierOf classifica um atributo de 0 a 100: 0 = bom, 1 = médio, 2 = ruim.
func tierOf(v int) int {
	switch {
	case v >= 66:
		return 0
	case v >= 38:
		return 1
	}
	return 2
}

// say escolhe ao acaso uma das formas de dizer a mesma coisa.
func say(r Rand, options ...string) string { return options[rint(r, 0, len(options)-1)] }

// reactions: a pista de afinidade. O texto mostra como o fundador se sente
// em relação a quem perguntou, sem dizer o número.
var reactions = map[string][]string{
	"alta": {
		"Que bom que foi você quem perguntou, %s. ",
		"%s, eu acompanho o seu trabalho faz tempo. ",
		"Ótima pergunta, %s. Adoraria ter você comigo nessa. ",
		"%s, era com você que eu queria falar. ",
		"(sorri) %s, você foi direto ao ponto. ",
		"Fico feliz de responder isso para você, %s. ",
	},
	"neutra": {"", "", "", "Certo. ", "Vamos lá. ", "Claro. "},
	"baixa": {
		"Como eu já disse no pitch... ",
		"(olha para os outros Sharks) ",
		"Vou ser breve. ",
		"(suspira) ",
		"Não sei aonde você quer chegar, mas tudo bem. ",
		"(cruza os braços) ",
	},
}

func affinityLevel(a float64) string {
	switch {
	case a > 1.04:
		return "alta"
	case a < 0.96:
		return "baixa"
	}
	return "neutra"
}

// answerText monta a resposta com números. f são os números que o fundador
// mostra: inflados, se ele for Vendedor e ainda não tiver sido desmascarado.
// Cada resposta tem várias redações, para o jogador ler o conteúdo em vez de decorar a frase.
func answerText(c *Company, f Fin, theme, tone string, r Rand) string {
	h := c.Hidden
	var a, extra string
	switch theme {
	case "vendas":
		rev, g := Brl(int64(f.Revenue)), int(math.Round(f.Growth*100))
		a = say(r,
			fmt.Sprintf("Vendemos %s nos últimos 12 meses, crescendo %d%% ao ano.", rev, g),
			fmt.Sprintf("Fechamos o último ano com %s em vendas. O ritmo é de %d%% ao ano.", rev, g),
			fmt.Sprintf("Foram %s de receita em 12 meses, %d%% acima do ano anterior.", rev, g))
		extra = [][]string{
			{" E a fila de pedidos só aumenta.", " Tem cliente esperando a gente dar conta."},
			{" O ritmo deve se manter.", " Não vejo motivo para isso mudar tão cedo."},
			{" Parte desse crescimento veio de uma promoção.", " Confesso que um bom pedaço veio de um mês atípico."},
		}[tierOf(int(h.Quality*80-20))][rint(r, 0, 1)]
	case "custos":
		cost, gm := int(math.Round((1-f.GM)*100)), int(math.Round(f.GM*100))
		a = say(r,
			fmt.Sprintf("De cada R$ 100 que vendemos, R$ %d são custo do produto. Sobram %d%% de margem bruta.", cost, gm),
			fmt.Sprintf("O produto custa R$ %d para cada R$ 100 de venda. Fico com %d%% antes das despesas.", cost, gm),
			fmt.Sprintf("Minha margem bruta é de %d%%: R$ %d de cada R$ 100 vão para fazer o que eu vendo.", gm, cost))
		extra = say(r,
			fmt.Sprintf(" As despesas fixas somam %s por ano.", Brl(int64(f.Opex))),
			fmt.Sprintf(" Fora isso, gasto %s por ano com equipe, aluguel e marketing.", Brl(int64(f.Opex))))
	case "clientes":
		a = say(r,
			fmt.Sprintf("Nosso maior cliente responde por %d%% da receita. ", h.Concentration),
			fmt.Sprintf("O cliente que mais compra representa %d%% das vendas. ", h.Concentration),
			fmt.Sprintf("Hoje %d%% do que vendo vai para um cliente só. ", h.Concentration)) +
			[][]string{
				{"Mais de 70% dos clientes compram de novo.", "Quem compra uma vez quase sempre volta.", "A recompra é o nosso forte: a maioria vira freguês."},
				{"Cerca de metade volta a comprar.", "Uns voltam, outros não: fica meio a meio.", "A recompra é razoável, perto de 50%."},
				{"A maioria compra uma vez só.", "Ainda não conseguimos fazer o cliente voltar.", "A recompra é baixa, estou trabalhando nisso."},
			}[tierOf(h.Loyalty)][rint(r, 0, 2)]
		extra = [][]string{
			{" Quase não gastamos para trazer cliente novo.", " O boca a boca faz o trabalho do marketing."},
			{" Conquistar cliente novo custa razoável.", " Cada cliente novo me custa um anúncio ou dois."},
			{" Conquistar cada cliente está caro.", " Pago caro por cada cliente que chega."},
		}[tierOf(h.Loyalty)][rint(r, 0, 1)]
	case "caixa":
		cash := Brl(int64(f.Cash))
		if burn := -(f.Ebitda() - f.Interest()); burn > 0 {
			months := int(math.Round(f.Cash / burn * 12))
			a = say(r,
				fmt.Sprintf("Temos %s em caixa, o que dá para uns %d meses.", cash, months),
				fmt.Sprintf("O caixa é de %s. No ritmo de hoje, aguento %d meses.", cash, months),
				fmt.Sprintf("Tenho %s no banco. São %d meses de fôlego.", cash, months))
		} else {
			a = say(r,
				fmt.Sprintf("Temos %s em caixa e a operação se paga.", cash),
				fmt.Sprintf("O caixa é de %s e todo mês sobra um pouco.", cash),
				fmt.Sprintf("Tenho %s no banco e não queimo dinheiro.", cash))
		}
		if f.Debt > 0 {
			debt, rate := Brl(int64(f.Debt)), int(math.Round(f.Rate*100))
			a += say(r,
				fmt.Sprintf(" Devemos %s, a %d%% ao ano.", debt, rate),
				fmt.Sprintf(" A dívida é de %s, com juros de %d%% ao ano.", debt, rate))
			extra = say(r, " A dívida vence em parcelas ao longo de três anos.", " O banco já aceitou alongar o prazo uma vez.")
		} else {
			a += say(r, " Não temos dívida.", " Não devo nada a ninguém.")
			extra = say(r, " Nunca precisamos de banco.", " Tudo foi construído com dinheiro próprio.")
		}
	case "protecao":
		a = [][]string{
			{"Temos patente registrada e uma marca forte. Copiar não é fácil.", "A fórmula é patenteada e o contrato com o fornecedor é exclusivo.", "Levei três anos para desenvolver isso. Ninguém chega aqui em menos tempo."},
			{"Nosso segredo é o processo, mas ainda não há patente.", "A marca está registrada; o produto em si, não.", "Dá para copiar, mas daria trabalho."},
			{"Não temos nada protegido. Qualquer um pode fazer igual.", "Sendo sincero, um concorrente com dinheiro copia em seis meses.", "A proteção é chegar primeiro. Só isso."},
		}[tierOf(h.Moat)][rint(r, 0, 2)]
		extra = [][]string{
			{" E os clientes já conhecem a gente pelo nome.", " Recusei duas propostas de licenciamento."},
			{" Estamos registrando a patente.", " O advogado disse que a patente sai em um ano."},
			{"", " Mas ninguém atende como a gente."},
		}[tierOf(h.Moat)][rint(r, 0, 1)]
	case "time":
		a = [][]string{
			{"Temos um time de gestão experiente, com metas e indicadores semanais.", "Meu diretor financeiro veio de uma multinacional. A casa está em ordem.", "Somos três sócios, cada um dono de uma área, e todo mundo entrega."},
			{"Eu e meu sócio dividimos tudo. Funciona, mas falta processo.", "O time é bom, só que ainda depende muito de mim.", "Tenho gente boa na operação. No financeiro, ainda improviso."},
			{"Sou eu que faço tudo: vendas, financeiro e entrega.", "Na prática, a empresa sou eu e dois ajudantes.", "Se eu ficar doente uma semana, a empresa para."},
		}[tierOf(h.Mgmt)][rint(r, 0, 2)]
		extra = [][]string{
			{" Ninguém saiu da empresa no último ano.", " As pessoas pedem para trabalhar com a gente."},
			{" Contratar gente boa está difícil.", " Perdi dois bons funcionários para concorrentes."},
			{" Metade da equipe entrou este mês.", " Não consigo segurar ninguém por mais de seis meses."},
		}[tierOf(h.Mgmt)][rint(r, 0, 1)]
	case "uso":
		switch c.Pub.Stage {
		case "apuros":
			a = say(r, "Sendo honesto: boa parte vai para acertar a dívida e respirar.", "Primeiro pago o banco. O que sobrar vai para vender mais.")
		case "ideia":
			a = say(r, "Vai para terminar o produto e fazer as primeiras vendas.", "Metade termina o protótipo, metade paga os primeiros clientes-piloto.")
		case "lucrativa":
			a = say(r, "Vai para abrir novas praças. A operação atual já se paga.", "É dinheiro para crescer: novas unidades e mais estoque.")
		default:
			a = say(r, "Metade em marketing, um terço em estoque e produção, o resto em equipe.", "Vou contratar vendedores e dobrar o estoque.", "A maior parte vai para anúncio, que é o que traz cliente hoje.")
		}
		extra = [][]string{
			{" Tenho o plano mês a mês.", " Posso mostrar a planilha agora."},
			{" O plano ainda é um rascunho.", " Tenho as linhas gerais, falta detalhar."},
			{" Vou descobrindo no caminho.", " Planilha eu não tenho, mas tenho faro."},
		}[tierOf(h.Mgmt)][rint(r, 0, 1)]
	case "socios":
		if h.OutsideMin > 0 {
			a = say(r, "Sou dono de 100%, mas já recebi uma proposta de um fundo.", "Ninguém é sócio ainda. Só que tem um investidor esperando minha resposta.", "A empresa é toda minha. E não são só vocês que estão interessados.")
		} else {
			a = say(r, "Sou dono de 100%. Ninguém de fora fez proposta ainda.", "A empresa é toda minha, e vocês são os primeiros com quem eu converso.", "Não tenho sócio nem outra proposta na mesa.")
		}
	case "preco":
		a = map[string][]string{
			"pe_no_chao":  {"Fiz a conta pelos múltiplos do setor. Tenho pouca gordura para queimar.", "Comparei com empresas parecidas. O número é esse, com uma pequena margem.", "Não chutei: é o que o mercado paga por um negócio como o meu."},
			"sonhador":    {"Esse valor mostra aonde vamos chegar. Mas estou aqui para ouvir.", "Em cinco anos isso vai valer dez vezes mais. Hoje... podemos conversar.", "Eu vejo uma empresa gigante. Se vocês virem também, a gente se acerta."},
			"teimoso":     {"O preço é esse. Eu sei o que construí.", "Não vim aqui para dar desconto.", "Quem acha caro não entendeu o negócio."},
			"desesperado": {"Preciso fechar hoje. Faço o que for razoável.", "O número é um ponto de partida. Eu preciso desse dinheiro.", "Me façam uma proposta. Eu escuto qualquer uma."},
			"vendedor":    {"Com esses números, está até barato!", "É a oportunidade da temporada, e vocês sabem disso.", "Quem entrar agora vai agradecer depois. Olhem o crescimento!"},
		}[h.Profile][rint(r, 0, 2)]
	}
	switch tone {
	case "acolhedor":
		a += extra // o fundador se abre e conta um pouco mais
	case "pratico":
		a += " " + map[string][]string{
			"ideia":       {"No dia seguinte ao aporte, contrato o desenvolvedor que falta.", "Com o dinheiro na conta, lanço a primeira versão em 60 dias."},
			"tracao":      {"No dia seguinte ao aporte, dobro a verba de anúncio que já dá retorno.", "Com o dinheiro na conta, contrato dois vendedores na mesma semana."},
			"crescimento": {"No dia seguinte ao aporte, abro a segunda operação.", "Com o dinheiro na conta, entro em mais três cidades até o fim do ano."},
			"lucrativa":   {"No dia seguinte ao aporte, assino o ponto da nova unidade.", "Com o dinheiro na conta, compro a máquina que dobra a produção."},
			"apuros":      {"No dia seguinte ao aporte, renegocio a dívida com o banco.", "Com o dinheiro na conta, pago os fornecedores atrasados e volto a comprar."},
		}[c.Pub.Stage][rint(r, 0, 1)]
	}
	return a
}

// answerSignal diz se a resposta de um tema traz boa ou má notícia sobre a empresa.
// Só os temas que falam de qualidade (clientes, proteção e time) têm sinal.
func answerSignal(c *Company, theme string) int {
	v := 0
	switch theme {
	case "clientes":
		v = c.Hidden.Loyalty
	case "protecao":
		v = c.Hidden.Moat
	case "time":
		v = c.Hidden.Mgmt
	default:
		return 0
	}
	return 1 - tierOf(v)
}

// shownFin são os números que o fundador apresenta agora.
func shownFin(c *Company) Fin {
	if c.Pub.Unmasked {
		return c.Hidden.Real
	}
	return declared(c.Hidden.Real, c.Hidden.Inflation)
}

func (s *State) questionsBy(idx int, playerID string) int {
	n := 0
	for _, q := range s.Questions {
		if q.CompanyIdx == idx && q.PlayerID == playerID {
			n++
		}
	}
	return n
}

func (s *State) themeAsked(idx int, theme string) bool {
	for _, q := range s.Questions {
		if q.CompanyIdx == idx && q.Theme == theme {
			return true
		}
	}
	return false
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// AskQuestion é a ação do jogador.
func AskQuestion(s *State, me *Player, theme, tone string, now time.Time, r Rand) error {
	if s.Room.Status != StQuestions {
		return fail("wrong_phase", "Não é hora de perguntas.")
	}
	if !contains(Themes, theme) || !contains(Tones, tone) {
		return fail("invalid_input", "Pergunta inválida.")
	}
	c := s.current()
	if contains(s.Room.Game.Passed, me.ID) {
		return fail("wrong_phase", "Você já encerrou suas perguntas para esta empresa.")
	}
	if s.questionsBy(c.Idx, me.ID) >= 3 {
		return fail("no_tokens", "São no máximo 3 perguntas por empresa.")
	}
	if s.themeAsked(c.Idx, theme) {
		return fail("topic_asked", "Esse tema já foi perguntado para esta empresa.")
	}
	if cost := QuestionCost(me, tone); me.Tokens < cost {
		return fail("no_tokens", "Fichas de pergunta insuficientes.")
	}
	s.ask(c, me, theme, tone, now, r)
	return nil
}

// ask registra a pergunta, a resposta e as consequências.
func (s *State) ask(c *Company, who *Player, theme, tone string, now time.Time, r Rand) {
	h := &c.Hidden
	who.Tokens -= QuestionCost(who, tone)

	// o tom mexe na afinidade de quem perguntou
	fit := toneFit[tone][h.Profile]
	before := s.personalAffinity(c, who)
	h.Affinity[who.ID] = roundTo(h.Affinity[who.ID]+fit, 3)
	if tone == "pressao" {
		h.Pressure++
	}

	twist := s.twistFor(c, who, theme, tone, fit, r)
	// a máscara cai antes da resposta: o fundador responde com os números de verdade
	if twist == "mascara" {
		c.Pub.Unmasked = true
		fillPub(c, h.Real)
	}
	level := affinityLevel(s.personalAffinity(c, who))
	if before < 0.96 && level == "neutra" {
		level = "baixa" // uma pergunta gentil não apaga a antipatia de uma vez
	}
	lines := reactions[level]
	answer := fmt.Sprintf(lines[rint(r, 0, len(lines)-1)]+"%s", answerArgs(level, who.Nickname, answerText(c, shownFin(c), theme, tone, r))...)

	q := &Question{CompanyIdx: c.Idx, PlayerID: who.ID, Seq: len(s.Questions), Theme: theme, Tone: tone,
		Answer: strings.TrimSpace(answer), Level: level, Signal: answerSignal(c, theme), Twist: twist, AskedAt: now}
	s.Questions = append(s.Questions, q)
	s.log(now, "question", "❓ %s: \"%s\"", who.Nickname, themeQuestion(theme, tone))
	s.log(now, "answer", "💬 %s: \"%s\"", c.Pub.Founder, q.Answer)
	if twist != "" {
		s.applyTwist(c, who, twist, now)
	}
}

// answerArgs: só a reação de afinidade alta cita o nome do Shark.
func answerArgs(level, nick, text string) []any {
	if level == "alta" {
		return []any{nick, text}
	}
	return []any{text}
}

// twistFor decide se a pergunta causa uma reviravolta. No máximo duas por empresa.
func (s *State) twistFor(c *Company, who *Player, theme, tone string, fit float64, r Rand) string {
	h := &c.Hidden
	if len(c.Pub.Twists) >= 2 {
		return ""
	}
	has := func(kind string) bool {
		for _, t := range c.Pub.Twists {
			if t.Kind == kind {
				return true
			}
		}
		return false
	}
	switch {
	case tone == "pressao" && (theme == "vendas" || theme == "custos") && h.Inflation > 1 && !c.Pub.Unmasked && r.Float64() < 0.75:
		return "mascara"
	case tone == "pressao" && theme == "preco" && (h.Profile == "sonhador" || h.Profile == "teimoso") && !contains(h.Offended, who.ID):
		return "ofendido"
	case tone == "pressao" && !h.Closed && (h.Pressure >= 3 || (h.Profile == "teimoso" && h.Affinity[who.ID] <= -0.05)):
		return "chega"
	case theme == "socios" && h.OutsideMin > 0 && !has("proposta"):
		return "proposta"
	case tone == "pressao" && theme == h.Weak && !has("abalado"):
		return "abalado"
	case theme == h.Strong && !has("brilhou") && !has("abalado"):
		return "brilhou"
	case fit >= 0.02 && !h.Exclusive && s.personalAffinity(c, who) >= 1.05 && r.Float64() < 0.6:
		return "ouvir"
	}
	return ""
}

func (s *State) applyTwist(c *Company, who *Player, kind string, now time.Time) {
	h := &c.Hidden
	text := ""
	switch kind {
	case "mascara":
		h.FloorPre = int64(float64(h.FloorPre) * 0.85)
		who.Reputation = clamp(who.Reputation+0.5, 1, 5)
		text = fmt.Sprintf("🎭 A máscara caiu! %s pressionou e os números reais apareceram. A ficha foi corrigida.", who.Nickname)
	case "ofendido":
		h.Offended = append(h.Offended, who.ID)
		text = fmt.Sprintf("💔 %s se ofendeu com %s e não quer negócio com esse Shark.", c.Pub.Founder, who.Nickname)
	case "chega":
		h.Closed = true
		text = fmt.Sprintf("🚪 \"Chega de perguntas!\" %s encerrou a rodada.", c.Pub.Founder)
	case "proposta":
		c.Pub.MinValuation = h.OutsideMin
		c.Pub.Rounds = 1
		text = fmt.Sprintf("📨 Há outra proposta na mesa: %s não aceita menos que %s de valuation. A negociação terá uma rodada só.", c.Pub.Founder, Brl(h.OutsideMin))
	case "abalado":
		h.FloorPre = int64(float64(h.FloorPre) * 0.95)
		if c.Pub.MinValuation == 0 && c.Pub.Rounds > 1 {
			c.Pub.Rounds--
		}
		text = fmt.Sprintf("😰 A pergunta de %s abalou %s. A negociação perde uma rodada.", who.Nickname, c.Pub.Founder)
	case "brilhou":
		h.FloorPre = int64(math.Min(float64(h.FloorPre)*1.05, float64(c.Pub.PreMoney)*0.97))
		if c.Pub.MinValuation == 0 && c.Pub.Rounds < 3 {
			c.Pub.Rounds++
		}
		text = fmt.Sprintf("🌟 %s brilhou no palco! Vem aí uma rodada extra de guerra de ofertas.", c.Pub.Founder)
	case "ouvir":
		h.Exclusive = true
		s.Room.Game.ExclusiveID = who.ID
		text = fmt.Sprintf("🤝 \"%s, quero ouvir você primeiro.\" Esse Shark fará uma oferta exclusiva antes da negociação.", who.Nickname)
	}
	c.Pub.Twists = append(c.Pub.Twists, Twist{Kind: kind, Text: text, PlayerID: who.ID})
	s.log(now, "twist", "%s", text)
}

// PassQuestions: o jogador não quer mais perguntar para esta empresa.
func PassQuestions(s *State, me *Player) error {
	if s.Room.Status != StQuestions {
		return fail("wrong_phase", "Não é hora de perguntas.")
	}
	if !contains(s.Room.Game.Passed, me.ID) {
		s.Room.Game.Passed = append(s.Room.Game.Passed, me.ID)
	}
	return nil
}
