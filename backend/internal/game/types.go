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
	"time"
)

const (
	StLobby      = "lobby"
	StSpecialty  = "specialty"
	StPitch      = "pitch"
	StQuestions  = "questions"
	StAuction    = "auction"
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
	AuctionTime  int    `json:"auction_time"`
	SimSpeed     string `json:"sim_speed"`
	SecretBids   bool   `json:"secret_bids"`
}

type Counter struct {
	PlayerID     string  `json:"player_id"`
	Nickname     string  `json:"nickname"`
	OfferAmount  int64   `json:"offer_amount"`
	OfferPercent float64 `json:"offer_percent"`
	Amount       int64   `json:"amount"`
	Percent      float64 `json:"percent"`
}

type Verdict struct {
	Result   string  `json:"result"` // deal | none
	PlayerID string  `json:"player_id,omitempty"`
	Nickname string  `json:"nickname,omitempty"`
	Amount   int64   `json:"amount,omitempty"`
	Percent  float64 `json:"percent,omitempty"`
	Note     string  `json:"note"`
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
	QuestionTurn   int
	QuestionOrder  []string
	Counter        *Counter
	Verdict        *Verdict
	PhaseSeq       int
	PhaseStartedAt *time.Time
	PhaseDeadline  *time.Time
	GameNo         int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Player struct {
	ID        string
	TokenHash []byte
	Nickname  string
	Avatar    int
	Seat      int
	IsReady   bool
	Specialty string
	Cash      int64
	AckSeq    int
	IsBot     bool
	BotStyle  string
	Kicked    bool
	Left      bool
	LastSeen  time.Time
	JoinedAt  time.Time
}

// Active diz se o jogador está na mesa (não foi expulso nem saiu).
func (p *Player) Active() bool { return !p.Kicked && !p.Left }

// CompanyPub é a ficha que todos veem.
type CompanyPub struct {
	Name            string   `json:"name"`
	Segment         string   `json:"segment"`
	SegmentLabel    string   `json:"segment_label"`
	Founder         string   `json:"founder"`
	FounderAvatar   int      `json:"founder_avatar"`
	City            string   `json:"city"`
	Product         string   `json:"product"`
	Story           string   `json:"story"`
	Revenue         int64    `json:"revenue"`
	Profit          int64    `json:"profit"`
	Customers       int      `json:"customers"`
	Growth          int      `json:"growth"`
	Debt            int64    `json:"debt"`
	Risks           []string `json:"risks"`
	MarketPotential string   `json:"market_potential"`
	AskAmount       int64    `json:"ask_amount"`
	AskPercent      int      `json:"ask_percent"`
	Valuation       int64    `json:"valuation"`
	LogoColor       string   `json:"logo_color"`
	LogoSeed        int      `json:"logo_seed"`
}

// CompanyHidden nunca sai do servidor. View não tem acesso a este tipo.
type CompanyHidden struct {
	Mgmt    int     `json:"mgmt"`
	Fin     int     `json:"fin"`
	Grow    int     `json:"grow"`
	Risk    int     `json:"risk"`
	Comp    int     `json:"comp"`
	Quality float64 `json:"quality"`
	Fair    float64 `json:"fair"`
	Flex    float64 `json:"flex"`
	Acq     int     `json:"acq"`
}

type SimPoint struct {
	Q      int     `json:"q"`
	Value  int64   `json:"value"`
	Event  *string `json:"event"`
	Text   *string `json:"text"`
	Change float64 `json:"change"`
}

type Sim struct {
	StartValue int64      `json:"start_value"`
	FinalValue int64      `json:"final_value"`
	Timeline   []SimPoint `json:"timeline"`
	Outcome    string     `json:"outcome"` // normal | falencia | aquisicao
	Specialist bool       `json:"specialist"`
	StakeValue *int64     `json:"stake_value"`
	Profit     *int64     `json:"profit"`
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
	CompanyIdx int
	PlayerID   string
	Turn       int
	Options    []string
	Chosen     string
	Answer     string
	AskedAt    *time.Time
}

type Offer struct {
	CompanyIdx int
	PlayerID   string
	Amount     int64 // 0 = passou
	Percent    float64
	UpdatedAt  time.Time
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
	return fmt.Sprintf("%.1f", v)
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

func (s *State) question(idx int, playerID string) *Question {
	for _, q := range s.Questions {
		if q.CompanyIdx == idx && q.PlayerID == playerID {
			return q
		}
	}
	return nil
}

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

// turnPlayer devolve o id de quem pergunta agora, ou "".
func (s *State) turnPlayer() string {
	if s.Room.QuestionTurn < len(s.Room.QuestionOrder) {
		return s.Room.QuestionOrder[s.Room.QuestionTurn]
	}
	return ""
}
