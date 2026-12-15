package game

import "time"

// View monta o que um jogador pode ver. É o ponto mais sensível do servidor:
// um campo a mais aqui é uma trapaça possível. Company.Hidden não é lido
// neste arquivo, e um teste procura os nomes escondidos no JSON de saída.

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
	QuestionTurn   int        `json:"question_turn"`
	QuestionOrder  []string   `json:"question_order"`
	Counter        *Counter   `json:"counter"`
	Verdict        *Verdict   `json:"verdict"`
	PhaseSeq       int        `json:"phase_seq"`
	PhaseStartedAt *time.Time `json:"phase_started_at"`
	PhaseDeadline  *time.Time `json:"phase_deadline"`
	TotalCompanies int        `json:"total_companies"`
}

type playerView struct {
	ID        string  `json:"id"`
	Nickname  string  `json:"nickname"`
	Avatar    int     `json:"avatar"`
	Seat      int     `json:"seat"`
	IsReady   bool    `json:"is_ready"`
	Specialty *string `json:"specialty"`
	Cash      int64   `json:"cash"`
	Online    bool    `json:"online"`
	Acked     bool    `json:"acked"`
	Left      bool    `json:"left"`
	IsBot     bool    `json:"is_bot"`
	BotStyle  string  `json:"bot_style,omitempty"`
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

type optionView struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

type questionView struct {
	CompanyIdx int          `json:"company_idx"`
	PlayerID   string       `json:"player_id"`
	Turn       int          `json:"turn"`
	Question   *string      `json:"question"`
	Answer     *string      `json:"answer"`
	Options    []optionView `json:"options"`
}

type offerView struct {
	PlayerID   string   `json:"player_id"`
	CompanyIdx int      `json:"company_idx"`
	Submitted  bool     `json:"submitted"`
	Amount     *int64   `json:"amount"`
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
	Feed      []FeedItem     `json:"feed"`
}

func View(s *State, meID string, now time.Time) ClientState {
	r := s.Room
	if me := s.Player(meID); me != nil && me.Kicked {
		return ClientState{ServerNow: now, Kicked: true, Me: meID,
			Room: map[string]string{"name": r.Name, "status": r.Status}}
	}
	out := ClientState{
		ServerNow: now, Me: meID,
		Players: []playerView{}, Companies: []companyView{}, Questions: []questionView{}, Offers: []offerView{}, Feed: []FeedItem{},
	}
	order := r.QuestionOrder
	if order == nil {
		order = []string{}
	}
	out.Room = roomView{
		ID: r.ID, Code: r.Code, Name: r.Name, IsPublic: r.IsPublic, MaxPlayers: r.MaxPlayers, Settings: r.Settings,
		Status: r.Status, LeaderID: r.LeaderID, CurrentIdx: r.CurrentIdx, QuestionTurn: r.QuestionTurn, QuestionOrder: order,
		Counter: r.Counter, Verdict: r.Verdict, PhaseSeq: r.PhaseSeq, PhaseStartedAt: r.PhaseStartedAt,
		PhaseDeadline: r.PhaseDeadline, TotalCompanies: len(s.Companies),
	}

	// quem saiu no lobby some da lista; quem saiu no meio da partida continua aparecendo
	all := append([]*Player(nil), s.Players...)
	for i := 1; i < len(all); i++ {
		for j := i; j > 0 && all[j].Seat < all[j-1].Seat; j-- {
			all[j], all[j-1] = all[j-1], all[j]
		}
	}
	for _, p := range all {
		if p.Kicked || (p.Left && r.Status == StLobby) {
			continue
		}
		pv := playerView{ID: p.ID, Nickname: p.Nickname, Avatar: p.Avatar, Seat: p.Seat, IsReady: p.IsReady || p.IsBot,
			Cash: p.Cash, Online: Online(p, now), Acked: p.AckSeq >= r.PhaseSeq, Left: p.Left, IsBot: p.IsBot, BotStyle: p.BotStyle}
		if p.Specialty != "" {
			sp := p.Specialty
			pv.Specialty = &sp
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
		qv := questionView{CompanyIdx: q.CompanyIdx, PlayerID: q.PlayerID, Turn: q.Turn}
		if q.Chosen != "" {
			t := QuestionText(q.Chosen)
			qv.Question = &t
		}
		if q.Answer != "" {
			a := q.Answer
			qv.Answer = &a
		}
		if q.PlayerID == meID && q.Chosen == "" && r.Status == StQuestions {
			for _, k := range q.Options {
				qv.Options = append(qv.Options, optionView{Key: k, Text: QuestionText(k)})
			}
		}
		out.Questions = append(out.Questions, qv)
	}
	for i := 1; i < len(out.Questions); i++ {
		for j := i; j > 0; j-- {
			a, b := out.Questions[j-1], out.Questions[j]
			if a.CompanyIdx < b.CompanyIdx || (a.CompanyIdx == b.CompanyIdx && a.Turn <= b.Turn) {
				break
			}
			out.Questions[j-1], out.Questions[j] = b, a
		}
	}

	// propostas secretas só aparecem depois que o leilão fecha
	showOffers := !(r.Settings.SecretBids && r.Status == StAuction)
	for _, o := range s.Offers {
		if o.CompanyIdx != r.CurrentIdx {
			continue
		}
		ov := offerView{PlayerID: o.PlayerID, CompanyIdx: o.CompanyIdx, Submitted: true}
		if showOffers || o.PlayerID == meID {
			a, p := o.Amount, o.Percent
			ov.Amount, ov.Percent = &a, &p
		}
		out.Offers = append(out.Offers, ov)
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
