FROM golang:1.25-alpine AS builder

WORKDIR /app/payment-service

COPY payment-service/go.mod payment-service/go.sum ./
COPY ap2-generated /app/ap2-generated

RUN go mod download

COPY payment-service /app/payment-service

RUN go build -o /payment-service ./cmd/payment-service

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /payment-service .

CMD ["./payment-service"]