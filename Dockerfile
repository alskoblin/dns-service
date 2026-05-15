FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o dns-service ./cmd/dns-service

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/dns-service /app/dns-service

EXPOSE 8080

CMD ["/app/dns-service"]