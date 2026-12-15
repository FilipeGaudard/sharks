# SHARKS — Documentação de gameplay

Este documento descreve as regras como estão implementadas na v0.3 (`0001_sharks.sql` e `0002_bots.sql`). Ele vale para qualquer arquitetura: uma reescrita em Go deve reproduzir exatamente estes números.

Há uma proposta de revisão destas regras, com negociação aberta e finanças realistas, em [GAMEPLAY-V2.md](GAMEPLAY-V2.md).

Convenções:

- `rnd(a, b)` é um número real uniforme entre `a` e `b`.
- `rint(a, b)` é um inteiro uniforme entre `a` e `b`, inclusive.
- `clamp(v, lo, hi)` limita `v` ao intervalo.
- "Valuation pedido" é o valor da empresa implícito no pedido do empreendedor.

## 1. Visão geral

SHARKS é um jogo para 4 ou 5 investidores (os Sharks). Todos começam com o mesmo capital. Uma série de empresas fictícias se apresenta, uma por vez. Para cada empresa, os Sharks leem o pitch, fazem perguntas e disputam um leilão. No fim, o mercado é simulado por 4 trimestres.

**Vence quem tiver o maior patrimônio final:** o dinheiro que sobrou mais o valor das participações compradas.

Uma partida padrão (8 empresas) dura de 15 a 25 minutos.

## 2. Sala e lobby

### Criar e entrar

| Regra | Valor |
|---|---|
| Nome da sala | 3 a 32 caracteres |
| Jogadores | 4 ou 5 lugares |
| Código da sala | 6 caracteres, sem `I`, `O`, `0` e `1` para evitar confusão |
| Apelido | 2 a 16 caracteres, único na sala (sem diferenciar maiúsculas) |
| Avatar | 8 opções (0 a 7) |
| Visibilidade | Pública (aparece na lista) ou privada (só por código ou link) |

Uma sala pública aparece na lista enquanto estiver no lobby, tiver vaga, tiver sido atualizada nas últimas 2 horas e tiver alguém visto nos últimos 60 segundos. A lista mostra no máximo 50 salas.

### Configurações da partida

| Configuração | Padrão | Mínimo | Máximo |
|---|---|---|---|
| Capital inicial de cada Shark | R$ 1.000.000 | R$ 100.000 | R$ 100.000.000 |
| Número de empresas | 8 | 3 | 12 |
| Tempo do pitch | 45 s | 10 s | 180 s |
| Tempo por pergunta | 25 s | 10 s | 120 s |
| Tempo do leilão | 45 s | 15 s | 180 s |
| Velocidade da simulação | normal (30 s) | rápida (16 s) | lenta (48 s) |
| Propostas secretas | sim | — | — |

Valores fora do intervalo são ajustados para o limite mais próximo.

### Líder

- Quem cria a sala é o líder (👑) e já entra como "pronto".
- Só o líder altera configurações, expulsa jogadores, adiciona e remove bots, inicia a partida, encerra a sala e pede "jogar de novo".
- Quando o líder muda uma configuração, todos os outros voltam para "aguardando".
- Expulsar só é possível no lobby. Quem foi expulso não consegue voltar.
- Se o líder sai ou fica 45 segundos sem sinal, a liderança passa para o humano online de menor assento. Bots nunca viram líder.
- Se não sobrar nenhum humano, a sala é encerrada.

### Iniciar

A partida exige **pelo menos 4 jogadores** (bots contam). O status "pronto" é informativo: o líder pode iniciar mesmo que alguém não tenha confirmado.

Depois do início ninguém novo entra. Quem já estava na sala pode reconectar com a sessão salva no navegador.

### Presença

Um jogador é considerado online se o servidor recebeu sinal dele nos últimos 20 segundos. Jogadores offline não travam a partida: as fases que esperam confirmação ignoram quem está offline, e o tempo da fase continua valendo.

## 3. Fases da partida

```
lobby → especialidade → ┌ pitch → perguntas → leilão ─┬→ veredito ┐ → carteiras → simulação → resultado
                        │                             └→ contraproposta ┘
                        └──────────── repete para cada empresa ──────────┘
```

| Fase | Duração | Termina antes se |
|---|---|---|
| Especialidade | 45 s | Todos escolheram |
| Pitch | configurável (45 s) | Todos os online clicaram em continuar |
| Perguntas | configurável (25 s) por Shark | O Shark da vez perguntou |
| Leilão | configurável (45 s) | Todos os online enviaram oferta ou passaram |
| Contraproposta | o maior entre 20 s e metade do tempo do leilão | O Shark respondeu |
| Veredito | 10 s | Todos os online clicaram em continuar |
| Carteiras | 45 s | Todos os online clicaram em continuar |
| Simulação | 16, 30 ou 48 s | Nunca |
| Resultado | sem limite | O líder pede "jogar de novo" |

## 4. Especialidades

Cada Shark escolhe um de seis segmentos. **Não pode haver dois Sharks com a mesma especialidade.** Quem não escolher em 45 segundos recebe uma especialidade livre ao acaso.

Segmentos: Varejo, Tecnologia, Alimentação, Imobiliário, Moda e Finanças.

Vantagens do especialista em empresas do seu segmento:

| Momento | Vantagem |
|---|---|
| Leilão | A oferta vale **15% a mais** aos olhos do empreendedor |
| Simulação, todo trimestre | **+4 pontos percentuais** de crescimento |
| Simulação, evento negativo | O impacto é reduzido em **40%** |
| Simulação, evento positivo | O ganho aumenta em **10%** |

A proposta de aquisição não recebe o bônus de 10%.

## 5. Empresas

As empresas são geradas ao acaso no início de cada partida. Os segmentos são distribuídos de forma que todos apareçam antes de algum se repetir.

### Atributos escondidos

Cada empresa tem cinco notas que os jogadores não veem:

| Atributo | Intervalo | Significado |
|---|---|---|
| Gestão | 15 a 95 | Qualidade de quem toca o negócio |
| Finanças | 10 a 95 | Saúde do caixa e das margens |
| Crescimento | 10 a 98 | Potencial real de crescer |
| Risco | 5 a 90 | Quanto maior, pior |
| Concorrência | 5 a 95 | Quanto maior, pior |

Delas saem quatro valores, também escondidos:

- **Qualidade** = média de Gestão, Finanças, Crescimento, (100 − Risco) e (100 − Concorrência).
- **Fator de valor justo** = `clamp(0,40 + Qualidade/100 × 1,15 + rnd(−0,18; 0,18); 0,25; 1,9)`. Diz quanto a empresa vale de verdade em relação ao que pede. Abaixo de 1, ela está cara.
- **Flexibilidade** = `rnd(0,70; 0,95)`. É a fração do valuation pedido que o empreendedor aceita.
- **Chance de aquisição** = `rint(0; 60)`.

Uma empresa de qualidade 50 tem fator médio de 0,975. Ou seja, **a empresa mediana vale mais ou menos o que pede**; acima de qualidade 52 ela tende a ser barata.

### Dados públicos (a ficha do pitch)

| Dado | Como é gerado | O que indica |
|---|---|---|
| Pedido (valor) | Capital inicial × `rnd(12%; 42%)`, arredondado para R$ 10 mil | Nada sobre a qualidade |
| Pedido (participação) | `rint(5%; 35%)` | Nada sobre a qualidade |
| Valuation pedido | Valor ÷ participação | — |
| Faturamento | Valuation × `rnd(1,0%; 3,5%)` | Nada sobre a qualidade |
| Lucro | Faturamento × margem, onde margem = `clamp((Finanças − 40)/260 ± 0,06; −25%; 35%)` | **Finanças** |
| Crescimento (%) | `clamp(Crescimento/6 ± 4; 0; 30)` | **Crescimento** |
| Dívida | Faturamento × `rnd(0; 7)` × (1 − Finanças/120) | **Finanças** (com muito ruído) |
| Potencial de mercado | Crescimento ± 20: abaixo de 35 Baixo, de 60 Médio, de 82 Alto, senão Gigante | **Crescimento** (com ruído) |
| Clientes | Faixa por segmento | Nada |
| Dois riscos | Sorteados de uma lista de 12 | Nada (são só texto) |
| Nome, fundador, cidade, produto, história | Sorteados | Nada |

**Gestão, Risco e Concorrência não aparecem na ficha.** Só as perguntas revelam esses três.

## 6. Perguntas

Cada Shark faz **uma pergunta por empresa**, na sua vez. O servidor oferece 3 opções entre as 12 perguntas que ainda não foram feitas para aquela empresa. Todos veem a pergunta e a resposta.

A ordem segue os assentos, e o primeiro a perguntar muda a cada empresa. Quem não perguntar no tempo perde a vez.

As respostas têm três tons. O atributo é comparado com dois cortes: **66 ou mais** dá a resposta boa, **38 a 65** a resposta morna e **abaixo de 38** a resposta ruim.

| Pergunta | Revela | Resposta boa contém | Resposta ruim contém |
|---|---|---|---|
| Qual é a sua margem de lucro de verdade? | Finanças | "custos estão sob controle" | "fecham no vermelho" |
| Como vocês vão pagar essas dívidas? | Finanças | "dívida é pequena... caixa saudável" | "apagar incêndio com o banco" |
| Quem são seus concorrentes? | Concorrência | "quase não temos concorrentes" | "os grandes estão de olho" |
| Vocês têm algo que ninguém consegue copiar? | Concorrência | "patente registrada" | "não temos nada protegido" |
| Quem toca o dia a dia da empresa? | Gestão | "time de gestão experiente" | "sou eu que faço tudo" |
| Como é a sua equipe hoje? | Gestão | "baixa rotatividade" | "metade entrou este mês" |
| Esse crescimento é sustentável? | Crescimento | "fila de espera de clientes" | "mercado meio saturado" |
| Qual é o maior risco do seu negócio? | Risco | "o risco é baixo" | "a operação para" |
| Seus clientes voltam a comprar? | Média de Gestão e Crescimento | "mais de 70% compram de novo" | "recompra ainda é baixa" |
| O que você vai fazer com o dinheiro? | Média de Gestão e Crescimento | "plano detalhado" | "contas atrasadas" |
| Por que sua empresa vale tudo isso? | Flexibilidade | "aberto a negociar" (abaixo de 0,80) | "não vou entregar barato" (0,80 ou mais) |
| Alguém já quis comprar a sua empresa? | Chance de aquisição | "uma empresa grande já sondou" (35 ou mais) | "ainda não" |

## 7. Leilão

Cada Shark envia uma oferta (valor e participação) ou passa.

| Regra | Valor |
|---|---|
| Valor mínimo | R$ 1.000 |
| Valor máximo | O saldo do Shark |
| Participação | 1% a 80%, com uma casa decimal |
| Passar | Enviar valor zero |

O Shark pode alterar a oferta enquanto o leilão estiver aberto. O leilão fecha quando o tempo acaba ou quando o último Shark online envia a sua.

- **Propostas secretas (padrão):** os outros só veem que você enviou. Os valores aparecem depois que o leilão fecha.
- **Propostas abertas:** todos veem os valores na hora.

### Como o empreendedor decide

1. Cada oferta vira um **valuation efetivo**: `valor × 100 ÷ participação`. Se o Shark é especialista no segmento, multiplica por 1,15.
2. Ofertas acima do saldo atual do Shark são descartadas.
3. O empreendedor olha **só para a melhor oferta**: maior valuation efetivo, depois maior valor, depois a que chegou primeiro.
4. A decisão segue esta tabela:

| Condição | Resultado |
|---|---|
| Valuation efetivo ≥ Flexibilidade × valuation pedido **e** valor ≥ 50% do pedido | **Negócio fechado** |
| Senão, valuation efetivo ≥ 55% do valuation pedido | **Contraproposta** para esse Shark |
| Senão | **Sem acordo** ("achou as ofertas baixas demais") |
| Ninguém ofertou | **Sem acordo** |

Consequências práticas:

- Você nunca precisa pagar o valuation pedido. Entre 70% e 95% dele já fecha, conforme a flexibilidade.
- Oferecer menos da metade do dinheiro pedido nunca fecha direto, por melhor que seja o valuation.
- Cada empresa tem um único investidor. Não há sociedade entre Sharks.
- Se o melhor ofertante recusa a contraproposta, a empresa sai sem acordo. A segunda melhor oferta não é consultada.

### Contraproposta

O empreendedor pede:

- **Valor:** o maior entre a sua oferta e 50% do pedido (arredondado para cima em R$ 1.000). Se você não tiver esse saldo, ele mantém o valor que você ofereceu.
- **Participação:** `valor × 100 ÷ alvo`, onde o alvo é `valuation pedido × (Flexibilidade + 1) ÷ 2`. A participação nunca passa da que você ofereceu.

Só o Shark que recebeu a contraproposta responde. Se aceitar, o negócio fecha. Se recusar ou o tempo acabar, a empresa sai sem acordo.

O dinheiro sai do saldo no momento em que o negócio fecha, e o saldo é conferido de novo nessa hora.

## 8. Carteiras

Depois da última empresa, todos veem quem comprou o quê, por quanto e quanto dinheiro sobrou. É a última parada antes da simulação.

## 9. Simulação

Todas as empresas são simuladas por 4 trimestres, inclusive as que ninguém comprou.

**Valor inicial** = valuation pedido × fator de valor justo. É aqui que uma compra cara ou barata aparece: o valor real pode começar bem abaixo ou bem acima do que foi pago.

**A cada trimestre:**

1. Crescimento base = `(Qualidade − 50) ÷ 450 + rnd(−6%; +6%)`, mais 4 pontos se o dono é especialista. Uma empresa de qualidade 80 cresce em média 6,7% por trimestre; uma de qualidade 20 encolhe 6,7%.
2. Sorteia-se um evento (tabela abaixo).
3. Novo valor = valor × (1 + crescimento base + efeito do evento).
4. Se o valor cair abaixo de **8% do valuation pedido**, a empresa **vai à falência**: valor zero e fim da simulação para ela.

### Eventos

Primeiro se testa a aquisição. Se não ocorrer, há 42% de chance de um dos outros eventos.

| Evento | Chance por trimestre | Efeito |
|---|---|---|
| 🏦 Aquisição | Chance de aquisição ÷ 450 (de 0% a 13,3%) | +30% a +100%, e a simulação da empresa termina |
| 📱 Viralizou | 42% × 13% | +25% a +60% |
| 👋 Perda de clientes | 42% × 13% | −10% a −25% |
| 📝 Grande contrato | 42% × 14% | +15% a +35% |
| 💸 Crise financeira | 42% × (100 − Finanças) ÷ 600 (de 0,8% a 15%) | −20% a −45% |
| 🗺️ Expansão | 42% × (22% − chance de crise) | +10% a +30%, multiplicado por Crescimento ÷ 60 |
| ⚔️ Concorrente forte | 42% × Concorrência ÷ 400 (de 1,3% a 23,8%) | −10% a −30% |
| 📦 Aumento de custos | 42% × o que sobrar | −5% a −15% |

Em 58% dos trimestres sem aquisição não acontece evento nenhum.

### Resultado de cada investimento

- **Valor da participação** = valor final da empresa × sua participação.
- **Lucro ou prejuízo** = valor da participação − valor investido.

Durante a fase de simulação a tela revela os trimestres aos poucos, mas o resultado já foi calculado no servidor no início da fase.

## 10. Resultado

**Patrimônio final = saldo que sobrou + soma do valor das participações.**

O ranking ordena pelo patrimônio final. A tela mostra, por Shark, o capital inicial, o total investido, o saldo restante e o lucro ou prejuízo sobre o capital inicial. Mostra também o desfecho de cada empresa: cresceu, encolheu, faliu ou foi vendida.

Não investir em nada garante terminar exatamente com o capital inicial. Isso vence quem perdeu dinheiro e perde de quem lucrou.

O líder pode pedir "jogar de novo". A sala volta ao lobby com os mesmos jogadores e as mesmas configurações.

## 11. Bots

O líder pode preencher vagas com bots no lobby. Cada bot recebe ao acaso um nome (Bot Barracuda, Bot Megalodon...) e um estilo.

Os bots **não leem os atributos escondidos**. Eles usam a ficha pública, o texto das respostas e a própria especialidade. Um teste automático garante isso.

### Comportamento

- Agem de 2 a 4 segundos depois do início de cada fase.
- Escolhem uma especialidade livre ao acaso.
- Nas perguntas, preferem nesta ordem: dívidas, margem, concorrência, gestão, crescimento, risco, clientes, uso do dinheiro, patente, equipe, valuation e saída.

### Como o bot avalia uma empresa

Ele calcula uma nota de 0 a 1:

| Peso | Componente |
|---|---|
| 25% | Margem de lucro: (margem + 10%) ÷ 40%, limitada a 0–1 |
| 25% | Crescimento ÷ 25%, limitado a 0–1 |
| 20% | Potencial de mercado: Gigante 1, Alto 0,75, Médio 0,5, Baixo 0,2 |
| 15% | Pouca dívida: 1 − dívida ÷ (6 × faturamento) |
| 7,5% | Constante |
| ± | Sentimento das respostas: +0,07 por expressão boa e −0,09 por expressão ruim, limitado entre −0,35 e +0,30 |

Valor estimado = valuation pedido × (0,45 + 1,15 × nota), com +12% se o bot é especialista e uma variação de ±7% a cada leilão.

### Estilos

| Estilo | Margem de segurança exigida | Parte do saldo que arrisca por empresa |
|---|---|---|
| Cauteloso | Paga até valor estimado ÷ 1,15 | 35% |
| Equilibrado | Paga até o valor estimado | 50% |
| Agressivo | Paga até valor estimado ÷ 0,85 | 70% |

Na última empresa todos os estilos arriscam 100% do saldo.

- **Oferta:** o valor é o menor entre o pedido e o orçamento, arredondado para baixo em R$ 1.000. A participação é valor ÷ valuation que o bot aceita pagar (nunca acima de 105% do valuation pedido).
- **Passa** se o valuation que aceita pagar é menor que 60% do pedido, ou se o orçamento não cobre metade do pedido.
- **Contraproposta:** aceita se o valuation implícito couber no valor estimado com 5% de tolerância e houver saldo.

## 12. Guia rápido de estratégia

1. **Olhe lucro e crescimento primeiro.** São os dois números públicos mais ligados à qualidade real.
2. **Use as perguntas para o que a ficha não mostra:** gestão, risco e concorrência.
3. **Pergunte sobre o valuation.** A resposta diz se dá para oferecer perto de 70% ou se é preciso chegar perto de 95%.
4. **Pergunte sobre a saída** quando a empresa parecer boa. Uma aquisição pode dobrar o valor.
5. **Dispute as empresas da sua especialidade.** Você ganha o leilão oferecendo 13% menos que os outros e ainda cresce 4 pontos a mais por trimestre.
6. **Ofereça pelo menos metade do dinheiro pedido.** Abaixo disso o negócio não fecha direto.
7. **Guarde saldo.** O pedido de cada empresa fica entre 12% e 42% do capital inicial, então o dinheiro dá para duas a quatro compras.
8. **Finanças baixas e concorrência alta aumentam a chance de crise e de falência.** Uma falência zera o investimento.

## 13. Ideias em aberto

Do `PROGRESS.md`: ofertas conjuntas de dois Sharks, chat e emotes, mais variedade de perguntas e eventos.

Pontos de balanceamento que valem um teste:

- A segunda melhor oferta nunca é consultada. Isso pune a mesa inteira quando um jogador faz uma oferta alta e recusa a contraproposta.
- Não investir é uma estratégia segura que termina no meio do ranking. Pode valer um custo de oportunidade (inflação sobre o saldo parado, por exemplo).
- Os dois "riscos" da ficha são decorativos. Poderiam ter ligação com os eventos da simulação.
