# SHARKS — Proposta de gameplay v2

**Status: o núcleo está implementado no fork `FilipeGaudard/sharks`, branch `arquitetura-go`.** As regras do jogo original (v0.3) estão em [GAMEPLAY.md](GAMEPLAY.md).

| Parte | Seção | Situação |
|---|---|---|
| Ficha financeira, estágios, segmentos e perfis de fundador | 3 | Implementado |
| Especialidade, estilo e reputação do Shark | 3.5 | Implementado. A reputação só muda durante os pitches (recusar contraproposta, desmascarar fundador), porque os anos são simulados no fim |
| Valuation, pedido e piso | 4 | Implementado |
| Perguntas com tom, pista de afinidade e reviravoltas | 6 | Implementado, menos a reviravolta "abriu o jogo" |
| Score e negociação em rodadas | 7.1 e 7.2 | Implementado |
| Simulação por caixa, dividendos, falência e aquisição | 9.2 e 9.6 | Implementado, com os 4 anos calculados de uma vez |
| Pontuação com liquidez e dinheiro parado | 10 | Implementado |
| Bots em três níveis | 13 | Implementado |
| Royalty, empréstimo e misto | 5 | Não implementado |
| Oferta relâmpago e oferta em dupla | 7.3 e 7.4 | Não implementado |
| Due diligence | 8 | Não implementado |
| Temporadas, socorro, cenário econômico e ações de sócio | 9.1, 9.3, 9.4 e 9.5 | Não implementado |
| Momentos de programa | 11.1 | Não implementado |

Diferenças entre o texto e o código: a fase de perguntas tem um tempo único para todos (não por pergunta); o desconto do piso em "máscara caiu", "abalado" e "brilhou" segue este documento; os números de crescimento foram calibrados pelo relatório dos testes e podem divergir dos exemplos.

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

### 3.1.1 Como a ficha aparece na tela

É um jogo, não uma planilha. A tela nunca mostra a DRE crua.

**Ficha resumida (padrão):** cinco medidores e um selo.

| Medidor | O que mostra | Leitura rápida |
|---|---|---|
| 💰 Vendas | Receita dos últimos 12 meses | Barra com o porte da empresa |
| 📈 Ritmo | Crescimento da receita | Seta: caindo, andando, correndo ou voando |
| 🥧 Sobra | Margem de lucro da operação | Fatia de pizza: de cada R$ 100 vendidos, quanto fica |
| 🏦 Dívida | Dívida líquida comparada às vendas | Peso: leve, médio ou pesado |
| ⛽ Fôlego | Meses de caixa | Tanque de combustível; "cheio" se a empresa gera caixa |
| 🏷️ Selo de preço | Múltiplo pedido comparado à faixa do segmento | "Pechincha", "preço justo", "salgado" ou "delirante" |

O selo de preço compara o pedido com a faixa pública do segmento, não com o valor justo escondido. Um pedido "salgado" pode valer a pena se a empresa for excepcional.

**Ficha completa (um toque):** os mesmos números em formato de **extrato**: "entrou R$ 1,2 mi de vendas → saiu R$ 540 mil de custo → sobrou R$ 660 mil → ...", uma linha por etapa, com barras coloridas. Mesma informação da DRE, lida de cima para baixo como uma conta de padaria.

Medidores que o jogador ainda não revelou por pergunta aparecem com faixa aproximada ("entre 40% e 60%") em vez do número exato.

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

### 3.5 O Shark

Cada jogador define seu Shark em três eixos. Os três pesam na escolha do empreendedor.

**Especialidade.** Um dos seis segmentos, sem repetição na mesa (como hoje).

**Estilo.** Escolhido no início da partida; pode repetir entre jogadores. O estilo muda como o Shark pergunta e com que tipo de fundador ele se dá bem.

| Estilo | Como é | Poder nas perguntas |
|---|---|---|
| 🧭 Mentor | Acolhe e orienta | Pergunta acolhedora: o fundador se abre e revela um dado a mais |
| 🔪 Negociador duro | Pressiona os números | Pergunta de pressão: pode desmontar número inflado e derrubar o piso |
| 🔧 Mão na massa | Quer operar junto | Pergunta prática: revela o problema operacional e o efeito real do aporte |
| 🤫 Investidor silencioso | Dá o dinheiro e não atrapalha | Pergunta pouco, mas cada pergunta custa meia ficha |

**Reputação.** De 1 a 5 estrelas, visível a todos. Todos começam com 3.

| Acontecimento | Efeito |
|---|---|
| Empresa da carteira fecha um ano crescendo | +½ estrela |
| Aquisição de uma empresa da carteira | +1 estrela |
| Recusar a contraproposta do fundador | −½ estrela |
| Desistir de um acordo na due diligence | −1 estrela (sem perda, se houve problema escondido) |
| Empresa da carteira vai à falência | −½ estrela |

A reputação cria memória entre as empresas: quem trata mal um fundador paga por isso com os próximos.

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

As perguntas deixam de ser só coleta de informação. **Toda pergunta faz três coisas:** revela um dado, mexe na relação entre o fundador e quem perguntou, e pode causar uma reviravolta que muda o resto da rodada.

### 6.1 Fichas de pergunta

- Cada Shark tem **fichas para a partida inteira**: 1,5 por empresa, arredondado para cima (9 fichas para 6 empresas, 18 para 12).
- Em cada empresa, o Shark gasta de 0 a 3 fichas. Onde cavar fundo passa a ser uma escolha.
- A fase de perguntas é aberta: quem quiser pergunta, em qualquer ordem, até o tempo acabar ou todos passarem.
- Pergunta e resposta são públicas, como no programa.

### 6.2 Temas

| Tema | O que revela |
|---|---|
| Vendas | Receita mês a mês: sazonalidade e se o crescimento é recente |
| Custos | Custo unitário, preço e margem bruta real |
| Clientes | CAC, recompra e quanto da receita vem do maior cliente |
| Caixa e dívida | Fôlego em meses, juros e vencimento da dívida |
| Proteção | Patente, marca, contrato de exclusividade ou nada |
| Time | Quem toca o negócio e se o fundador se dedica em tempo integral |
| Uso do dinheiro | Para onde vai o aporte e o efeito dele no crescimento |
| Sócios | Quem já é sócio e se há outra proposta na mesa |
| Preço | Por que a empresa vale o que pede. Indica o quanto o fundador cede |

### 6.3 O tom da pergunta

Ao perguntar, o Shark escolhe o tom. O tom do seu estilo é gratuito; outro tom custa meia ficha a mais.

| Tom | Efeito na resposta | Risco |
|---|---|---|
| Acolhedor | O fundador revela o dado e mais um do mesmo tema | Fundador Vendedor aproveita para enfeitar |
| De pressão | Resposta sem enfeite. Número inflado tem chance de cair | Irrita Teimoso e Sonhador: afinidade cai |
| Prático | Revela também o que o fundador faria no dia seguinte ao aporte | Nenhum; revela menos número |
| Neutro | Só o dado pedido | Nenhum |

### 6.4 A pista de afinidade

A resposta sempre vem com uma **reação do fundador a quem perguntou**. É assim que a afinidade pessoal aparece, sem número na tela.

| Afinidade do fundador por quem perguntou | Como a resposta soa |
|---|---|
| Alta (acima de 1,04) | Chama o Shark pelo nome, elogia, se alonga: "Que bom que foi você quem perguntou..." |
| Neutra | Resposta direta, sem floreio |
| Baixa (abaixo de 0,96) | Curta e seca, olha para os outros: "Como eu já disse no pitch..." |

Os textos variam, para o jogador aprender a ler o tom em vez de decorar frases. Perguntar passa a ter um valor só de quem pergunta, mesmo com a resposta sendo pública.

Cada pergunta também **move** a afinidade de quem perguntou: de +0,01 a +0,03 se o tom combina com o perfil do fundador, e de −0,01 a −0,03 se não combina.

### 6.5 Reviravoltas

Uma pergunta pode disparar uma reviravolta, anunciada a toda a mesa com destaque. O que dispara é a combinação de tema, tom e os dados escondidos da empresa. Há no máximo duas por empresa.

| Reviravolta | O que dispara | O que muda no fluxo |
|---|---|---|
| 🎭 **Máscara caiu** | Pressão em Vendas ou Custos de um fundador que inflou os números | A ficha é corrigida na frente de todos. O piso cai 15%. Quem perguntou ganha ½ estrela |
| 😰 **Fundador abalado** | Pressão no ponto fraco da empresa (dívida alta, cliente único, sem proteção) | A negociação perde uma rodada. O piso cai 5% |
| 🌟 **Brilhou no palco** | Qualquer tom no ponto forte da empresa | O piso sobe 5% e a negociação ganha uma rodada extra de guerra de ofertas |
| 🤝 **"Quero ouvir você primeiro"** | Tom que combina com o perfil, feito por um Shark de afinidade alta | Esse Shark faz uma oferta exclusiva antes da negociação. Se o fundador aceitar, a empresa sai da mesa |
| 📨 **Outra proposta na mesa** | Tema Sócios, quando existe investidor de fora interessado | O fundador revela um valuation mínimo. Ofertas abaixo dele são recusadas sem contraproposta, e a negociação tem uma rodada só |
| 🚪 **"Chega de perguntas"** | Terceira pergunta de pressão seguida, ou qualquer pressão em um Teimoso já irritado | A fase de perguntas acaba na hora. As fichas não usadas ficam com os jogadores |
| 🔓 **Abriu o jogo** | Tom acolhedor ou prático em Uso do dinheiro ou Caixa | O fundador passa a aceitar empréstimo ou royalty sem penalidade nesta negociação |
| 💔 **Ofendido** | Pressão no tema Preço de um Sonhador ou Teimoso | O fundador não aceita oferta de quem perguntou nesta empresa, a menos que seja a única |

Efeitos em cadeia:

- **O número de rodadas da negociação deixa de ser fixo.** Começa em 2 e as reviravoltas levam para 1, 2 ou 3.
- **Uma pergunta pode tirar a empresa da mesa** antes do leilão ("quero ouvir você primeiro").
- **Uma pergunta pode tirar o próprio perguntador do jogo** naquela empresa ("ofendido").
- **Perguntar pouco também é jogada.** Se ninguém pressiona, um fundador que inflou os números chega intacto à negociação, e só a due diligence mostra a verdade.

Os bots também perguntam e também disparam reviravoltas.

## 7. Negociação

Sai o lance fechado único. Entra uma negociação aberta de até 3 rodadas. O modo de propostas secretas continua como opção da sala.

### 7.1 Rodadas

A negociação tem **2 rodadas por padrão**. As reviravoltas das perguntas podem reduzir para 1 ou aumentar para 3.

| Rodada | Tempo | O que cada Shark faz, ao mesmo tempo |
|---|---|---|
| Abertura | 30 s | **Ofertar**, **esperar** (uma vez só) ou **sair** |
| Reação | 20 s | Melhorar a oferta, propor dupla a outro Shark, manter ou sair |
| Guerra de ofertas (só com "brilhou no palco") | 15 s | Última oferta ou sair |

No fim de cada rodada todas as ofertas são reveladas e o fundador reage conforme o score da melhor oferta:

- **Fecha** com ela, e a negociação termina.
- **Faz contraproposta** às duas melhores, dizendo em público o que quer ("menos participação", "sem royalty").
- **Recusa tudo** e segue para a próxima rodada, se houver.

Se quem recebeu a contraproposta recusar, **o fundador consulta a segunda melhor oferta** antes de desistir.

Sair é público e definitivo para aquela empresa. Quando todos saem, não há acordo.

### 7.2 O score

O fundador dá uma nota a cada oferta. Quatro fatores se multiplicam:

```
score = fator do valor      (0,80 a 1,20)
      × afinidade pessoal   (0,90 a 1,10)
      × afinidade de nicho  (0,90 a 1,10)
      × humor do dia        (0,95 a 1,05)
```

| Score | Decisão do fundador |
|---|---|
| 1,00 ou mais | Fecha negócio |
| De 0,90 a 0,99 | Faz contraproposta |
| Abaixo de 0,90 | Recusa |

A cada rodada sem acordo, a exigência cai 5% (10% com fundador Sonhador, nada com Teimoso).

#### Fator do valor

Compara a oferta com o **piso** do fundador (seção 4.3), que é escondido. O jogador o estima pela ficha, pelo selo de preço e pela pergunta de Preço.

```
fator do valor = 50% × (valuation da oferta ÷ valuation do piso)
               + 25% × (dinheiro ofertado ÷ dinheiro pedido)         no máximo 1
               + 25% × (participação do piso ÷ participação ofertada)  no máximo 1,2
```

O resultado é limitado entre 0,80 e 1,20.

- "Participação do piso" é a fatia que o fundador aceitaria ceder pelo dinheiro pedido, ao valuation do piso.
- Dar mais dinheiro que o pedido não rende pontos. Dar menos, sim, tira.
- Abaixo de 0,80 no cálculo bruto, o fundador nem considera a oferta.
- Acima de 1,20, pagar mais não ajuda. Não dá para comprar a empresa só no dinheiro contra um Shark de quem o fundador gosta.

#### Afinidade pessoal

Parte do encontro entre o perfil do fundador e o estilo do Shark:

| | Pé no chão | Sonhador | Teimoso | Desesperado | Vendedor |
|---|---|---|---|---|---|
| 🧭 Mentor | 1,00 | 1,05 | 0,96 | 1,04 | 1,00 |
| 🔪 Negociador duro | 1,04 | 0,96 | 0,94 | 0,98 | 1,02 |
| 🔧 Mão na massa | 1,02 | 1,02 | 0,96 | 1,06 | 0,98 |
| 🤫 Silencioso | 1,00 | 1,00 | 1,06 | 0,96 | 1,04 |

Depois somam-se:

- **Reputação:** +0,02 por estrela acima de 3 e −0,02 por estrela abaixo.
- **Perguntas feitas a este fundador:** de −0,03 a +0,03 cada, conforme o tom (seção 6.4).

O total é limitado entre 0,90 e 1,10.

#### Afinidade de nicho

| Relação entre a especialidade do Shark e o segmento da empresa | Fator |
|---|---|
| Mesmo segmento | 1,10 |
| Segmento vizinho | 1,03 |
| Sem relação | 0,95 |
| O Shark já é sócio de uma concorrente direta | 0,90 |

Segmentos vizinhos: Moda e Varejo; Alimentação e Varejo; Tecnologia e Finanças; Imobiliário e Finanças; Tecnologia e Varejo.

#### Humor do dia

Sorteado uma vez para cada par de empresa e Shark, entre 0,95 e 1,05. Reenviar a mesma oferta não muda o resultado.

#### Ajustes pelo tipo de acordo

Multiplicam o score, depois dos quatro fatores:

| Situação | Efeito |
|---|---|
| Cada 1% de royalty sobre a receita | −8% (sem penalidade após "abriu o jogo") |
| Empréstimo no lugar de participação | +10% se a empresa gera caixa; inaceitável se queima caixa |
| Oferta em dupla | Usa a melhor afinidade de nicho e a média das afinidades pessoais |
| Participação total dos Sharks acima de 49% | Inaceitável, salvo fundador Desesperado |

#### O que os números significam

- Com tudo neutro, igualar o piso fecha negócio.
- O melhor conjunto de afinidades (1,10 × 1,10 × 1,05 = 1,27) fecha até com fator do valor de 0,80, o mínimo que o fundador considera.
- O pior conjunto (0,90 × 0,90 × 0,95 = 0,77) não fecha nem no teto do fator do valor: 1,20 × 0,77 = 0,92, que só rende contraproposta. **Um fundador que não gosta de você não vende para você de primeira.**
- O humor do dia sozinho move o score em no máximo 5%. A sorte desempata, mas não decide.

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

Para a afinidade, vale o lado Sonhador da fundadora. O piso de R$ 1.470.000 equivale a ceder 16,9% pelos R$ 300.000 pedidos.

**Nas perguntas:** o Shark A (Mentor) pergunta sobre Uso do dinheiro em tom acolhedor. A resposta vem calorosa ("Que bom que foi você quem perguntou...") e dispara **"abriu o jogo"**. O Shark B (Negociador duro) pressiona no tema Preço e dispara **"ofendido"**: ela não aceita oferta dele nesta empresa, a menos que seja a única.

**Rodada de abertura:**

| | Shark A | Shark C |
|---|---|---|
| Perfil | Mentor, especialista em Alimentação, 3 estrelas | Silencioso, especialista em Tecnologia, 4 estrelas |
| Oferta | R$ 300 mil por 16% | R$ 300 mil por 13% |
| Valuation pré-aporte | R$ 1.575.000 | R$ 2.007.692 |
| Valuation ÷ piso | 1,071 | 1,366 |
| Dinheiro ÷ pedido | 1,00 | 1,00 |
| Participação do piso ÷ ofertada | 16,9 ÷ 16 = 1,06 | 16,9 ÷ 13 = 1,30 → 1,20 |
| **Fator do valor** | 0,536 + 0,250 + 0,265 = **1,05** | 0,683 + 0,250 + 0,300 = 1,23 → **1,20** |
| Afinidade pessoal | 1,05 + 0,02 da pergunta = **1,07** | 1,00 + 0,02 da reputação = **1,02** |
| Afinidade de nicho | Mesmo segmento: **1,10** | Sem relação: **0,95** |
| Humor do dia | **0,98** | **1,01** |
| **Score** | 1,05 × 1,07 × 1,10 × 0,98 = **1,21** | 1,20 × 1,02 × 0,95 × 1,01 = **1,17** |

Os dois passam de 1,00. A fundadora fecha com A, que ofereceu um valuation 22% menor que o de C. O que pesou foi o segmento e a pergunta bem feita. O Shark B, ofendido, ficou de fora, e o Shark D saiu.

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

Os bots avaliam como um analista: estimam o múltiplo pelo segmento, crescimento e margem, descontam a dívida líquida e comparam com o pedido. Continuam sem ler dados escondidos. Cada bot tem especialidade, estilo e reputação, como um jogador.

### Como o bot decide o lance

O bot conhece a fórmula do score, mas não os valores escondidos. Ele estima o piso pela ficha e pelas respostas, estima a própria afinidade pelo tom das respostas que recebeu e escolhe a oferta de **maior retorno esperado**:

```
retorno esperado = chance de fechar com esta oferta × (valor estimado da fatia − dinheiro investido)
```

### Nível

O líder escolhe o nível de cada bot ao adicioná-lo.

| | 🐟 Fácil | 🦈 Médio | 🐋 Difícil |
|---|---|---|---|
| Erro ao avaliar a empresa | ±25% | ±15% | ±8% |
| Lê o tom das respostas | Não | Às vezes | Sim |
| Reage às ofertas reveladas | Não: repete o lance | Melhora uma vez, se estiver perto | Cobre a melhor oferta até o limite do próprio valor |
| Guarda dinheiro | Não: gasta nas primeiras | Reserva para a própria especialidade | Planeja pelo número de empresas que faltam e pela especialidade |
| Perguntas | Ao acaso | No ponto fraco aparente | Escolhe tema e tom para ganhar afinidade ou derrubar o piso |
| Oferta relâmpago | Nunca | Raramente | Quando a empresa parece barata antes das perguntas |
| Sai da negociação | Na primeira recusa | Na segunda | Só quando o preço passa do valor |

### O que cada nível faz no código

| | 🐟 Fácil | 🦈 Médio | 🐋 Difícil |
|---|---|---|---|
| Quanto acha que a empresa vale | Mistura a própria conta (70%) com o valor que o fundador pediu (30%) | A própria conta, corrigida de leve pelas respostas | A própria conta, corrigida pelas respostas |
| Usa as respostas sobre clientes, proteção e time | Não | Sim, com peso de 3% por resposta | Sim, com peso de 6% por resposta, de qualquer Shark |
| Sinais de perigo na ficha | Ignora | Ignora | Desconta 10% se o caixa dura menos de 6 meses e 10% se a empresa é só uma ideia |
| Margem de segurança | Paga até 5% acima do que acha que vale | Exige 4% de desconto | Exige 8% de desconto |
| Como oferta | A fatia que o fundador pediu, sem negociar | A fatia que acha suficiente para fechar | A fatia que acha suficiente, com folga para o humor do dia |
| Interesse | Ignora uma em cada três empresas, por impulso | Todas | Todas |

Resultado em 1.000 partidas simuladas, com um bot de cada nível e um jogador ao acaso na mesa:

| | Patrimônio final sobre o dinheiro parado | Ganhou do dinheiro parado |
|---|---|---|
| Bot fácil | 0,94 | em 32% das partidas |
| Bot médio | 1,01 | em 44% |
| Bot difícil | 1,03 | em 49% |

Um teste automático falha se essa ordem deixar de valer.

### Temperamento

Além do nível, cada bot tem um temperamento sorteado, que define o gosto e não a competência.

| Temperamento | Acordos preferidos | Margem de segurança |
|---|---|---|
| Cauteloso | Empréstimo e royalty; evita o estágio Ideia | Só paga 15% abaixo do valor estimado |
| Equilibrado | Participação | Paga até o valor estimado |
| Agressivo | Participação; usa a oferta relâmpago | Paga até 15% acima |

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

## 15. Decisões

### Tomadas

| Tema | Decisão |
|---|---|
| Escolha do empreendedor | Score com quatro fatores multiplicados (seção 7.2) |
| Sorte | Humor do dia de 0,95 a 1,05, sorteado uma vez por empresa e por Shark |
| Afinidade pessoal | Perfil do fundador × estilo do Shark, mais reputação. Aparece no tom das respostas, nunca como número |
| Afinidade de nicho | Em graus: mesmo segmento, vizinho, sem relação e conflito de interesse |
| Fator do valor | Valuation (50%), dinheiro (25%) e participação (25%) |
| Segunda melhor oferta | Consultada quando o primeiro recusa a contraproposta |
| Negociação | Rodadas abertas, com ofertas simultâneas reveladas no fim de cada uma. De 1 a 3 rodadas, conforme as perguntas |
| Perguntas | Alteram o fluxo: movem a afinidade e disparam reviravoltas (seção 6.5) |
| Bots | Reagem às ofertas e guardam dinheiro. Três níveis, escolhidos por bot |
| Tamanho da partida | De 6 a 12 empresas, à escolha da sala |
| Ficha financeira | Resumida e gamificada por padrão; a completa vira um extrato visual |
| Regras antigas | A v0.3 deixa de ser mantida. Só a v2 evolui |
| Onde implementar | No fork, branch `arquitetura-go`, em Go |

### Em aberto

1. **Votação na aquisição.** Hoje o fundador decide sozinho. Os Sharks sócios deveriam votar?
2. **Imposto sobre ganho de capital.** Ficou de fora para não pesar. Entra?
3. **Duração.** Rodadas, perguntas livres e ações de sócio alongam a partida. Só o teste dirá se 6 empresas cabem em 15 a 20 minutos.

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
