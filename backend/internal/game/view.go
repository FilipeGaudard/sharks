package game

import (
	"sort"
	"time"
)

// View monta o que um jogador pode ver. É o ponto mais sensível do servidor:
// um campo a mais aqui é uma trapaça possível. Os dados escondidos das empresas
// não são lidos neste arquivo, e um teste procura os nomes deles no JSON de saída.

type roomView struct {
	ID             string     `json:"id"`
	Code           string     `json:"code"`
	Name           string     `json:"name"`
	IsPublic       bool       `json:"is_public"`
	MaxPlayers     int        `json:"max_players"`
	Settings       Settings   `json:"settings"`
	Status         string     `json:"status"`
	LeaderID       string     `json:"leader_id"`
	CurrentIdx     int        `json:"current_idx"`
	Round          int        `json:"round"`
	Passed         []string   `json:"passed"`
	Reply          *Reply     `json:"reply"`
	Counter        *Counter   `json:"counter"`
	Verdict        *Verdict   `json:"verdict"`
	ExclusiveID    string     `json:"exclusive_id"`
	PhaseSeq       int        `json:"phase_seq"`
	PhaseStartedAt *time.Time `json:"phase_started_at"`
	PhaseDeadline  *time.Time `json:"phase_deadline"`
	TotalCompanies int        `json:"total_companies"`
}

type playerView struct {
	ID         string  `json:"id"`
	Nickname   string  `json:"nickname"`
	Avatar     int     `json:"avatar"`
	Seat       int     `json:"seat"`
	IsReady    bool    `json:"is_ready"`
	Specialty  *string `json:"specialty"`
	Style      *string `json:"style"`
	Reputation float64 `json:"reputation"`
	Tokens     float64 `json:"tokens"`
	Cash       int64   `json:"cash"`
	Online     bool    `json:"online"`
	Acked      bool    `json:"acked"`
	Left       bool    `json:"left"`
	IsBot      bool    `json:"is_bot"`
	BotStyle   string  `json:"bot_style,omitempty"`
	BotLevel   string  `json:"bot_level,omitempty"`
}

type companyView struct {
	CompanyPub
	Idx         int      `json:"idx"`
	Status      string   `json:"status"`
	WinnerID    *string  `json:"winner_id"`
	DealAmount  *int64   `json:"deal_amount"`
	DealPercent *float64 `json:"deal_percent"`
	Sim         *Sim     `json:"sim"`
}

type questionView struct {
	CompanyIdx int    `json:"company_idx"`
	PlayerID   string `json:"player_id"`
	Seq        int    `json:"seq"`
	Theme      string `json:"theme"`
	ThemeLabel string `json:"theme_label"`
	Tone       string `json:"tone"`
	Question   string `json:"question"`
	Answer     string `json:"answer"`
	Twist      string `json:"twist,omitempty"`
}

type offerView struct {
	PlayerID   string   `json:"player_id"`
	CompanyIdx int      `json:"company_idx"`
	Acted      bool     `json:"acted"` // já jogou nesta rodada
	Out        bool     `json:"out"`
	Waited     bool     `json:"waited"`
	Amount     *int64   `json:"amount"` // termos visíveis para quem está olhando
	Percent    *float64 `json:"percent"`
}

// ClientState é o estado enviado ao navegador.
type ClientState struct {
	ServerNow time.Time      `json:"server_now"`
	Kicked    bool           `json:"kicked,omitempty"`
	Room      any            `json:"room"`
	Me        string         `json:"me"`
	Players   []playerView   `json:"players"`
	Companies []companyView  `json:"companies"`
	Questions []questionView `json:"questions"`
	Offers    []offerView    `json:"offers"`
	Results   []Worth        `json:"results"`
	Feed      []FeedItem     `json:"feed"`
}

func View(s *State, meID string, now time.Time) ClientState {
	r := s.Room
	g := r.Game
	if me := s.Player(meID); me != nil && me.Kicked {
		return ClientState{ServerNow: now, Kicked: true, Me: meID,
			Room: map[string]string{"name": r.Name, "status": r.Status}}
	}
	out := ClientState{
		ServerNow: now, Me: meID,
		Players: []playerView{}, Companies: []companyView{}, Questions: []questionView{}, Offers: []offerView{},
		Results: []Worth{}, Feed: []FeedItem{},
	}
	passed := g.Passed
	if passed == nil {
		passed = []string{}
	}
	out.Room = roomView{
		ID: r.ID, Code: r.Code, Name: r.Name, IsPublic: r.IsPublic, MaxPlayers: r.MaxPlayers, Settings: r.Settings,
		Status: r.Status, LeaderID: r.LeaderID, CurrentIdx: r.CurrentIdx, Round: g.Round, Passed: passed, Reply: g.Reply,
		Counter: g.Counter, Verdict: g.Verdict, ExclusiveID: g.ExclusiveID, PhaseSeq: r.PhaseSeq,
		PhaseStartedAt: r.PhaseStartedAt, PhaseDeadline: r.PhaseDeadline, TotalCompanies: len(s.Companies),
	}

	// quem saiu no lobby some da lista; quem saiu no meio da partida continua aparecendo
	all := append([]*Player(nil), s.Players...)
	sort.SliceStable(all, func(i, j int) bool { return all[i].Seat < all[j].Seat })
	for _, p := range all {
		if p.Kicked || (p.Left && r.Status == StLobby) {
			continue
		}
		pv := playerView{ID: p.ID, Nickname: p.Nickname, Avatar: p.Avatar, Seat: p.Seat, IsReady: p.IsReady || p.IsBot,
			Reputation: p.Reputation, Tokens: p.Tokens, Cash: p.Cash, Online: Online(p, now), Acked: p.AckSeq >= r.PhaseSeq,
			Left: p.Left, IsBot: p.IsBot, BotStyle: p.BotStyle, BotLevel: p.BotLevel}
		if p.Specialty != "" {
			v := p.Specialty
			pv.Specialty = &v
		}
		if p.Style != "" {
			v := p.Style
			pv.Style = &v
		}
		out.Players = append(out.Players, pv)
	}

	late := r.Status == StPortfolio || r.Status == StSimulation || r.Status == StResults
	showSim := r.Status == StSimulation || r.Status == StResults
	for _, c := range s.Companies {
		if c.Idx > r.CurrentIdx && !late {
			continue // empresa que ainda não se apresentou
		}
		cv := companyView{CompanyPub: c.Pub, Idx: c.Idx, Status: c.Status}
		if cv.Twists == nil {
			cv.Twists = []Twist{}
		}
		if c.WinnerID != "" {
			w, a, p := c.WinnerID, c.DealAmount, c.DealPercent
			cv.WinnerID, cv.DealAmount, cv.DealPercent = &w, &a, &p
		}
		if showSim {
			cv.Sim = c.Sim
		}
		out.Companies = append(out.Companies, cv)
	}

	for _, q := range s.Questions {
		out.Questions = append(out.Questions, questionView{CompanyIdx: q.CompanyIdx, PlayerID: q.PlayerID, Seq: q.Seq,
			Theme: q.Theme, ThemeLabel: ThemeLabel(q.Theme), Tone: q.Tone, Question: themeQuestion(q.Theme, q.Tone),
			Answer: q.Answer, Twist: q.Twist})
	}

	// Ofertas: cada um vê a sua. Dos outros, só os termos já revelados no fim de uma rodada.
	for _, o := range s.Offers {
		if o.CompanyIdx != r.CurrentIdx {
			continue
		}
		ov := offerView{PlayerID: o.PlayerID, CompanyIdx: o.CompanyIdx, Out: o.Out, Waited: o.Waited,
			Acted: o.Out || o.Round == g.Round}
		amount, percent := o.ShownAmount, o.ShownPercent
		if o.PlayerID == meID {
			amount, percent = o.Amount, o.Percent
		}
		if amount > 0 {
			ov.Amount, ov.Percent = &amount, &percent
		}
		out.Offers = append(out.Offers, ov)
	}

	if r.Status == StResults || r.Status == StSimulation {
		if g.Results != nil {
			out.Results = g.Results
		}
	}

	feed := append(append([]FeedItem(nil), s.Feed...), s.NewFeed...)
	if len(feed) > 40 {
		feed = feed[len(feed)-40:]
	}
	if feed != nil {
		out.Feed = feed
	}
	return out
}

// PublicRoom é uma linha da lista de salas públicas.
type PublicRoom struct {
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	MaxPlayers int       `json:"max_players"`
	Players    int       `json:"players"`
	Leader     string    `json:"leader"`
	Capital    int64     `json:"capital"`
	CreatedAt  time.Time `json:"created_at"`
}
