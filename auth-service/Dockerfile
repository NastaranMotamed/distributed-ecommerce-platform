FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY shared ./shared
COPY auth-service ./auth-service
COPY proto ./proto

WORKDIR /app/auth-service

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /usr/local/bin/auth-service ./cmd/api

FROM alpine:3.18

RUN apk add --no-cache ca-certificates

COPY --from=builder /usr/local/bin/auth-service /usr/local/bin/auth-service

WORKDIR /app

EXPOSE 8081
EXPOSE 50051

ENTRYPOINT ["/usr/local/bin/auth-service"]