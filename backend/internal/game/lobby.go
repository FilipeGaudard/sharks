package game

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// SettingsInput é o que o cliente envia. Campo ausente usa o padrão.
type SettingsInput struct {
	Capital      *float64 `json:"capital"`
	Companies    *float64 `json:"companies"`
	PitchTime    *float64 `json:"pitch_time"`
	QuestionTime *float64 `json:"question_time"`
	AuctionTime  *float64 `json:"auction_time"`
	SimSpeed     *string  `json:"sim_speed"`
}

func DefaultSettings() Settings {
	return Settings{Capital: 1000000, Companies: 6, PitchTime: 30, QuestionTime: 40, AuctionTime: 30, SimSpeed: "normal"}
}

// CleanSettings aplica os padrões e limita cada valor ao intervalo permitido.
func CleanSettings(in *SettingsInput) Settings {
	d := DefaultSettings()
	if in == nil {
		return d
	}
	num := func(p *float64, def, lo, hi float64) float64 {
		if p == nil {
			return def
		}
		return clamp(*p, lo, hi)
	}
	d.Capital = int64(num(in.Capital, 1000000, 100000, 100000000))
	d.Companies = int(num(in.Companies, 6, 6, 12))
	d.PitchTime = int(num(in.PitchTime, 30, 10, 180))
	d.QuestionTime = int(num(in.QuestionTime, 40, 15, 180))
	d.AuctionTime = int(num(in.AuctionTime, 30, 15, 120))
	if in.SimSpeed != nil && (*in.SimSpeed == "lenta" || *in.SimSpeed == "normal" || *in.SimSpeed == "rapida") {
		d.SimSpeed = *in.SimSpeed
	}
	return d
}

func simSeconds(st Settings) int {
	switch st.SimSpeed {
	case "lenta":
		return 48
	case "rapida":
		return 16
	}
	return 30
}

var spaces = regexp.MustCompile(`\s+`)

func cleanNick(p string) (string, error) {
	n := strings.TrimSpace(spaces.ReplaceAllString(p, " "))
	if utf8.RuneCountInString(n) < 2 {
		return "", fail("invalid_input", "O apelido precisa ter pelo menos 2 letras.")
	}
	return truncate(n, 16), nil
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

func cleanRoomName(p string) (string, error) {
	n := truncate(strings.TrimSpace(p), 32)
	if utf8.RuneCountInString(n) < 3 {
		return "", fail("invalid_input", "O nome da sala precisa ter pelo menos 3 letras.")
	}
	return n, nil
}

const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// NewCode gera um código de sala de 6 caracteres, sem I, O, 0 e 1.
func NewCode(r Rand) string {
	b := make([]byte, 6)
	for i := range b {
		b[i] = codeAlphabet[rint(r, 0, len(codeAlphabet)-1)]
	}
	return string(b)
}

func (s *State) freeSeat() int {
	used := map[int]bool{}
	for _, p := range s.active() {
		used[p.Seat] = true
	}
	for i := 0; i <= 4; i++ {
		if !used[i] {
			return i
		}
	}
	return 0
}

// NewRoom cria a sala com o primeiro jogador, que vira líder.
func NewRoom(code, name string, isPublic bool, maxPlayers int, st Settings, nickname string, avatar int, now time.Time) (*State, *Player, error) {
	name, err := cleanRoomName(name)
	if err != nil {
		return nil, nil, err
	}
	if maxPlayers != 4 && maxPlayers != 5 {
		return nil, nil, fail("invalid_input", "A sala deve ter 4 ou 5 jogadores.")
	}
	nick, err := cleanNick(nickname)
	if err != nil {
		return nil, nil, err
	}
	p := &Player{ID: NewID(), Nickname: nick, Avatar: ((avatar % 8) + 8) % 8, Seat: 0, IsReady: true, Reputation: 3, AckSeq: -1, LastSeen: now, JoinedAt: now}
	s := &State{Room: Room{
		ID: NewID(), Code: code, Name: name, IsPublic: isPublic, MaxPlayers: maxPlayers, Settings: st,
		Status: StLobby, LeaderID: p.ID, CreatedAt: now, UpdatedAt: now,
	}, Players: []*Player{p}}
	s.log(now, "info", "🏢 Sala criada por %s.", p.Nickname)
	return s, p, nil
}

// Rejoin trata a reconexão de quem já tem sessão.
// Devolve false quando o jogador saiu no lobby e precisa entrar como novo.
func Rejoin(s *State, p *Player, now time.Time) (bool, error) {
	if p.Kicked {
		return false, fail("kicked", "Você foi removido desta sala pelo líder.")
	}
	if p.Left && s.Room.Status == StLobby {
		return false, nil
	}
	p.Left = false
	p.LastSeen = now
	return true, nil
}

// Join coloca um novo jogador na sala.
func Join(s *State, nickname string, avatar int, now time.Time) (*Player, error) {
	if s.Room.Status == StClosed {
		return nil, fail("room_closed", "Esta sala foi encerrada.")
	}
	if s.Room.Status != StLobby {
		return nil, fail("game_started", "A partida já começou. Só quem já estava na sala pode reconectar.")
	}
	if len(s.active()) >= s.Room.MaxPlayers {
		return nil, fail("room_full", "A sala está cheia.")
	}
	nick, err := cleanNick(nickname)
	if err != nil {
		return nil, err
	}
	for _, o := range s.active() {
		if strings.EqualFold(o.Nickname, nick) {
			return nil, fail("nickname_taken", "Já existe um Shark com esse apelido na sala.")
		}
	}
	p := &Player{ID: NewID(), Nickname: nick, Avatar: ((avatar % 8) + 8) % 8, Seat: s.freeSeat(), Reputation: 3, AckSeq: -1, LastSeen: now, JoinedAt: now}
	s.Players = append(s.Players, p)
	s.log(now, "join", "🦈 %s entrou na sala.", p.Nickname)
	return p, nil
}

func needLeader(s *State, me *Player, msg string) error {
	if s.Room.LeaderID != me.ID {
		return fail("not_leader", msg)
	}
	return nil
}

func SetReady(s *State, me *Player, ready bool) error {
	if s.Room.Status != StLobby {
		return fail("wrong_phase", "A partida já começou.")
	}
	me.IsReady = ready
	return nil
}

func UpdateRoom(s *State, me *Player, name *string, isPublic *bool, maxPlayers int, in *SettingsInput, now time.Time) error {
	if err := needLeader(s, me, "Só o líder pode alterar as configurações."); err != nil {
		return err
	}
	if s.Room.Status != StLobby {
		return fail("wrong_phase", "Não dá para mudar as regras depois do início.")
	}
	n := s.Room.Name
	if name != nil {
		n = *name
	}
	n, err := cleanRoomName(n)
	if err != nil {
		return err
	}
	if maxPlayers != 4 && maxPlayers != 5 {
		return fail("invalid_input", "A sala deve ter 4 ou 5 jogadores.")
	}
	if maxPlayers < len(s.active()) {
		return fail("invalid_input", "Já há mais jogadores do que esse limite.")
	}
	s.Room.Name = n
	if isPublic != nil {
		s.Room.IsPublic = *isPublic
	}
	s.Room.MaxPlayers = maxPlayers
	s.Room.Settings = CleanSettings(in)
	// mudou a regra: todos precisam confirmar de novo
	for _, p := range s.Players {
		p.IsReady = p.ID == me.ID
	}
	s.log(now, "info", "⚙️ O líder alterou as configurações da sala.")
	return nil
}

func Kick(s *State, me *Player, targetID string, now time.Time) error {
	if err := needLeader(s, me, "Só o líder pode expulsar jogadores."); err != nil {
		return err
	}
	if s.Room.Status != StLobby {
		return fail("wrong_phase", "Só é possível expulsar antes do início.")
	}
	if targetID == me.ID {
		return fail("invalid_input", "Você não pode expulsar a si mesmo.")
	}
	t := s.Player(targetID)
	if t == nil {
		return fail("invalid_input", "Jogador não encontrado.")
	}
	t.Kicked = true
	s.log(now, "kick", "🚫 %s foi removido pelo líder.", t.Nickname)
	return nil
}

func closeRoom(s *State) {
	s.Room.Status = StClosed
	s.Room.PhaseDeadline = nil
}

// Leave tira o jogador da sala. A liderança nunca vai para um bot;
// se não sobrar humano, a sala é encerrada.
func Leave(s *State, me *Player, now time.Time) error {
	me.Left = true
	me.IsReady = false
	s.log(now, "leave", "👋 %s saiu da sala.", me.Nickname)
	if s.Room.LeaderID == me.ID {
		var next *Player
		for _, p := range s.active() {
			if p.IsBot {
				continue
			}
			if next == nil || (Online(p, now) && !Online(next, now)) {
				next = p
			}
		}
		if next != nil {
			s.Room.LeaderID = next.ID
			s.log(now, "info", "👑 %s agora é o líder da sala.", next.Nickname)
		}
	}
	if s.humanCount() == 0 {
		closeRoom(s)
	}
	return nil
}

func Close(s *State, me *Player, now time.Time) error {
	if err := needLeader(s, me, "Só o líder pode encerrar a sala."); err != nil {
		return err
	}
	closeRoom(s)
	s.log(now, "info", "🔒 O líder encerrou a sala.")
	return nil
}

// FixLeader passa a liderança adiante se o líder saiu ou sumiu por 45 s.
func FixLeader(s *State, now time.Time) bool {
	if s.Room.Status == StClosed {
		return false
	}
	ld := s.Player(s.Room.LeaderID)
	if ld != nil && ld.Active() && !ld.LastSeen.Before(now.Add(-45*time.Second)) {
		return false
	}
	for _, p := range s.active() {
		if !p.IsBot && p.ID != s.Room.LeaderID && p.LastSeen.After(now.Add(-20*time.Second)) {
			s.Room.LeaderID = p.ID
			s.log(now, "info", "👑 %s agora é o líder da sala.", p.Nickname)
			return true
		}
	}
	return false
}

func (s *State) dropGone() {
	var keep []*Player
	for _, p := range s.Players {
		if p.Active() {
			keep = append(keep, p)
		}
	}
	s.Players = keep
}

func Start(s *State, me *Player, now time.Time) error {
	if err := needLeader(s, me, "Só o líder pode iniciar a partida."); err != nil {
		return err
	}
	if s.Room.Status != StLobby {
		return fail("wrong_phase", "A partida já começou.")
	}
	if n := len(s.active()); n < 4 {
		return fail("not_enough_players", "São necessários pelo menos 4 jogadores (agora: %d).", n)
	}
	s.dropGone()
	for _, p := range s.Players {
		p.Cash = s.Room.Settings.Capital
		p.Specialty, p.Style = "", ""
		p.Reputation, p.Tokens = 3, 0
		p.AckSeq = -1
	}
	s.Questions, s.Offers, s.Companies = nil, nil, nil
	s.Room.CurrentIdx = 0
	s.Room.Game = GameData{}
	s.Room.GameNo++
	s.log(now, "info", "🚀 A partida começou! Escolham suas especialidades.")
	s.setPhase(StSpecialty, 45, now)
	return nil
}

func PlayAgain(s *State, me *Player, now time.Time) error {
	if err := needLeader(s, me, "Só o líder pode reiniciar."); err != nil {
		return err
	}
	if s.Room.Status != StResults {
		return fail("wrong_phase", "A partida ainda não terminou.")
	}
	s.dropGone()
	for _, p := range s.Players {
		p.IsReady = p.ID == me.ID
		p.Specialty, p.Style = "", ""
		p.Reputation, p.Tokens = 3, 0
		p.Cash = 0
		p.AckSeq = -1
	}
	s.Questions, s.Offers, s.Companies = nil, nil, nil
	s.Room.Status = StLobby
	s.Room.CurrentIdx = 0
	s.Room.Game = GameData{}
	s.Room.PhaseDeadline = nil
	s.Room.PhaseSeq++
	s.log(now, "info", "🔄 Nova partida! Voltando ao lobby.")
	return nil
}

var botNames = []string{"Bot Barracuda", "Bot Martelo", "Bot Tintureira", "Bot Byte Branco", "Bot Arraia", "Bot Moreia", "Bot Baleia Azul", "Bot Piranha", "Bot Megalodon", "Bot Peixe-Espada", "Bot Tubarão-Tigre", "Bot Cação", "Bot Anequim", "Bot Raia-Manta", "Bot Garoupa", "Bot Marlim"}

// BotLevels são os níveis de habilidade dos bots.
var BotLevels = []string{"facil", "medio", "dificil"}

func AddBot(s *State, me *Player, level string, now time.Time, r Rand) error {
	if level == "" {
		level = "medio"
	}
	if level != "facil" && level != "medio" && level != "dificil" {
		return fail("invalid_input", "Nível de bot inválido.")
	}
	if err := needLeader(s, me, "Só o líder pode adicionar bots."); err != nil {
		return err
	}
	if s.Room.Status != StLobby {
		return fail("wrong_phase", "Só é possível adicionar bots antes do início.")
	}
	if len(s.active()) >= s.Room.MaxPlayers {
		return fail("room_full", "A sala está cheia.")
	}
	used := map[string]bool{}
	for _, p := range s.active() {
		used[p.Nickname] = true
	}
	name := ""
	for _, n := range shuffled(r, botNames) {
		if !used[n] {
			name = n
			break
		}
	}
	if name == "" {
		name = "Bot " + pct(float64(rint(r, 100, 999)))
	}
	style := pick(r, []string{"cauteloso", "equilibrado", "agressivo"})
	b := &Player{ID: NewID(), Nickname: name, Avatar: rint(r, 0, 7), Seat: s.freeSeat(), IsReady: true, IsBot: true,
		BotStyle: style, BotLevel: level, Reputation: 3, AckSeq: -1, LastSeen: now, JoinedAt: now}
	s.Players = append(s.Players, b)
	s.log(now, "join", "🤖 %s (nível %s) entrou na sala.", name, levelLabel(level))
	return nil
}

func RemoveBot(s *State, me *Player, targetID string, now time.Time) error {
	if err := needLeader(s, me, "Só o líder pode remover bots."); err != nil {
		return err
	}
	if s.Room.Status != StLobby {
		return fail("wrong_phase", "Só é possível remover bots antes do início.")
	}
	for i, p := range s.Players {
		if p.ID == targetID && p.IsBot {
			s.Players = append(s.Players[:i], s.Players[i+1:]...)
			s.log(now, "leave", "🤖 %s saiu da sala.", p.Nickname)
			return nil
		}
	}
	return fail("invalid_input", "Bot não encontrado.")
}

func levelLabel(l string) string {
	switch l {
	case "facil":
		return "fácil"
	case "dificil":
		return "difícil"
	}
	return "médio"
}
