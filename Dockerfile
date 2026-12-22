# builder
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
# создаем бинарник
RUN CGO_ENABLED=0 GOOS=linux go build -o shortener ./cmd

#runner
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/web ./web
COPY --from=builder /app/shortener ./

EXPOSE 8080

# Создаем обычного пользователя
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

CMD [ "./shortener" ]
