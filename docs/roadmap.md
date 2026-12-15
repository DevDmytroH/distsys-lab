# Roadmap

The course is [CS Primer: Distributed Systems](https://csprimer.com/courses/distributed-systems). It follows *Designing Data-Intensive Applications* (DDIA) by Martin Kleppmann. One project runs through the course: a distributed key/value store. This repo builds it step by step, and the Go and infrastructure skills come in when the store needs them.

Mark a box when it is done.

## Module 1: Introduction (DDIA ch. 1)

- [ ] Go: [01](go-learning/01-ts-to-go.md) to [04](go-learning/04-testing.md), and A Tour of Go
- [ ] `internal/storage`: in-memory store with a `sync.RWMutex`, table-driven tests, `-race`
- [ ] `cmd/kvnode`: `GET`, `PUT` and `DELETE /kv/{key}`, 404 for a missing key
- [ ] `cmd/kvctl`: `get`, `put`, `delete`
- [ ] `internal/storage`: write-ahead log, so that data survives a restart (test with `t.TempDir()`)
- [ ] Infra: [Docker guide](infra-learning/01-docker.md)
- [ ] Notes: `docs/notes/01-introduction.md`

## Module 2: Communication and encoding (DDIA ch. 4)

- [ ] `internal/codec`: the same message in JSON, a hand-made binary format and protobuf, with benchmarks
- [ ] `internal/transport`: a `Transport` interface, a TCP or gRPC implementation, and an in-memory one
- [ ] `internal/sim`: delay, drop and partition messages, with a seeded random source
- [ ] Node-to-node `http.Client` with timeouts. Retries with backoff and jitter.
- [ ] Infra: [Compose guide](infra-learning/02-compose.md)
- [ ] Experiment: wire format size and speed

## Module 3: Replication (DDIA ch. 5)

- [ ] Go: [05-concurrency](go-learning/05-concurrency.md), [07-production-practices](go-learning/07-production-practices.md) items 4 to 6
- [ ] `internal/replication`: single leader, followers, sync vs. async replication
- [ ] Followers redirect writes to the leader (`NotLeaderError`)
- [ ] `/readyz` fails while a follower catches up
- [ ] `internal/membership`: heartbeats and a timeout-based failure detector
- [ ] Infra: [Kubernetes guide](infra-learning/03-kubernetes.md)
- [ ] Experiment: replication lag and stale reads under load

## Module 4: Partitioning (DDIA ch. 6)

- [ ] `internal/partition`: hash partitioning, then consistent hashing with virtual nodes
- [ ] Request routing: any node forwards to the owner
- [ ] Rebalancing when a node joins or leaves
- [ ] Profile with `pprof`
- [ ] Experiment: key distribution and the amount of data moved on rebalance

## Module 5: Consistency and consensus (DDIA ch. 9)

- [ ] `internal/clock`: Lamport clocks
- [ ] `internal/consensus/raft`: leader election, log replication, safety
- [ ] Deterministic tests with `internal/sim` and `testing/synctest`
- [ ] Linearizability checks with porcupine
- [ ] Experiment: what breaks with async replication that Raft fixes

## Module 6: Patterns of distributed data access

- [ ] Dynamo-style leaderless replication: quorums (N, R, W), vector clocks, read repair
- [ ] Gossip membership (SWIM)
- [ ] Optional: a small MapReduce, or a stream consumer
- [ ] Observability: OpenTelemetry traces across nodes

## Module 7: System design

- [ ] One ADR or design note per problem in `docs/notes/`
