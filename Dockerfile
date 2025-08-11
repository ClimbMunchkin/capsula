# Используем официальный образ Go для сборки
FROM golang:1.24.4 AS builder

WORKDIR /app

# Копируем исходники и собираем
COPY . .

#RUN go build -o capsula .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o capsula .


# Финальный образ — минимальный alpine с бинарником
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/capsula .
COPY config.yaml .

RUN mkdir workspace

# Задаём точку входа
CMD ["./capsula"]
