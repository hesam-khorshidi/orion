# Orion

**Orion** is a Kafka-like, append-only log broker built in Go, designed as a learning-driven but production-grade system.  
The project focuses on **clean architecture, strong boundaries, and correctness-first design**, with performance optimizations introduced incrementally.

The initial goal is a **single-node broker**, implemented using **Hexagonal Architecture (Ports & Adapters)**, with a clear path toward more advanced features (replication, compaction, group coordination).

---

## Goals & Non-Goals

### Goals
- Understand and implement the core mechanics of a Kafka-like log broker
- Enforce clean boundaries using bounded contexts
- Prioritize correctness, crash safety, and clarity over premature optimization
- Make storage, networking, and protocols replaceable via ports/adapters
- Use idiomatic Go and production-grade tooling

### Non-Goals (for now)
- Multi-node replication
- Exactly-once semantics
- Full Kafka protocol compatibility
- ZooKeeper / KRaft-style controllers

---

## High-Level Architecture

Orion is organized around **explicit bounded contexts**, each with its own domain, ports, services, and adapters.

```
internal/
  broker/      # Data plane (produce / fetch semantics)
  logstore/    # Persistence engine (append-only logs)
  metadata/    # Control plane (topics, partitions, config)
  offsets/     # Consumer offsets (planned)
  groups/      # Group coordination (planned)
```

Each bounded context follows the same internal structure:

```
<context>/
  adapter/
    inbound/   # TCP, HTTP, CLI, etc.
    outbound/  # FS, KV store, external services
  core/
    domain/    # Entities, value objects, invariants
    port/      # Inbound & outbound interfaces
    service/   # Use-case orchestration
```

No context is allowed to “reach across” another context’s internals.

---

## Bounded Contexts

### 1. Broker (Data Plane)

**Responsibility**
- Accept produce requests
- Assign offsets
- Serve fetch requests with ordering guarantees
- Enforce request semantics (`maxBytes`, offsets, partition selection)

**Does NOT**
- Manage files or segments
- Persist topic metadata
- Store consumer offsets

**Inbound**
- Custom TCP binary protocol (produce/fetch)
- HTTP (optional admin passthrough)

**Outbound**
- Metadata lookup
- Logstore append/fetch

---

### 2. Logstore (Persistence Engine)

**Responsibility**
- Durable append-only log per `(topic, partition)`
- Segment rolling
- Sparse indexing
- Crash recovery
- Retention enforcement (time/size)
- Long-poll fetch wait/notify

**Does NOT**
- Decide topic existence or partition count
- Expose filesystem details to broker

**Implementation plan**
- Phase 1: In-memory logstore (semantic harness)
- Phase 2: Filesystem-based segment store

---

### 3. Metadata (Control Plane)

**Responsibility**
- Topic lifecycle (create, describe, list)
- Partition counts
- Topic-level configuration (retention, segment policy)

**Persistence**
- Phase 1: In-memory
- Phase 2: Embedded KV store (bbolt)

---

### 4. Offsets (Planned)

**Responsibility**
- Commit and fetch consumer offsets
- Persist `(group, topic, partition) → offset`

**Initial approach**
- bbolt KV store

**Future**
- Internal compacted offsets topic

---

### 5. Groups (Planned)

**Responsibility**
- Consumer group membership
- Heartbeats and session timeouts
- Partition assignment and rebalancing

Kept separate from offsets to avoid mixing state machines with persistence.

---

## Networking

### Data Plane
- **Custom TCP binary protocol**
- Length-prefixed, versioned envelope
- Correlation IDs for multiplexing
- Binary encoding (`encoding/binary`)
- Little-endian

### Admin & UI
- **HTTP**
- Health checks
- Topic administration
- Metrics & profiling
- Future web UI

---

## Logging & Observability

### Logging
- **zerolog** (structured, zero-allocation)
- Context-aware logging (topic, partition, request ID)
- Centralized configuration under `infra/`

### Metrics
- Prometheus
- Append/fetch latency
- Bytes in/out
- Segment count
- Active partitions

### Profiling
- `net/http/pprof` via admin HTTP (optional, gated)

---

## Technology Stack

| Area            | Choice                       |
|-----------------|------------------------------|
| Language        | Go 1.22+                     |
| Architecture    | Hexagonal (Ports & Adapters) |
| Logging         | zerolog                      |
| Data Plane      | Custom TCP binary protocol   |
| Admin/API       | net/http                     |
| Log Storage     | FS segments + sparse indexes |
| Metadata Store  | In-memory → bbolt            |
| Offsets Store   | bbolt                        |
| DI              | Fx                           |

---

## Log Storage Design (Phase 2)

- Append-only `.log` segment files
- Each segment has a base offset
- Sparse `.index` files mapping offset → position
- Optional `.timeindex` for timestamp seeks
- CRC32 checksums
- Safe recovery by truncating partial records
- Retention deletes whole segments only (never partial)

The broker never interacts with segments directly; all logic lives in the logstore adapter.

---

## Project Structure (Top Level)

```
cmd/
  app/        # Broker runtime
  migrator/  # Future migrations (metadata, log format)
  module/    # Dependency wiring

config/      # Configuration structs and loaders
infra/       # Logging, metrics, shared infra

internal/
  broker/
  logstore/
  metadata/
  offsets/   # planned
  groups/    # planned
  shared/
```

---

## Development Roadmap

### Phase 0 – Architecture & Contracts
- Finalize bounded contexts
- Define port interfaces
- Lock protocol envelope

### Phase 1 – Semantics First
- In-memory logstore
- Produce / Fetch correctness
- Tests for ordering and offsets

### Phase 2 – Durable Storage
- Filesystem segment logstore
- Sparse index
- Crash recovery
- Retention

### Phase 3 – Networking
- TCP binary protocol implementation
- Admin HTTP endpoints

### Phase 4 – Consumer State
- Offsets context (bbolt)
- Simple consumers

### Phase 5 – Advanced Topics
- Compaction
- Group coordination
- Replication (research)


---

## License

TBD (likely Apache 2.0 or MIT)
