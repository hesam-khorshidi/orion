# Orion Roadmap

This document outlines the technical roadmap for **Orion**, a single-node Kafka-like log broker written in Go, following Hexagonal Architecture and explicit bounded contexts.

The roadmap is structured to prioritize correctness, clear boundaries, and incremental delivery, while keeping future evolution (multi-node, replication, offsets, durability) feasible without architectural rewrites.

---

## Guiding Principles

- **Hexagonal Architecture (Ports & Adapters)** with strict boundaries
- **Bounded Contexts (Option A)** enforced at the package level
- **Custom TCP Binary Protocol** for data plane (produce/fetch)
- **HTTP/JSON** for admin and UI
- **Single-node first**, multi-node later
- **Append-only log semantics**
- **Operational simplicity over premature optimization**

---

## Phase 0 — Foundations

### Goals
Establish the project skeleton, shared infrastructure, and development conventions.

### Deliverables
- Repository structure finalized (Option A)
- Fx-based dependency injection wiring
- Central configuration system
- Structured logging with zerolog
- Graceful startup/shutdown lifecycle
- Health/readiness probes

### Key Decisions
- Logging: `zerolog`
- DI: `uber/fx`
- Config: environment + file-based
- No persistence yet

---

## Phase 1 — Metadata (In-Memory)

### Goals
Provide a working topic/partition registry for the broker.

### Deliverables
- In-memory topic registry
- Topic creation/deletion
- Fixed partition count per topic
- Partition resolution (explicit or round-robin)
- Metadata port interface

### Admin API
- `POST /v1/topics`
- `GET /v1/topics`
- `GET /v1/topics/{name}`
- `DELETE /v1/topics/{name}`

### Non-goals
- Persistence
- Rebalancing
- Multi-node metadata

---

## Phase 2 — Logstore Phase 1 (In-Memory)

### Goals
Validate broker semantics with a simple, fast logstore.

### Deliverables
- Per-partition append-only logs in memory
- Monotonic offset assignment
- Single-writer-per-partition guarantee
- Read by offset with limits
- High watermark tracking

### Invariants
- Ordering guaranteed per partition
- Atomic append per request
- Fetch returns empty when offset == HWM

### Non-goals
- Durability
- Retention
- Consumer offsets

---

## Phase 3 — TCP Data Plane Protocol

### Goals
Enable clients to produce and fetch records.

### Deliverables
- Custom TCP binary protocol
- Length-prefixed framing
- Correlation IDs
- Versioned API keys
- Error code system
- Produce API
- Fetch API
- Ping/keepalive API

### Protocol Guarantees
- Backward-compatible versioning
- Deterministic error mapping
- Explicit size limits

---

## Phase 4 — Broker Core

### Goals
Tie metadata, logstore, and protocol together.

### Deliverables
- Broker request dispatcher
- Partition-level concurrency control
- Append and fetch orchestration
- Domain-to-protocol error mapping
- Backpressure-safe request handling

### Non-goals
- Replication
- Transactions
- Exactly-once semantics

---

## Phase 5 — End-to-End MVP

### Goals
Achieve a usable single-node broker.

### Deliverables
- Create topic via HTTP
- Produce records via TCP
- Fetch records via TCP
- Observability via logs
- Manual testing with sample clients

### Outcome
At this point, Orion is a functional Kafka-like broker (single node, in-memory).

---

## Phase 6 — Logstore Phase 2 (Filesystem)

### Goals
Add durability and crash recovery.

### Deliverables
- Partition directories
- Segment-based storage (`.log` files)
- Sparse index files
- Length-prefixed record encoding
- Segment rolling
- Crash-safe recovery
- High watermark reconstruction

### Retention
- Time-based retention
- Size-based retention
- Segment deletion

---

## Phase 7 — Metadata Persistence

### Goals
Make broker restarts safe.

### Deliverables
- bbolt-backed metadata store
- Topic and partition persistence
- Config durability
- Migration support via `cmd/migrator`

---

## Phase 8 — Consumer Offsets (Optional but Planned)

### Goals
Enable basic consumer group semantics.

### Deliverables
- Offset commit API
- Offset fetch API
- Offset storage in bbolt
- Simple group coordination (single-node)

### Non-goals
- Cooperative rebalancing
- Advanced group protocols

---

## Phase 9 — Hardening & Operations

### Goals
Prepare Orion for real workloads.

### Deliverables
- TLS for TCP protocol
- Configurable fsync policies
- Request quotas and limits
- Metrics endpoint (Prometheus-style)
- Structured error reporting
- Load testing

---

## Phase 10 — Future Directions (Out of Scope for v1)

These are explicitly **not** v1 goals but the architecture allows them:

- Multi-node clustering
- Replication and leader election
- ISR and fault tolerance
- Transactions and idempotent producers
- Tiered storage
- Pluggable logstore backends

---

## Roadmap Philosophy

Each phase must:
- Compile cleanly
- Be testable in isolation
- Preserve bounded context boundaries
- Avoid leaking infrastructure concerns into domain logic

The project should always be in a **runnable, inspectable state**.

---

End of roadmap.
