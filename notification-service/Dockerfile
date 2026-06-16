FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY shared ./shared
COPY notification-service ./notification-service

WORKDIR /app/notification-service

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /usr/local/bin/notification-service ./cmd

FROM alpine:3.18

RUN apk add --no-cache ca-certificates

COPY --from=builder /usr/local/bin/notification-service /usr/local/bin/notification-service

WORKDIR /app

EXPOSE 8084

ENTRYPOINT ["/usr/local/bin/notification-service"]
