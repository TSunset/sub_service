# Этап сборки
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . ./

RUN go build -o sub_service ./cmd

# Финальный образ
FROM alpine:3.17

WORKDIR /app
COPY --from=builder /app/sub_service .

EXPOSE 8080

CMD ["./sub_service"]
