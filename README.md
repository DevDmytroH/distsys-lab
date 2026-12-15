# distsys-lab

A practice repo for the [CS Primer Distributed Systems](https://csprimer.com/courses/distributed-systems) course. I build a distributed key/value store in Go, one building block at a time, and run it in tests, in Docker Compose and in Kubernetes.

I am a TypeScript engineer, and this is also how I learn Go, Docker and Kubernetes.

## Start here

1. [Roadmap](docs/roadmap.md): what to build in each course module.
2. [Go for a TypeScript engineer](docs/go-learning/README.md).
3. [Docker and Kubernetes guides](docs/infra-learning/README.md).

## Layout

```
cmd/kvnode/          one node of the KV store (HTTP)
cmd/kvctl/           command-line client
internal/storage/    single-node storage, WAL
internal/codec/      wire formats
internal/transport/  node-to-node messages (real and in-memory)
internal/sim/        simulated unreliable network for tests
internal/replication/
internal/partition/
internal/consensus/raft/
internal/membership/
internal/clock/
experiments/         one question per folder, with results
deploy/              Dockerfile, Compose, Kubernetes (written while learning)
docs/                roadmap, learning notes, ADRs, course notes
```

## Commands

Requirements: Go 1.27, [Task](https://taskfile.dev), [golangci-lint](https://golangci-lint.run) v2. Later: Docker and [kind](https://kind.sigs.k8s.io).

```bash
task            # list all tasks
task run        # start one node on :8080
task test
task check      # lint + race tests, the same as CI
go run ./cmd/kvctl health
```
