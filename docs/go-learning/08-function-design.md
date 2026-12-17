# Function design and clean code in Go

Go engineers keep functions small, but they do not follow a line-count rule. A function is extracted when it names a real concept or is reused, not when it reaches a size limit.

## What real Go code looks like

Function size across well-known Go codebases. Non-test, non-generated code only.

| Codebase | Functions | Median lines | p90 | p99 | Over 80 lines | Nesting 4+ | 3 params or fewer |
|---|---|---|---|---|---|---|---|
| Go standard library | 37,584 | 5 | 39 | 177 | 3.8% | 3.7% | 93% |
| etcd raft | 434 | 5 | 29 | 86 | 1.6% | 1.8% | 99% |
| HashiCorp raft | 508 | 6 | 31 | 129 | 3.1% | 3.1% | 91% |
| Prometheus | 6,000 | 7 | 44 | 155 | 3.8% | 3.1% | 91% |
| kind | 595 | 9 | 41 | 105 | 2.4% | 2.5% | 96% |

Most functions are short, flat and take few parameters. The few long functions are almost all of two kinds: wiring code, or a `switch`/`select` that dispatches over states.

## Three kinds of function

Each kind has its own rules.

### 1. Wiring and entry functions

Examples: `run` in `cmd/kvnode`, `NewRaft` in [hashicorp/raft](https://github.com/hashicorp/raft/blob/main/api.go), `create.Cluster` in [kind](https://github.com/kubernetes-sigs/kind/blob/main/pkg/cluster/internal/create/create.go).

They read as a list of named steps. Each step is one call and an `if err != nil { return ... }`. The whole function stays at one level of abstraction. They can be long (HashiCorp's `NewRaft` is about 130 lines, with a comment before each step). Nobody splits them, because the order of the steps *is* the information.

### 2. Dispatch and loop functions

Examples: a protocol state machine, or a `for { select { ... } }` loop.

- etcd raft's `stepLeader` is about 386 lines: one `switch` over message types.
- HashiCorp raft's `leaderLoop` is about 295 lines: one `select`.
- `net/http`'s `conn.serve` is about 255 lines.

These stay long on purpose, so that you can read the whole decision table in one place. The authors extract the *transitions* (`becomeLeader`, `becomeFollower`) and the *predicates* (`pastElectionTimeout`), not the individual cases. Your Raft will have this shape.

### 3. Leaf and domain functions

This is most of the code: 5 to 20 lines, one job, guard clauses, happy path at the left margin.

A good top-level domain function reads like this:

```go
func (s *Service) Put(ctx context.Context, key string, value []byte) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if !s.isLeader() {
		return &NotLeaderError{LeaderAddr: s.leaderAddr()}
	}
	entry := s.log.Append(key, value)
	if err := s.replicate(ctx, entry); err != nil {
		return fmt.Errorf("replicate entry %d: %w", entry.Index, err)
	}
	return s.store.Apply(entry)
}
```

Every line is at the same level: "validate, check leadership, append, replicate, apply". How replication works lives one level down.

The failure to avoid is **mixed levels of abstraction**, not length. A domain method that opens files, builds storage keys, fills large struct literals and formats debug logs in one 130-line body is hard to read, because the reader must switch levels on every line.

## Practices

1. **Guard clauses, happy path on the left.** Handle the error or special case first and `return`. Do not write `else` after a `return`.
2. **One level of abstraction per function.** If one line says "replicate the entry" and the next does byte arithmetic, move the arithmetic down into a helper. Do not extract only to reach a line count.
3. **Nesting of 2 to 3 levels.** Use early returns, `continue`, or a tagless `switch { case cond: ... }` in place of if-else chains.
4. **3 parameters or fewer.** With more, use a `Config` struct. `ctx context.Context` always comes first.
5. **Config struct + `DefaultConfig()` + `validate()`** for a component with many settings, as in [etcd raft](https://github.com/etcd-io/raft/blob/main/raft.go) and HashiCorp raft. A struct can be validated as a whole, documented field by field, and loaded from a file. Use functional options (`WithTimeout(...)`) only for a public API with many optional settings, as in kind.
6. **Up to about 5 dependencies as constructor parameters, more in a `Config` struct.** Constructors return concrete types: `func NewService(store Store, log *slog.Logger) *Service`.
7. **Small interfaces, declared by the consumer.** One method is the most common size (`io.Reader`, `http.Handler`). Declare the interface in the package that *uses* it. Do not create an interface that only exists so that you can mock one implementation.
8. **Compile-time interface checks.** `var _ Store = (*MemoryStore)(nil)` next to the implementation. The compiler then checks that the type satisfies the interface.
9. **Names get shorter as scope gets smaller.**
   - Receivers have 1 or 2 letters taken from the type (`r *raft`, `s *Service`), the same in every method.
   - Loop variables have 1 letter. Long-lived variables get descriptive names.
   - Accessors have no `Get` prefix: `Leader()`, `Term()`.
   - Names do not repeat the package name: `raft.Config`, not `raft.RaftConfig`.
   - Constructors are `New` or `NewX`. Sentinel errors are `ErrX`.
10. **Errors.** Check them right away and wrap them with short lowercase context and `%w`. Use `panic` only for a broken invariant, as etcd raft does with `panic("invalid transition [leader -> candidate]")`.
11. **Comments explain why.** Every exported name has a doc comment that starts with the name. Tricky branches get a paragraph-long reason, often with a link to the paper or an issue. etcd raft spends 20 lines explaining why a node answers a message from a lower term.
12. **One goroutine owns mutable state.** It runs `for { select { ... } }`. The type that starts a goroutine also tracks it and stops it.
13. **Separate pure logic from I/O.** This is the most important design lesson for this course. See the next section.

## Pure logic, I/O at the edge: the etcd raft design

[etcd raft](https://github.com/etcd-io/raft) splits the algorithm into layers:

- `raft` is the protocol core. It has no goroutines, no network, no disk and no clock. Time comes in as explicit `Tick()` calls. Outgoing messages are collected in a slice, not sent.
- `RawNode` packages the output into a `Ready` struct: entries to save, messages to send, entries to apply.
- `node` is the only concurrent layer. It runs a goroutine with channels around a `RawNode`.
- The application does all disk and network I/O.

Its README gives the reason: "In order to easily test the Raft library, its behavior should be deterministic." A test builds a `raft`, puts it into a state, steps one message and checks the fields. It needs no sleeps, no mocks and no real network. Tests mirror the sections of the Raft paper.

Design `internal/consensus/raft` this way: a `Step(msg)` and `Tick()` core that returns what to send and what to persist, with a separate driver that does the I/O.

## Habits from TypeScript and Java "Clean Code" to drop

| Habit | Go practice | Example |
|---|---|---|
| Tiny functions everywhere | Small leaf functions, but a long `switch` over states stays whole | etcd raft `stepLeader` |
| Getters and setters for every field | Exported fields for plain data. Methods only to protect state (a lock, an atomic). | etcd raft `Term`, `Vote` fields |
| DRY at any cost | "A little copying is better than a little dependency." Duplicate a few lines instead of building the wrong abstraction. | `bufio.Reader.Read` repeats a check on purpose |
| Abstraction layers in advance: factories, base classes, `IService` with one implementation | Concrete types first. Interfaces when a second implementation or a consumer needs one. Function types in place of strategy classes. | `http.HandlerFunc`, etcd raft `stepFunc` |
| "Comments are a failure" | Comments explain why, at length when the algorithm is subtle | etcd raft `Step` |

## Linter enforcement

`.golangci.yml` enables three complexity linters:

- `funlen` with at most 50 **statements** and no line limit. A line limit pushes people to cram code onto fewer lines.
- `gocyclo` with a cyclomatic complexity of at most 15.
- `nestif` with its default limit for nested `if` blocks.

Tests are exempt. When a function legitimately breaks a limit (a long wiring function, a state machine dispatch), add a directive with a reason:

```go
//nolint:funlen // wiring: the order of steps is the information
func run(ctx context.Context, args []string) error {
```

## Exercises

1. Read `stepLeader` and `becomeLeader` in [etcd raft's raft.go](https://github.com/etcd-io/raft/blob/main/raft.go). Note which code is extracted and which stays in the `switch`.
2. Read `create.Cluster` in [kind](https://github.com/kubernetes-sigs/kind/blob/main/pkg/cluster/internal/create/create.go). Write down its steps as a list. Does each line stay at one level?
3. After course module 1, ask Claude to review your `internal/storage` against this note.
