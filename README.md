# 🦈 SHARKS

Webgame multiplayer online (4 a 5 jogadores) inspirado na dinâmica de investimentos do Shark Tank.
Pixel art 16-bit, em português, jogável direto no navegador, sem cadastro.

> **Este é um fork de [eunathhan/sharks](https://github.com/eunathhan/sharks) com a arquitetura trocada.**
> O original roda as regras em SQL, no navegador do criador da sala (P2P) ou no Supabase.
> Aqui há um servidor em Go, um frontend em React e um banco PostgreSQL.
> As regras do jogo são as mesmas da v0.3.

## Arquitetura

```
┌──────────────┐  HTTPS (ações)    ┌──────────────────────────────┐        ┌────────────┐
│  React (SPA) │ ─────────────────▶│  API REST                    │        │            │
│  frontend/   │                   │    └ serviço de sala ────────┼──────▶ │ PostgreSQL │
│              │ ◀─────────────────│  Hub WebSocket               │  pgx   │            │
└──────────────┘  WSS (estado)     │  Agendador (prazos e bots) ──┼──────▶ │            │
                                   └──────────────────────────────┘        └────────────┘
                                        backend/ (um binário Go)
```

| Camada | Onde | Responsabilidade |
|---|---|---|
| Frontend | `frontend/` — React, TypeScript, Vite, Tailwind CSS 4 | Telas, animações e som. Não decide nada |
| Backend | `backend/` — Go | Todas as regras, relógio das fases, bots, sessão e envio de estado |
| Banco | PostgreSQL 16 | Só armazena. Nenhuma regra de jogo |

Três princípios:

1. **O servidor é a única autoridade.** O navegador envia intenções e recebe o estado já filtrado para aquele jogador.
2. **Uma ação por vez em cada sala.** Toda ação abre uma transação e trava a linha da sala (`SELECT ... FOR UPDATE`).
3. **Informação escondida não sai do servidor antes da hora.** Atributos ocultos das empresas e propostas secretas são filtrados em `internal/game/view.go`, e testes procuram esses campos no JSON de saída.

### Backend por dentro

| Pacote | O que faz |
|---|---|
| `internal/game` | **Regras puras.** Sem banco, sem rede e sem relógio global: a hora e o acaso chegam por parâmetro. Empresas, perguntas, leilão, simulação, bots, máquina de fases e projeção do estado |
| `internal/store` | Carrega a sala inteira com a linha travada e grava de volta. Aplica as migrações |
| `internal/service` | Junta transação, regras e aviso aos conectados. Sessão por token |
| `internal/httpapi` | Rotas REST, WebSocket, CORS e entrega do frontend |
| `internal/realtime` | Conexões WebSocket por sala. Envia a cada jogador o estado que ele pode ver |
| `internal/scheduler` | Relógio do servidor: avança fases vencidas, faz os bots jogarem, troca o líder que sumiu e apaga salas antigas |
| `migrations/` | SQL embutido no binário, aplicado na inicialização |

### O que mudou em relação ao original

| Tema | Original | Este fork |
|---|---|---|
| Regras | 1.400 linhas de PL/pgSQL | Pacote Go `internal/game` |
| Servidor | Navegador do criador (P2P) ou Supabase | Servidor Go |
| Sincronização | WebRTC, Realtime do Supabase ou polling | WebSocket, com o estado enviado a cada mudança |
| Avanço das fases | Um cliente precisava pedir o estado | Agendador no servidor. A partida anda mesmo sem ninguém conectado |
| Sessão | Token em texto puro no banco | Só o hash SHA-256 do token é guardado |
| Hospedagem | GitHub Pages, sem servidor | Precisa de um host para o Go e para o Postgres |

**O modo P2P deixou de existir.** Em troca, somem a dependência de relays públicos, os problemas de NAT do WebRTC e o host que podia ler o banco da partida.

## Rodar

### Tudo com Docker

```bash
docker compose up --build
```

O jogo fica em http://localhost:8080. Abra em várias abas (cada aba é um jogador) ou jogue sozinho contra 3 bots.

### Desenvolvimento

Pré-requisitos: Go 1.22+, Node 24 e Docker.

Banco:

```bash
docker compose up -d db
```

Servidor (aplica as migrações ao iniciar):

```bash
cd backend && go run ./cmd/server
```

Frontend, em outro terminal (o Vite encaminha `/api` para `localhost:8080`):

```bash
cd frontend && npm install && npm run dev
```

Abra http://localhost:5173.

### Configuração do servidor

| Variável | Padrão | Descrição |
|---|---|---|
| `DATABASE_URL` | `postgres://sharks:sharks@localhost:5432/sharks?sslmode=disable` | Conexão com o Postgres |
| `PORT` | `8080` | Porta HTTP |
| `ALLOWED_ORIGINS` | vazio (qualquer origem) | Origens aceitas em CORS e no WebSocket, separadas por vírgula. **Preencha em produção** |
| `STATIC_DIR` | vazio | Pasta do frontend compilado. Se preenchida, o servidor também entrega o site |
| `ROOM_TTL_HOURS` | `24` | Horas sem atividade até uma sala ser apagada |

No build do frontend, `VITE_API_URL` aponta para o servidor quando o site fica em outro domínio. Vazio significa "mesma origem".

## Testes

```bash
cd backend && go test ./...
```

Os testes de regras (`internal/game`) rodam sem banco. Os de API (`internal/httpapi`) usam um Postgres de verdade e são pulados sem a variável abaixo:

```bash
cd backend && TEST_DATABASE_URL='postgres://sharks:sharks@localhost:5432/sharks?sslmode=disable' go test ./...
```

O que é verificado:

- **Regras:** 40 partidas completas com um humano e três bots. Em todas, o saldo nunca fica negativo, o caixa de cada jogador fecha com o que ele investiu, as especialidades não se repetem e cada Shark faz no máximo uma pergunta por empresa.
- **Segredos:** em toda fase de uma partida, o estado enviado a cada jogador não contém atributos escondidos, propostas secretas alheias, simulação antes da hora nem empresas futuras. O código dos bots e da projeção não pode citar os dados escondidos.
- **Lobby:** apelido repetido, sala cheia, mínimo de 4, permissões do líder, expulsão, limites das configurações e sala encerrada quando só sobram bots.
- **API e banco:** sala privada fora da lista, reconexão com o mesmo jogador, token falso ou de outra sala, e uma partida inteira por HTTP com o WebSocket entregando todas as fases.

## API

Base `/api`. Ações de jogo exigem `Authorization: Bearer <token>` e devolvem o estado visto pelo jogador.

| Método e rota | Quem pode | Corpo |
|---|---|---|
| `GET /rooms/public` | Qualquer um | — |
| `POST /rooms` | Qualquer um | `nickname, avatar, name, is_public, max_players, settings` |
| `POST /rooms/join` | Qualquer um | `code, nickname, avatar, token?` |
| `GET /rooms/{id}/state` | Jogador | — |
| `GET /rooms/{id}/ws` | Jogador | WebSocket. Primeira mensagem: `{"type":"auth","token":"…"}` |
| `POST /rooms/{id}/ready` | Jogador, no lobby | `ready` |
| `PATCH /rooms/{id}` | Líder, no lobby | `name, is_public, max_players, settings` |
| `POST /rooms/{id}/kick` | Líder, no lobby | `player_id` |
| `POST /rooms/{id}/bots` | Líder, no lobby | — |
| `DELETE /rooms/{id}/bots/{playerId}` | Líder, no lobby | — |
| `POST /rooms/{id}/start` | Líder, com 4 ou mais jogadores | — |
| `POST /rooms/{id}/specialty` | Jogador | `specialty` |
| `POST /rooms/{id}/ack` | Jogador | `seq` |
| `POST /rooms/{id}/question` | Jogador da vez | `key` |
| `POST /rooms/{id}/offer` | Jogador, no leilão | `amount, percent` (`amount: 0` = estou fora) |
| `POST /rooms/{id}/counter` | Quem recebeu a contraproposta | `accept` |
| `POST /rooms/{id}/play-again` | Líder, no resultado | — |
| `POST /rooms/{id}/leave` | Jogador | — |
| `POST /rooms/{id}/close` | Líder | — |
| `GET /healthz` | Qualquer um | — |

Erros vêm como `{"error":{"code":"not_leader","message":"Só o líder pode iniciar a partida."}}`. O `code` é estável; a `message` é o texto mostrado ao jogador.

## Como se joga

1. **Sala:** pública ou privada, de 4 ou 5 jogadores, com capital, número de empresas, tempos e velocidade configuráveis. Gera código e link de convite.
2. **Lobby:** o líder (👑) inicia com pelo menos 4 jogadores, expulsa, encerra, altera as regras e pode completar a mesa com 🤖 bots.
3. **Especialidades:** cada Shark escolhe um segmento. Nas empresas dele, sua oferta vale 15% a mais para o empreendedor e a empresa rende mais na simulação.
4. **Pitches, perguntas e leilão**, empresa por empresa. As perguntas revelam dados escondidos. O empreendedor aceita, recusa ou faz contraproposta.
5. **Carteiras**, depois uma **simulação** de 4 trimestres com eventos, e o **ranking final**.

Regras e fórmulas completas: [docs/GAMEPLAY.md](docs/GAMEPLAY.md).

## Documentação

| Arquivo | Conteúdo |
|---|---|
| [docs/GAMEPLAY.md](docs/GAMEPLAY.md) | Regras em vigor (v0.3), com todas as fórmulas |
| [docs/GAMEPLAY-V2.md](docs/GAMEPLAY-V2.md) | Proposta de novas regras: finanças realistas e negociação em rodadas. **Não implementada** |
| [docs/ARQUITETURA.md](docs/ARQUITETURA.md) | Desenho completo da arquitetura, já pensando nas regras da v2 |
| [docs/00-DOCUMENTACAO-ATUAL.md](docs/00-DOCUMENTACAO-ATUAL.md) | Avaliação da documentação do projeto original |

O `ARQUITETURA.md` descreve o destino (esquema e API para as regras da v2). O código deste fork implementa a mesma arquitetura com as regras da v0.3, então o esquema do banco é mais simples que o do documento.

## O que falta

- **Teste com vários humanos.** No navegador foi conferida uma partida de um jogador contra três bots. Falta jogar com duas ou mais pessoas, em abas e em máquinas diferentes.
- **Deploy.** Não há ambiente publicado. A imagem Docker foi construída e testada localmente.
- **Limite de requisições** por IP e por sessão.
- **Mais de uma instância do servidor.** O hub WebSocket vive na memória de um processo. Para escalar na horizontal, falta avisar as outras instâncias (por exemplo com `LISTEN/NOTIFY`).
- **Regras da v2**, descritas em `docs/GAMEPLAY-V2.md`.
