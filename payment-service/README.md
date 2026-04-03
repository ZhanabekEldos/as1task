# Payment Service

Bounded context: payment authorization and transaction persistence.

## Responsibilities
- Authorize or decline payments
- Enforce amount limit (`> 100000` => declined)
- Persist payment records in its own DB
- Expose REST API for order service or direct querying
