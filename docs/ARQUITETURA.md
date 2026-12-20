# SHARKS — Arquitetura

Este documento descreve o que está construído no fork `FilipeGaudard/sharks`, branch `arquitetura-go`: backend em Go, frontend em React e banco PostgreSQL, jogando o núcleo das regras da v2. As regras estão em [GAMEPLAY-V2.md](GAMEPLAY-V2.md), que também lista o que ainda não foi implementado.

A última seção trata do que muda na arquitetura quando as partes que faltam entrarem.

## 1. Resumo

| Camada | Tecnologia | Responsabilidade |
|---|---|---|
| Frontend | React 19, TypeScript, Vite, Tailwind CSS 4 | Telas, animações e som. Não decide nada |
| Backend | Go 1.22, um binário | Todas as regras, relógio das fases, bots, sessão e envio de estado |
| Banco | PostgreSQL 16 | Guarda o estado. Não contém regra de jogo |

Três princípios:

1. **O servidor é a única autoridade.** O navegador envia intenções e recebe o estado já filtrado para aquele jogador.
2. **Uma ação por vez em cada sala.** Toda ação abre uma transação e trava a linha da sala.
3. **Informação escondida não sai do servidor antes da hora.** O piso do fundador, o perfil dele, as afinidades e as ofertas da rodada em andamento são filtrados na projeção do estado.

## 2. Visão geral

```
┌──────────────┐  HTTPS (ações)    ┌──────────────────────────────┐        ┌────────────┐
│  React (SPA) │ ─────────────────▶│  API REST                    │        │            │
│  frontend/   │                   │    └ serviço de sala ────────┼──────▶ │ PostgreSQL │
│              │ ◀─────────────────│  Hub WebSocket               │  pgx   │            │
└──────────────┘  WSS (estado)     │  Agendador (prazos e bots) ──┼──────▶ │            │
                                   └──────────────────────────────┘        └────────────┘
                                        backend/ (um binário Go)
```

Caminho de uma ação (exemplo: enviar uma oferta):

1. O navegador faz `POST /api/rooms/{id}/offer` com o token do jogador.
2. O serviço abre uma transação e carrega a sala inteira com `SELECT ... FOR UPDATE`.
3. Só depois da trava ele lê o relógio. Assim o horário do servidor nunca anda para trás dentro de uma sala.
4. A função de regra altera o estado em memória. Em seguida os bots agem e as fases vencidas avançam.
5. O estado é gravado e a transação é confirmada.
6. O hub envia a cada jogador conectado o estado que ele pode ver.

O navegador descarta qualquer estado com horário mais antigo que o último aplicado. Isso resolve mensagens que chegam fora de ordem.

## 3. Estrutura do repositório

```
sharks/
├── backend/
│   ├── cmd/server/main.go        # inicialização, configuração e encerramento limpo
│   ├── internal/
│   │   ├── game/                 # REGRAS PURAS: sem banco, sem rede e sem relógio global
│   │   │   ├── types.go          # sala, jogador, empresa, pergunta, oferta e utilitários
│   │   │   ├── lobby.go          # configurações, entrar, sair, líder, iniciar, bots
│   │   │   ├── names.go          # segmentos e listas de nomes, produtos, cidades
│   │   │   ├── company.go        # economia dos segmentos, valuation e geração de empresas
│   │   │   ├── questions.go      # temas, tons, respostas, afinidade e reviravoltas
│   │   │   ├── score.go          # o score do empreendedor e a contraproposta
│   │   │   ├── phases.go         # máquina de fases, rodadas e ações dos jogadores
│   │   │   ├── sim.go            # 4 anos por caixa e resultado final
│   │   │   ├── bots.go           # leitura da empresa, lance, perguntas e níveis
│   │   │   ├── view.go           # o que cada jogador pode ver
│   │   │   └── game_test.go
│   │   ├── store/                # carrega e grava a sala; aplica migrações
│   │   ├── service/              # transação + regras + aviso aos conectados; sessão
│   │   ├── httpapi/              # rotas REST, WebSocket, CORS, entrega do frontend
│   │   ├── realtime/             # conexões WebSocket por sala
│   │   └── scheduler/            # relógio do servidor
│   └── migrations/               # SQL embutido no binário
├── frontend/src/
│   ├── lib/api.ts                # REST e WebSocket
│   ├── lib/useRoom.ts            # sincronização do estado
│   ├── lib/types.ts, format.ts   # formato do estado, rótulos e textos de interface
│   ├── components/               # pixel art, ficha da empresa, formulário da sala
│   ├── phases/                   # uma tela por fase
│   └── screens/                  # início, convite e a casca da partida
├── docs/
├── Dockerfile                    # imagem única: o servidor entrega a API e o frontend
├── docker-compose.yml
└── .github/workflows/ci.yml
```

Dependências do backend: `jackc/pgx/v5` (Postgres) e `coder/websocket`. O resto é biblioteca padrão. O acesso ao banco é escrito à mão; não há gerador de código.

## 4. O pacote de regras

Regra de ouro: **nada em `game` fala com banco ou rede, nem lê o relógio ou sorteia por conta própria.** A hora (`now`) e o acaso (`Rand`) chegam por parâmetro. Por isso os testes rodam 200 partidas completas em menos de um segundo.

As funções alteram o `State` recebido:

```go
type State struct {
    Room      Room          // inclui Game: rodada, reação do fundador, contraproposta, resultado
    Players   []*Player
    Companies []*Company    // cada uma com Pub (ficha pública) e Hidden (o que só o servidor sabe)
    Questions []*Question
    Offers    []*Offer
    Feed, NewFeed []FeedItem
}
```

Ações dos jogadores:

| Função | O que faz |
|---|---|
| `NewRoom`, `Join`, `Rejoin`, `Leave`, `Kick`, `Close` | Sala e presença |
| `SetReady`, `UpdateRoom`, `AddBot`, `RemoveBot`, `Start`, `PlayAgain` | Lobby |
| `Choose` | Especialidade e estilo do Shark |
| `Ack` | Confirma pitch, veredito ou carteiras |
| `AskQuestion`, `PassQuestions` | Perguntas |
| `PlaceOffer` | Jogada da rodada: ofertar, manter, esperar ou sair. Também a oferta exclusiva |
| `RespondCounter` | Aceita ou recusa a contraproposta final |

Funções que o servidor chama sozinho:

| Função | O que faz |
|---|---|
| `MaybeAdvance` | Deixa os bots agirem e avança as fases vencidas, em laço de até 16 passos |
| `FixLeader` | Passa a liderança adiante se o líder sumiu |
| `View` | Monta o estado visível para um jogador |

Onde está cada regra:

| Regra | Arquivo | Função central |
|---|---|---|
| Múltiplos por segmento e valor dos sócios | `company.go` | `revMultiple`, `enterpriseValue`, `equityValue` |
| Geração da empresa, do pedido e do piso | `company.go` | `genCompany` |
| Resposta, pista de afinidade e reviravolta | `questions.go` | `ask`, `twistFor`, `applyTwist` |
| Score e contraproposta | `score.go` | `valueFactor`, `personalAffinity`, `nicheAffinity`, `counterTerms` |
| Fim de rodada | `phases.go` | `resolveRound` |
| Um ano de uma empresa | `sim.go` | `stepYear` |
| Resultado final | `sim.go` | `runSimulation` |
| Lance e perguntas dos bots | `bots.go` | `botRead`, `botTerms`, `botQuestion`, `botBid` |

Erros de regra são do tipo `game.Error`, com um código estável para o frontend e uma mensagem em português para o jogador.

## 5. Máquina de fases

```
lobby ─▶ specialty ─▶ ┌─ pitch ─▶ questions ─┬─────────────▶ auction ⟲ ─┬─▶ verdict ─┐
                      │                      └▶ exclusive ─┬▶ auction   └▶ counter ──┤
                      │                                    └▶ verdict                │
                      └───────────────── próxima empresa ◀───────────────────────────┘
                                                              │ (última empresa)
                                                              ▼
                                           portfolio ─▶ simulation ─▶ results ─▶ lobby (jogar de novo)
```

| Fase | Duração | Avança antes se | Ao sair |
|---|---|---|---|
| `specialty` | 45 s | Todos têm especialidade e estilo | Sorteia o que faltou, distribui as fichas e gera as empresas |
| `pitch` | configurável (30 s) | Todos os online confirmaram | — |
| `questions` | configurável (40 s) | Todos os online encerraram, ou "chega de perguntas" | Vai para `exclusive` se houve "quero ouvir você primeiro" |
| `exclusive` | 20 s | O Shark escolhido ofertou ou abriu mão | Negócio fechado ou negociação normal |
| `auction` | 30 s, depois 20 s e 15 s | Todos os online jogaram na rodada | `resolveRound`: negócio, nova rodada, contraproposta final ou sem acordo |
| `counter` | 20 s | O Shark respondeu | Negócio, próximo da fila ou sem acordo |
| `verdict` | 10 s | Todos os online confirmaram | Próxima empresa ou `portfolio` |
| `portfolio` | 45 s | Todos os online confirmaram | Calcula os 4 anos e o resultado |
| `simulation` | 16, 30 ou 48 s | Nunca | — |
| `results` | sem limite | Líder pede "jogar de novo" | — |

O número de rodadas de `auction` é por empresa (`rounds`, de 1 a 3) e muda com as reviravoltas das perguntas.

Quem está offline não trava a mesa: as fases que esperam confirmação ignoram quem não dá sinal há 20 segundos.

## 6. Banco de dados

O estado de uma sala é pequeno (até 5 jogadores e 12 empresas) e é sempre lido e gravado inteiro. Por isso o esquema usa colunas tipadas para o que o servidor consulta e JSONB para o resto.

| Tabela | Chave | Colunas tipadas | JSONB |
|---|---|---|---|
| `rooms` | `id` | código, nome, visibilidade, vagas, `status`, líder, empresa atual, sequência e prazo da fase | `settings`; `game` (rodada, reação do fundador, contraproposta e fila, veredito, resultado) |
| `players` | `id` | sala, hash do token, apelido, avatar, assento, especialidade, estilo, reputação, fichas, caixa, dados de bot, presença | — |
| `companies` | `room_id, idx` | situação, vencedor, valor e participação do negócio | `pub` (ficha pública), `hidden` (o que só o servidor sabe), `sim` (os 4 anos) |
| `questions` | `room_id, seq` | — | `data` (tema, tom, resposta, reviravolta) |
| `offers` | `room_id, seq` | — | `data` (termos atuais e termos já revelados à mesa) |
| `feed` | `id` | sala, hora, tipo, texto | — |

Detalhes que importam:

- **`companies.hidden`** guarda perfil do fundador, valor justo, piso, números reais, humor do dia, afinidades e ofendidos. O tipo Go correspondente (`CompanyHidden`) não é lido por `view.go` nem por `bots.go`; um teste falha se for.
- **O token de sessão é guardado como hash SHA-256.** Um vazamento do banco não entrega sessões.
- **`last_seen` é gravado com `greatest(...)`.** O WebSocket marca presença sem travar a sala, e uma gravação da sala não pode voltar esse valor.
- **As restrições (`CHECK`) são rede de segurança**, não regra: caixa e fichas nunca negativos, reputação entre 1 e 5, `status` dentro da lista.
- **Gravar a sala** atualiza `rooms`, faz upsert dos jogadores e substitui empresas, perguntas e ofertas. É simples e barato nesse tamanho.

Há uma única migração, `0001_init.sql`. Ela foi reescrita para a v2, sem preservar dados antigos, porque o fork nunca teve ambiente publicado. A partir do primeiro deploy, toda mudança de esquema precisa ser um arquivo novo.

## 7. Serviço, agendador e tempo real

### Serviço (`internal/service`)

- `Create` e `Join` criam a sessão: geram um token de 32 bytes, guardam o hash e devolvem o token uma única vez.
- `Act` executa uma ação autenticada: trava, confere a sessão, roda a regra, roda `FixLeader` e `MaybeAdvance`, grava e avisa.
- `State` devolve o estado e marca presença. Só grava se algo mudou.
- `Tick` é o que o agendador chama.

### Agendador (`internal/scheduler`)

| Laço | Intervalo | O que procura |
|---|---|---|
| Rápido | 500 ms | Salas com prazo vencido e salas em partida com bots |
| Lento | 5 s | Salas com alguém presente nos últimos 2 minutos (líder que sumiu, jogador que caiu) |
| Limpeza | 1 h | Salas sem atividade há mais de `ROOM_TTL_HOURS` |

A partida anda mesmo sem ninguém com a página aberta. Os bots esperam de 2 a 4 segundos depois do início de cada fase e fazem uma pergunta por vez, para a mesa conseguir ler.

### Tempo real (`internal/realtime`)

- `GET /api/rooms/{id}/ws`. A primeira mensagem do cliente precisa ser `{"type":"auth","token":"…"}`, em até 5 segundos. O token não vai na URL para não aparecer em logs.
- O servidor envia `{"type":"state","state":{…}}` com o **estado inteiro** a cada mudança. Ele tem poucos KB, e isso elimina erros de sincronização.
- Enquanto a conexão está aberta, o servidor marca presença a cada 8 segundos.
- O cliente reconecta com espera crescente (1, 2, 4... até 15 s) e, enquanto isso, busca o estado a cada 3 segundos.

O hub vive na memória de um processo. Com uma instância do servidor isso basta.

## 8. API REST

Base `/api`. Ações de jogo exigem `Authorization: Bearer <token>` e devolvem o estado visto pelo jogador.

| Método e rota | Quem pode | Corpo |
|---|---|---|
| `GET /rooms/public` | Qualquer um | — |
| `POST /rooms` | Qualquer um | `nickname, avatar, name, is_public, max_players, settings` |
| `POST /rooms/join` | Qualquer um | `code, nickname, avatar, token?` |
| `GET /rooms/{id}/state` | Jogador | — |
| `GET /rooms/{id}/ws` | Jogador | WebSocket |
| `PATCH /rooms/{id}` | Líder, no lobby | `name, is_public, max_players, settings` |
| `POST /rooms/{id}/ready` | Jogador, no lobby | `ready` |
| `POST /rooms/{id}/kick` | Líder, no lobby | `player_id` |
| `POST /rooms/{id}/bots` | Líder, no lobby | `level`: `facil`, `medio` ou `dificil` |
| `DELETE /rooms/{id}/bots/{playerId}` | Líder, no lobby | — |
| `POST /rooms/{id}/start` | Líder, com 4 ou mais jogadores | — |
| `POST /rooms/{id}/specialty` | Jogador | `specialty` e/ou `style` |
| `POST /rooms/{id}/ack` | Jogador | `seq` |
| `POST /rooms/{id}/question` | Jogador | `theme, tone` |
| `POST /rooms/{id}/questions/done` | Jogador | — |
| `POST /rooms/{id}/offer` | Jogador | `action` (`offer`, `keep`, `wait`, `out`), `amount, percent` |
| `POST /rooms/{id}/counter` | Quem recebeu a contraproposta final | `accept` |
| `POST /rooms/{id}/play-again` | Líder, no resultado | — |
| `POST /rooms/{id}/leave` | Jogador | — |
| `POST /rooms/{id}/close` | Líder | — |
| `GET /healthz` | Qualquer um | — |

`settings`: `capital` (100 mil a 100 milhões), `companies` (6 a 12), `pitch_time`, `question_time`, `auction_time` (tempo da primeira rodada) e `sim_speed`. Valores fora do intervalo são ajustados no servidor.

Erros: `{"error":{"code":"…","message":"…"}}`.

| HTTP | Códigos |
|---|---|
| 400 | `invalid_input` |
| 401 | `invalid_session` |
| 403 | `not_leader`, `kicked` |
| 404 | `room_not_found` |
| 409 | `wrong_phase`, `not_your_turn`, `room_full`, `room_closed`, `nickname_taken`, `specialty_taken`, `game_started`, `not_enough_players`, `insufficient_cash`, `no_tokens`, `topic_asked`, `already_out` |
| 500 | `internal` (sem detalhes; o erro vai para o log) |

Ainda não há limite de requisições. O corpo é limitado a 16 KB.

## 9. O que cada jogador vê

`view.go` é o ponto mais sensível do servidor: um campo a mais ali é uma trapaça possível.

| Dado | Visível quando |
|---|---|
| Perfil do fundador, valor justo, piso, números reais, humor, afinidades, ofendidos | **Nunca** |
| Fila de contrapropostas (quem é consultado se o primeiro recusar) | **Nunca** |
| Nível de afinidade de uma resposta | Nunca como dado; só pelo texto da resposta |
| Empresas que ainda não se apresentaram | A partir da fase de carteiras |
| Números corrigidos de quem inflou as vendas | Depois da reviravolta "máscara caiu", para todos |
| A própria oferta | Sempre |
| Oferta de outro jogador | Só os termos já revelados no fim de uma rodada. Durante a rodada, só se ele já jogou |
| Valuation mínimo de uma proposta de fora | Depois da reviravolta "outra proposta na mesa" |
| Simulação e resultado | Só em `simulation` e `results` |
| Token de qualquer jogador | Nunca |
| Feed | Últimas 40 mensagens |

Cálculos derivados (margens, múltiplo pedido, selo de preço, valor antes e depois do aporte, fôlego) são feitos no servidor e vão prontos na ficha. O frontend só os desenha.

Os bots não têm acesso privilegiado: `bots.go` usa a ficha pública, o texto das respostas e o tom das respostas às próprias perguntas.

## 10. Frontend

| Arquivo | Papel |
|---|---|
| `lib/api.ts` | `fetch` para as ações e o cliente WebSocket. Um mapa liga o nome de cada ação à sua rota |
| `lib/useRoom.ts` | Mantém o estado da sala: aplica o que chega pelo WebSocket e pelas respostas das ações, descarta o que chega fora de ordem e corrige a diferença de relógio para as contagens regressivas |
| `lib/session.ts` | Sessão por aba (`sessionStorage`) e última sessão por sala (`localStorage`), para reconectar |
| `screens/Game.tsx` | A casca da partida: cabeçalho, cronômetro, lista de Sharks, feed e a tela da fase |
| `components/CompanyCard.tsx` | A ficha: cinco medidores, pedido, selo de preço e o extrato do ano |
| `phases/*.tsx` | Uma tela por fase. `Auction.tsx` cuida de `exclusive`, `auction` e `counter` |

Em desenvolvimento, o Vite encaminha `/api` (inclusive o WebSocket) para `localhost:8080`. Em produção, ou o próprio servidor Go entrega o frontend (`STATIC_DIR`), ou o site fica em outro domínio e `VITE_API_URL` aponta para o servidor.

## 11. Configuração e deploy

| Variável | Padrão | Descrição |
|---|---|---|
| `DATABASE_URL` | `postgres://sharks:sharks@localhost:5432/sharks?sslmode=disable` | Conexão com o Postgres |
| `PORT` | `8080` | Porta HTTP |
| `ALLOWED_ORIGINS` | vazio (qualquer origem) | Origens aceitas em CORS e no WebSocket. **Preencha em produção** |
| `STATIC_DIR` | vazio | Pasta do frontend compilado |
| `ROOM_TTL_HOURS` | `24` | Horas sem atividade até uma sala ser apagada |

A imagem Docker tem três estágios: compila o frontend, compila o Go e monta uma imagem Alpine com o binário e os arquivos estáticos. As migrações rodam na inicialização.

O host precisa aceitar WebSocket e manter o processo ligado. Se a plataforma suspender o servidor por inatividade, as fases vencidas avançam na primeira requisição depois da pausa.

Não há ambiente publicado.

## 12. Testes

| Onde | O que cobre |
|---|---|
| `internal/game` (sem banco) | 200 partidas completas com um humano ao acaso e um bot de cada nível; o exemplo de score do GAMEPLAY-V2; cada reviravolta; custo das perguntas; segredos em toda fase; proibição de `bots.go` e `view.go` lerem dados escondidos |
| `internal/httpapi` (Postgres real) | Lobby, permissões, reconexão, sessão inválida e uma partida inteira por HTTP com o WebSocket entregando todas as fases |
| CI | Formatação, `go vet`, os dois conjuntos de teste, build do frontend e build da imagem |

Invariantes verificadas em todas as partidas simuladas:

1. Capital inicial = caixa que sobrou + total investido, para cada jogador.
2. Dinheiro realizado = caixa + rendimento + dividendos + aquisições.
3. Patrimônio final = realizado + 75% do papel.
4. Quem não investe termina exatamente na linha do dinheiro parado.
5. Caixa, fichas e reputação nunca saem dos limites.
6. No máximo 3 perguntas por jogador e um tema por empresa; no máximo 2 reviravoltas; de 1 a 3 rodadas.
7. O piso nunca passa do valuation pedido.

O teste de partidas imprime um relatório de balanceamento (negócios por partida, falências, aquisições e patrimônio final sobre o dinheiro parado, por nível de bot). É com ele que os números de calibragem são ajustados.

Não há testes automáticos do frontend. As telas foram conferidas à mão no Chrome, em uma partida contra três bots.

## 13. Decisões

| Decisão | Alternativa descartada | Motivo |
|---|---|---|
| Regras em Go puro | Manter PL/pgSQL | Mais fácil de testar, depurar e revisar; roda milhares de partidas por segundo |
| Carregar e gravar a sala inteira | Consultas e gravações por campo | O estado é pequeno; o código de acesso fica curto e sem estados intermediários |
| JSONB para ficha, perguntas, ofertas e estado da partida | Colunas tipadas para tudo | Esses dados mudam de formato com as regras e nunca são consultados pelo banco |
| Enviar o estado inteiro | Enviar só as diferenças | Evita uma classe inteira de erros de sincronização |
| REST para ações e WebSocket só para estado | Tudo por WebSocket | Ações por HTTP têm resposta, código de erro e nova tentativa de graça |
| Token opaco com hash no banco | JWT | Pode ser invalidado na hora (expulsão) e não exige validação sem banco |
| Ofertas simultâneas, reveladas no fim da rodada | Ofertas ao vivo | Ninguém espera a vez e a latência não dá vantagem |
| Relógio lido depois da trava da sala | Relógio lido no início da requisição | Garante ordem total dos estados de uma sala |
| Sem modo P2P | Regras em WASM no navegador do criador | O host veria os dados escondidos; dois transportes para manter |

## 14. Limitações conhecidas

- **Uma instância só.** O hub WebSocket vive na memória. Para escalar na horizontal, falta avisar as outras instâncias (por exemplo com `LISTEN/NOTIFY`) e usar `FOR UPDATE SKIP LOCKED` no agendador.
- **Sem limite de requisições** por IP ou por sessão.
- **Sem testes automáticos de frontend.**
- **Sem semente por partida.** O acaso vem de um gerador do processo, então uma partida não pode ser reproduzida depois.
- **Uma migração reescrita.** Bancos criados antes da v2 precisam ser recriados.

## 15. O que muda quando o resto da v2 entrar

| Parte que falta | Mudança na arquitetura |
|---|---|
| Royalty, empréstimo e misto | A oferta ganha tipo e termos. O negócio deixa de caber em `deal_amount` e `deal_percent`: vale criar uma tabela `deals`, porque passa a existir mais de um contrato por empresa e eles geram pagamentos por anos |
| Oferta em dupla | Dois vencedores por empresa: mais um motivo para `deals` |
| Temporadas e ações de sócio | A simulação deixa de rodar de uma vez. Novas fases (`year`, `partner_action`), e os números de cada ano passam a ser estado guardado, não só resultado |
| Rodada de socorro e falência com ordem de pagamento | Nova fase (`rescue`) e a noção de credor |
| Dinheiro entrando ao longo da partida (dividendos, royalties, juros) | Um livro-caixa por jogador (`ledger`), para o caixa ser sempre a soma dos lançamentos |
| Due diligence | Nova fase, e um relatório que só o dono do acordo vê: mais uma regra em `view.go` |
| Cenário econômico e momentos de programa | Só regras e textos; a arquitetura não muda |

Nenhuma dessas mudanças mexe nos três princípios, no transporte ou no agendador.
