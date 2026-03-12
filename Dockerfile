# Этап сборки
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o subscriptions-service cmd/server/main.go

# Финальный образ
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/subscriptions-service .
COPY .env.example .env
EXPOSE 8080
CMD ["./subscriptions-service"]