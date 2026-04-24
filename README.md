# AP2 Assignment 2 — gRPC Migration & Contract-First Development

This project is a continuation of Assignment 1.

In Assignment 1, Order Service and Payment Service communicated using REST.

In Assignment 2, internal communication was migrated from REST to gRPC.

## Repositories

Main Repository:  
https://github.com/ZhanabekEldos/as1task/tree/assignment2

Proto Repository:  
https://github.com/ZhanabekEldos/ap2-protos-As2-

Generated Code Repository:  
https://github.com/ZhanabekEldos/ap2-generated-As2-

## Services

### Order Service

Order Service is responsible for:

- creating orders
- getting orders
- cancelling orders
- calling Payment Service through gRPC
- providing gRPC server-side streaming for order status updates

Ports:

- REST API: `8080`
- gRPC Streaming: `50052`

### Payment Service

Payment Service is responsible for:

- processing payments
- saving payment information
- returning payment status through gRPC

Port:

- gRPC Server: `50051`

## Architecture

```mermaid
flowchart LR
    User[User / Postman] -->|REST| OS[Order Service]
    OS -->|gRPC ProcessPayment| PS[Payment Service]
    SC[Stream Client] -->|gRPC SubscribeToOrderUpdates| OS

    OS --> ODB[(order_db)]
    PS --> PDB[(payment_db)]
