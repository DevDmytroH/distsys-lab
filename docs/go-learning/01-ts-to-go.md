# From TypeScript to Go

Go is a small language. It has about 25 keywords, and most features you know from TypeScript have a simpler (and sometimes stricter) Go form.

## Quick map

| TypeScript | Go | Note |
|---|---|---|
| `let x = 1` / `const` | `x := 1` / `const` | `:=` declares and infers the type. `const` is for compile-time values only. |
| `number` | `int`, `int64`, `float64`, `uint8`... | Pick the size. `int` is 64-bit on your machine. No implicit conversion: `float64(i)`. |
| `string` | `string` | Bytes (UTF-8), immutable. `len(s)` counts bytes, not characters. |
| `T[]` | `[]T` (slice) | `append(s, v)` returns a new slice header. Always assign the result. |
| `Record<K, V>` / `Map` | `map[K]V` | Make it before you write to it: `m := map[string]int{}`. A nil map panics on write. |
| `interface` / `type` (object shape) | `struct` | Data only. Methods are declared separately. |
| `interface` (behavior) | `interface` | Implemented **implicitly**, like structural typing in TS. |
| `class` + `extends` | struct + methods + embedding | No inheritance. Use composition. |
| `undefined` / `null` | zero values and `nil` | Every type has a zero value: `0`, `""`, `false`, `nil`. |
| `T \| undefined` | `*T`, or a `(T, bool)` return | `v, ok := m[key]` is the "comma ok" idiom. |
| `throw` / `try/catch` | `return err` | Errors are values. See [03-errors.md](03-errors.md). |
| `async/await`, `Promise` | goroutines and channels | See [05-concurrency.md](05-concurrency.md). |
| `export` | Capitalized name | `Get` is exported, `get` is private to the package. |
| generics `<T>` | generics `[T any]` | Exist since Go 1.18. Use them less than in TS. |
| `enum` | `const` + `iota` | `const (Follower Role = iota; Candidate; Leader)` |
| `npm` / `package.json` | `go` command / `go.mod` | Dependencies are versioned by git tags. |

## Structs and methods

```go
type Node struct {
	ID    string
	peers []string // lowercase: private to the package
}

// A method with a pointer receiver can change the struct.
func (n *Node) AddPeer(addr string) {
	n.peers = append(n.peers, addr)
}

// A constructor is a plain function, by convention named New or NewX.
func NewNode(id string) *Node {
	return &Node{ID: id}
}
```

Rule of thumb: when a method changes the struct, or the struct holds a mutex, use a pointer receiver (`*Node`). Use the same receiver kind for all methods of a type.

## Interfaces are implicit

```go
type Store interface {
	Get(key string) ([]byte, bool)
	Put(key string, value []byte) error
}
```

Any type with these two methods is a `Store`. There is no `implements` keyword. This is the TypeScript experience, but checked at compile time.

The Go convention differs from TS habits in one important way: **the consumer declares the interface, not the producer.** The `replication` package declares the small interface it needs. The `storage` package returns a concrete type. Keep interfaces small (1 to 3 methods). "Accept interfaces, return structs."

## Composition with embedding

```go
type Server struct {
	*http.Server // embedded: Server gets all methods of *http.Server
	logger *slog.Logger
}
```

Embedding is not inheritance. It is a shortcut that promotes the methods of the inner type.

## Zero values are useful

Design types so that the zero value works. `var mu sync.Mutex` is ready to use. `var b bytes.Buffer` is an empty buffer. You do not need a constructor for these.

## Things that surprise TS engineers

1. Unused imports and unused local variables are compile errors.
2. A `for` loop is the only loop: `for i := 0; i < n; i++`, `for cond {}`, `for {}`, `for k, v := range m {}`.
3. Map iteration order is random on purpose. Sort the keys when order matters.
4. `defer f()` runs `f` when the function returns. Use it for cleanup, like `finally`.
5. A slice shares memory with the array under it. Two slices can see each other's writes.
6. Strings are bytes. Use `for _, r := range s` to iterate over runes (characters).
7. There is no `this`. The receiver has a name you choose, usually one or two letters.
8. Formatting is not a debate: `gofmt` decides. Tabs for indentation.

## Exercises

1. Do [A Tour of Go](https://go.dev/tour/) up to and including "Methods and interfaces".
2. Read `cmd/kvnode/main.go`. Explain to yourself what each line of `run` does. Ask Claude about every line you are not sure of.
3. Write a `Store` interface and a `MemoryStore` struct in `internal/storage` that uses a `map[string][]byte`. You will need it in course module 1.
