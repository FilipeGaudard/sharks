# Estado da documentação atual

Avaliação feita em 14/12/2026 sobre o commit mais recente da `main` (v0.3, bots).

## O que existe hoje

| Arquivo | Tamanho | O que cobre |
|---|---|---|
| `README.md` | 5,8 KB | Visão geral, os dois modos de servidor (P2P e Supabase), resumo das fases, arquitetura em tópicos, passo a passo do Supabase, como rodar e testar |
| `PROGRESS.md` | 2,0 KB | Diário de versões (v0.1 a v0.3), o que foi verificado, pendências e ideias |
| Comentários em `supabase/migrations/*.sql` | — | Cabeçalhos de seção e uma linha por função importante |
| Comentários em `src/lib/*.ts` | — | Um parágrafo no topo de cada módulo de transporte |
| Nomes dos testes em `tests/*.mjs` | — | Funcionam como uma lista informal de requisitos |

Não existe pasta `docs/`, referência de API, documento de regras, guia de contribuição nem licença.

## Pontos fortes

- **O README responde "o que é" e "como rodo" em menos de um minuto.** A tabela dos dois modos de servidor é clara.
- **O passo a passo do Supabase é executável.** Cada passo diz onde clicar e o que colar.
- **O `PROGRESS.md` separa "feito e verificado" de "pendente".** Isso evita que alguém assuma que o Supabase já foi testado.
- **Os comentários do SQL explicam o porquê das decisões de segurança** (schema não exposto, `SECURITY DEFINER`, sinal mínimo no Realtime).

## Lacunas

### Gameplay

1. **As fórmulas não estão escritas em lugar nenhum.** Quem quiser saber como o empreendedor decide, como a empresa é avaliada ou qual a chance de falência precisa ler 1.400 linhas de PL/pgSQL.
2. **A máquina de fases não está documentada.** Faltam as fases `counter`, `verdict` e `closed`, os tempos fixos (45 s, 10 s) e as condições de avanço antecipado.
3. **Não há guia para o jogador.** O jogo não explica o que cada pergunta revela nem como ler os números de uma empresa.
4. **Os bots estão descritos em uma linha.** A diferença real entre Cauteloso, Equilibrado e Agressivo não aparece.

### Técnica

5. **Não há referência das 18 funções RPC** (parâmetros, quem pode chamar, erros possíveis).
6. **O formato do estado (`GameState`) só existe como tipo TypeScript.** Não está dito quais campos ficam escondidos em cada fase.
7. **O modelo de dados não tem diagrama nem dicionário.** As colunas `pub`, `hidden`, `sim`, `counter` e `verdict` são JSONB sem esquema descrito.
8. **O protocolo P2P não está documentado** (ações `rpc`, `hi`, `sig`, canal `lobby-v1`).
9. **Não há registro de decisões.** Por que as regras ficam em SQL? Por que P2P é o padrão? Isso está só na cabeça de vocês.
10. **Faltam `LICENSE`, `CONTRIBUTING` e um guia de como adicionar uma pergunta, um evento ou um segmento.**

### Divergências entre o README e o código

| README diz | Código faz |
|---|---|
| "as crises pesam 40% menos" para o especialista | **Todo** evento negativo pesa 40% menos, e todo evento positivo rende 10% a mais (`run_simulation`) |
| Lobby tem "status PRONTO" | O líder pode iniciar sem ninguém estar pronto. `start_game` só exige 4 jogadores |
| "Bots rodam no servidor" | Os bots só agem quando algum cliente chama uma RPC. Sem cliente conectado, nada anda |
| "O empreendedor aceita, recusa ou faz uma contraproposta" | Só a **melhor** oferta é avaliada. Se o melhor ofertante recusa a contraproposta, a segunda melhor oferta nunca é considerada |
| Lista de testes cita "9 testes" no `PROGRESS.md` | Hoje são 13 (9 de regras e 4 de bots) |

## Como a documentação muda com Go + React + PostgreSQL

| Tema | Hoje | Com backend em Go |
|---|---|---|
| Onde ficam as regras | PL/pgSQL (`supabase/migrations`) | Pacote Go `internal/game` |
| Modos de servidor | P2P (padrão) e Supabase | Um só: servidor Go. **O modo P2P deixa de existir** |
| Contrato cliente-servidor | RPC do PostgREST, descrito no SQL | API REST e WebSocket, descritos em documento próprio |
| Avanço de fase | Um cliente precisa chamar `get_state` | Agendador no servidor, independente dos clientes |
| Sincronização | Realtime do Supabase, WebRTC ou polling | WebSocket |
| Configuração | Variáveis do GitHub e painel do Supabase | Variáveis de ambiente do servidor |
| Deploy | GitHub Pages (grátis) | Pages para o front e um host pago ou gratuito limitado para o Go e o Postgres |
| Testes | SQL real no PGlite | Testes unitários em Go e de integração com Postgres real |

A documentação completa para essa arquitetura está em dois arquivos:

- [GAMEPLAY.md](GAMEPLAY.md): regras, fórmulas e guia do jogador. Vale para qualquer arquitetura.
- [ARQUITETURA.md](ARQUITETURA.md): documentação técnica para Go, React e PostgreSQL.
- [GAMEPLAY-V2.md](GAMEPLAY-V2.md): proposta de novas regras, menos repetitivas e com valuation, economia e contabilidade realistas.
