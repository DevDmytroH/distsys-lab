# Packages, modules and project layout

## Module and package

- A **module** is the unit you version and download. It is defined by `go.mod`. This repo is one module: `github.com/DevDmytroH/distsys-lab`. It is like one `package.json`.
- A **package** is one folder. All `.go` files in a folder belong to the same package. Code imports a package by its path: `github.com/DevDmytroH/distsys-lab/internal/storage`.
- There is no `index.ts` and no barrel file. Everything a package exports is visible as `storage.Name`.

## The layout of this repo

| Folder | Purpose |
|---|---|
| `cmd/<name>/` | One folder for each executable. Package `main`. Keep it thin: parse config, wire objects, start. |
| `internal/<name>/` | Library code. The Go compiler **does not let** other modules import `internal/` packages. This keeps your API private. |
| `experiments/NNN-name/` | One experiment = one question. See `experiments/README.md`. |
| `docs/` | Notes, ADRs and these learning notes. |

There is no `pkg/` folder on purpose. The Go team does not recommend it, and `internal/` gives you the same structure with the extra protection.

The official guide is [Organizing a Go module](https://go.dev/doc/modules/layout).

## Package design rules

1. Name a package after what it provides, not what it contains: `storage`, `raft`, `clock`. Avoid `utils`, `common`, `helpers`.
2. Package names are short, lowercase, one word, no underscores.
3. Do not repeat the package name in its exports: `storage.Store`, not `storage.StorageStore`. A caller reads `raft.New()`, not `raft.NewRaft()`.
4. Import cycles are a compile error. If two packages need each other, a third package or an interface is missing.
5. Start with fewer, larger packages. Split a package when it has two clear jobs.

## Dependencies

```bash
go get github.com/anishathalye/porcupine@latest   # add or upgrade
go mod tidy                                        # remove unused, add missing
go list -m all                                     # list everything (like npm ls)
```

`go.sum` is like a lock file with checksums. Commit both `go.mod` and `go.sum`.

Go culture prefers the standard library. Before you add a dependency, check if `net/http`, `encoding/json`, `log/slog`, `slices`, `maps` or `sync` already do the job.

## Exercises

1. Run `go doc net/http.Server` and `go doc -all ./internal/storage`. `go doc` reads the package comments in `doc.go`.
2. Create `internal/storage/memory.go` with your `MemoryStore`, and use it from `cmd/kvnode`. Notice the import path.
