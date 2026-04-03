# Order Service

Bounded context: order lifecycle and orchestration.

## Responsibilities
- Create orders
- Fetch order details
- Cancel pending orders only
- Call Payment Service over REST
- Update order status based on payment response
- Handle payment unavailability with timeout and 503
