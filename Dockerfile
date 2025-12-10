FROM golang:1.24.10-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /migrator ./cmd/migrator
RUN go build -o /server ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /migrator /server ./
COPY --from=builder /app/migrations ./migrations

EXPOSE 9991

# Запуск только сервера
CMD ["./server"]
