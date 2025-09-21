FROM golang:1.21.5-alpine3.19 AS builder
WORKDIR /app
COPY . .

# Cài git để build các package Go phụ thuộc (như kafka-go)
RUN apk add --no-cache git
RUN go mod download
RUN go install github.com/segmentio/kafka-go/cmd/kafka@latest
RUN go build -o user-service main.go
# Cài golang-migrate CLI
RUN wget -O /usr/local/bin/migrate https://github.com/golang-migrate/migrate/releases/download/v4.17.1/migrate.linux-amd64 \
    && chmod +x /usr/local/bin/migrate

FROM alpine:3.19
WORKDIR /app
RUN apk --no-cache upgrade && apk --no-cache add ca-certificates
COPY --from=builder /app/user-service .
COPY --from=builder /app/internal/database/migrations ./migrations
COPY --from=builder /usr/local/bin/migrate /usr/local/bin/migrate
COPY entrypoint.sh .
RUN chmod +x entrypoint.sh

ENTRYPOINT ["./entrypoint.sh"]