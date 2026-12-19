# SHARKS — Proposta de gameplay v2

**Status: proposta. Nada aqui está implementado.** As regras em vigor estão em [GAMEPLAY.md](GAMEPLAY.md).

Objetivos da revisão:

1. **Menos repetição.** Hoje as 8 empresas passam pelo mesmo ciclo, com a mesma decisão.
2. **Mais realismo** em valuation, economia e contabilidade.
3. **Mais programa.** Trazer para a mesa o que acontece no Shark Tank de verdade.

Todos os números deste documento são **calibragem inicial de jogo**, escolhidos para parecerem plausíveis. Não são dados de mercado e devem ser ajustados com partidas de teste.

## 1. Diagnóstico da v0.3

### Por que cansa

| Causa | Efeito |
|---|---|
| Toda empresa segue pitch → 1 pergunta → 1 lance fechado → veredito | Na terceira empresa o jogador já viu tudo |
| A única decisão é "quanto por quantos %" | Não há leitura de mesa nem blefe |
| As respostas têm 3 tons fixos por pergunta | Depois de duas partidas o jogador decora as frases |
| A simulação é um filme de 30 segundos | Depois do leilão ninguém decide mais nada |
| Os Sharks não interagem entre si | Poderia ser um jogo solo |

### Onde foge da realidade

| Na v0.3 | No mundo real |
|---|---|
| Faturamento = 1% a 3,5% do valuation, ou seja, a empresa pede de 30 a 100 vezes a receita | Pequenas empresas negociam a poucas vezes a receita ou a um múltiplo do lucro |
| O pedido depende do capital dos jogadores | O pedido depende de quanto a empresa precisa e de quanto o fundador acha que ela vale |
| O valor real é "valuation pedido × fator escondido" | O valor vem dos fundamentos: receita, margem, crescimento, dívida e caixa |
| O dinheiro investido some | O aporte entra no caixa da empresa e financia o crescimento |
| A empresa quebra quando o "valor" cai abaixo de 8% | Empresa quebra quando **acaba o caixa** |
| A dívida é um número decorativo | Dívida cobra juros e é paga antes dos sócios na falência |
| Só existe compra de participação | O programa tem royalty, empréstimo, acordos mistos e ofertas em dupla |
| Um lance fechado e o fundador decide por fórmula | Ofertas abertas, Sharks saindo um a um, contraproposta e guerra de ofertas |
| Negócio fechado é definitivo | Muitos acordos do programa mudam ou caem na due diligence |
| O retorno é "participação × valor" no fim | O retorno vem de dividendos, royalties, juros e da venda da empresa. Participação que não foi vendida é valor no papel |
| Dinheiro parado não rende | Dinheiro parado rende juros. Esse é o adversário de todo investidor |

## 2. O que vem do programa

| No programa | No jogo v2 | Seção |
|---|---|---|
| "Peço R$ 300 mil por 10% da empresa" → "Então você vale R$ 3 milhões?" | A ficha calcula o valuation e os múltiplos do pedido | 4 |
| Sharks perguntam vendas, custo, margem, dívida | Perguntas livres por tema, com respostas em números | 6 |
| "Estou fora", um a um | Sair é público e definitivo para aquela empresa | 7 |
| Ofertas abertas e guerra de ofertas | Negociação em até 3 rodadas, com ofertas reveladas | 7 |
| Royalty até recuperar o investimento | Novo tipo de acordo | 5 |
| Empréstimo em vez de participação | Novo tipo de acordo | 5 |
| Dois Sharks entram juntos | Oferta em dupla | 7 |
| "Você tem 10 segundos para decidir" | Oferta relâmpago, uma por Shark por partida | 7 |
| O Shark certo vale mais que o dinheiro | Valor estratégico do especialista pesa na escolha do fundador | 7 |
| Fundador teimoso recusa tudo e vai embora | Perfis de fundador | 3 |
| O acordo cai depois da gravação | Fase de due diligence | 8 |
| Quadros de "como está a empresa hoje" | O tempo passa entre blocos de pitches e as empresas voltam com resultados | 9 e 10 |

Os Sharks do jogo são personagens próprios. Não usamos nomes nem imagem dos investidores reais.

## 3. A empresa

### 3.1 Ficha financeira

Cada empresa tem um demonstrativo de resultado (DRE) dos últimos 12 meses e um balanço resumido. Tudo o que o jogo simula sai desses números.

**DRE resumido**

| Linha | Como se calcula |
|---|---|
| Receita líquida | Vendas, já sem impostos sobre vendas |
| (−) Custo do produto ou serviço | Receita × (1 − margem bruta) |
| **= Lucro bruto** | |
| (−) Despesas operacionais | Marketing, pessoal e administrativo |
| **= EBITDA** | Lucro da operação |
| (−) Juros | Dívida × taxa de juros |
| (−) Imposto sobre o lucro | Alíquota única simplificada de 15%, só se houver lucro |
| **= Lucro líquido** | |

**Balanço resumido**

| Linha | Papel no jogo |
|---|---|
| Caixa | Se zerar, a empresa quebra ou precisa de socorro |
| Estoque e contas a receber | Viram dinheiro na liquidação, com desconto |
| Dívida | Cobra juros todo ano e é paga antes dos sócios |
| Dívida líquida | Dívida − caixa. Entra na conta do valuation |

**Indicadores derivados**, calculados pela interface: margem bruta, margem EBITDA, crescimento da receita, fôlego de caixa em meses (para quem queima caixa) e, quando fizer sentido, custo de aquisição de cliente (CAC) e valor do cliente ao longo do tempo (LTV).

### 3.2 Estágios

O estágio muda o que importa na análise. É a principal fonte de variedade entre empresas.

| Estágio | Perfil | Como se avalia | Risco típico |
|---|---|---|---|
| Ideia | Sem receita ou quase. Protótipo e fundador | Não há múltiplo. Vale o time, o mercado e a proteção | Nunca vender |
| Tração | Receita pequena crescendo rápido, lucro perto de zero | Múltiplo de receita | Acabar o caixa antes de dar lucro |
| Crescimento | Receita relevante, queima caixa para crescer | Múltiplo de receita, de olho no CAC | Precisar de nova rodada e diluir os sócios |
| Lucrativa | Cresce pouco, dá lucro e distribui dividendos | Múltiplo de EBITDA | Pagar caro por algo que não cresce |
| Em apuros | Boa receita, dívida alta, caixa no fim | Valor da operação menos a dívida | Quebrar; mas é onde estão as pechinchas |

### 3.3 Segmentos

O segmento define a economia do negócio.

| Segmento | Margem bruta | Capital de giro | Múltiplo de receita | Múltiplo de EBITDA |
|---|---|---|---|---|
| Tecnologia | 65% a 85% | Baixo (2%) | 2,5 a 7 | 10 a 18 |
| Finanças | 40% a 70% | Médio (8%) | 2 a 5 | 8 a 14 |
| Moda | 45% a 65% | Alto (18%) | 0,8 a 2,2 | 5 a 9 |
| Alimentação | 35% a 60% | Médio (10%) | 0,8 a 2 | 5 a 9 |
| Imobiliário | 25% a 45% | Muito alto (25%) | 1 a 3 | 6 a 10 |
| Varejo | 20% a 40% | Alto (15%) | 0,4 a 1,2 | 4 a 7 |

Capital de giro é a parte do crescimento da receita que fica presa em estoque e prazo de clientes. Uma loja que cresce R$ 1 milhão precisa de R$ 150 mil a mais em caixa só para girar. É por isso que empresas que crescem rápido quebram mesmo dando lucro.

Dentro da faixa, o múltiplo sobe com o crescimento e com a margem bruta.

### 3.4 O fundador

Cada fundador tem um perfil que o pitch deixa transparecer. O perfil muda a negociação, não a qualidade da empresa.

| Perfil | Pedido | Na negociação |
|---|---|---|
| Pé no chão | Perto do valor justo | Fecha rápido com oferta razoável |
| Sonhador | 2 a 3 vezes o valor justo | Cede bastante se for pressionado |
| Teimoso | Alto | Quase não cede. Pode sair sem acordo |
| Desesperado | Qualquer | Aceita muito abaixo do pedido. O caixa está acabando |
| Vendedor | Alto, com números inflados | Bom de palco. A due diligence mostra a verdade |

## 4. Valuation

### 4.1 Antes e depois do aporte

"R$ 300 mil por 10%" significa:

- **Valuation pós-aporte (post-money)** = 300.000 ÷ 10% = R$ 3.000.000.
- **Valuation pré-aporte (pre-money)** = 3.000.000 − 300.000 = R$ 2.700.000.

O dinheiro **entra no caixa da empresa**. Não vai para o bolso do fundador. A interface mostra os dois valores ao lado de qualquer pedido ou oferta.

### 4.2 Valor da operação e valor dos sócios

- **Valor da operação** = múltiplo × receita (ou múltiplo × EBITDA, nas lucrativas).
- **Valor dos sócios** = valor da operação − dívida líquida.

Duas empresas com a mesma receita e o mesmo múltiplo valem diferente se uma delas deve ao banco. Na v0.3 a dívida não afetava nada.

### 4.3 Valor justo, pedido e piso

O servidor calcula três números. Só o pedido é público.

| Número | Cálculo | Quem vê |
|---|---|---|
| Valor justo | Múltiplo do segmento (ajustado por crescimento e margem) × receita − dívida líquida, com ruído de ±15% | Ninguém |
| Pedido | Valor justo × otimismo do fundador (0,9 a 3, conforme o perfil) | Todos |
| Piso | Valor justo × 0,75 a 1,1 (conforme o perfil), reduzido em até 30% se o fôlego de caixa for menor que 6 meses | Ninguém |

O valor do aporte pedido vem da necessidade da empresa: de 12 a 18 meses de queima de caixa, ou o custo do plano de expansão. O porte das empresas é sorteado para que os pedidos fiquem entre 5% e 40% do capital inicial dos Sharks.

**A habilidade do jogador passa a ser a de um investidor de verdade:** olhar a ficha, estimar o múltiplo razoável, descontar a dívida e comparar com o pedido. A ficha já mostra "pede 2,3× a receita" para ninguém precisar de calculadora.

## 5. Tipos de acordo

| Tipo | O Shark dá | O Shark recebe | Fundador gosta? |
|---|---|---|---|
| Participação | Dinheiro | % da empresa: dividendos e parte da venda | É o padrão |
| Royalty | Dinheiro | % da receita todo ano, até receber um teto (por exemplo, 1,5× o aporte) | Não. Come a margem |
| Empréstimo | Dinheiro | Juros anuais e o principal no fim. É pago antes dos sócios na falência | Sim, se a empresa gera caixa. Não dilui |
| Misto | Dinheiro | Menos participação, mais um royalty ou juros | Depende |

Regras:

- Royalty e juros saem do caixa da empresa. Um royalty alto pode quebrar uma empresa de margem baixa, e o Shark perde junto.
- A participação total dos Sharks em uma empresa não passa de 49%, salvo com fundador desesperado.
- Empresas no estágio Ideia não aceitam royalty nem empréstimo, porque não têm receita para pagar.

O tipo de acordo vira uma decisão de verdade. Empresa lucrativa que não cresce combina com royalty ou empréstimo. Empresa de tecnologia em crescimento combina com participação. Empresa em apuros combina com empréstimo, porque ele tem prioridade se ela quebrar.

## 6. Perguntas

Sai o "3 opções, 1 por empresa". Entra um orçamento de perguntas.

- Cada Shark tem **fichas de pergunta para a partida inteira**: 1,5 por empresa, arredondado para cima (12 fichas para 8 empresas).
- Em cada empresa, o Shark pode gastar de 0 a 3 fichas. **Onde cavar fundo passa a ser uma escolha.**
- As respostas são públicas, como no programa. Perguntar ajuda a mesa toda; guardar a ficha é uma aposta.
- As respostas trazem **números**, não frases prontas.

| Tema | O que revela |
|---|---|
| Vendas | Receita mês a mês dos últimos 12 meses (mostra sazonalidade e se o crescimento é recente) |
| Custos | Custo unitário, preço e margem bruta real |
| Clientes | CAC, recompra e concentração (quanto da receita vem do maior cliente) |
| Caixa e dívida | Fôlego em meses, taxa de juros e vencimento da dívida |
| Proteção | Patente, marca, contrato de exclusividade ou nada |
| Time | Quem toca o negócio e se o fundador se dedica em tempo integral |
| Uso do dinheiro | Para onde vai o aporte. Define o efeito dele no crescimento |
| Sócios | Quem já é sócio e se alguma rodada anterior deu direitos especiais |

O fundador de perfil **Vendedor** arredonda os números para cima (de 10% a 30%). A ficha pública dele também vem inflada. Só a due diligence mostra o valor real.

## 7. Negociação

Sai o lance fechado único. Entra uma negociação aberta de até 3 rodadas. O modo de propostas secretas continua como opção da sala.

### 7.1 Rodadas

| Rodada | Tempo | O que cada Shark faz, ao mesmo tempo |
|---|---|---|
| 1. Abertura | 30 s | **Ofertar**, **esperar** (uma vez só) ou **sair** |
| 2. Reação | 20 s | Melhorar a oferta, propor dupla a outro Shark, manter ou sair |
| 3. Decisão final | 15 s | Última oferta ou sair |

No fim de cada rodada todas as ofertas são reveladas e o fundador reage:

- **Aceita** uma oferta, e a negociação termina.
- **Faz contraproposta** às duas melhores, dizendo em público o que quer ("menos participação", "sem royalty").
- **Recusa tudo** e segue para a próxima rodada, se houver.

Sair é público e definitivo para aquela empresa. Quando todos saem, não há acordo. Muitas empresas se resolvem na primeira rodada, então o tempo médio por empresa fica parecido com o de hoje.

### 7.2 Como o fundador compara as ofertas

Cada oferta recebe uma nota. O fundador aceita a melhor se a nota for 1 ou mais.

```
nota = valuation pré-aporte da oferta ÷ piso
       × (1 + valor estratégico)
       × (1 − penalidades)
```

| Fator | Efeito |
|---|---|
| Shark especialista no segmento | +10% |
| Oferta em dupla com um especialista | +5% |
| Cada 1% de royalty sobre a receita | −8% |
| Empréstimo no lugar de participação | +10% se a empresa gera caixa; inaceitável se queima caixa |
| Valor do aporte abaixo de 70% do pedido | Inaceitável. O plano não fecha |
| Participação total acima de 49% | Inaceitável, salvo fundador desesperado |

A cada rodada sem acordo, o piso do fundador cai 5% (10% se for Sonhador, 0% se for Teimoso). Esperar pode baratear o negócio, mas dá tempo para outro Shark levar.

### 7.3 Oferta relâmpago

Uma vez por partida, cada Shark pode fazer uma oferta relâmpago **durante o pitch ou as perguntas**, antes de a negociação abrir. O fundador decide na hora, com exigência 5% maior que a normal. Se aceitar, a empresa sai da mesa e ninguém mais oferta.

Serve para tirar da disputa uma empresa boa antes que as perguntas mostrem isso a todos.

### 7.4 Oferta em dupla

Na rodada 2 ou 3, um Shark pode convidar outro para dividir uma oferta. Os dois dividem o aporte e a participação em partes iguais. Permite entrar em empresas grandes demais para um só e somar o bônus de especialista.

## 8. Due diligence

Acordo fechado no palco ainda não é dinheiro transferido. Depois de cada bloco de pitches, cada Shark recebe o **relatório de auditoria** das empresas em que fechou acordo, com os números verdadeiros.

| Situação | Opções do Shark |
|---|---|
| Os números batem | O acordo é confirmado |
| Diferença de até 15% | Confirmar ou **renegociar**: o valuation cai na proporção da diferença, e o fundador aceita |
| Diferença acima de 15%, ou problema escondido (dívida não declarada, processo, cliente único) | Confirmar, renegociar ou **desistir** e receber o dinheiro de volta |

Só o Shark do acordo vê o relatório. Os outros ficam sabendo apenas se o acordo foi confirmado, renegociado ou cancelado.

## 9. O tempo passa: simulação por caixa

### 9.1 Temporadas

A partida deixa de ser "todos os pitches e depois um filme". Ela é dividida em **temporadas**, e um ano passa entre uma e outra.

```
Temporada 1: pitches 1 a 3 → due diligence → ANO 1
Temporada 2: pitches 4 a 6 → due diligence → ANO 2
Temporada 3: pitches 7 e 8 → due diligence → ANO 3 → ANO 4 → resultado
```

Isso quebra a repetição e traz os quadros de atualização do programa: o jogador vê como foi a primeira compra antes de fazer a quarta. Quem investiu cedo tem mais tempo de retorno; quem guardou dinheiro compra com mais informação.

### 9.2 Um ano de uma empresa

Para cada empresa, a cada ano:

1. **Receita** = receita anterior × (1 + crescimento). O crescimento parte do histórico e perde 20% de força a cada ano. Somam-se o efeito do aporte (conforme o uso do dinheiro), a ajuda do Shark, o evento do ano e o cenário econômico.
2. **Lucro bruto** = receita × margem bruta.
3. **Despesas operacionais** crescem 60% do que a receita cresce. É assim que empresas ganham margem quando crescem.
4. **EBITDA** = lucro bruto − despesas.
5. Pagam-se **juros**, **royalties** e **imposto** (15% do lucro, se houver).
6. O **capital de giro** consome caixa: crescimento da receita × percentual do segmento.
7. **Caixa final** = caixa inicial + EBITDA − juros − royalties − imposto − capital de giro.
8. Se sobrar caixa e houver lucro, empresas no estágio Lucrativa **distribuem dividendos**: de 30% a 50% do lucro líquido, na proporção de cada sócio.

### 9.3 Quando o caixa acaba

Caixa negativo abre uma **rodada de socorro**, só para os Sharks que já são sócios ou credores:

- **Aportar de novo** por participação, a um valuation 40% menor que o atual. Quem não acompanha é **diluído**.
- **Emprestar**, com prioridade sobre as dívidas antigas.
- **Não fazer nada.** Se ninguém socorrer, a empresa quebra.

**Na falência, a ordem de pagamento é a da vida real:**

1. Vende-se o que há: caixa, 50% do estoque e 70% das contas a receber.
2. Pagam-se as dívidas, inclusive os empréstimos dos Sharks, na proporção de cada uma.
3. Se sobrar, os sócios dividem. Quase nunca sobra.

Por isso emprestar a uma empresa arriscada perde menos do que comprar participação.

### 9.4 Cenário econômico

A cada ano sorteia-se um cenário, visível a todos, que afeta todas as empresas.

| Cenário | Efeito |
|---|---|
| Estável | Nenhum |
| Juros em alta | Múltiplos caem 20%, dívidas ficam mais caras, e o dinheiro parado rende mais |
| Juros em baixa | Múltiplos sobem 20%, e o dinheiro parado rende menos |
| Recessão | Receita de Varejo, Moda e Imobiliário cai; Alimentação resiste |
| Onda de um segmento | Um segmento sorteado cresce mais e seus múltiplos sobem 30% |

Os eventos por empresa da v0.3 continuam, mas agora mexem em linhas da ficha. "Viralizou" aumenta a receita. "Aumento de custos" derruba a margem bruta. "Perda de cliente importante" pesa mais em quem tem receita concentrada. Os riscos da ficha deixam de ser decorativos: cada um aumenta a chance de um evento específico.

### 9.5 Ações de sócio

A simulação deixa de ser passiva. Em cada ano, cada Shark escolhe **uma** ação (20 segundos):

| Ação | Efeito |
|---|---|
| Abrir portas | +8 pontos de crescimento em uma empresa da carteira (+15 na sua especialidade) |
| Cobrar eficiência | +3 pontos de margem EBITDA e −5 de crescimento |
| Aportar mais | Compra mais participação ao valuation atual. O dinheiro entra no caixa |
| Vender participação | Vende sua parte a um comprador externo por 20% abaixo do valuation atual. Vira dinheiro na hora |
| Nenhuma | — |

### 9.6 Saídas

- **Aquisição.** Uma empresa pode receber proposta de compra, a um prêmio de 20% a 60% sobre o valor justo do momento. O fundador aceita se o prêmio for de pelo menos 30%. Paga-se a dívida, e os sócios dividem o resto em dinheiro.
- **Venda da participação**, pela ação de sócio acima.
- **Fim do jogo.** O que não foi vendido é valor no papel.

## 10. Pontuação

```
Patrimônio final = caixa
                 + participações não vendidas × valor dos sócios × 75%
                 + empréstimos e royalties a receber × 90%
```

- **Caixa** inclui tudo o que foi recebido: dividendos, royalties, juros, vendas e aquisições.
- O desconto de 25% nas participações é o **desconto de liquidez**: participação em empresa fechada não vira dinheiro pelo valor cheio.
- **Dinheiro parado rende juros** todo ano (6% por padrão, variando com o cenário).

A tela final mostra três colunas por Shark: patrimônio final, quanto dele é **dinheiro realizado** e quanto é **papel**. Mostra também uma linha de referência: **quanto renderia deixar todo o capital parado**. Ganhar do último colocado não basta; o Shark de verdade precisa ganhar dessa linha.

## 11. Variedade

### 11.1 Momentos de programa

Cada pitch tem 35% de chance de trazer um momento. O jogador nunca sabe qual vem.

| Momento | O que muda |
|---|---|
| A demonstração falhou | O piso do fundador cai 10%. A empresa não é pior por isso |
| História de vida | Só emoção. É a armadilha de investir com o coração |
| Já tenho um investidor | Um sócio anterior tem 20%. Sobra menos para negociar |
| Pedido absurdo | Fundador Sonhador pede 3× o valor justo. Vale insistir |
| Um Shark em especial | O fundador veio por causa de um segmento. O bônus do especialista dobra |
| Encomenda na mão | Contrato grande assinado. Garante o crescimento do ano 1, mas exige capital de giro |
| Quero licenciar | Inventor sem empresa. Só aceita royalty |
| Concorrente no tanque | A empresa seguinte é rival direta desta. Só uma das duas cresce bem |
| De volta ao tanque | Uma empresa que ficou sem acordo volta um ano depois, com números reais e novo pedido |

### 11.2 O que deixa de ser igual entre empresas

| Antes | Depois |
|---|---|
| Mesma análise para todas | Cinco estágios, cada um com seu método de avaliação |
| Mesma decisão (valor e %) | Quatro tipos de acordo, dupla, relâmpago, esperar ou sair |
| Uma pergunta obrigatória | Orçamento de fichas: cavar fundo ou guardar |
| Leilão em um passo | De uma a três rodadas, conforme a disputa |
| Pitches em fila e simulação no fim | Temporadas intercaladas com anos e empresas que voltam |
| Depois do leilão, só assistir | Due diligence, socorro, ações de sócio e venda |

## 12. Exemplo completo

**Grão Natural**: marmitas saudáveis por assinatura. Segmento Alimentação, estágio Tração, fundadora Pé no chão com um toque de Sonhadora.

| DRE (12 meses) | R$ |
|---|---|
| Receita líquida | 1.200.000 |
| Custo do produto | −540.000 |
| **Lucro bruto (55%)** | **660.000** |
| Despesas operacionais | −600.000 |
| **EBITDA (5%)** | **60.000** |
| Juros (16% sobre a dívida) | −24.000 |
| Imposto (15%) | −5.400 |
| **Lucro líquido** | **30.600** |

Balanço: caixa de R$ 80.000 e dívida de R$ 150.000. A dívida líquida é de R$ 70.000. Crescimento de 40% ao ano.

**O pedido:** R$ 300.000 por 10%.

- Pós-aporte: R$ 3.000.000. Pré-aporte: R$ 2.700.000.
- Valor da operação implícito: 2.700.000 + 70.000 = R$ 2.770.000, ou **2,3× a receita**.
- A faixa de Alimentação vai de 0,8 a 2. O pedido está acima do teto.

**O que o servidor sabe:** múltiplo justo de 1,5. Valor da operação de R$ 1.800.000 e valor justo dos sócios de R$ 1.730.000. O piso é 85% disso: R$ 1.470.000.

**Rodada 1:**

| Shark | Oferta | Pré-aporte | Ajuste | Nota |
|---|---|---|---|---|
| A (especialista em Alimentação) | R$ 300 mil por 16% | 1.575.000 | +10% | 1.732.500 ÷ 1.470.000 = **1,18** |
| B | R$ 300 mil por 12%, mais royalty de 3% da receita | 2.200.000 | −24% | 1.672.000 ÷ 1.470.000 = **1,14** |
| C | R$ 150 mil por 8% | — | Menos de 70% do aporte pedido | Inaceitável |
| D | Sai | — | — | — |

A fundadora aceita a oferta de A. O valuation nominal de B era maior, mas o royalty e a falta de especialidade pesaram.

**Ano 1**, com A usando "abrir portas" (+15 pontos):

- Receita: 1.200.000 × 1,55 = R$ 1.860.000.
- Lucro bruto (55%): R$ 1.023.000.
- Despesas: 600.000 × (1 + 60% × 55%) = R$ 798.000.
- EBITDA: R$ 225.000 (12%). A margem subiu porque as despesas cresceram menos que a receita.
- Juros de R$ 24.000 e imposto de R$ 30.150.
- Capital de giro: 660.000 × 10% = R$ 66.000.
- Caixa: 80.000 + 300.000 + 225.000 − 24.000 − 30.150 − 66.000 = R$ 484.850.

Valor da operação a 1,5× a receita: R$ 2.790.000. A empresa agora tem mais caixa do que dívida (R$ 334.850 de sobra), então o valor dos sócios é R$ 3.124.850. Os 16% de A valem R$ 499.976 no papel e R$ 374.982 com o desconto de liquidez, para R$ 300.000 investidos.

## 13. Bots

Os bots passam a avaliar como um analista simples: estimam o múltiplo pelo segmento, crescimento e margem, descontam a dívida líquida e comparam com o pedido. Continuam sem ler dados escondidos.

| Estilo | Erro de avaliação | Acordos preferidos | Na negociação |
|---|---|---|---|
| Cauteloso | ±10% | Empréstimo e royalty; evita o estágio Ideia | Sai cedo |
| Equilibrado | ±15% | Participação | Melhora a oferta uma vez |
| Agressivo | ±25% | Participação; usa a oferta relâmpago | Vai até a rodada 3 |

## 14. Impacto na implementação

| Área | Mudança |
|---|---|
| Modelo de dados | A empresa ganha DRE e balanço por ano. Novas tabelas de acordos (tipo e termos), rodadas de negociação e ações de sócio |
| Máquina de fases | Novas fases: rodadas de negociação, due diligence, ano, socorro e ação de sócio |
| Interface | Ficha financeira, calculadora de valuation, construtor de oferta por tipo e painel da carteira ano a ano |
| Bots | Reescrita da avaliação e das decisões novas |
| Testes | Propriedades novas: caixa confere com a DRE, soma das participações ≤ 100%, ordem de pagamento na falência |

O [ARQUITETURA.md](ARQUITETURA.md) descreve o esquema e a API da v0.3. Ele precisa ser atualizado para esta proposta depois que vocês decidirem o que entra.

### Ordem sugerida

| Etapa | O que entra | Por quê primeiro |
|---|---|---|
| 1 | Ficha financeira, valuation por múltiplos, pré e pós-aporte, simulação por caixa | É a base do realismo. Não muda o fluxo da partida |
| 2 | Negociação aberta em rodadas e perfis de fundador | Maior ganho contra a repetição |
| 3 | Temporadas, ações de sócio e pontuação com liquidez | Torna a simulação jogável |
| 4 | Royalty, empréstimo e oferta em dupla | Dependem da simulação por caixa |
| 5 | Due diligence, fichas de pergunta e momentos de programa | Tempero |

## 15. Decisões em aberto

1. **Duração.** Com rodadas e ações de sócio, a partida de 8 empresas deve passar de 30 minutos. Vale reduzir o padrão para 6 empresas?
2. **Complexidade.** A ficha financeira assusta quem nunca viu uma DRE. Vale um modo "simples" que mostra só receita, lucro, dívida e o múltiplo já calculado?
3. **Perguntas públicas ou privadas?** Públicas imitam o programa. Privadas premiam quem pergunta.
4. **Votação na aquisição.** Hoje o fundador decide sozinho. Os Sharks sócios deveriam votar?
5. **Imposto sobre ganho de capital.** Ficou de fora para não pesar. Entra?

## 16. Glossário

| Termo | Significado |
|---|---|
| DRE | Demonstrativo de resultado: receita, custos e lucro de um período |
| Margem bruta | Lucro bruto ÷ receita. Quanto sobra de cada venda depois do custo do produto |
| EBITDA | Lucro da operação, antes de juros, impostos, depreciação e amortização |
| Múltiplo | Quantas vezes a receita ou o EBITDA a empresa vale |
| Pré e pós-aporte | Valor da empresa antes e depois de receber o dinheiro do investidor |
| Dívida líquida | Dívida menos caixa |
| Capital de giro | Dinheiro preso em estoque e prazo de clientes |
| Fôlego de caixa | Meses que a empresa aguenta com o caixa atual |
| CAC e LTV | Custo para conquistar um cliente e quanto ele rende ao longo do tempo |
| Diluição | Redução da sua porcentagem quando entram novos aportes |
| Royalty | Porcentagem da receita paga ao investidor |
| Due diligence | Auditoria feita antes de transferir o dinheiro |
| Desconto de liquidez | Abatimento por um ativo ser difícil de vender |
