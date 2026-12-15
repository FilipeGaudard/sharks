# Progresso — SHARKS

## 2026-11-30 — v0.1

**Feito e verificado**
- Regras completas do servidor em SQL (`supabase/migrations/0001_sharks.sql`): salas, lobby, líder, especialidades, empresas aleatórias, perguntas, leilão secreto/aberto, contraproposta, simulação, ranking, jogar de novo.
- `npm run test:rpc`: 9 testes passando, repetidos 8x, com caminhos aleatórios.
- `npm run build`: sem erros de tipo.
- Partida ponta a ponta com 4 abas no servidor local (PGlite): criar sala, entrar pelo link, configurar, pronto, iniciar, especialidades, pitch, perguntas (com perda de vez), leilão secreto, negócio fechado, carteiras, simulação e ranking.

## 2026-11-30 — v0.2: modo P2P

- Sem Supabase o jogo roda em P2P: o criador hospeda o mesmo SQL no PGlite (IndexedDB) e os convidados falam com ele via WebRTC (Trystero/Nostr).
- Verificado no build de produção local com 4 abas e relays públicos reais: criar sala, entrar pelo link, entrar pela lista pública, criador recarregando no lobby (a sala volta), partida completa até o ranking.
- Limitação: se o criador fechar a página de vez, a sala para até ele voltar (Reconectar).

## 2026-11-30 — v0.3: bots

- Líder adiciona/remove 🤖 bots no lobby (`0002_bots.sql`, idempotente; o host P2P aplica sozinho).
- Bots no servidor: especialidade, perguntas, ofertas (por personalidade) e contrapropostas, sem ler dados escondidos.
- Verificado: 13 testes (5x), 6 partidas simuladas (bots compraram 32 de 48 empresas), e 1 aba contra 3 bots até o ranking no build de produção P2P.

**Pendente**
- Testado no link publicado (eunathhan.github.io/sharks) com 2 abas na mesma máquina: criar sala privada e entrar pelo convite. Falta um teste entre máquinas/redes diferentes (ex.: celular no 4G).
- Supabase continua opcional; não foi testado num projeto real.

**Ideias para próximas versões**
- Ofertas conjuntas de 2 Sharks na mesma empresa.
- Chat/emotes na mesa.
- Limpeza automática de salas antigas (pg_cron).
- Mais variedade de perguntas e eventos.

## 2026-12-15 — fork: arquitetura Go + React + PostgreSQL

Feito no fork `FilipeGaudard/sharks`, branch `arquitetura-go`. As regras do jogo continuam as da v0.3.

**Feito e verificado**
- Regras portadas do PL/pgSQL para Go (`backend/internal/game`), sem dependência de banco ou rede.
- Servidor Go com API REST, WebSocket (estado enviado a cada mudança) e agendador (prazos, bots, líder ausente, limpeza de salas).
- PostgreSQL só como armazenamento; migrações embutidas no binário.
- Frontend movido para `frontend/`, falando com a API. Removidos o modo P2P, o PGlite e o cliente Supabase (o pacote JS caiu para 279 KB).
- `go vet` e `go test ./...` passando, incluindo testes de API contra um Postgres real.
- Partida completa no servidor real com 1 jogador por script HTTP e 3 bots: 3 empresas em 91 s, com o agendador avançando as fases.
- Imagem Docker construída; servidor respondeu em `/healthz`, entregou o frontend e a lista de salas.
- Conferido no navegador (Chrome), com o servidor entregando o frontend: criar sala, lobby atualizando pelo WebSocket, bots, partida de 3 empresas até o ranking, recarregar a página no meio da partida, queda e volta do servidor (o aviso aparece e a conexão volta em cerca de 1,5 s) e "jogar de novo".

**Pendente**
- Jogar com dois ou mais humanos, em abas e em máquinas diferentes.
- Publicar em algum host e testar entre redes diferentes.
- Limite de requisições; suporte a mais de uma instância do servidor.
- Regras da v2 (`docs/GAMEPLAY-V2.md`).

## 2026-12-15 — fork: núcleo das regras v2

No branch `arquitetura-go`. As regras da v0.3 foram substituídas.

**Feito e verificado**
- Empresa com ficha financeira (DRE e balanço resumidos), cinco estágios, valuation por múltiplos do segmento, pedido e piso do fundador.
- Shark com especialidade, estilo e reputação.
- Perguntas com tema e tom, fichas para a partida, pista de afinidade na resposta e sete reviravoltas que mudam o fluxo.
- Score do empreendedor (valor × afinidade pessoal × afinidade de nicho × humor do dia), negociação em 1 a 3 rodadas, contraproposta e consulta à segunda melhor oferta.
- Simulação de 4 anos por caixa, com dividendos, falência, aquisição e pontuação que separa dinheiro realizado de papel.
- Bots em três níveis, sem acesso a dados escondidos.
- Telas refeitas: montar o Shark, ficha com medidores e extrato, perguntas, negociação, simulação e ranking.
- `go test ./...` passando (200 partidas simuladas, score, reviravoltas, segredos e API com Postgres real). Uma partida completa jogada no Chrome contra três bots.

**Balanceamento (200 partidas simuladas)**
- Patrimônio final sobre o dinheiro parado: bot fácil 1,00; médio 1,02; difícil 1,03; jogador ao acaso 0,94.
- 90% das empresas fecham negócio; das vendidas, 8% quebram e 15% são adquiridas.

**Pendente**
- Royalty, empréstimo, dupla, relâmpago, due diligence, temporadas, ações de sócio, cenário econômico e momentos de programa.
- Partidas com gente de verdade para ajustar o balanceamento.

## 2026-12-15 — fork: mais conteúdo

- Produtos: de 6 para 14 por segmento (84 no total). Mais nomes de fundador, cidades, começos e objetivos de história, e nomes de bot.
- Respostas: cada resposta tem duas ou três redações; as reações de afinidade passaram de 9 para 18; os eventos de mercado têm três textos cada.
- Pitch gerado no servidor, com abertura e fechamento que mudam conforme o perfil do fundador. É a primeira pista do perfil.
- A lista de riscos da v0.3, que não era mais usada, foi removida.

**Correção do balanceamento.** Os números do registro anterior (fácil 1,00; médio 1,02; difícil 1,03) vinham de 200 partidas e eram ruído. Em 3.000 partidas: fácil 1,02; médio 1,02; difícil 1,03; jogador ao acaso 0,91. Os níveis de bot ainda não se distinguem pelo resultado.

## 2026-12-15 — fork: níveis de bot que pesam no resultado

- Fácil: acredita em parte no valor pedido, oferta a fatia pedida sem negociar e ignora uma em cada três empresas.
- Médio e difícil: corrigem a avaliação pelas respostas sobre clientes, proteção e time (o difícil com o dobro do peso).
- Difícil: desconta empresas com caixa no fim ou sem vendas e exige mais margem de segurança.
- 1.000 partidas simuladas: fácil 0,94; médio 1,01; difícil 1,03 sobre o dinheiro parado. Um teste falha se a ordem se inverter.

## 2026-12-15 — fork: preparação do deploy

- `render.yaml` (servidor + Postgres), workflow `pages.yml` (site no GitHub Pages) e `docs/DEPLOY.md` com o passo a passo.
- Testado localmente: site servido em uma origem e em subpasta (`/sharks/`), servidor em outra, com `ALLOWED_ORIGINS` restrito. Criar sala, adicionar bot e WebSocket funcionaram; uma origem não autorizada não recebe permissão de CORS.
- Não testado: o `render.yaml` numa conta do Render e o workflow do Pages no GitHub.
