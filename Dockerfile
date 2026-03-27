FROM golang:1.25-bookworm AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o /out/logsolver ./cmd

FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /out/logsolver /usr/local/bin/logsolver

RUN mkdir -p /app/data

ENV APP_PORT=8002
ENV SQLITE_DSN=/app/data/logServer.db
ENV REDIS_ADDR=redis:6379
ENV REDIS_PASSWORD=
ENV REDIS_DB=0
ENV REDIS_PROTOCOL=2

EXPOSE 8002

VOLUME ["/app/data"]

CMD ["logsolver"]
