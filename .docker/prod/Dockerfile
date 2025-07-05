# 1) Builder stage
FROM golang:1.24 AS builder
WORKDIR /app

# 1.1) Копируем только манифесты модулей
COPY ../../go.mod go.sum ./
RUN go mod download

# 1.2) Копируем остальной код и собираем бинарь
COPY ../.. .

# Сборка бинарника в корне образа с именем /api собираем из папки cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o /api ./cmd/server

# 2) Runtime stage
FROM alpine:latest
WORKDIR /

# Копируем готовый бинарь из builder
COPY --from=builder /api .

EXPOSE 8080
CMD ["./api"]