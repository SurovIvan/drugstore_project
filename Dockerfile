#Dockerfile
FROM golang:1.24-alpine AS builder

WORKDIR /app

#копируем зависимости
COPY go.mod go.sum ./
RUN go mod download

#копируем исходный код
COPY . .

#собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/server


#образ
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

#копируем бинарник и .env
COPY --from=builder /app/main .
COPY --from=builder /app/.env .env

EXPOSE 8080

CMD ["./main"]



