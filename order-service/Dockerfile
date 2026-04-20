FROM golang:1.25-alpine AS builder

WORKDIR /app/order-service

COPY order-service/go.mod order-service/go.sum ./
COPY ap2-generated /app/ap2-generated

RUN go mod download

COPY order-service /app/order-service

RUN go build -o /order-service ./cmd/order-service

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /order-service .

CMD ["./order-service"]