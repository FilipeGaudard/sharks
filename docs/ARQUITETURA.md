# SHARKS — Documentação técnica (Go + React + PostgreSQL)

Este documento descreve a arquitetura **proposta**: backend em Go, frontend em React e banco PostgreSQL. Nada disto está implementado ainda. A arquitetura atual (regras em PL/pgSQL, modos P2P e Supabase) está resumida em [00-DOCUMENTACAO-ATUAL.md](00-DOCUMENTACAO-ATUAL.md). As regras que este documento implementa são as da proposta [GAMEPLAY-V2.md](GAMEPLAY-V2.md): ficha financeira, negociação em rodadas, tipos de acordo, due diligence e simulação por caixa. As regras em vigor hoje (v0.3) estão em [GAMEPLAY.md](GAMEPLAY.md).

## 1. Resumo

| Camada | Tecnologia | Responsabilidade |
|---|---|---|
| Frontend | React 19, TypeScript, Vite, Tailwind CSS 4 | Telas, animações e som. Não decide nada |
| Backend | Go (um binário) | Todas as regras, relógio das fases, bots, autenticação e envio de estado |
| Banco | PostgreSQL 16 ou mais novo | Guarda o estado. Não contém regra de jogo |

Princípios, herdados da versão atual:

1. **O servidor é a única autoridade.** O cliente envia intenções e recebe o estado já filtrado para ele.
2. **Uma ação por vez em cada sala.** Toda ação abre uma transação e trava a linha da sala.
3. **Informação escondida nunca sai do servidor antes da hora.** Atributos ocultos das empresas e propostas secretas são filtrados na projeção do estado.

## 2. O que muda em relação a hoje

| Tema | Hoje | Proposto |
|---|---|---|
| Regras | 1.400 linhas de PL/pgSQL | Pacote Go `internal/game`, puro e testável sem banco |
| Transporte | RPC do PostgREST, WebRTC ou polling | REST para ações e WebSocket para estado |
| Relógio | Um cliente precisa pedir `get_state` para a fase avançar | Agendador no servidor |
| Bots | Agem quando algum cliente chama o servidor | Agem pelo agendador |
| Aleatoriedade | `random()` do Postgres | Gerador injetável, com semente nos testes |
| Estado em JSONB | `pub`, `hidden`, `sim`, `settings`, `counter`, `verdict` | Colunas tipadas onde há consulta; JSONB só para respostas, relatórios e reações do fundador |
| Hospedagem | GitHub Pages, sem servidor | Pages para o front, mais um host para o Go e o Postgres |
| Regras do jogo | v0.3: lance único e simulação por fator escondido | v2: finanças por empresa, acordos de vários tipos e anos simulados por caixa |
| Dinheiro dos jogadores | Uma coluna `cash` alterada direto | Livro-caixa: cada entrada e saída é um lançamento |

### Consequência importante: o modo P2P acaba

Hoje o jogo roda sem servidor porque o Postgres (PGlite) executa no navegador do criador da sala. Um backend em Go não roda no navegador de forma prática. Com esta arquitetura:

- **É preciso hospedar** o binário Go e um Postgres. Há planos gratuitos limitados (Fly.io, Render, Railway, Neon), mas deixa de ser custo zero garantido.
- Em troca, somem os três maiores riscos atuais: NAT e falta de TURN no WebRTC, dependência de relays Nostr públicos e o host que pode ler o banco e trapacear.

## 3. Visão geral

```
┌──────────────┐  HTTPS (REST)   ┌───────────────────────────────┐        ┌────────────┐
│  React (SPA) │ ───────────────▶│  API HTTP                     │        │            │
│              │                 │    └ serviço de sala ─────────┼──────▶ │ PostgreSQL │
│              │ ◀───────────────│  Hub WebSocket                │  pgx   │            │
└──────────────┘  WSS (estado)   │  Agendador (prazos e bots) ───┼──────▶ │            │
                                 └───────────────────────────────┘        └────────────┘
                                          binário Go único
```

Fluxo de uma ação (exemplo: enviar oferta):

1. O cliente faz `POST /api/rooms/{id}/offer` com o token do jogador.
2. O serviço abre uma transação e executa `SELECT ... FROM rooms WHERE id = $1 FOR UPDATE`.
3. Carrega o estado da sala, chama a função pura do pacote `game` e grava o resultado.
4. Confirma a transação.
5. O hub envia a cada jogador conectado o estado projetado para ele.
6. O agendador reprograma o próximo prazo da sala.

## 4. Estrutura do repositório

```
sharks/
├── backend/
│   ├── cmd/server/main.go          # inicialização, configuração, encerramento limpo
│   ├── internal/
│   │   ├── game/                   # REGRAS PURAS: sem banco, sem HTTP, sem relógio global
│   │   │   ├── types.go            # Room, Player, Company, Financials, Deal, Offer, Phase
│   │   │   ├── settings.go         # padrões, limites e tabela de calibragem
│   │   │   ├── segments.go         # margem, capital de giro e múltiplos por segmento
│   │   │   ├── company.go          # geração: estágio, ficha financeira, fundador, momento
│   │   │   ├── valuation.go        # valor da operação, valor dos sócios, justo, pedido e piso
│   │   │   ├── questions.go        # temas e respostas em números
│   │   │   ├── founder.go          # perfis e nota das ofertas
│   │   │   ├── negotiation.go      # rodadas, relâmpago, dupla, contraproposta
│   │   │   ├── deals.go            # participação, royalty, empréstimo e misto
│   │   │   ├── diligence.go        # relatório, renegociação e desistência
│   │   │   ├── year.go             # um ano: DRE, caixa, dividendos, eventos e cenário
│   │   │   ├── rescue.go           # rodada de socorro, diluição e falência
│   │   │   ├── actions.go          # ações de sócio e saídas
│   │   │   ├── scoring.go          # patrimônio final, realizado e no papel
│   │   │   ├── phases.go           # máquina de fases: Advance, AllDone
│   │   │   ├── bots.go             # avaliação e decisões dos bots
│   │   │   ├── view.go             # projeção do estado por jogador
│   │   │   └── rng.go              # interface Rand
│   │   ├── store/                  # acesso ao Postgres (sqlc + pgx)
│   │   ├── service/                # casos de uso: transação + game + store
│   │   ├── httpapi/                # rotas, middlewares, erros
│   │   ├── realtime/               # hub WebSocket
│   │   └── scheduler/              # prazos de fase, bots, limpeza
│   ├── migrations/                 # SQL versionado (goose)
│   ├── queries/                    # SQL de entrada do sqlc
│   ├── sqlc.yaml
│   └── go.mod
├── frontend/                       # o src/ atual, com o transporte trocado
│   └── src/
│       ├── lib/api.ts              # substitui transport.ts e p2p/
│       ├── lib/useRoom.ts
│       ├── phases/  screens/  components/
├── docs/
├── docker-compose.yml              # Postgres para desenvolvimento
└── .github/workflows/
```

### Bibliotecas sugeridas

| Necessidade | Escolha | Motivo |
|---|---|---|
| Roteador HTTP | `net/http` da biblioteca padrão (Go 1.22+) | Já aceita método e parâmetros na rota |
| Postgres | `jackc/pgx/v5` com `pgxpool` | Driver nativo, rápido e bem mantido |
| Consultas | `sqlc` | Gera Go tipado a partir do SQL. Erro de coluna aparece na compilação |
| Migrações | `pressly/goose` | Arquivos SQL simples, embutíveis no binário |
| WebSocket | `coder/websocket` | API pequena, aceita `context` |
| Logs | `log/slog` | Biblioteca padrão |
| Testes com banco | `testcontainers-go` | Postgres real em contêiner |

São sugestões. O desenho não depende de nenhuma delas.

## 5. Banco de dados

O banco só armazena. Restrições (`CHECK`, `UNIQUE`, chaves estrangeiras) ficam como rede de segurança, não como regra de jogo.

### Diagrama

```
rooms 1 ─┬─ N players ──┬─ N offers          (uma por empresa, rodada e jogador)
         │              ├─ N questions       (fichas gastas)
         │              ├─ N deals           (acordos com empresas)
         │              ├─ N partner_actions (uma por ano)
         │              └─ N ledger          (livro-caixa do jogador)
         ├─ N companies ─── N company_financials (uma linha por ano)
         ├─ N room_years    (cenário econômico de cada ano)
         └─ N feed
```

### Esquema

```sql
create table rooms (
  id               uuid primary key default gen_random_uuid(),
  code             text not null unique,
  name             text not null check (char_length(name) between 3 and 32),
  is_public        boolean not null default true,
  max_players      int  not null check (max_players in (4, 5)),
  -- configurações
  capital          bigint not null check (capital between 100000 and 100000000),
  company_count    int  not null check (company_count between 3 and 12),
  pitch_secs       int  not null check (pitch_secs between 10 and 180),
  question_secs    int  not null check (question_secs between 10 and 120),
  round_secs       int  not null check (round_secs between 15 and 180),  -- rodada 1 da negociação
  secret_bids      boolean not null default false,
  simple_sheet     boolean not null default false,   -- ficha financeira resumida
  -- andamento
  status           text not null default 'lobby'
                   check (status in ('lobby','specialty','pitch','questions','negotiation','verdict',
                                     'diligence','partner_action','year_report','rescue','results','closed')),
  leader_id        uuid,
  season           int  not null default 0,          -- temporada atual
  year             int  not null default 0,          -- anos já simulados (0 a 4)
  current_idx      int  not null default 0,          -- empresa no palco
  nego_round       int  not null default 0,          -- 1 a 3
  founder_reply    jsonb,                            -- reação pública do fundador à última rodada
  verdict          jsonb,
  phase_seq        int  not null default 0,
  phase_started_at timestamptz,
  phase_deadline   timestamptz,
  game_no          int  not null default 0,
  rng_seed         bigint not null,                  -- semente da partida, para reproduzir e auditar
  created_at       timestamptz not null default now(),
  updated_at       timestamptz not null default now()
);
create index rooms_deadline_idx on rooms (phase_deadline) where phase_deadline is not null;
create index rooms_public_idx   on rooms (updated_at desc) where is_public and status = 'lobby';

create table players (
  id              uuid primary key default gen_random_uuid(),
  room_id         uuid not null references rooms(id) on delete cascade,
  token_hash      bytea not null unique,             -- SHA-256 do token; o token puro não é guardado
  nickname        text not null check (char_length(nickname) between 2 and 16),
  avatar          int  not null check (avatar between 0 and 7),
  seat            int  not null check (seat between 0 and 4),
  is_ready        boolean not null default false,
  specialty       text,
  cash            bigint not null default 0 check (cash >= 0),  -- sempre igual à soma do ledger
  question_tokens int  not null default 0,
  flash_used      boolean not null default false,
  ack_seq         int  not null default -1,
  is_bot          boolean not null default false,
  bot_style       text check (bot_style in ('cauteloso', 'equilibrado', 'agressivo')),
  kicked          boolean not null default false,
  left_room       boolean not null default false,
  last_seen       timestamptz not null default now(),
  joined_at       timestamptz not null default now()
);
create index players_room_idx on players (room_id);

create table companies (
  room_id        uuid not null references rooms(id) on delete cascade,
  idx            int  not null,
  season         int  not null,
  -- público
  name text not null, segment text not null, founder text not null, founder_avatar int not null,
  city text not null, product text not null, story text not null,
  stage          text not null check (stage in ('ideia','tracao','crescimento','lucrativa','apuros')),
  moment         text,                               -- momento de programa, se houver
  risks          text[] not null,
  use_of_funds   text not null,                      -- marketing, estoque, equipe, dívida...
  prior_investor_pct numeric(4,1) not null default 0,
  ask_amount     bigint not null,
  ask_percent    numeric(4,1) not null,
  rival_idx      int,                                -- "concorrente no tanque"
  logo_color text not null, logo_seed int not null,
  -- escondido: nunca entra na projeção do estado
  h_profile      text not null check (h_profile in ('pe_no_chao','sonhador','teimoso','desesperado','vendedor')),
  h_fair_multiple numeric(5,2) not null,
  h_fair_equity  bigint not null,                    -- valor justo dos sócios no pitch
  h_floor        bigint not null,                    -- piso do fundador (pré-aporte)
  h_inflation    numeric(4,3) not null default 0,    -- quanto o Vendedor inflou os números
  h_issue        text,                               -- problema que só a due diligence mostra
  -- situação
  status         text not null default 'pending'
                 check (status in ('pending','funded','unsold','bankrupt','acquired')),
  exit_year      int,
  exit_equity_value bigint,
  primary key (room_id, idx)
);

-- Uma linha por empresa e ano. Ano 0 é a ficha do pitch.
-- kind = 'declarado' só existe no ano 0 de quem inflou os números; é o que a mesa vê.
create table company_financials (
  room_id      uuid not null,
  company_idx  int  not null,
  year         int  not null check (year between 0 and 4),
  kind         text not null default 'real' check (kind in ('real', 'declarado')),
  revenue      bigint not null,
  cogs         bigint not null,                      -- custo do produto ou serviço
  opex         bigint not null,                      -- despesas operacionais
  ebitda       bigint not null,
  interest     bigint not null default 0,
  royalties    bigint not null default 0,
  tax          bigint not null default 0,
  net_income   bigint not null,
  working_capital_delta bigint not null default 0,
  dividends    bigint not null default 0,
  cash         bigint not null,                      -- pode ficar negativo antes do socorro
  inventory    bigint not null default 0,
  receivables  bigint not null default 0,
  debt         bigint not null default 0,
  growth_pct   numeric(5,1),
  multiple     numeric(5,2),                         -- múltiplo de mercado aplicado no ano
  equity_value bigint,                               -- valor dos sócios no fim do ano
  event        text,
  event_text   text,
  unit         jsonb,                                -- preço, custo unitário, CAC, LTV, concentração
  primary key (room_id, company_idx, year, kind),
  foreign key (room_id, company_idx) references companies(room_id, idx) on delete cascade
);

create table room_years (
  room_id    uuid not null references rooms(id) on delete cascade,
  year       int  not null check (year between 1 and 4),
  scenario   text not null check (scenario in ('estavel','juros_alta','juros_baixa','recessao','onda')),
  hot_segment text,
  idle_rate  numeric(4,3) not null,                  -- rendimento do dinheiro parado
  primary key (room_id, year)
);

create table questions (
  id          bigserial primary key,
  room_id     uuid not null references rooms(id) on delete cascade,
  company_idx int  not null,
  player_id   uuid not null references players(id) on delete cascade,
  topic       text not null check (topic in ('vendas','custos','clientes','caixa','protecao','time','uso','socios')),
  answer      jsonb not null,                        -- números e um texto curto
  asked_at    timestamptz not null default now(),
  unique (room_id, company_idx, topic)               -- cada tema é respondido uma vez por empresa
);

create table offers (
  room_id      uuid not null references rooms(id) on delete cascade,
  company_idx  int  not null,
  round        int  not null check (round between 0 and 3),   -- 0 = oferta relâmpago
  player_id    uuid not null references players(id) on delete cascade,
  action       text not null check (action in ('offer', 'wait', 'out')),
  kind         text check (kind in ('participacao','royalty','emprestimo','misto')),
  amount       bigint  check (amount >= 0),
  equity_pct   numeric(4,1) check (equity_pct between 0 and 80),
  royalty_pct  numeric(4,1) check (royalty_pct between 0 and 15),
  royalty_cap  bigint,
  interest_pct numeric(4,1) check (interest_pct between 0 and 40),
  partner_id   uuid references players(id),          -- oferta em dupla
  partner_ok   boolean,
  score        numeric(6,3),                         -- nota dada pelo fundador; escondida
  updated_at   timestamptz not null default now(),
  primary key (room_id, company_idx, round, player_id)
);

create table deals (
  id            uuid primary key default gen_random_uuid(),
  room_id       uuid not null references rooms(id) on delete cascade,
  company_idx   int  not null,
  player_id     uuid not null references players(id) on delete cascade,
  kind          text not null check (kind in ('participacao','royalty','emprestimo','misto')),
  origin        text not null check (origin in ('palco','socorro','aporte')),
  amount        bigint not null,
  equity_pct    numeric(5,2) not null default 0,     -- muda com diluição e venda
  royalty_pct   numeric(4,1) not null default 0,
  royalty_cap   bigint,
  royalty_paid  bigint not null default 0,
  interest_pct  numeric(4,1) not null default 0,
  principal_due bigint not null default 0,
  senior        boolean not null default false,      -- empréstimo de socorro tem prioridade
  year_made     int not null,
  status        text not null default 'agreed'
                check (status in ('agreed','confirmed','cancelled','sold','exited','written_off')),
  diligence     jsonb,                               -- relatório; só o dono do acordo vê
  foreign key (room_id, company_idx) references companies(room_id, idx) on delete cascade
);
create index deals_room_idx on deals (room_id, company_idx);

create table partner_actions (
  room_id     uuid not null references rooms(id) on delete cascade,
  year        int  not null,
  player_id   uuid not null references players(id) on delete cascade,
  action      text not null check (action in ('abrir_portas','eficiencia','aportar','vender','nenhuma')),
  company_idx int,
  amount      bigint,
  primary key (room_id, year, player_id)
);

-- Livro-caixa do jogador. Valor positivo entra, negativo sai.
create table ledger (
  id          bigserial primary key,
  room_id     uuid not null references rooms(id) on delete cascade,
  player_id   uuid not null references players(id) on delete cascade,
  year        int  not null,
  company_idx int,
  deal_id     uuid references deals(id) on delete set null,
  kind        text not null check (kind in ('capital_inicial','aporte','devolucao','dividendo','royalty','juros',
                                            'principal','venda','aquisicao','liquidacao','rendimento')),
  amount      bigint not null,
  created_at  timestamptz not null default now()
);
create index ledger_player_idx on ledger (room_id, player_id);

create table feed (
  id bigserial primary key,
  room_id uuid not null references rooms(id) on delete cascade,
  created_at timestamptz not null default now(),
  kind text not null, text text not null
);
create index feed_room_idx on feed (room_id, id);
```

### Decisões do modelo

- **A empresa tem uma linha financeira por ano.** A tela de carteira e os quadros de atualização leem o histórico sem recalcular nada.
- **`deals` separa o acordo da oferta.** Uma oferta é uma intenção numa rodada. Um acordo é um contrato que gera pagamentos por anos, muda com diluição e termina em venda, saída ou perda.
- **`ledger` é a fonte da verdade do dinheiro.** `players.cash` é só um total guardado para leitura rápida. O "dinheiro realizado" da tela final é a soma do ledger, e um teste garante que os dois sempre batem.
- **O token do jogador é guardado como hash.** Um vazamento do banco não entrega sessões.
- **As colunas escondidas têm prefixo `h_`.** Isso facilita revisar a projeção e escrever um teste que proíbe esses nomes no JSON de saída.
- **`rng_seed` permite reproduzir uma partida inteira** ao investigar um bug ou uma reclamação de balanceamento.
- Não há schema escondido, `SECURITY DEFINER` nem `room_signals`. O navegador não fala com o banco, e o aviso de mudança é o WebSocket.

### Invariantes

Verificadas por testes, não pelo banco:

1. `players.cash` = soma de `ledger.amount` do jogador, e nunca é negativo.
2. Participação dos Sharks + `prior_investor_pct` ≤ 100% em toda empresa.
3. `royalty_paid` ≤ `royalty_cap`.
4. Em cada ano: caixa final = caixa inicial + aportes + EBITDA − juros − royalties − imposto − capital de giro − dividendos.
5. O que a empresa paga em dividendos, royalties e juros aos Sharks aparece no ledger com o mesmo valor.

### Concorrência

Toda ação começa com `SELECT ... FROM rooms WHERE id = $1 FOR UPDATE`. Ações da mesma sala ficam em fila; salas diferentes rodam em paralelo. Nível de isolamento: `READ COMMITTED` (padrão), suficiente por causa da trava.

## 6. Backend

### 6.1 Pacote `game` (regras puras)

Regra de ouro: **nada em `game` importa `database/sql`, `net/http` ou chama `time.Now()` e `math/rand` diretamente.** O relógio e o acaso chegam por parâmetro.

```go
type Rand interface {
    Float64() float64          // [0, 1)
    IntN(n int) int
}

type State struct {
    Room      Room
    Years     []YearScenario
    Players   []Player
    Companies []Company        // cada uma com []Financials, um por ano
    Questions []Question
    Offers    []Offer
    Deals     []Deal
    Actions   []PartnerAction
}

// Toda ação recebe o estado e devolve o novo estado e o que aconteceu.
type Result struct {
    State  State
    Feed   []FeedEvent      // mensagens para a mesa
    Ledger []LedgerEntry    // movimentações de dinheiro dos jogadores
}

func AskQuestion(s State, player uuid.UUID, topic string, now time.Time) (Result, error)
func FlashOffer(s State, player uuid.UUID, terms Terms, now time.Time, r Rand) (Result, error)
func PlaceOffer(s State, player uuid.UUID, o OfferInput, now time.Time) (Result, error)
func AnswerJoint(s State, player uuid.UUID, accept bool, now time.Time) (Result, error)
func DecideDiligence(s State, player uuid.UUID, deal uuid.UUID, d Decision, now time.Time) (Result, error)
func ChooseAction(s State, player uuid.UUID, a ActionInput, now time.Time) (Result, error)
func AnswerRescue(s State, player uuid.UUID, in RescueInput, now time.Time) (Result, error)

func Advance(s State, now time.Time, r Rand) Result        // prazo vencido ou todos prontos
func BotsAct(s State, now time.Time, r Rand) (Result, bool)
func View(s State, viewer uuid.UUID, now time.Time) ClientState   // projeção sem segredos
```

Funções internas que concentram as regras financeiras, todas puras e testáveis sozinhas:

| Função | O que faz | Seção do GAMEPLAY-V2 |
|---|---|---|
| `GenCompany(seg, stage, capital, r)` | Monta a ficha do ano 0, o fundador e o momento | 3 |
| `FairEquity(fin, seg, scenario)` | Múltiplo × receita ou EBITDA, menos dívida líquida | 4.2 |
| `Floor(fair, profile, runway)` | Piso do fundador | 4.3 |
| `ScoreOffer(offer, company, shark)` | Nota de uma oferta | 7.2 |
| `ResolveRound(s, r)` | Aceita, faz contraproposta ou recusa | 7.1 |
| `Diligence(company, deal)` | Relatório e opções do Shark | 8 |
| `StepYear(company, deals, actions, scenario, r)` | DRE, caixa, dividendos, royalties e juros de um ano | 9.2 |
| `Rescue(company, answers)` | Aporte com desconto, diluição ou falência | 9.3 |
| `Liquidate(company, deals)` | Ordem de pagamento na falência | 9.3 |
| `FinalWorth(player, s)` | Patrimônio final, realizado e no papel | 10 |

`StepYear` é o coração da v2. Ele recebe a ficha do ano anterior e devolve a do ano seguinte com as movimentações de caixa de cada Shark. Não lê nada além dos parâmetros, o que permite testar centenas de cenários por segundo.

Todos os números de calibragem (faixas de múltiplo, penalidades, descontos) ficam em uma única estrutura `Tuning` em `settings.go`. Ajustar o balanceamento não exige procurar constantes pelo código.

O que se aproveita do SQL da v0.3:

| Função SQL | Destino em Go | Situação |
|---|---|---|
| `clean_settings`, `default_settings` | `settings.go` | Portada, com campos novos |
| `gen_company`, `gen_companies` | `company.go` | Nomes, cidades e produtos aproveitados; números refeitos |
| `question_text`, `question_answer` | `questions.go` | Substituída: temas com respostas numéricas |
| `resolve_auction`, `close_deal`, `no_deal` | `negotiation.go`, `deals.go` | Substituída |
| `run_simulation` | `year.go`, `rescue.go` | Substituída: lista de eventos aproveitada |
| `advance`, `all_done`, `maybe_advance`, `set_phase` | `phases.go` | Portada, com fases novas |
| `bot_value`, `bots_act` | `bots.go` | Substituída |
| `state_json` | `view.go` | Portada, com regras novas de visibilidade |
| `auth`, `fix_leader`, `clean_nick`, `new_code` | `service/` | Portada sem mudança |

### 6.2 Máquina de fases

```
lobby ─start─▶ specialty ─▶ ┌──────────────── TEMPORADA ────────────────┐
                            │ pitch ─▶ questions ─▶ negotiation ─▶ verdict│  repete por empresa
                            │   │          │         ▲      │            │
                            │   └─ relâmpago aceita ─┼──────┼──▶ verdict │
                            │                        └──────┘ (até 3 rodadas)
                            └────────────────────┬───────────────────────┘
                                                 ▼
                                             diligence
                                                 ▼
                                          partner_action ─▶ (calcula o ano) ─▶ rescue? ─▶ year_report
                                                 ▲                                            │
                                                 │ ainda há ano a simular sem novos pitches   │
                                                 └────────────────────────────────────────────┤
                                                        próxima temporada ◀───────────────────┤
                                                                results ◀─────────────────────┘
```

| Fase | Duração | Avança antes se | Ao sair |
|---|---|---|---|
| `specialty` | 45 s | Todos escolheram | Gera as empresas da partida e sorteia os cenários |
| `pitch` | configurável | Todos os online confirmaram | — |
| `questions` | configurável | Todos os online confirmaram que terminaram | — |
| `negotiation` | 30, 20 e 15 s nas rodadas 1, 2 e 3 | Todos os online agiram | `ResolveRound`: acordo, nova rodada ou sem acordo |
| `verdict` | 10 s | Todos os online confirmaram | Próxima empresa ou `diligence` |
| `diligence` | 30 s | Todos com acordo pendente decidiram | Confirma os acordos sem resposta |
| `partner_action` | 20 s | Todos os online escolheram | `StepYear` em todas as empresas |
| `rescue` | 20 s | Todos os sócios das empresas sem caixa responderam | `Rescue` ou `Liquidate` |
| `year_report` | 20 s | Todos os online confirmaram | Próxima temporada, novo ano ou `results` |
| `results` | sem limite | Líder pede "jogar de novo" | — |

Regras da máquina:

- `rescue` só acontece se alguma empresa com Shark sócio ou credor terminou o ano com caixa negativo.
- `diligence` é pulada se não houve acordo na temporada.
- Na primeira temporada não há carteira, então `partner_action` é pulada e o ano é calculado direto.
- A oferta relâmpago não é uma fase. É uma ação aceita durante `pitch` e `questions` que, se o fundador aceitar, leva direto a `verdict`.
- O número de temporadas vem do número de empresas (3 por temporada, a última com o resto). São sempre 4 anos: um depois de cada temporada e os restantes em sequência no fim.

### 6.3 Agendador

Substitui o "cliente pede `get_state` quando o prazo vence".

- Um laço acorda a cada 500 ms e busca salas com `phase_deadline <= now()` ou com bots que têm ação pendente.
- Para cada sala, abre a transação com a trava e chama `BotsAct` e `Advance` em laço, até não haver mais nada a fazer (limite de 16 iterações, como hoje).
- Depois de confirmar, pede ao hub para enviar o estado.
- Uma tarefa diária apaga salas sem atividade há mais de 24 horas. Isso resolve a "limpeza automática" pendente no `PROGRESS.md`.

Com uma única instância do servidor isso basta. Para rodar várias instâncias, o laço usa `FOR UPDATE SKIP LOCKED` e o hub passa a se avisar por `LISTEN/NOTIFY`.

### 6.4 Autenticação e sessão

Continua sem cadastro.

- Ao criar ou entrar em uma sala, o servidor gera um token aleatório de 32 bytes, guarda o hash e devolve o token uma única vez.
- O cliente guarda o token (`sessionStorage` e `localStorage`, como hoje) e envia em `Authorization: Bearer <token>`.
- O token identifica jogador e sala. O `{id}` da rota precisa bater com a sala do token.
- Presença: o WebSocket aberto e seus pings atualizam `last_seen`. As janelas continuam as mesmas (20 s para online, 45 s para trocar o líder).

### 6.5 API REST

Base: `/api`. Corpo e resposta em JSON. Toda ação de jogo devolve `200` com o estado projetado (`ClientState`).

**Sala e lobby**

| Método e rota | Quem pode | Corpo |
|---|---|---|
| `GET /rooms/public` | Qualquer um | — |
| `POST /rooms` | Qualquer um | `nickname, avatar, name, is_public, max_players, settings` |
| `POST /rooms/join` | Qualquer um | `code, nickname, avatar, token?` |
| `GET /rooms/{id}/state` | Jogador | — |
| `POST /rooms/{id}/ready` | Jogador, no lobby | `ready` |
| `PATCH /rooms/{id}` | Líder, no lobby | `name, is_public, max_players, settings` |
| `POST /rooms/{id}/kick` | Líder, no lobby | `player_id` |
| `POST /rooms/{id}/bots` | Líder, no lobby | — |
| `DELETE /rooms/{id}/bots/{playerId}` | Líder, no lobby | — |
| `POST /rooms/{id}/start` | Líder, 4+ jogadores | — |
| `POST /rooms/{id}/play-again` | Líder, no resultado | — |
| `POST /rooms/{id}/leave` | Jogador | — |
| `POST /rooms/{id}/close` | Líder | — |

**Partida**

| Método e rota | Fase | Corpo |
|---|---|---|
| `POST /rooms/{id}/specialty` | `specialty` | `specialty` |
| `POST /rooms/{id}/ack` | Fases com confirmação | `phase_seq` |
| `POST /rooms/{id}/question` | `questions` | `topic` |
| `POST /rooms/{id}/flash-offer` | `pitch`, `questions` | Termos da oferta (abaixo) |
| `POST /rooms/{id}/offer` | `negotiation` | `action` (`offer`, `wait`, `out`), termos e `partner_id?` |
| `POST /rooms/{id}/joint` | `negotiation` | `accept` (resposta ao convite de dupla) |
| `POST /rooms/{id}/diligence` | `diligence` | `deal_id, decision` (`confirm`, `renegotiate`, `withdraw`) |
| `POST /rooms/{id}/partner-action` | `partner_action` | `action, company_idx?, amount?` |
| `POST /rooms/{id}/rescue` | `rescue` | `company_idx, decision` (`equity`, `loan`, `none`), `amount?` |
| `GET /healthz` | — | — |

Termos de uma oferta:

```json
{
  "kind": "misto",
  "amount": 300000,
  "equity_pct": 12.0,
  "royalty_pct": 3.0,
  "royalty_cap": 450000,
  "interest_pct": 0
}
```

O servidor valida os termos conforme o tipo: participação exige `equity_pct`; royalty exige `royalty_pct` e `royalty_cap`; empréstimo exige `interest_pct`. Os campos que não pertencem ao tipo devem ser zero.

Resposta de `POST /rooms` e `POST /rooms/join`:

```json
{ "room_id": "…", "code": "K7M2QP", "player_id": "…", "token": "…", "reconnected": false }
```

Em relação à v0.3: `place_offer` ganhou termos e ações, `respond_counter` deixou de existir (a resposta à contraproposta é a oferta da rodada seguinte), e `flash-offer`, `joint`, `diligence`, `partner-action` e `rescue` são novas.

#### Erros

```json
{ "error": { "code": "not_your_turn", "message": "Não é a sua vez." } }
```

| HTTP | `code` | Quando |
|---|---|---|
| 400 | `invalid_input` | Apelido curto, termos incompatíveis com o tipo de acordo, valor abaixo de R$ 1.000 |
| 401 | `invalid_session` | Token ausente, inválido ou de outra sala |
| 403 | `not_leader`, `kicked` | Ação restrita ao líder; jogador expulso |
| 404 | `room_not_found`, `deal_not_found` | Sala ou acordo inexistente |
| 409 | `wrong_phase`, `room_full`, `nickname_taken`, `specialty_taken`, `game_started` | Conflito com o estado da sala |
| 409 | `insufficient_cash`, `no_tokens`, `topic_asked`, `already_out`, `flash_used`, `not_a_partner`, `deal_not_allowed` | Conflito com as regras da partida |
| 429 | `rate_limited` | Excesso de requisições |

`deal_not_allowed` cobre as recusas automáticas: royalty ou empréstimo para empresa no estágio Ideia, e participação total acima de 49%.

O `code` é estável e serve ao frontend. A `message` é o texto em português mostrado ao jogador.

### 6.6 WebSocket

`GET /api/rooms/{id}/ws`. O token vai na primeira mensagem, não na URL, para não aparecer em logs.

| Direção | Mensagem | Conteúdo |
|---|---|---|
| Cliente → servidor | `{"type":"auth","token":"…"}` | Primeira mensagem obrigatória, em até 5 s |
| Servidor → cliente | `{"type":"state","state":{…}}` | Estado completo projetado, a cada mudança |
| Servidor → cliente | `{"type":"kicked"}` | O jogador foi expulso |
| Servidor → cliente | `{"type":"closed"}` | A sala foi encerrada |
| Ambos | ping e pong do protocolo | A cada 10 s; atualiza a presença |

O servidor envia o **estado inteiro** a cada mudança, como hoje. Ele é pequeno (poucos KB) e isso elimina erros de sincronização. Diferenças incrementais só valem a pena se virar gargalo.

O cliente reconecta com espera crescente (1 s, 2 s, 4 s, até 15 s). Enquanto estiver desconectado, faz `GET /state` a cada 3 s como reserva.

### 6.7 Projeção do estado (`ClientState`)

`view.go` monta o que cada jogador pode ver. É o ponto mais sensível do servidor: um campo a mais aqui é uma trapaça possível.

```ts
interface ClientState {
  server_now: string
  me: string
  room: Room                    // fase, temporada, ano, rodada, prazo, reação do fundador
  years: YearScenario[]         // cenários já revelados
  players: Player[]             // caixa, fichas de pergunta, relâmpago usado, online
  companies: Company[]          // ficha pública, com financials[] dos anos já simulados
  questions: Question[]
  offers: Offer[]               // da empresa no palco
  deals: Deal[]                 // todos os acordos, com termos públicos
  my_diligence: Report[]        // só os relatórios do próprio jogador
  my_action: PartnerAction | null
  rescue: RescueCall[]          // empresas que pedem socorro a este jogador
  ranking: Worth[] | null       // só em results
  feed: FeedItem[]
}
```

Regras de visibilidade, verificadas por teste:

| Dado | Visível quando |
|---|---|
| Colunas `h_*` das empresas e `score` das ofertas | **Nunca** |
| Empresas de temporadas futuras | Nunca antes do pitch delas |
| Ficha do ano 0 | A versão `declarado`, se existir; senão a `real` |
| Ficha `real` do ano 0 de quem inflou os números | Só para o Shark do acordo, dentro do relatório de due diligence |
| Fichas dos anos 1 a 4 | Sempre reais, a partir do `year_report` de cada ano |
| Ofertas da rodada em andamento | Só a própria. Os outros veem apenas quem já agiu |
| Ofertas de rodadas encerradas | Todos, com os termos. No modo de propostas secretas, só a própria e a vencedora |
| Convite de oferta em dupla | Só quem convidou e quem foi convidado, até a resposta |
| Relatório de due diligence | Só o dono do acordo. Os outros veem o desfecho: confirmado, renegociado ou cancelado |
| Ação de sócio do ano | Só a própria até o ano ser calculado; depois, todos |
| Chamada de socorro | Só sócios e credores da empresa |
| Ledger | Cada um vê o seu. Os outros veem só o caixa total |
| Cenário econômico | A partir do `year_report` do ano |
| Tokens dos jogadores | Nunca |
| Feed | Últimas 40 mensagens |

`server_now` continua no estado, para o cliente corrigir a diferença de relógio nas contagens regressivas.

Os indicadores derivados (margens, múltiplo pedido, pré e pós-aporte, fôlego de caixa) são calculados **no servidor** e enviados prontos. Assim todos os jogadores veem o mesmo número e a conta não fica duplicada no frontend.

### 6.8 Configuração

| Variável | Exemplo | Descrição |
|---|---|---|
| `DATABASE_URL` | `postgres://sharks:…@db:5432/sharks` | Conexão com o Postgres |
| `PORT` | `8080` | Porta HTTP |
| `ALLOWED_ORIGINS` | `https://eunathhan.github.io` | Origens aceitas em CORS e no WebSocket |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` ou `error` |
| `ROOM_TTL_HOURS` | `24` | Tempo até apagar salas paradas |

### 6.9 Segurança

- **CORS e origem do WebSocket** restritos a `ALLOWED_ORIGINS`.
- **Limite de requisições** por IP (criar sala e entrar) e por token (ações).
- **Limite de corpo** de 16 KB e tempo máximo por requisição.
- **Consultas sempre parametrizadas** (o `sqlc` garante).
- **Texto do jogador** (apelido, nome da sala) é limpo no servidor e renderizado pelo React, que já escapa HTML.
- **Sem dados pessoais:** só apelido e avatar.
- **O código da sala não é segredo forte** (32⁶ ≈ 1 bilhão de combinações). O limite de requisições em `/rooms/join` impede varredura.

### 6.10 Observabilidade

- Logs estruturados com `slog`: `room_id`, `player_id`, rota, duração e `code` de erro.
- `GET /healthz` verifica o banco.
- Métricas úteis: salas ativas, conexões WebSocket, duração das transações por ação e atraso do agendador.

## 7. Frontend

A casca do `src/` atual é reaproveitada: tela inicial, lobby, componentes de pixel art, som, sessão e o padrão `useRoom` com `act(fn, args)`. As telas de fase mudam bastante, porque as regras da v2 são outras.

| Arquivo atual | O que acontece |
|---|---|
| `lib/transport.ts` | Vira `lib/api.ts`: `fetch` para REST e um cliente WebSocket |
| `lib/p2p/*` (host, client, lobby, common) | **Removido** |
| `lib/useRoom.ts` | Mantém a interface (`state`, `act`, `busy`, `error`, `now`). Por dentro, troca sinal e polling por WebSocket. O `setTimeout` que pede avanço no prazo deixa de existir |
| `lib/session.ts` | Igual, sem o campo `hostDb` |
| `lib/types.ts` | Igual. Pode ser gerado a partir do Go para não divergir |
| Dependências `@electric-sql/pglite`, `trystero`, `@supabase/supabase-js` | **Removidas.** O pacote inicial fica bem menor |

Telas de fase:

| Tela | Situação | Conteúdo |
|---|---|---|
| `Specialty`, `Lobby`, `Home` | Mantidas | — |
| `Pitch` | Refeita | Ficha financeira (DRE e balanço), múltiplo pedido, pré e pós-aporte, momento de programa, botão de oferta relâmpago |
| `Questions` | Refeita | Oito temas, fichas restantes, respostas em números |
| `Auction` → `Negotiation` | Refeita | Construtor de oferta por tipo de acordo, calculadora de valuation, quem saiu, reação do fundador, convite de dupla |
| `Verdict` | Ajustada | Mostra os termos do acordo |
| `Diligence` | Nova | Relatório lado a lado (declarado e real) e as três decisões |
| `Portfolio` + `Simulation` → `Year` | Refeita | Carteira ano a ano, ação de sócio, cenário econômico, dinheiro recebido |
| `Rescue` | Nova | Empresa sem caixa: aportar, emprestar ou deixar quebrar |
| `Results` | Refeita | Patrimônio final, realizado, no papel e a linha do dinheiro parado |

Componentes novos e reutilizáveis: `FinancialSheet` (ficha completa ou resumida, conforme `simple_sheet`), `ValuationBox` (pré, pós e múltiplos de qualquer pedido ou oferta) e `OfferBuilder`.

Variável de build: `VITE_API_URL` (por exemplo `https://api.sharks.example`). Em desenvolvimento, o Vite faz proxy de `/api` para `localhost:8080`.

O `act` continua com nomes de ação, mapeados para rotas em um só lugar:

```ts
const ROUTES = {
  set_ready:        ['POST',  'ready'],
  place_offer:      ['POST',  'offer'],
  ask_question:     ['POST',  'question'],
  flash_offer:      ['POST',  'flash-offer'],
  decide_diligence: ['POST',  'diligence'],
  partner_action:   ['POST',  'partner-action'],
  answer_rescue:    ['POST',  'rescue'],
  // …
} as const
```

## 8. Testes

| Nível | O que cobre | Como |
|---|---|---|
| Unitário (`game`) | Valuation, nota das ofertas, um ano de empresa, socorro, falência e pontuação | `go test` com `Rand` de semente fixa. Sem banco, roda em milissegundos |
| Tabela | Casos escritos à mão com resultado conhecido | O exemplo "Grão Natural" do GAMEPLAY-V2 vira um teste: mesmos números de entrada, mesmos de saída |
| Propriedade | As cinco invariantes da seção 5 e a ausência de `h_` em qualquer projeção | Milhares de partidas de bots com sementes aleatórias |
| Balanceamento | Distribuição dos resultados | Relatório, não teste que falha: taxa de falência, retorno médio por tipo de acordo e por estilo de bot, quantos Sharks ganham do dinheiro parado |
| Integração | Transações, trava da sala, migrações, API e WebSocket | `testcontainers-go` com Postgres real |
| Frontend | `useRoom`, construtor de oferta e ficha financeira | Vitest com servidor falso |
| Ponta a ponta | Partida completa com 1 humano e 3 bots | Playwright |

Os testes da v0.3 que continuam valendo como especificação são os de sala e lobby: sala privada fora da lista, apelido repetido, sala cheia, mínimo de 4, permissões do líder, reconexão, especialidade única, transferência de liderança, bots sem acesso a dados escondidos e sala encerrada quando só sobram bots. Os de leilão e simulação são substituídos.

O relatório de balanceamento é o que permite ajustar a `Tuning` com dados em vez de palpite. Sinais de problema: um tipo de acordo que sempre rende mais, falência acima de um terço das empresas financiadas, ou nenhum estilo de bot ganhando do dinheiro parado.

## 9. Desenvolvimento local

Pré-requisitos: Go, Node 24 e Docker.

```bash
docker compose up -d db
```

```bash
cd backend && go run ./cmd/server
```

```bash
cd frontend && npm install && npm run dev
```

O servidor aplica as migrações ao iniciar. Abra http://localhost:5173 em quatro abas, ou em uma aba com três bots.

## 10. Build e deploy

- **Backend:** imagem Docker em dois estágios, com binário estático em imagem mínima. As migrações vão embutidas no binário (`embed`).
- **Frontend:** continua no GitHub Pages pelo workflow atual, agora com `VITE_API_URL`. Outra opção é o próprio binário Go servir os arquivos estáticos, o que elimina o CORS e deixa um só deploy.
- **Banco:** Postgres gerenciado (Neon, Supabase só como banco, RDS) ou contêiner com volume e backup.

Pipeline:

```
push na main
  ├─ backend:  go vet → go test → build da imagem → deploy
  └─ frontend: npm ci → testes → build → GitHub Pages
```

Requisitos de hospedagem: o host precisa aceitar **WebSocket** e manter o processo sempre ligado. Plataformas que suspendem o servidor por inatividade travam o agendador; nesse caso, a primeira requisição depois da pausa precisa disparar o avanço das fases vencidas.

## 11. Plano de implementação

A troca de arquitetura e a troca de regras são duas mudanças grandes. Fazer as duas de uma vez dificulta saber de onde vem um erro. O plano separa as duas: primeiro o servidor novo com as regras financeiras mais simples, depois as mecânicas de programa.

| Etapa | Entrega | Regras do GAMEPLAY-V2 | Como validar |
|---|---|---|---|
| 1 | Esqueleto Go, migrações, sala e lobby, WebSocket | — | Os testes de sala e lobby da v0.3 passam contra a API |
| 2 | Ficha financeira, valuation, `StepYear`, ledger e pontuação | Seções 3, 4, 9.2 e 10 | Teste do exemplo "Grão Natural" e as cinco invariantes |
| 3 | Partida jogável com uma rodada de negociação, só participação, anos no fim | Parte das seções 7 e 9 | Partida de 4 bots sem cliente; partida com 4 abas |
| 4 | Negociação em 3 rodadas, perfis de fundador, relâmpago e dupla | Seções 3.4 e 7 | Relatório de balanceamento |
| 5 | Temporadas, ações de sócio, socorro e falência com ordem de pagamento | Seções 9.1, 9.3 e 9.5 | Invariantes e relatório |
| 6 | Royalty, empréstimo e misto | Seção 5 | Relatório: nenhum tipo domina |
| 7 | Due diligence, fichas de pergunta e momentos de programa | Seções 6, 8 e 11 | Teste de visibilidade do relatório |
| 8 | Deploy e teste entre redes (celular no 4G) | — | Fecha a pendência antiga do `PROGRESS.md` |
| 9 | Remoção do P2P, do PGlite e do SQL de regras | — | README e docs atualizados |

Ao fim da etapa 3 já existe um jogo completo e mais realista que o atual. As etapas 4 a 7 são independentes entre si e podem mudar de ordem.

Até a etapa 8, o site publicado continua na v0.3.

## 12. Decisões e alternativas

| Decisão | Alternativa descartada | Motivo |
|---|---|---|
| Regras em Go | Manter PL/pgSQL e usar Go só como gateway | Seria manter duas linguagens de regra. Go é mais fácil de testar, depurar e revisar |
| Estado sempre no Postgres | Estado em memória, com gravação periódica | O banco permite reiniciar o servidor no meio da partida sem perder nada. A carga é baixa (poucas ações por segundo por sala) |
| Enviar o estado inteiro | Enviar só as diferenças | O estado é pequeno e isso evita uma classe inteira de erros |
| REST para ações e WebSocket só para estado | Tudo por WebSocket | Ações por HTTP têm resposta, código de erro e nova tentativa de graça |
| Token opaco com hash no banco | JWT | Não há necessidade de validar sem banco, e o token opaco pode ser revogado na hora (expulsão) |
| Abandonar o P2P | Compilar as regras em Go para WASM e manter o host no navegador | Duplicaria o transporte e manteria o problema do host que vê tudo |
| Livro-caixa (`ledger`) | Só a coluna `cash` | A v2 tem sete tipos de entrada de dinheiro. Sem o histórico não dá para separar realizado de papel nem investigar um saldo errado |
| Uma linha financeira por ano | Recalcular os anos a partir da semente | Ler é mais simples que recalcular, e o histórico sobrevive a mudanças de calibragem |
| Indicadores calculados no servidor | Calcular no frontend | Evita duas implementações da mesma conta |
| Ofertas simultâneas reveladas no fim da rodada | Ofertas por turno, em tempo real | Ninguém espera a vez, e a latência de cada jogador não dá vantagem |

## 13. Glossário

| Termo | Significado |
|---|---|
| Shark | Jogador investidor |
| Pitch | Apresentação de uma empresa |
| Valuation pedido | Valor pedido ÷ participação oferecida |
| Valuation efetivo | Valuation de uma oferta, com o bônus de especialista |
| Fator de valor justo | Quanto a empresa vale de verdade em relação ao que pede |
| Flexibilidade | Fração do valuation pedido que o empreendedor aceita |
| Projeção | Versão do estado filtrada para um jogador |
| `phase_seq` | Contador que aumenta a cada mudança de fase; evita confirmar a fase errada |
