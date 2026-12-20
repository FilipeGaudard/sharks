# Colocar o SHARKS no ar

O jogo tem três partes. O GitHub hospeda só a primeira.

| Parte | O que é | Onde pode ficar |
|---|---|---|
| Site | As telas (arquivos estáticos) | GitHub Pages |
| Servidor | Programa em Go que roda as regras e o WebSocket | Um host que rode Docker e aceite WebSocket |
| Banco | PostgreSQL | Um Postgres gerenciado |

Há três jeitos de jogar online. O primeiro não custa nada e não precisa de conta; os outros dois deixam o jogo no ar sem depender do seu computador.

## Jeito rápido: seu computador e um link temporário

Serve para jogar com amigos numa noite, sem conta em lugar nenhum. Precisa de Docker e do [cloudflared](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/downloads/) (o programa de túnel da Cloudflare).

```bash
./scripts/jogar-online.sh
```

O script sobe o banco e o jogo em contêineres, abre um túnel e mostra um link do tipo `https://algo.trycloudflare.com`. Mande o link para os amigos.

| Comando | O que faz |
|---|---|
| `./scripts/jogar-online.sh` | Sobe o jogo e abre o link público. Ctrl+C fecha o link |
| `./scripts/jogar-online.sh local` | Sobe o jogo só neste computador, em http://localhost:8080 |
| `./scripts/jogar-online.sh parar` | Desliga o jogo. As salas ficam guardadas |
| `./scripts/jogar-online.sh apagar` | Desliga e apaga o banco |

O que saber:

- **Só funciona com o seu computador ligado** e com o script rodando.
- **O link muda** toda vez que o túnel é aberto.
- **Quem tiver o link entra no jogo.** Feche o túnel (Ctrl+C) quando terminar.
- **É um recurso de teste da Cloudflare**, sem garantia de disponibilidade.
- A porta do jogo só abre para o próprio computador; quem vem de fora passa pelo túnel. Para usar outra porta: `PORTA=9000 ./scripts/jogar-online.sh`.

Testado em 20/12/2026: site, criação de sala e a conexão ao vivo (WebSocket) funcionaram pelo link público.

## Deixar no ar

Há dois caminhos. Comece pelo primeiro: ele já deixa o jogo jogável, e o segundo só acrescenta o endereço do GitHub Pages.

## Caminho 1: tudo no host (um endereço só)

A imagem Docker deste repositório já entrega o site junto com o servidor. Basta um host e um banco.

O repositório traz um arquivo pronto para o [Render](https://render.com), o `render.yaml`. Ele cria o servidor e o Postgres de uma vez. O mesmo `Dockerfile` serve em Fly.io, Railway, Koyeb ou qualquer host de contêiner; nesses, a configuração é manual (veja "Outros hosts").

> Planos gratuitos e seus limites mudam com frequência. Confira no site do host antes de contar com eles. Este arquivo não foi testado em uma conta de verdade.

### Passo a passo no Render

1. Crie uma conta em https://render.com e conecte sua conta do GitHub.
2. No painel, clique em **New** e depois em **Blueprint**.
3. Escolha o repositório `sharks` e o branch que tem o `render.yaml`.
4. O Render mostra o que vai criar: um serviço web `sharks` e um banco `sharks-db`. Ele pede o valor de `ALLOWED_ORIGINS`:
   - Se for usar só este caminho, digite o próprio endereço do serviço, que tem a forma `https://sharks-xxxx.onrender.com`. Se ainda não souber o endereço, digite um valor provisório e corrija depois em **Environment**.
   - Se for usar também o caminho 2, acrescente o endereço do Pages, separado por vírgula: `https://sharks-xxxx.onrender.com,https://eunathhan.github.io`.
5. Clique em **Apply** e espere o build (alguns minutos).
6. Abra `https://SEU-ENDERECO/healthz`. Deve aparecer `{"connections":0,"ok":true}`.
7. Abra `https://SEU-ENDERECO/`. O jogo já funciona nesse endereço.

O servidor cria as tabelas sozinho na primeira vez que sobe.

### Variáveis do servidor

| Variável | Obrigatória | Valor |
|---|---|---|
| `DATABASE_URL` | Sim | Endereço do Postgres. No Render, vem do banco criado pelo Blueprint |
| `ALLOWED_ORIGINS` | Em produção, sim | Endereços que podem chamar o servidor, separados por vírgula, sem barra no fim. Vazio aceita qualquer origem |
| `PORT` | Não | O host costuma definir. O padrão é 8080 |
| `ROOM_TTL_HOURS` | Não | Horas até apagar uma sala parada. O padrão é 24 |

`ALLOWED_ORIGINS` leva só o endereço de origem, sem caminho: `https://eunathhan.github.io`, e não `https://eunathhan.github.io/sharks/`.

## Caminho 2: site no GitHub Pages, servidor no host

Faça o caminho 1 primeiro. Depois:

1. No GitHub, abra o repositório e vá em **Settings → Secrets and variables → Actions → aba Variables → New repository variable**.
   - Nome: `VITE_API_URL`
   - Valor: o endereço do servidor, sem barra no fim. Exemplo: `https://sharks-xxxx.onrender.com`
2. Em **Settings → Pages**, em **Source**, escolha **GitHub Actions**.
3. Confira que `ALLOWED_ORIGINS` no servidor inclui o endereço do Pages (`https://eunathhan.github.io`).
4. Em **Actions**, abra **Publicar o site no GitHub Pages** e clique em **Run workflow**.
5. Em cerca de um minuto o jogo está em `https://eunathhan.github.io/sharks/`.

Pelo terminal, com o `gh` instalado:

```bash
gh variable set VITE_API_URL --body "https://sharks-xxxx.onrender.com" --repo eunathhan/sharks
```

```bash
gh workflow run pages.yml --repo eunathhan/sharks
```

O workflow roda sozinho a cada push na `main` que mexa em `frontend/`. Ele só publica a partir da `main`, então o branch com a nova arquitetura precisa ser mesclado antes.

Enquanto a variável `VITE_API_URL` não existir, o workflow é pulado e não publica nada. O site que já está no ar (a versão antiga, P2P) continua como está.

## Conferir se deu certo

| Teste | Esperado |
|---|---|
| Abrir `/healthz` no servidor | `{"connections":0,"ok":true}` |
| Abrir o site | Tela inicial, com a lista de salas vazia |
| Criar uma sala | Vai para o lobby e aparece "● ao vivo" no canto |
| Adicionar três bots e iniciar | A partida anda sozinha quando você age |

Se o site abre mas mostra "Sem conexão com o servidor":

- `VITE_API_URL` está errado ou tem barra no fim. Corrija e rode o workflow de novo.
- `ALLOWED_ORIGINS` não inclui o endereço do site. O console do navegador mostra um erro de CORS.
- O servidor está acordando (veja abaixo). Espere um pouco e recarregue.

## O que saber antes

- **Servidor que dorme.** Planos gratuitos costumam desligar o servidor depois de um tempo sem uso. A primeira pessoa a abrir o jogo espera o servidor acordar. As salas não se perdem, porque ficam no banco.
- **Banco gratuito pode expirar.** Alguns hosts apagam bancos gratuitos depois de um prazo. Para um jogo sem cadastro isso só apaga salas antigas.
- **Uma instância só.** O servidor guarda as conexões WebSocket na memória. Não configure mais de uma instância.
- **Sem limite de requisições.** O servidor ainda não se protege contra abuso. Para um grupo de amigos isso não é problema; para divulgar publicamente, é.
- **O site antigo sai do ar.** Publicar o Pages por este workflow substitui a versão P2P que está hoje em `eunathhan.github.io/sharks`.

## Outros hosts

Qualquer host que rode um contêiner serve. O que configurar:

1. Build a partir do `Dockerfile` da raiz do repositório.
2. Porta: a que o host informar em `PORT` (o servidor lê essa variável).
3. Verificação de saúde: `GET /healthz`.
4. Variáveis: `DATABASE_URL` e `ALLOWED_ORIGINS`.
5. WebSocket habilitado e uma única instância.

Para o banco, qualquer PostgreSQL 14 ou mais novo. Se o provedor exigir conexão segura, acrescente `?sslmode=require` ao fim do `DATABASE_URL`.
