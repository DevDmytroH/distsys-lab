# Concurrency

In TypeScript you have one thread and an event loop. `await` gives control back to the loop. In Go, many goroutines run **truly in parallel** on all CPU cores. This is more power and more risk: two goroutines can write the same variable at the same time.

## Goroutines

```go
go sendHeartbeat(peer) // starts a goroutine and continues at once
```

A goroutine is cheap (a few KB). A node can run thousands. You do not `await` a goroutine. You wait for it with a channel, a `sync.WaitGroup` or an `errgroup`.

**Every goroutine you start needs a known way to stop.** A goroutine that never ends is a leak.

## Channels

A channel is a typed pipe between goroutines.

```go
results := make(chan AppendResult, len(peers)) // buffered
for _, p := range peers {
	go func() {
		results <- send(ctx, p, entry) // send
	}()
}
acks := 0
for range peers {
	if r := <-results; r.OK { // receive
		acks++
	}
}
```

`select` waits on several channels, like `Promise.race`:

```go
select {
case msg := <-inbox:
	handle(msg)
case <-ticker.C:
	sendHeartbeats()
case <-ctx.Done():
	return ctx.Err()
}
```

A Raft node main loop is a `for { select { ... } }`.

## Mutexes

Channels are not always better. To protect shared state (a map, the current term), a `sync.Mutex` is simpler:

```go
type MemoryStore struct {
	mu   sync.RWMutex
	data map[string][]byte
}

func (s *MemoryStore) Get(key string) ([]byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	return v, ok
}
```

Rule: "use channels to pass ownership of data, use a mutex to guard state".

## context.Context

`context.Context` is how Go cancels work and sets deadlines, like `AbortController` and `AbortSignal`. It is the first parameter of every function that does I/O or waits:

```go
func (c *Client) Get(ctx context.Context, key string) ([]byte, error)
```

```go
ctx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
defer cancel() // always call cancel, or resources leak
```

In a distributed system every network call needs a timeout. Without one, a dead peer blocks your node forever.

## errgroup

`golang.org/x/sync/errgroup` runs a group of goroutines. When one fails, it cancels the shared context, and `Wait` returns the first error. It is like `Promise.all` with cancellation:

```go
g, ctx := errgroup.WithContext(ctx)
g.Go(func() error { return serveHTTP(ctx) })
g.Go(func() error { return runRaft(ctx) })
return g.Wait()
```

## Common bugs

1. A data race: two goroutines touch the same variable and one of them writes. Always run tests with `-race`.
2. A deadlock: you send to a channel that nobody reads. Go panics with "all goroutines are asleep" only when *every* goroutine is blocked.
3. A goroutine leak: a goroutine waits on a channel that never gets a value. Use `ctx.Done()` in every `select`.
4. You hold a mutex while you make a network call. Then the whole node waits for one slow peer.

## Exercises

1. Read [Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines).
2. Watch Rob Pike's talk "Concurrency is not Parallelism".
3. In course module 3, write the leader's replication: send one entry to all followers in parallel, wait for a majority of acks or a timeout.
