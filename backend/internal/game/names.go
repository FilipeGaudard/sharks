package game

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
