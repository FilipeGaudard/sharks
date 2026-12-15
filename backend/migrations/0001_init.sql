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
                   check (status in ('lobby','specialty','pitch','questions','exclusive','auction','counter',
                                     'verdict','portfolio','simulation','results','closed')),
  leader_id        uuid,
  current_idx      int  not null default 0,
  game             jsonb not null default '{}',   -- rodada, reação do fundador, contraproposta, veredito e resultado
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
  style      text,                             -- mentor | duro | pratico | silencioso
  reputation double precision not null default 3 check (reputation between 1 and 5),
  tokens     double precision not null default 0 check (tokens >= 0),   -- fichas de pergunta
  cash       bigint not null default 0 check (cash >= 0),
  ack_seq    int  not null default -1,
  is_bot     boolean not null default false,
  bot_style  text,                             -- temperamento
  bot_level  text,                             -- facil | medio | dificil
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

-- Perguntas e ofertas são pequenas e sempre lidas junto com a sala.
create table questions (
  room_id uuid  not null references rooms(id) on delete cascade,
  seq     int   not null,
  data    jsonb not null,                      -- tema, tom, resposta e reviravolta
  primary key (room_id, seq)
);

create table offers (
  room_id uuid  not null references rooms(id) on delete cascade,
  seq     int   not null,
  data    jsonb not null,                      -- termos atuais e termos já revelados à mesa
  primary key (room_id, seq)
);

create table feed (
  id         bigserial primary key,
  room_id    uuid not null references rooms(id) on delete cascade,
  created_at timestamptz not null,
  kind       text not null,
  text       text not null
);
create index feed_room_idx on feed (room_id, id);
