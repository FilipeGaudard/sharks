# Imagem única: o servidor Go entrega a API, o WebSocket e o frontend.

FROM node:24-alpine AS web
WORKDIR /web
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

FROM golang:1.22-alpine AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /sharks ./cmd/server

FROM alpine:3.20
RUN adduser -D -u 10001 sharks
COPY --from=api /sharks /usr/local/bin/sharks
COPY --from=web /web/dist /app/web
ENV STATIC_DIR=/app/web PORT=8080
USER sharks
EXPOSE 8080
ENTRYPOINT ["sharks"]
