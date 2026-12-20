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
		prod:   []string{"mercadinho autônomo em condomínios", "loja de utilidades com entrega em 1 hora", "rede de minimercados de bairro", "marketplace de produtos usados", "máquina de venda automática de itens de farmácia", "loja de pet shop com assinatura de ração", "loja de material de construção por aplicativo", "rede de lojas de celulares seminovos com garantia", "clube de compras de produtos de limpeza a granel", "papelaria criativa com assinatura mensal", "quiosques de conserto rápido em shoppings", "atacarejo de bairro para pequenos comerciantes", "loja de brinquedos educativos com aluguel", "rede de óticas populares com exame na hora"},
		custLo: 800, custHi: 40000,
	},
	"tecnologia": {
		pre:    []string{"Byte", "Nuvem", "Pixel", "Quantum", "Code", "Data", "Robo", "Neo", "Giga", "Logic"},
		suf:    []string{"Lab", "Hub", "Flow", "Soft", "IA", "Stack", "Mind", "Sync", "Tech", "Ware"},
		prod:   []string{"app que agenda consultas médicas", "IA que corrige redações do ENEM", "plataforma de gestão para salões de beleza", "software de controle de frota", "robô de atendimento via WhatsApp", "sistema de ponto eletrônico por reconhecimento facial", "plataforma de aulas ao vivo para concursos", "aplicativo de prontuário para clínicas veterinárias", "sistema de pedidos para restaurantes por QR code", "IA que lê contratos e aponta cláusulas de risco", "aplicativo de caronas para cidades do interior", "sensor que avisa quando a máquina da fábrica vai quebrar", "plataforma de vagas para trabalhadores da construção", "software de roteiros para transportadoras pequenas"},
		custLo: 50, custHi: 120000,
	},
	"alimentacao": {
		pre:    []string{"Sabor", "Grão", "Fit", "Brasa", "Tempero", "Doce", "Horta", "Café", "Forno", "Raiz"},
		suf:    []string{"da Vó", "Natural", "Burger", "Bowl", "Gourmet", "Express", "Mineiro", "Delivery", "& Cia", "do Sertão"},
		prod:   []string{"hambúrguer artesanal em food truck", "marmitas saudáveis por assinatura", "sorvete de frutas do cerrado", "café especial em cápsulas", "pão de queijo congelado gourmet", "cerveja artesanal sem glúten", "açaí em pó para exportação", "rede de quiosques de tapioca recheada", "kombucha artesanal em lata", "comida congelada para bebês", "dark kitchen de comida nordestina", "molhos de pimenta de pequenos produtores", "padaria de fermentação natural por assinatura", "snacks de castanha do Pará sem açúcar"},
		custLo: 500, custHi: 60000,
	},
	"imobiliario": {
		pre:    []string{"Casa", "Lar", "Teto", "Vila", "Prédio", "Chave", "Morar", "Terra", "Bloco", "Quadra"},
		suf:    []string{"Prime", "Smart", "Fácil", "Urbano", "Já", "Invest", "Office", "Club", "Moderno", "Lofts"},
		prod:   []string{"coliving para estudantes", "plataforma de aluguel sem fiador", "construtora de casas modulares", "gestão de imóveis para temporada", "escritórios compartilhados no interior", "reforma de apartamentos por assinatura", "loteamentos populares com energia solar", "galpões compartilhados para pequenos lojistas online", "aplicativo de vistoria de imóveis por vídeo", "retrofit de prédios antigos no centro", "moradia assistida para idosos", "condomínio de minicasas para aluguel", "administradora de condomínios 100% digital", "estacionamentos automatizados em terrenos ociosos"},
		custLo: 30, custHi: 8000,
	},
	"moda": {
		pre:    []string{"Estilo", "Trama", "Fio", "Look", "Moda", "Agulha", "Vibe", "Ponto", "Corte", "Tecido"},
		suf:    []string{"Urbano", "Brasil", "Eco", "Street", "Chic", "Atelier", "Fit", "Retrô", "Tropical", "Lab"},
		prod:   []string{"tênis feitos de garrafa PET", "aluguel de roupas de festa", "moda plus size sob medida", "camisetas com estampas da cultura nordestina", "brechó online com curadoria", "biquínis de tecido reciclado", "uniformes escolares por assinatura", "bolsas de couro de pirarucu", "marca de roupas com proteção solar", "sapatos sob medida feitos por impressão 3D", "moda fitness para o público 50+", "joias feitas com ouro reciclado de eletrônicos", "roupas infantis que crescem com a criança", "aluguel de ternos e vestidos por aplicativo"},
		custLo: 300, custHi: 50000,
	},
	"financas": {
		pre:    []string{"Cofre", "Moeda", "Crédito", "Banco", "Conta", "Pix", "Cash", "Grana", "Lucro", "Poupa"},
		suf:    []string{"Fácil", "Seguro", "Digital", "Jovem", "Pay", "Bank", "Mais", "Livre", "Já", "Certo"},
		prod:   []string{"cartão pré-pago para adolescentes", "crédito para pequenos agricultores", "app de controle de gastos para casais", "maquininha de cartão para ambulantes", "seguro de celular por assinatura", "consórcio digital para motos", "antecipação de recebíveis para lojistas de feira", "conta digital para motoristas de aplicativo", "plataforma de investimento em energia solar", "seguro agrícola pago por satélite", "cashback para compras em mercadinhos de bairro", "empréstimo com garantia de celular", "gestão financeira para igrejas e associações", "carteira digital para mesada de crianças"},
		custLo: 200, custHi: 90000,
	},
}

var (
	founders  = []string{"Ana", "Bruno", "Carla", "Diego", "Elisa", "Fábio", "Gabi", "Heitor", "Iara", "João", "Karina", "Lucas", "Marina", "Nando", "Olívia", "Paulo", "Rafa", "Sofia", "Tiago", "Vivi", "Wesley", "Yasmin", "Zeca", "Lia", "Beatriz", "Caio", "Dandara", "Enzo", "Fernanda", "Guto", "Helena", "Ícaro", "Jussara", "Kauã", "Luana", "Mateus"}
	surnames  = []string{"Souza", "Lima", "Ferreira", "Rocha", "Alves", "Martins", "Barbosa", "Ribeiro", "Costa", "Nunes", "Teixeira", "Moura", "Pires", "Campos", "Duarte", "Araújo", "Cardoso", "Macedo", "Nascimento", "Queiroz", "Sampaio", "Vasconcelos"}
	cities    = []string{"São Paulo", "Recife", "Curitiba", "Belo Horizonte", "Salvador", "Porto Alegre", "Manaus", "Fortaleza", "Goiânia", "Florianópolis", "Belém", "Campinas", "Natal", "Vitória", "Cuiabá", "Aracaju", "João Pessoa", "Londrina", "Ribeirão Preto", "São Luís", "Uberlândia", "Caruaru"}
	starts    = []string{"na garagem de casa", "com a rescisão do antigo emprego", "vendendo para os vizinhos", "depois de uma viagem ao exterior", "com um empréstimo da família", "numa feira universitária", "durante a pandemia", "com R$ 500 e muita coragem", "depois de ser demitido", "num quartinho nos fundos da casa da mãe", "vendendo de porta em porta", "com o dinheiro da venda do carro", "como trabalho de conclusão de curso", "num grupo de mensagens do bairro"}
	goals     = []string{"expandir para outros estados", "contratar um time de vendas", "montar uma fábrica própria", "investir pesado em marketing", "ganhar escala nacional", "abrir novas unidades", "lançar um aplicativo próprio", "exportar para a América Latina", "dobrar a produção", "entrar nas grandes redes de varejo", "profissionalizar a gestão", "quitar as dívidas e voltar a crescer", "comprar um concorrente menor", "montar uma rede de franquias"}
	logoColor = []string{"#2bd97c", "#f5c542", "#3aa0ff", "#ff5d73", "#b06bff", "#ff9f43", "#23d5d5", "#e8e8e8"}
)
