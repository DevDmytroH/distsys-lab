# Errors

Go has no exceptions. A function that can fail returns an `error` as its last value, and the caller checks it.

```go
value, err := store.Get(ctx, key)
if err != nil {
	return fmt.Errorf("get %q: %w", key, err)
}
```

You will write `if err != nil` many times. This is normal Go. The benefit: every place where something can fail is visible in the code.

## Rules

1. **Wrap with context, using `%w`.** Each layer adds what it was doing: `"replicate to node-2: send append: dial tcp: connection refused"`. The message reads like a stack trace written by people.
2. Messages are lowercase and have no final period, because they get joined together.
3. **Handle an error once.** Either log it or return it, not both. Otherwise the same error appears in the log three times.
4. Do not ignore an error silently. If you ignore one on purpose, write `_ = f()` and a comment that says why.
5. `panic` is for programmer bugs (an impossible state), not for normal failures like "key not found" or "network down".

## Sentinel errors and `errors.Is`

A sentinel error is a package-level value the caller can check for:

```go
package storage

var ErrNotFound = errors.New("key not found")
```

```go
if errors.Is(err, storage.ErrNotFound) {
	// return HTTP 404
}
```

`errors.Is` looks through all `%w` wraps. Never compare error strings.

## Error types and `errors.As`

When the caller needs data from the error, use a type:

```go
type NotLeaderError struct {
	LeaderAddr string // the client should retry here
}

func (e *NotLeaderError) Error() string {
	return "not the leader, leader is " + e.LeaderAddr
}
```

```go
var nl *NotLeaderError
if errors.As(err, &nl) {
	// redirect the client to nl.LeaderAddr
}
```

You will need exactly this in course module 3, when a follower gets a write.

## Translate errors at the edge

Domain packages (`storage`, `raft`) return domain errors. Only the transport layer (the HTTP handler or the gRPC server) turns them into status codes. A good pattern for many errors is a small "kind" or an interface such as `interface{ HTTPStatus() int }`, so you do not need a long `switch` that you must update for every new error.

## Exercises

1. Add `ErrNotFound` to `internal/storage` and return it from `Get`.
2. In the HTTP handler, return 404 for `ErrNotFound` and 500 for anything else.
3. Read [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors).
