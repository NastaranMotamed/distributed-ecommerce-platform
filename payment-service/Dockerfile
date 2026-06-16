FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY shared ./shared
COPY payment-service ./payment-service

WORKDIR /app/payment-service

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /usr/local/bin/payment-service ./cmd/api

FROM alpine:3.18

RUN apk add --no-cache ca-certificates

COPY --from=builder /usr/local/bin/payment-service /usr/local/bin/payment-service

WORKDIR /app

EXPOSE 8083

ENTRYPOINT ["/usr/local/bin/payment-service"]