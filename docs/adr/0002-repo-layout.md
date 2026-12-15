# 2. One Go module, building blocks in internal/, experiments in experiments/

Date: 2026-12-15. Status: accepted.

## Context

The repo must grow with new building blocks (storage, replication, consensus, ...) and new experiments that combine them. I am new to Go.

## Decision

- One Go module. No `go.work` until a second module is really needed.
- Binaries in `cmd/`. Building blocks in `internal/`, one package each, behind small interfaces.
- The network sits behind a `Transport` interface. Tests use an in-memory transport with a simulated network (`internal/sim`).
- Each experiment in `experiments/NNN-name/` asks one question and records the result.
- No `pkg/` folder.
- Docker, Compose and Kubernetes files are written by hand while I learn each tool, in `deploy/`.

## Consequences

The same code runs in unit tests, in Docker Compose and in Kubernetes. Correctness tests stay fast and repeatable. A new experiment does not need a new repo.
