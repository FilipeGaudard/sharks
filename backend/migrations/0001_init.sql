-- SHARKS: o banco só armazena. Nenhuma regra de jogo fica aqui.
-- As regras estão em backend/internal/game.

create table rooms (
  id               uuid primary key,
  code             text not null unique,
  name             text not null check (char_length(name) between 3 and 32),
  is_public        boolean not null default true,
  max_players      int  not null check (max_players in (4, 5)),
  settings         jsonb not null,
  status           text not null default 'lobby'
                   check (status in ('lobby','specialty','pitch','questions','auction','counter',
                                     'verdict','portfolio','simulation','results','closed')),
  leader_id        uuid,
  current_idx      int  not null default 0,
  question_turn    int  not null default 0,
  question_order   uuid[] not null default '{}',
  counter          jsonb,
  verdict          jsonb,
  phase_seq        int  not null default 0,
  phase_started_at timestamptz,
  phase_deadline   timestamptz,
  game_no          int  not null default 0,
  created_at       timestamptz not null,
  updated_at       timestamptz not null
);
create index rooms_deadline_idx on rooms (phase_deadline) where phase_deadline is not null;
create index rooms_public_idx   on rooms (updated_at desc) where is_public and status = 'lobby';

create table players (
  id         uuid primary key,
  room_id    uuid not null references rooms(id) on delete cascade,
  token_hash bytea not null unique,           -- SHA-256 do token; o token puro não é guardado
  nickname   text not null,
  avatar     int  not null check (avatar between 0 and 7),
  seat       int  not null check (seat between 0 and 4),
  is_ready   boolean not null default false,
  specialty  text,
  cash       bigint not null default 0 check (cash >= 0),
  ack_seq    int  not null default -1,
  is_bot     boolean not null default false,
  bot_style  text,
  kicked     boolean not null default false,
  left_room  boolean not null default false,
  last_seen  timestamptz not null,
  joined_at  timestamptz not null
);
create index players_room_idx on players (room_id);

create table companies (
  room_id      uuid not null references rooms(id) on delete cascade,
  idx          int  not null,
  pub          jsonb not null,                -- ficha pública
  hidden       jsonb not null,                -- atributos escondidos: nunca vão ao navegador
  status       text not null default 'pending' check (status in ('pending', 'sold', 'unsold')),
  winner_id    uuid,
  deal_amount  bigint,
  deal_percent double precision,
  sim          jsonb,
  primary key (room_id, idx)
);

create table questions (
  room_id     uuid not null references rooms(id) on delete cascade,
  company_idx int  not null,
  player_id   uuid not null,
  turn        int  not null,
  options     text[] not null,
  chosen      text,
  answer      text,
  asked_at    timestamptz,
  primary key (room_id, company_idx, player_id)
);

create table offers (
  room_id     uuid not null references rooms(id) on delete cascade,
  company_idx int  not null,
  player_id   uuid not null,
  amount      bigint not null check (amount >= 0),   -- 0 = passou
  percent     double precision not null,
  updated_at  timestamptz not null,
  primary key (room_id, company_idx, player_id)
);

create table feed (
  id         bigserial primary key,
  room_id    uuid not null references rooms(id) on delete cascade,
  created_at timestamptz not null,
  kind       text not null,
  text       text not null
);
create index feed_room_idx on feed (room_id, id);
