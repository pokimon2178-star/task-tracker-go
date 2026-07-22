# 1. Этап сборки
FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o task-tracker main.go

# 2. Финальный образ
FROM alpine:latest

WORKDIR /app

# Копируем собранный бинарник
COPY --from=builder /app/task-tracker .
# Явно копируем файл спецификации Swagger
COPY --from=builder /app/swagger.yaml .

EXPOSE 8080

CMD ["./task-tracker"]