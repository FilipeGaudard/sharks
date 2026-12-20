# 🦈 SHARKS

Webgame multiplayer online (4 a 5 jogadores) inspirado na dinâmica de investimentos do Shark Tank.
Pixel art 16-bit, em português, jogável direto no navegador, sem cadastro.

> **Este é um fork de [eunathhan/sharks](https://github.com/eunathhan/sharks) com a arquitetura trocada.**
> O original roda as regras em SQL, no navegador do criador da sala (P2P) ou no Supabase.
> Aqui há um servidor em Go, um frontend em React e um banco PostgreSQL.
> As regras também mudaram: este fork joga o núcleo da **v2** (ficha financeira, score do empreendedor, perguntas que mudam o fluxo e negociação em rodadas).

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

### Jogar online com amigos, sem hospedar

```bash
./scripts/jogar-online.sh
```

Sobe o jogo neste computador e abre um link público temporário (túnel da Cloudflare). Não precisa de `docker compose` nem de conta. Detalhes em [docs/DEPLOY.md](docs/DEPLOY.md).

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

- **Regras:** 200 partidas completas com um humano e três bots (um de cada nível). Em todas, o caixa de cada jogador fecha com o que ele investiu, o patrimônio final bate com as parcelas, quem não investe termina exatamente na linha do dinheiro parado, e os limites de perguntas, reviravoltas e rodadas são respeitados. O teste imprime um relatório de balanceamento.
- **Score:** o exemplo do `GAMEPLAY-V2.md` vira teste, com os mesmos números de entrada e de saída, além dos limites de cada fator.
- **Reviravoltas:** cada uma muda o que deveria mudar (rodadas, piso, quem pode ofertar, fim das perguntas, ficha corrigida).
- **Segredos:** em toda fase, o estado enviado a cada jogador não contém dados escondidos da empresa, a fila de contrapropostas nem ofertas da rodada em andamento. O código dos bots e da projeção não pode citar os dados escondidos.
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
| `POST /rooms/{id}/bots` | Líder, no lobby | `level` (`facil`, `medio` ou `dificil`) |
| `DELETE /rooms/{id}/bots/{playerId}` | Líder, no lobby | — |
| `POST /rooms/{id}/start` | Líder, com 4 ou mais jogadores | — |
| `POST /rooms/{id}/specialty` | Jogador | `specialty` e/ou `style` (`mentor`, `duro`, `pratico`, `silencioso`) |
| `POST /rooms/{id}/ack` | Jogador | `seq` |
| `POST /rooms/{id}/question` | Jogador, na fase de perguntas | `theme, tone` |
| `POST /rooms/{id}/questions/done` | Jogador | — (encerra as próprias perguntas) |
| `POST /rooms/{id}/offer` | Jogador, na negociação ou na oferta exclusiva | `action` (`offer`, `keep`, `wait`, `out`), `amount, percent` |
| `POST /rooms/{id}/counter` | Quem recebeu a contraproposta final | `accept` |
| `POST /rooms/{id}/play-again` | Líder, no resultado | — |
| `POST /rooms/{id}/leave` | Jogador | — |
| `POST /rooms/{id}/close` | Líder | — |
| `GET /healthz` | Qualquer um | — |

Erros vêm como `{"error":{"code":"not_leader","message":"Só o líder pode iniciar a partida."}}`. O `code` é estável; a `message` é o texto mostrado ao jogador.

## Como se joga

1. **Sala e lobby:** de 4 a 5 jogadores, de 6 a 12 empresas. O líder completa a mesa com 🤖 bots de três níveis (fácil, médio e difícil).
2. **Monte seu Shark:** uma especialidade (segmento) e um estilo (Mentor, Negociador duro, Mão na massa ou Investidor silencioso). Os dois mudam que fundadores gostam de você.
3. **Pitch:** cada empresa traz uma ficha com cinco medidores (vendas, ritmo, sobra, dívida e fôlego), o pedido e um selo de preço que compara o múltiplo pedido com o do setor.
4. **Perguntas:** você tem fichas para a partida inteira. Escolha o tema e o tom. A resposta traz números, mostra pelo jeito se o fundador simpatiza com você e pode causar uma reviravolta: desmascarar número inflado, tirar ou dar rodadas, ofender o fundador ou ganhar o direito de ofertar primeiro.
5. **Negociação:** de 1 a 3 rodadas, com ofertas simultâneas reveladas no fim de cada uma. O fundador dá uma nota a cada oferta: valor × afinidade pessoal × afinidade de nicho × humor do dia. Nem sempre vence o maior valor.
6. **4 anos de mercado:** as empresas crescem, pagam dividendos, são compradas ou quebram quando o caixa acaba. O dinheiro que você não investiu rende 6% ao ano.
7. **Ranking:** dinheiro de verdade mais 75% do que ainda é papel. A referência é quanto renderia deixar tudo parado.

Regras e fórmulas completas: [docs/GAMEPLAY-V2.md](docs/GAMEPLAY-V2.md).

## Documentação

| Arquivo | Conteúdo |
|---|---|
| [docs/GAMEPLAY-V2.md](docs/GAMEPLAY-V2.md) | Regras da v2, com as fórmulas e uma tabela do que já está implementado |
| [docs/GAMEPLAY.md](docs/GAMEPLAY.md) | Regras do jogo original (v0.3), para referência |
| [docs/DEPLOY.md](docs/DEPLOY.md) | Como colocar o jogo no ar: servidor e banco num host, site no GitHub Pages |
| [docs/ARQUITETURA.md](docs/ARQUITETURA.md) | Desenho completo da arquitetura, já pensando nas regras da v2 |
| [docs/00-DOCUMENTACAO-ATUAL.md](docs/00-DOCUMENTACAO-ATUAL.md) | Avaliação da documentação do projeto original |

O `ARQUITETURA.md` descreve o destino completo da v2. O código implementa o núcleo dela com um esquema de banco mais simples que o do documento (ficha, perguntas e ofertas ficam em JSONB).

## O que falta

Da v2, ainda não foram implementados:

- **Royalty, empréstimo e acordo misto.** Hoje só existe compra de participação.
- **Oferta em dupla e oferta relâmpago.**
- **Due diligence** depois do palco.
- **Temporadas** (o tempo passando entre blocos de pitches), **ações de sócio** e **rodada de socorro**. Os 4 anos são simulados de uma vez, no fim.
- **Cenário econômico** e **momentos de programa**.
- A reviravolta **"abriu o jogo"**, que depende de royalty e empréstimo.

Fora das regras:

- **Teste com vários humanos.** No navegador foi conferida uma partida de um jogador contra três bots. Falta jogar com duas ou mais pessoas.
- **Balanceamento fino.** Os números são calibragem inicial. Em 1.000 partidas simuladas, o bot fácil termina 6% abaixo do dinheiro parado, o médio 1% acima e o difícil 3% acima; um teste garante essa ordem. Só partidas com gente de verdade dirão se está divertido.
- **Deploy de verdade.** Os arquivos estão prontos (`render.yaml`, workflow do Pages e `docs/DEPLOY.md`) e o site em uma origem falando com o servidor em outra foi testado localmente. Ninguém publicou ainda.
- **Limite de requisições** e **mais de uma instância do servidor** (o hub WebSocket vive na memória de um processo).
