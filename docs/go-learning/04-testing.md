# Testing

Go has a test runner in the standard library. There is no Jest and no config file.

- A test file ends with `_test.go` and lives next to the code it tests.
- A test is `func TestXxx(t *testing.T)`.
- `go test ./...` runs every test in the repo. `./...` means "this folder and all subfolders".

## Table-driven tests

The idiomatic shape, like `test.each` in Jest. See `cmd/kvnode/router_test.go`:

```go
tests := []struct {
	name string
	in   string
	want int
}{
	{name: "empty", in: "", want: 0},
	{name: "ascii", in: "abc", want: 3},
}
for _, tc := range tests {
	t.Run(tc.name, func(t *testing.T) {
		t.Parallel()
		if got := Len(tc.in); got != tc.want {
			t.Errorf("Len(%q) = %d, want %d", tc.in, got, tc.want)
		}
	})
}
```

Message format: `got X, want Y`. Use `t.Errorf` to continue the test, and `t.Fatalf` to stop it.

## Useful commands

```bash
go test ./internal/storage                    # one package
go test -run TestRouter/liveness ./cmd/kvnode # one test or subtest (regex)
go test -v ./...                              # verbose
go test -race ./...                           # detect data races (important here!)
go test -count=1 ./...                        # do not use the test cache
go test -bench=. -benchmem ./internal/codec   # benchmarks
go test -cover ./...                          # coverage
```

`-race` needs a C compiler (cgo) on Windows. If it does not work locally, CI runs it on Linux for you.

## Helpers you will use

- `t.Helper()` in a helper function, so a failure points to the caller line.
- `t.Cleanup(func() {...})` registers cleanup, like `afterEach` for one test.
- `t.TempDir()` gives a temporary folder that Go deletes after the test. Use it for WAL files.
- `t.Context()` gives a context that is cancelled when the test ends.
- `httptest.NewRecorder()` and `httptest.NewServer()` test HTTP without a real port.
- `testing/synctest` runs code with a fake clock. Time-based code (timeouts, heartbeats, Raft elections) runs instantly and deterministically. This is very useful in this course.

## Fakes, not mocks

Prefer a small hand-written fake (for example an in-memory transport) over a mock library. Because interfaces are small and implicit, a fake is usually 20 lines. Add `testify` (`require`, `assert`) later if you miss Jest-style assertions. Many teams use it.

## Testing distributed code

Distributed bugs appear only under specific timing. The plan for this repo:

1. Put the network behind the `transport` interface.
2. In tests, use the in-memory transport with `internal/sim` to drop, delay and partition messages, with a fixed random seed.
3. Run many seeds in a loop. When a seed fails, you can repeat it exactly.
4. Record every client operation and check the history for linearizability with [porcupine](https://github.com/anishathalye/porcupine).

## Exercises

1. Write a table-driven test for your `MemoryStore`.
2. Write a test that runs 100 goroutines that `Put` at the same time, and run it with `-race`. Remove the mutex and watch the race detector fail.
