#!/usr/bin/env bash
# Sobe o SHARKS neste computador e abre um link público temporário para jogar com amigos.
#
#   ./scripts/jogar-online.sh           sobe o jogo e o túnel; Ctrl+C fecha o túnel
#   ./scripts/jogar-online.sh local     sobe o jogo só neste computador, sem link público
#   ./scripts/jogar-online.sh parar     desliga o jogo (as salas ficam guardadas)
#   ./scripts/jogar-online.sh apagar    desliga e apaga o banco
#
# Precisa de Docker. Para o link público, precisa também do cloudflared:
#   https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/downloads/
#
# Enquanto o túnel estiver aberto, qualquer pessoa com o link entra no jogo.
# O link muda toda vez que o túnel é aberto.
set -euo pipefail

cd "$(dirname "$0")/.."

PORTA="${PORTA:-8080}"
REDE=sharks-net
BANCO=sharks-db
APP=sharks-app
IMAGEM=sharks-jogo

aviso() { printf '\n\033[1;33m%s\033[0m\n' "$*"; }
erro()  { printf '\n\033[1;31m%s\033[0m\n' "$*" >&2; exit 1; }

command -v docker >/dev/null || erro "Docker não encontrado. Instale o Docker e tente de novo."
docker info >/dev/null 2>&1 || erro "O Docker está instalado, mas não está rodando."

parar() {
  docker rm -f "$APP" >/dev/null 2>&1 || true
  docker stop "$BANCO" >/dev/null 2>&1 || true
}

ACAO="${1:-online}"
case "$ACAO" in
  parar)
    parar
    echo "Jogo desligado. As salas continuam guardadas no banco."
    exit 0 ;;
  apagar)
    parar
    docker rm -f "$BANCO" >/dev/null 2>&1 || true
    docker volume rm "$BANCO" >/dev/null 2>&1 || true
    docker network rm "$REDE" >/dev/null 2>&1 || true
    echo "Jogo desligado e banco apagado."
    exit 0 ;;
  online|local) MODO="$ACAO" ;;
  *) erro "Uso: $0 [online|local|parar|apagar]" ;;
esac

# o cloudflared pode estar no PATH ou em ~/.local/bin
TUNEL=""
if [ "$MODO" = online ]; then
  TUNEL="$(command -v cloudflared || true)"
  [ -n "$TUNEL" ] || { [ -x "$HOME/.local/bin/cloudflared" ] && TUNEL="$HOME/.local/bin/cloudflared"; }
  [ -n "$TUNEL" ] || erro "cloudflared não encontrado. Instale-o ou rode '$0 local' para jogar só neste computador."
fi

docker network inspect "$REDE" >/dev/null 2>&1 || docker network create "$REDE" >/dev/null

# banco: fica numa rede interna do Docker, sem porta aberta no computador
if docker inspect "$BANCO" >/dev/null 2>&1; then
  docker start "$BANCO" >/dev/null
else
  echo "Criando o banco..."
  docker run -d --name "$BANCO" --network "$REDE" \
    -e POSTGRES_USER=sharks -e POSTGRES_PASSWORD=sharks -e POSTGRES_DB=sharks \
    -v "$BANCO":/var/lib/postgresql/data postgres:16-alpine >/dev/null
fi
for _ in $(seq 1 40); do
  docker exec "$BANCO" pg_isready -U sharks >/dev/null 2>&1 && break
  sleep 1
done
docker exec "$BANCO" pg_isready -U sharks >/dev/null 2>&1 || erro "O banco não subiu. Veja: docker logs $BANCO"

# a imagem é reconstruída a cada vez, para o jogo acompanhar o código; o Docker reaproveita o que não mudou
echo "Preparando o jogo (a primeira vez leva alguns minutos)..."
LOG="$(mktemp)"
docker build -q -t "$IMAGEM" . >"$LOG" 2>&1 || { cat "$LOG"; rm -f "$LOG"; erro "Não consegui montar o jogo. O erro está acima."; }
rm -f "$LOG"

docker rm -f "$APP" >/dev/null 2>&1 || true
# a porta só abre para este computador (127.0.0.1); quem vem de fora passa pelo túnel
docker run -d --name "$APP" --network "$REDE" -p "127.0.0.1:$PORTA:8080" \
  -e DATABASE_URL="postgres://sharks:sharks@$BANCO:5432/sharks?sslmode=disable" \
  "$IMAGEM" >/dev/null

for _ in $(seq 1 30); do
  curl -fs "http://localhost:$PORTA/healthz" >/dev/null 2>&1 && break
  sleep 1
done
curl -fs "http://localhost:$PORTA/healthz" >/dev/null 2>&1 || erro "O jogo não respondeu. Veja: docker logs $APP"

aviso "Jogo no ar neste computador: http://localhost:$PORTA"

if [ "$MODO" = local ]; then
  echo "Para desligar: $0 parar"
  exit 0
fi

echo "Abrindo o link público..."
echo "(Ctrl+C fecha o link. O jogo continua ligado neste computador até você rodar '$0 parar'.)"
MOSTROU=0
"$TUNEL" tunnel --no-autoupdate --url "http://localhost:$PORTA" 2>&1 | while IFS= read -r linha; do
  link="$(printf '%s' "$linha" | grep -oE 'https://[a-z0-9-]+\.trycloudflare\.com' || true)"
  if [ -n "$link" ] && [ "$MOSTROU" = 0 ]; then
    MOSTROU=1
    aviso "Mande este link para os seus amigos:"
    printf '\n    \033[1;32m%s\033[0m\n\n' "$link"
    echo "Quem tiver o link entra no jogo. Ele vale até você fechar esta janela ou apertar Ctrl+C."
  fi
done
