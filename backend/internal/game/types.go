// Package game contém as regras do SHARKS.
//
// Regra de ouro: nada aqui fala com banco, rede ou relógio global.
// O relógio (now) e o acaso (Rand) chegam por parâmetro, e as funções
// alteram o State recebido. Quem carrega e grava o State é o pacote service.
package game

import (
	"crypto/rand"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const (
	StLobby      = "lobby"
	StSpecialty  = "specialty"
	StPitch      = "pitch"
	StQuestions  = "questions"
	StAuction    = "auction"
	StExclusive  = "exclusive"
	StCounter    = "counter"
	StVerdict    = "verdict"
	StPortfolio  = "portfolio"
	StSimulation = "simulation"
	StResults    = "results"
	StClosed     = "closed"
)

// Error é um erro de regra: tem um código estável para o frontend
// e uma mensagem em português para o jogador.
type Error struct{ Code, Msg string }

func (e *Error) Error() string { return e.Msg }

func fail(code, format string, a ...any) error {
	return &Error{Code: code, Msg: fmt.Sprintf(format, a...)}
}

// Rand é a fonte de acaso. Nos testes usa-se uma semente fixa.
type Rand interface{ Float64() float64 }

type Settings struct {
	Capital      int64  `json:"capital"`
	Companies    int    `json:"companies"`
	PitchTime    int    `json:"pitch_time"`
	QuestionTime int    `json:"question_time"`
	AuctionTime  int    `json:"auction_time"` // tempo da rodada de abertura da negociação
	SimSpeed     string `json:"sim_speed"`
}

// Counter é a contraproposta final do fundador a um Shark.
type Counter struct {
	PlayerID string  `json:"player_id"`
	Nickname string  `json:"nickname"`
	Amount   int64   `json:"amount"`
	Percent  float64 `json:"percent"`
}

type Verdict struct {
	Result   string  `json:"result"` // deal | none
	PlayerID string  `json:"player_id,omitempty"`
	Nickname string  `json:"nickname,omitempty"`
	Amount   int64   `json:"amount,omitempty"`
	Percent  float64 `json:"percent,omitempty"`
	Note     string  `json:"note"`
}

// ReplyLine é a reação pública do fundador à oferta de um Shark no fim de uma rodada.
type ReplyLine struct {
	PlayerID string  `json:"player_id"`
	Kind     string  `json:"kind"` // counter | low | blocked | min
	Amount   int64   `json:"amount,omitempty"`
	Percent  float64 `json:"percent,omitempty"`
}

type Reply struct {
	Round int         `json:"round"`
	Lines []ReplyLine `json:"lines"`
}

// Worth é o resultado final de um jogador.
type Worth struct {
	PlayerID  string `json:"player_id"`
	Initial   int64  `json:"initial"`
	Invested  int64  `json:"invested"`
	CashLeft  int64  `json:"cash_left"`
	IdleYield int64  `json:"idle_yield"` // rendimento do dinheiro que ficou parado
	Dividends int64  `json:"dividends"`
	Exits     int64  `json:"exits"`    // recebido em aquisições
	Paper     int64  `json:"paper"`    // participações não vendidas, pelo valor cheio
	Realized  int64  `json:"realized"` // dinheiro de verdade
	Final     int64  `json:"final"`    // realizado + papel com desconto de liquidez
	Benchmark int64  `json:"benchmark"`
}

// GameData é o estado da partida que muda a cada fase.
type GameData struct {
	Passed      []string  `json:"passed"`  // quem encerrou as perguntas nesta empresa
	Round       int       `json:"round"`   // rodada atual da negociação
	Reply       *Reply    `json:"reply"`   // reação do fundador à rodada anterior
	Counter     *Counter  `json:"counter"` // contraproposta final aberta
	Queue       []Counter `json:"queue"`   // próximos a receber contraproposta (escondido)
	Verdict     *Verdict  `json:"verdict"`
	ExclusiveID string    `json:"exclusive_id"` // quem ganhou o direito de ofertar primeiro
	Results     []Worth   `json:"results"`
}

type Room struct {
	ID             string
	Code           string
	Name           string
	IsPublic       bool
	MaxPlayers     int
	Settings       Settings
	Status         string
	LeaderID       string
	CurrentIdx     int
	Game           GameData
	PhaseSeq       int
	PhaseStartedAt *time.Time
	PhaseDeadline  *time.Time
	GameNo         int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Player struct {
	ID         string
	TokenHash  []byte
	Nickname   string
	Avatar     int
	Seat       int
	IsReady    bool
	Specialty  string
	Style      string  // mentor | duro | pratico | silencioso
	Reputation float64 // 1 a 5 estrelas
	Tokens     float64 // fichas de pergunta
	Cash       int64
	AckSeq     int
	IsBot      bool
	BotStyle   string // temperamento: cauteloso | equilibrado | agressivo
	BotLevel   string // facil | medio | dificil
	Kicked     bool
	Left       bool
	LastSeen   time.Time
	JoinedAt   time.Time
}

// Active diz se o jogador está na mesa (não foi expulso nem saiu).
func (p *Player) Active() bool { return !p.Kicked && !p.Left }

// Twist é uma reviravolta causada por uma pergunta.
type Twist struct {
	Kind     string `json:"kind"`
	Text     string `json:"text"`
	PlayerID string `json:"player_id"`
}

// CompanyPub é a ficha que todos veem.
type CompanyPub struct {
	Name          string  `json:"name"`
	Segment       string  `json:"segment"`
	SegmentLabel  string  `json:"segment_label"`
	Founder       string  `json:"founder"`
	FounderAvatar int     `json:"founder_avatar"`
	City          string  `json:"city"`
	Product       string  `json:"product"`
	Story         string  `json:"story"`
	Pitch         string  `json:"pitch"` // a fala de abertura; o jeito de falar dá pistas do perfil
	Stage         string  `json:"stage"`
	StageLabel    string  `json:"stage_label"`
	Revenue       int64   `json:"revenue"`      // últimos 12 meses
	GrossMargin   int     `json:"gross_margin"` // %
	Ebitda        int64   `json:"ebitda"`
	NetIncome     int64   `json:"net_income"`
	Growth        int     `json:"growth"` // % ao ano
	Cash          int64   `json:"cash"`
	Debt          int64   `json:"debt"`
	Runway        int     `json:"runway"` // meses de caixa; -1 = a empresa gera caixa
	AskAmount     int64   `json:"ask_amount"`
	AskPercent    float64 `json:"ask_percent"`
	Valuation     int64   `json:"valuation"` // pós-aporte
	PreMoney      int64   `json:"pre_money"`
	Multiple      float64 `json:"multiple"`      // múltiplo pedido
	MultipleKind  string  `json:"multiple_kind"` // receita | lucro
	MultipleLo    float64 `json:"multiple_lo"`   // faixa do segmento
	MultipleHi    float64 `json:"multiple_hi"`
	PriceTag      string  `json:"price_tag"` // pechincha | justo | salgado | delirante | aposta
	LogoColor     string  `json:"logo_color"`
	LogoSeed      int     `json:"logo_seed"`
	Rounds        int     `json:"rounds"`        // rodadas de negociação previstas
	MinValuation  int64   `json:"min_valuation"` // valuation mínimo revelado (0 = nenhum)
	Twists        []Twist `json:"twists"`
	Unmasked      bool    `json:"unmasked"` // os números foram corrigidos em público
}

// Fin são os números de um ano de uma empresa.
type Fin struct {
	Revenue float64 `json:"revenue"`
	GM      float64 `json:"gm"` // margem bruta (0 a 1)
	Opex    float64 `json:"opex"`
	Cash    float64 `json:"cash"`
	Debt    float64 `json:"debt"`
	Rate    float64 `json:"rate"`   // juros da dívida ao ano
	Growth  float64 `json:"growth"` // crescimento anual esperado
}

func (f Fin) Ebitda() float64   { return f.Revenue*f.GM - f.Opex }
func (f Fin) Interest() float64 { return f.Debt * f.Rate }
func (f Fin) Net() float64 {
	pre := f.Ebitda() - f.Interest()
	if pre > 0 {
		return pre * 0.85 // imposto simplificado de 15%
	}
	return pre
}

// CompanyHidden nunca sai do servidor. View não tem acesso a este tipo.
type CompanyHidden struct {
	Profile       string             `json:"profile"` // pe_no_chao | sonhador | teimoso | desesperado | vendedor
	Mgmt          int                `json:"mgmt"`
	Moat          int                `json:"moat"`
	Loyalty       int                `json:"loyalty"`
	Concentration int                `json:"concentration"` // % da receita no maior cliente
	Quality       float64            `json:"quality"`       // 0,75 a 1,25
	Real          Fin                `json:"real"`          // números verdadeiros
	Inflation     float64            `json:"inflation"`     // quanto o Vendedor inflou a receita (1 = nada)
	WC            float64            `json:"wc"`            // capital de giro do segmento
	Boost         float64            `json:"boost"`         // prêmio de múltiplo do estágio Ideia
	FairPre       int64              `json:"fair_pre"`      // valor justo dos sócios, antes do aporte
	FloorPre      int64              `json:"floor_pre"`     // piso do fundador, antes do aporte
	Drop          float64            `json:"drop"`          // quanto a exigência cai por rodada
	OutsideMin    int64              `json:"outside_min"`   // proposta de fora (0 = não há)
	Weak          string             `json:"weak"`          // tema do ponto fraco
	Strong        string             `json:"strong"`        // tema do ponto forte
	AcqProb       float64            `json:"acq_prob"`
	Mood          map[string]float64 `json:"mood"`     // humor do dia por Shark
	Affinity      map[string]float64 `json:"affinity"` // o que as perguntas mudaram, por Shark
	Offended      []string           `json:"offended"`
	Pressure      int                `json:"pressure"`  // perguntas de pressão já feitas
	Closed        bool               `json:"closed"`    // "chega de perguntas"
	Exclusive     bool               `json:"exclusive"` // "quero ouvir você primeiro" já aconteceu
}

// YearPoint é um ano da simulação de uma empresa.
type YearPoint struct {
	Year      int     `json:"year"`
	Revenue   int64   `json:"revenue"`
	Ebitda    int64   `json:"ebitda"`
	Cash      int64   `json:"cash"`
	Value     int64   `json:"value"`     // valor dos sócios no fim do ano
	Dividends int64   `json:"dividends"` // pagos ao Shark no ano
	Event     *string `json:"event"`
	Text      *string `json:"text"`
	Change    float64 `json:"change"` // crescimento da receita no ano
}

type Sim struct {
	StartValue int64       `json:"start_value"` // valor justo dos sócios logo após o aporte
	FinalValue int64       `json:"final_value"`
	Timeline   []YearPoint `json:"timeline"`
	Outcome    string      `json:"outcome"` // normal | falencia | aquisicao
	Specialist bool        `json:"specialist"`
	StakeValue *int64      `json:"stake_value"` // valor da fatia do Shark no fim (papel ou venda)
	Dividends  *int64      `json:"dividends"`   // total recebido em dividendos
	Profit     *int64      `json:"profit"`      // fatia + dividendos - investido
}

type Company struct {
	Idx         int
	Pub         CompanyPub
	Hidden      CompanyHidden
	Status      string // pending | sold | unsold
	WinnerID    string
	DealAmount  int64
	DealPercent float64
	Sim         *Sim
}

type Question struct {
	CompanyIdx int    `json:"company_idx"`
	PlayerID   string `json:"player_id"`
	Seq        int    `json:"seq"`
	Theme      string `json:"theme"`
	Tone       string `json:"tone"`
	Answer     string `json:"answer"`
	Level      string `json:"level"` // afinidade na hora: alta | neutra | baixa (escondido)
	// Signal resume o que a resposta diz sobre a empresa: +1 boa notícia, -1 má notícia, 0 neutra.
	// É a mesma informação que um humano tira do texto; existe para os bots não precisarem interpretar frases.
	Signal  int       `json:"signal"`
	Twist   string    `json:"twist"`
	AskedAt time.Time `json:"asked_at"`
}

type Offer struct {
	CompanyIdx   int       `json:"company_idx"`
	PlayerID     string    `json:"player_id"`
	Amount       int64     `json:"amount"`
	Percent      float64   `json:"percent"`
	Out          bool      `json:"out"`
	Waited       bool      `json:"waited"`
	Round        int       `json:"round"`        // última rodada em que o Shark agiu
	ShownAmount  int64     `json:"shown_amount"` // termos já revelados à mesa
	ShownPercent float64   `json:"shown_percent"`
	ShownRound   int       `json:"shown_round"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type FeedItem struct {
	ID   int64     `json:"id"`
	Kind string    `json:"kind"`
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

// State é tudo o que existe sobre uma sala.
type State struct {
	Room      Room
	Players   []*Player
	Companies []*Company
	Questions []*Question
	Offers    []*Offer
	Feed      []FeedItem // últimas mensagens já gravadas
	NewFeed   []FeedItem // geradas nesta ação; o store grava e move para Feed
}

// ---------------------------------------------------------------------
// Utilitários
// ---------------------------------------------------------------------

// NewID gera um UUID v4.
func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func rnd(r Rand, a, b float64) float64 { return a + (b-a)*r.Float64() }

func rint(r Rand, a, b int) int { return a + int(math.Floor(r.Float64()*float64(b-a+1))) }

func pick(r Rand, arr []string) string { return arr[rint(r, 0, len(arr)-1)] }

func shuffled(r Rand, arr []string) []string {
	out := append([]string(nil), arr...)
	for i := len(out) - 1; i > 0; i-- {
		j := rint(r, 0, i)
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func roundTo(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}

// Brl formata um valor em reais: R$ 1.250.000.
func Brl(v int64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := fmt.Sprintf("%d", v)
	out := ""
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out += "."
		}
		out += string(c)
	}
	if neg {
		out = "-" + out
	}
	return "R$ " + out
}

func pct(v float64) string {
	v = roundTo(v, 1)
	if v == math.Trunc(v) {
		return fmt.Sprintf("%d", int64(v))
	}
	return strings.Replace(fmt.Sprintf("%.1f", v), ".", ",", 1) // vírgula decimal, como se escreve em português
}

func (s *State) log(now time.Time, kind, format string, a ...any) {
	s.NewFeed = append(s.NewFeed, FeedItem{Kind: kind, Text: fmt.Sprintf(format, a...), At: now})
}

// Player devolve o jogador pelo id, ou nil.
func (s *State) Player(id string) *Player {
	for _, p := range s.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// active devolve os jogadores na mesa, por ordem de assento.
func (s *State) active() []*Player {
	var out []*Player
	for _, p := range s.Players {
		if p.Active() {
			out = append(out, p)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Seat < out[j].Seat })
	return out
}

func (s *State) humanCount() int {
	n := 0
	for _, p := range s.active() {
		if !p.IsBot {
			n++
		}
	}
	return n
}

func (s *State) company(idx int) *Company {
	for _, c := range s.Companies {
		if c.Idx == idx {
			return c
		}
	}
	return nil
}

func (s *State) current() *Company { return s.company(s.Room.CurrentIdx) }

func (s *State) offer(idx int, playerID string) *Offer {
	for _, o := range s.Offers {
		if o.CompanyIdx == idx && o.PlayerID == playerID {
			return o
		}
	}
	return nil
}

// Online: bots estão sempre online; humanos, se deram sinal nos últimos 20 s.
func Online(p *Player, now time.Time) bool {
	return p.IsBot || p.LastSeen.After(now.Add(-20*time.Second))
}

func (s *State) setPhase(status string, seconds int, now time.Time) {
	s.Room.Status = status
	s.Room.PhaseSeq++
	t := now
	s.Room.PhaseStartedAt = &t
	if seconds <= 0 {
		s.Room.PhaseDeadline = nil
		return
	}
	d := now.Add(time.Duration(seconds) * time.Second)
	s.Room.PhaseDeadline = &d
}
