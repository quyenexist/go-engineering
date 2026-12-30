# Learning roadmap

## Go core

- [W01 Go values and ownership](modules/W01.md) — Copy a struct containing a slice. Predict which edits reach the original, then test both element mutation and replacement.
- [W02 Errors and boundaries](modules/W02.md) — Wrap a sentinel error twice and check errors.Is. Compare a typed error with string matching.
- [W03 Concurrent transfers](modules/W03.md) — Force two goroutines to read the same balance before either writes. Compare a mutex with single-owner message passing.
- [W04 Cancellation and profiling](modules/W04.md) — Cancel a blocked worker using context and a channel. Benchmark the hot path with -benchmem.

## HTTP and MySQL

- [W05 HTTP contracts](modules/W05.md) — Use httptest to compare malformed JSON, unknown fields and excessive input.
- [W06 MySQL persistence](modules/W06.md) — Compare EXPLAIN before and after indexing a wallet history query with realistic synthetic data.
- [W07 Isolation and locks](modules/W07.md) — Use two SQL sessions to reproduce conflicting updates. Record lock order and isolation level.
- [W08 Ledger and idempotency](modules/W08.md) — Model a balanced journal with a funding account. Try an unbalanced posting and a repeated request key.

## Architecture

- [W09 Domain modeling](modules/W09.md) — Draw a state machine for an invoice and list forbidden transitions.
- [W10 Modular monolith](modules/W10.md) — Sketch package dependencies using go list. Locate a dependency that could be inverted.
- [W11 Integration testing](modules/W11.md) — Compare a fake repository with real MySQL for uniqueness and rollback behavior.
- [W12 Access control](modules/W12.md) — Create a matrix of actors, owned resources and allowed actions using synthetic identities.

## Microservices

- [W13 Service extraction](modules/W13.md) — Compare notification and ledger coupling. Estimate failure impact for each extraction.
- [W14 Service contracts](modules/W14.md) — Compare HTTP and gRPC for one notification request. Sketch a compatible optional field.
- [W15 Bounded retries](modules/W15.md) — Use a fake clock to compare fixed retries with jitter and a total deadline.
- [W16 Data ownership](modules/W16.md) — Simulate delayed and reordered updates to a read model.

## Messaging

- [W17 Kafka basics](modules/W17.md) — Start a local broker and observe partition assignment with two consumers in one group.
- [W18 Duplicate delivery](modules/W18.md) — Crash a consumer after storing a result but before acknowledging it.
- [W19 Transactional outbox](modules/W19.md) — Enumerate crash points around database commit, publish and acknowledgement. Sketch a compensation flow.
- [W20 Reconciliation](modules/W20.md) — Compare two synthetic settlement exports containing missing, duplicate and mismatched records.

## Operations

- [W21 Deployment](modules/W21.md) — Compare readiness and liveness under database failure. Sketch a Kubernetes probe configuration.
- [W22 Observability](modules/W22.md) — Trace one request through HTTP, SQL and messaging. Identify high-cardinality labels.
- [W23 Load and failure testing](modules/W23.md) — Define a local SLO and a reproducible workload. Compare a baseline with induced broker latency.
- [W24 Architecture defense](modules/W24.md) — Review the original monolith against the final design. Identify one component you would remove.
