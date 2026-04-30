FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod ./
# COPY go.sum ./
RUN go mod download

COPY . .
RUN go build -o collector cmd/collector/main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/collector .

# ポート22は特権ポートなので、コンテナ内で実行するために必要
EXPOSE 22

CMD ["./collector"]
