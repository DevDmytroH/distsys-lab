# Production practices

These practices come from a real production Go backend with about 17 services. Each one has a reason. Adopt a practice when this repo needs it, not before. The "When" column says when that is.

| # | Practice | Why | When |
|---|---|---|---|
| 1 | Thin `main()` that calls `run(ctx, ...) error` | One place for failure handling. `run` is testable. | Done in `cmd/kvnode` |
| 2 | Set all four `http.Server` timeouts | A server without `IdleTimeout` or `ReadHeaderTimeout` keeps dead connections open. | Done in `cmd/kvnode` |
| 3 | `http.Client` with a `Timeout`. Never `http.DefaultClient` for calls to other nodes. | `DefaultClient` waits forever for a dead peer. | Module 2, first node-to-node call |
| 4 | Supervise every server and loop with one `errgroup`. Give each goroutine a name for its errors. `Wait` before the deferred `Close` calls run. | When one part fails, everything stops cleanly, and nothing uses a closed resource. | Module 3, when a node runs an HTTP server and a replication loop |
| 5 | Graceful drain: on cancel, `Shutdown` with a timeout, then `Close`. For gRPC: `GracefulStop`, then `Stop`. | Kubernetes sends SIGTERM and later SIGKILL. Open requests must finish in between. | Done for HTTP. gRPC in module 2. |
| 6 | `context.WithCancelCause` with a sentinel such as `ErrShutdown` | Tells a clean shutdown apart from a crash, so `main` exits with the correct code. | Module 3 |
| 7 | `log/slog` with JSON output and context-aware calls (`logger.InfoContext(ctx, ...)`). Add trace and span IDs from the context. | You can filter logs of a 5-node cluster by node and by request. | Now: JSON. Trace IDs when you add OpenTelemetry. |
| 8 | Sentinel errors in domain packages, `%w` everywhere, status codes only at the transport edge | See [03-errors.md](03-errors.md). | Module 1 |
| 9 | Separate liveness (`/livez` or `/healthz`: the process runs) from readiness (`/readyz`: named checks with a short timeout) | Kubernetes restarts a pod that fails liveness, but only stops traffic to a pod that fails readiness. Mixing them up causes restart loops. | Module 3: a follower is "not ready" while it catches up |
| 10 | A separate admin port with health checks and `net/http/pprof` on its own `ServeMux` | Profiling never ends up on the public API. | Module 4, when you profile |
| 11 | Retries with exponential backoff and jitter, and a sleep that stops on `ctx.Done()` | Without jitter, all nodes retry at the same moment ("thundering herd"). | Module 2 |
| 12 | Tests: `t.Parallel()`, table-driven tests, `t.Cleanup` helpers, fakes behind small interfaces | Fast tests that do not interfere with each other. | Module 1 |
| 13 | `testing/synctest` for code that uses time; `goleak` to detect goroutine leaks | Raft timers test instantly and deterministically. Leaks show up in CI, not in production. | Module 5 |
| 14 | A test helper that runs the real `run()` of a binary with test flags, then cancels it | Tests config parsing, wiring and graceful shutdown together. | Module 3 |
| 15 | A strict linter config. `depguard` enforces which package may import which. `forbidigo` bans `fmt.Print*`, `http.ListenAndServe` and `http.DefaultServeMux`. | The linter keeps the architecture. You do not need to remember the rules. | When the package graph grows (module 4) |
| 16 | Distroless, nonroot, static binary built with `-trimpath`. The version is injected with `-ldflags "-X main.version=..."`. | Small image, no shell to attack, and the binary knows its version. | When you write your Dockerfile (see `docs/infra-learning`) |
| 17 | Lint and `test -race` on every push. Not only nightly, and not only in local git hooks. | You learn about a mistake while you still remember the change. | Done in CI |

## What to avoid

- A `switch` that maps 20 sentinel errors to status codes by hand. It breaks when someone adds an error. Prefer an error kind or an `interface{ HTTPStatus() int }`.
- Environment-specific addresses in config defaults. Defaults stay neutral (`:8080`, `localhost`). Deployment values go into the Compose file or the Kubernetes manifest.
- A dependency for something the standard library does. Go 1.22+ `ServeMux` handles methods and path parameters, so a router library is optional.

## Libraries that production Go teams commonly use

Learn the standard library version first. Then switch only when you feel the need.

- `golang.org/x/sync/errgroup`: groups of goroutines with cancellation.
- `github.com/go-chi/chi/v5`: a router built on plain `net/http` handlers.
- `google.golang.org/grpc` and `protoc-gen-go`: RPC between nodes (module 2).
- `github.com/stretchr/testify`: `require` and `assert` helpers.
- `github.com/matryer/moq`: generates a fake from an interface with `go generate`.
- `github.com/testcontainers/testcontainers-go`: starts real containers from a Go test.
- `go.opentelemetry.io/otel`: traces and metrics.
- `go.uber.org/goleak`: fails a test when goroutines leak.
