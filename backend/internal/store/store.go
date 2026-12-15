// Package store lê e grava o estado das salas no PostgreSQL.
//
// O acesso é simples de propósito: uma ação carrega a sala inteira com a linha
// travada, as regras alteram o estado em memória e Save grava tudo de volta.
// Uma sala tem no máximo 5 jogadores e 12 empresas, então isso é barato.
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/eunathhan/sharks/backend/internal/game"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("não encontrado")

type Store struct{ Pool *pgxpool.Pool }

func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{Pool: pool}, nil
}

func (s *Store) Close() { s.Pool.Close() }

// Migrate aplica, em ordem, os arquivos .sql que ainda não foram aplicados.
func (s *Store) Migrate(ctx context.Context, files fs.FS) error {
	if _, err := s.Pool.Exec(ctx, `create table if not exists schema_migrations (version text primary key, applied_at timestamptz not null default now())`); err != nil {
		return err
	}
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		var done bool
		if err := s.Pool.QueryRow(ctx, `select exists(select 1 from schema_migrations where version = $1)`, name).Scan(&done); err != nil {
			return err
		}
		if done {
			continue
		}
		sql, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		tx, err := s.Pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("migração %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `insert into schema_migrations(version) values ($1)`, name); err != nil {
			tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

func jsonArg(v any, isNil bool) any {
	if isNil {
		return nil
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// RoomIDByCode devolve o id da sala com esse código.
func (s *Store) RoomIDByCode(ctx context.Context, code string) (string, error) {
	var id string
	err := s.Pool.QueryRow(ctx, `select id::text from rooms where code = $1`, code).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// CodeExists diz se já há sala com esse código.
func (s *Store) CodeExists(ctx context.Context, code string) (bool, error) {
	var ok bool
	err := s.Pool.QueryRow(ctx, `select exists(select 1 from rooms where code = $1)`, code).Scan(&ok)
	return ok, err
}

// PlayerByToken devolve o jogador e a sala donos de um token.
func (s *Store) PlayerByToken(ctx context.Context, hash []byte) (playerID, roomID string, err error) {
	err = s.Pool.QueryRow(ctx, `select id::text, room_id::text from players where token_hash = $1`, hash).Scan(&playerID, &roomID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	return
}

// Touch marca presença sem travar a sala.
func (s *Store) Touch(ctx context.Context, playerID string, now time.Time) error {
	_, err := s.Pool.Exec(ctx, `update players set last_seen = $2 where id = $1::text::uuid`, playerID, now)
	return err
}

// Load carrega a sala inteira dentro da transação, com a linha travada.
// A trava põe em fila todas as ações da mesma sala.
func (s *Store) Load(ctx context.Context, tx pgx.Tx, roomID string) (*game.State, error) {
	st := &game.State{}
	r := &st.Room
	var settings, counter, verdict []byte
	var leader *string
	err := tx.QueryRow(ctx, `
		select id::text, code, name, is_public, max_players, settings, status, leader_id::text, current_idx,
		       question_turn, question_order::text[], counter, verdict, phase_seq, phase_started_at, phase_deadline,
		       game_no, created_at, updated_at
		  from rooms where id = $1::text::uuid for update`, roomID).Scan(
		&r.ID, &r.Code, &r.Name, &r.IsPublic, &r.MaxPlayers, &settings, &r.Status, &leader, &r.CurrentIdx,
		&r.QuestionTurn, &r.QuestionOrder, &counter, &verdict, &r.PhaseSeq, &r.PhaseStartedAt, &r.PhaseDeadline,
		&r.GameNo, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	r.LeaderID = deref(leader)
	if err := json.Unmarshal(settings, &r.Settings); err != nil {
		return nil, err
	}
	if counter != nil {
		r.Counter = &game.Counter{}
		if err := json.Unmarshal(counter, r.Counter); err != nil {
			return nil, err
		}
	}
	if verdict != nil {
		r.Verdict = &game.Verdict{}
		if err := json.Unmarshal(verdict, r.Verdict); err != nil {
			return nil, err
		}
	}

	rows, err := tx.Query(ctx, `
		select id::text, token_hash, nickname, avatar, seat, is_ready, specialty, cash, ack_seq, is_bot, bot_style,
		       kicked, left_room, last_seen, joined_at
		  from players where room_id = $1::text::uuid order by joined_at, seat`, roomID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		p := &game.Player{}
		var spec, style *string
		if err := rows.Scan(&p.ID, &p.TokenHash, &p.Nickname, &p.Avatar, &p.Seat, &p.IsReady, &spec, &p.Cash, &p.AckSeq,
			&p.IsBot, &style, &p.Kicked, &p.Left, &p.LastSeen, &p.JoinedAt); err != nil {
			rows.Close()
			return nil, err
		}
		p.Specialty, p.BotStyle = deref(spec), deref(style)
		st.Players = append(st.Players, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = tx.Query(ctx, `
		select idx, pub, hidden, status, winner_id::text, deal_amount, deal_percent, sim
		  from companies where room_id = $1::text::uuid order by idx`, roomID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		c := &game.Company{}
		var pub, hidden, sim []byte
		var winner *string
		var amount *int64
		var percent *float64
		if err := rows.Scan(&c.Idx, &pub, &hidden, &c.Status, &winner, &amount, &percent, &sim); err != nil {
			rows.Close()
			return nil, err
		}
		c.WinnerID = deref(winner)
		if amount != nil {
			c.DealAmount = *amount
		}
		if percent != nil {
			c.DealPercent = *percent
		}
		if err := json.Unmarshal(pub, &c.Pub); err != nil {
			rows.Close()
			return nil, err
		}
		if err := json.Unmarshal(hidden, &c.Hidden); err != nil {
			rows.Close()
			return nil, err
		}
		if sim != nil {
			c.Sim = &game.Sim{}
			if err := json.Unmarshal(sim, c.Sim); err != nil {
				rows.Close()
				return nil, err
			}
		}
		st.Companies = append(st.Companies, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = tx.Query(ctx, `
		select company_idx, player_id::text, turn, options, chosen, answer, asked_at
		  from questions where room_id = $1::text::uuid order by company_idx, turn`, roomID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		q := &game.Question{}
		var chosen, answer *string
		if err := rows.Scan(&q.CompanyIdx, &q.PlayerID, &q.Turn, &q.Options, &chosen, &answer, &q.AskedAt); err != nil {
			rows.Close()
			return nil, err
		}
		q.Chosen, q.Answer = deref(chosen), deref(answer)
		st.Questions = append(st.Questions, q)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = tx.Query(ctx, `
		select company_idx, player_id::text, amount, percent, updated_at
		  from offers where room_id = $1::text::uuid order by updated_at`, roomID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		o := &game.Offer{}
		if err := rows.Scan(&o.CompanyIdx, &o.PlayerID, &o.Amount, &o.Percent, &o.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		st.Offers = append(st.Offers, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = tx.Query(ctx, `
		select id, kind, text, created_at from (
		  select * from feed where room_id = $1::text::uuid order by id desc limit 40) f order by id`, roomID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var f game.FeedItem
		if err := rows.Scan(&f.ID, &f.Kind, &f.Text, &f.At); err != nil {
			rows.Close()
			return nil, err
		}
		st.Feed = append(st.Feed, f)
	}
	return st, rows.Err()
}

// Save grava o estado inteiro. Serve tanto para sala nova quanto para sala existente.
func (s *Store) Save(ctx context.Context, tx pgx.Tx, st *game.State, now time.Time) error {
	r := &st.Room
	r.UpdatedAt = now
	order := r.QuestionOrder
	if order == nil {
		order = []string{}
	}
	_, err := tx.Exec(ctx, `
		insert into rooms (id, code, name, is_public, max_players, settings, status, leader_id, current_idx, question_turn,
		                   question_order, counter, verdict, phase_seq, phase_started_at, phase_deadline, game_no, created_at, updated_at)
		values ($1::text::uuid, $2, $3, $4, $5, $6::jsonb, $7, $8::text::uuid, $9, $10,
		        $11::text[]::uuid[], $12::jsonb, $13::jsonb, $14, $15, $16, $17, $18, $19)
		on conflict (id) do update set
		  name = excluded.name, is_public = excluded.is_public, max_players = excluded.max_players, settings = excluded.settings,
		  status = excluded.status, leader_id = excluded.leader_id, current_idx = excluded.current_idx,
		  question_turn = excluded.question_turn, question_order = excluded.question_order, counter = excluded.counter,
		  verdict = excluded.verdict, phase_seq = excluded.phase_seq, phase_started_at = excluded.phase_started_at,
		  phase_deadline = excluded.phase_deadline, game_no = excluded.game_no, updated_at = excluded.updated_at`,
		r.ID, r.Code, r.Name, r.IsPublic, r.MaxPlayers, jsonArg(r.Settings, false), r.Status, nullable(r.LeaderID), r.CurrentIdx,
		r.QuestionTurn, order, jsonArg(r.Counter, r.Counter == nil), jsonArg(r.Verdict, r.Verdict == nil), r.PhaseSeq,
		r.PhaseStartedAt, r.PhaseDeadline, r.GameNo, r.CreatedAt, r.UpdatedAt)
	if err != nil {
		return fmt.Errorf("gravar sala: %w", err)
	}

	ids := []string{}
	for _, p := range st.Players {
		ids = append(ids, p.ID)
		// last_seen usa o maior valor: o WebSocket marca presença sem travar a sala
		_, err := tx.Exec(ctx, `
			insert into players (id, room_id, token_hash, nickname, avatar, seat, is_ready, specialty, cash, ack_seq,
			                     is_bot, bot_style, kicked, left_room, last_seen, joined_at)
			values ($1::text::uuid, $2::text::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
			on conflict (id) do update set
			  nickname = excluded.nickname, avatar = excluded.avatar, seat = excluded.seat, is_ready = excluded.is_ready,
			  specialty = excluded.specialty, cash = excluded.cash, ack_seq = excluded.ack_seq, kicked = excluded.kicked,
			  left_room = excluded.left_room, last_seen = greatest(players.last_seen, excluded.last_seen)`,
			p.ID, r.ID, p.TokenHash, p.Nickname, p.Avatar, p.Seat, p.IsReady, nullable(p.Specialty), p.Cash, p.AckSeq,
			p.IsBot, nullable(p.BotStyle), p.Kicked, p.Left, p.LastSeen, p.JoinedAt)
		if err != nil {
			return fmt.Errorf("gravar jogador: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `delete from players where room_id = $1::text::uuid and not (id::text = any($2::text[]))`, r.ID, ids); err != nil {
		return err
	}

	for _, table := range []string{"companies", "questions", "offers"} {
		if _, err := tx.Exec(ctx, `delete from `+table+` where room_id = $1::text::uuid`, r.ID); err != nil {
			return err
		}
	}
	for _, c := range st.Companies {
		var amount *int64
		var percent *float64
		if c.WinnerID != "" {
			amount, percent = &c.DealAmount, &c.DealPercent
		}
		_, err := tx.Exec(ctx, `
			insert into companies (room_id, idx, pub, hidden, status, winner_id, deal_amount, deal_percent, sim)
			values ($1::text::uuid, $2, $3::jsonb, $4::jsonb, $5, $6::text::uuid, $7, $8, $9::jsonb)`,
			r.ID, c.Idx, jsonArg(c.Pub, false), jsonArg(c.Hidden, false), c.Status, nullable(c.WinnerID), amount, percent,
			jsonArg(c.Sim, c.Sim == nil))
		if err != nil {
			return fmt.Errorf("gravar empresa: %w", err)
		}
	}
	for _, q := range st.Questions {
		opts := q.Options
		if opts == nil {
			opts = []string{}
		}
		_, err := tx.Exec(ctx, `
			insert into questions (room_id, company_idx, player_id, turn, options, chosen, answer, asked_at)
			values ($1::text::uuid, $2, $3::text::uuid, $4, $5, $6, $7, $8)`,
			r.ID, q.CompanyIdx, q.PlayerID, q.Turn, opts, nullable(q.Chosen), nullable(q.Answer), q.AskedAt)
		if err != nil {
			return fmt.Errorf("gravar pergunta: %w", err)
		}
	}
	for _, o := range st.Offers {
		_, err := tx.Exec(ctx, `
			insert into offers (room_id, company_idx, player_id, amount, percent, updated_at)
			values ($1::text::uuid, $2, $3::text::uuid, $4, $5, $6)`,
			r.ID, o.CompanyIdx, o.PlayerID, o.Amount, o.Percent, o.UpdatedAt)
		if err != nil {
			return fmt.Errorf("gravar oferta: %w", err)
		}
	}
	for i := range st.NewFeed {
		f := &st.NewFeed[i]
		if err := tx.QueryRow(ctx, `insert into feed (room_id, created_at, kind, text) values ($1::text::uuid, $2, $3, $4) returning id`,
			r.ID, f.At, f.Kind, f.Text).Scan(&f.ID); err != nil {
			return fmt.Errorf("gravar feed: %w", err)
		}
	}
	st.Feed = append(st.Feed, st.NewFeed...)
	if len(st.Feed) > 40 {
		st.Feed = st.Feed[len(st.Feed)-40:]
	}
	st.NewFeed = nil
	return nil
}

// ListPublic devolve as salas públicas abertas no lobby, com vaga e com alguém presente.
func (s *Store) ListPublic(ctx context.Context, now time.Time) ([]game.PublicRoom, error) {
	rows, err := s.Pool.Query(ctx, `
		select r.code, r.name, r.max_players,
		       (select count(*) from players p where p.room_id = r.id and not p.kicked and not p.left_room)::int,
		       coalesce((select nickname from players where id = r.leader_id), ''),
		       (r.settings->>'capital')::bigint, r.created_at
		  from rooms r
		 where r.is_public and r.status = 'lobby' and r.updated_at > $1::timestamptz - interval '2 hours'
		   and exists (select 1 from players p where p.room_id = r.id and not p.kicked and not p.left_room
		               and not p.is_bot and p.last_seen > $1::timestamptz - interval '60 seconds')
		   and (select count(*) from players p where p.room_id = r.id and not p.kicked and not p.left_room) < r.max_players
		 order by r.created_at desc limit 50`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []game.PublicRoom{}
	for rows.Next() {
		var p game.PublicRoom
		if err := rows.Scan(&p.Code, &p.Name, &p.MaxPlayers, &p.Players, &p.Leader, &p.Capital, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// DueRooms devolve as salas que o agendador precisa olhar agora:
// as que têm prazo vencido e as que têm bots em partida.
func (s *Store) DueRooms(ctx context.Context, now time.Time) ([]string, error) {
	return s.ids(ctx, `
		select r.id::text from rooms r
		 where r.status not in ('lobby', 'results', 'closed')
		   and (r.phase_deadline <= $1
		        or exists (select 1 from players p where p.room_id = r.id and p.is_bot and not p.kicked and not p.left_room))`, now)
}

// LiveRooms devolve as salas com alguém presente nos últimos dois minutos.
func (s *Store) LiveRooms(ctx context.Context, now time.Time) ([]string, error) {
	return s.ids(ctx, `
		select r.id::text from rooms r
		 where r.status <> 'closed'
		   and exists (select 1 from players p where p.room_id = r.id and not p.is_bot
		               and p.last_seen > $1::timestamptz - interval '2 minutes')`, now)
}

func (s *Store) ids(ctx context.Context, sql string, args ...any) ([]string, error) {
	rows, err := s.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// DeleteStale apaga salas sem atividade há mais tempo que ttl.
func (s *Store) DeleteStale(ctx context.Context, now time.Time, ttl time.Duration) (int64, error) {
	tag, err := s.Pool.Exec(ctx, `delete from rooms where updated_at < $1`, now.Add(-ttl))
	return tag.RowsAffected(), err
}
