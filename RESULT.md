# Project Overview

## Solution
This project implements a backend service (`core`) that processes transactions and submits them to a block simulation service (`blocks`). A load generator (`sender`) creates transactions. The system maximizes fee collection under a gas limit constraint.

## Algorithm
- **Greedy approach**: Transactions are buffered and sorted by fee (descending).
- **Selection**: The loop attempts to pick the highest fee transactions first. If a high-fee transaction doesn't fit, it tries to fill the remaining gas space with smaller (cheaper) transactions (Knapsack-like).

## File Structure
- `cmd/`: Entry points (`core`, `sender`).
- `internal/`: Private application code.
  - `entities/`: Domain models.
  - `services/`: Business logic (`processing.go`).
  - `storage/`: In-memory transaction storage.
  - `handlers/`: HTTP handlers.
  - `clients/`: HTTP clients for external services.

## Makefile
- `make gen`: Generate mocks.
- `make test`: Run unit tests.
- `make up`: Start docker environment.

# Roadmap & Improvements
- Add external storage (Nats, Kafka, Redis, Postgres) for persistence and reliability.
- Add metrics (trx in queue, block processing time, RPS, success/failure counts) using Prometheus/Grafana.
- Add structured logging (e.g., zap, zerolog) with tracing (OpenTelemetry).
- Implement rate limiting