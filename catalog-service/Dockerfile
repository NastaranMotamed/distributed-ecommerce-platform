FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY shared ./shared
COPY catalog-service ./catalog-service
COPY proto ./proto

WORKDIR /app/catalog-service

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /usr/local/bin/catalog-service ./cmd/api

FROM alpine:3.18

RUN apk add --no-cache ca-certificates

COPY --from=builder /usr/local/bin/catalog-service /usr/local/bin/catalog-service

WORKDIR /app

EXPOSE 8085
EXPOSE 50052

ENTRYPOINT ["/usr/local/bin/catalog-service"]