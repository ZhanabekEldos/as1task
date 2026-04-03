FROM golang:1.23-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o payment-service ./cmd/payment-service

FROM alpine:3.20
WORKDIR /app

COPY --from=builder /app/payment-service /app/payment-service

EXPOSE 8081

CMD ["/app/payment-service"]