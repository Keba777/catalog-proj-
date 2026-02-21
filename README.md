# Product Catalog Service

A high-performance, domain-driven Product Catalog Service built with Go and Google Cloud Spanner. This service demonstrates advanced architectural patterns used in production-grade microservices.

## Architecture

This project strictly follows **Clean Architecture** and **Domain-Driven Design (DDD)** principles.

### Key Patterns

*   **Domain Purity**: The domain layer (`internal/app/product/domain`) is completely isolated from infrastructure concerns, importing only standard Go libraries.
*   **Golden Mutation Pattern**: Every write operation follows a strictly enforced flow:
    1.  Load Aggregate
    2.  Execute Domain Logic
    3.  Build Atomic Commit Plan (using `commitplan`)
    4.  Apply Mutations and Outbox Events in a single transaction
*   **CQRS**: Clear separation between Command (Write) usecases and Query (Read) models.
*   **Transactional Outbox**: Reliable event publishing ensuring every state change is accompanied by a domain event stored in the same transaction.
*   **Precise Arithmetic**: Uses `math/big.Rat` for all monetary and percentage calculations to ensure zero precision loss.

## Tech Stack

*   **Language**: Go 1.25+
*   **Database**: Google Cloud Spanner
*   **Transport**: gRPC / Protocol Buffers
*   **Transaction Management**: Custom `commitplan` implementation with Spanner driver
*   **Testing**: Testify for assertions, comprehensive E2E suite

## Getting Started

### 1. Prerequisites

*   Docker and Docker Compose
*   Go 1.25 or higher

### 2. Start Spanner Emulator

```bash
docker-compose up -d
```

### 3. Run Migrations

Ensure you have the Spanner CLI or use a client to apply the DDL in `migrations/001_initial_schema.sql`.

### 4. Running the Service

```bash
# Set Spanner Emulator environment (if needed)
export SPANNER_EMULATOR_HOST=localhost:9010
export SPANNER_DSN=projects/local-project/instances/local-instance/databases/local-db

# Run server
go run cmd/server/main.go
```

## Testing

The project includes unit tests for domain logic and a comprehensive E2E suite.

```bash
# Run all tests
go test ./...

# Run E2E tests specifically
go test -v ./tests/e2e/...
```

## API Reference

The service exposes a gRPC API defined in `proto/product/v1/product_service.proto`:

*   `CreateProduct`: Create a new inactive product.
*   `UpdateProduct`: Update product details.
*   `ActivateProduct`: Move product to ACTIVE state.
*   `DeactivateProduct`: Move product to INACTIVE state.
*   `ApplyDiscount`: Apply a percentage-based discount for a specifies time period.
*   `RemoveDiscount`: Remove any active or future discounts.
*   `GetProduct`: Get product details with the current **Effective Price**.
*   `ListProducts`: Paginated listing of products filtered by category.
