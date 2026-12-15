# Tooling

## The go command

| Command | What it does | npm equivalent |
|---|---|---|
| `go run ./cmd/kvnode` | Compile and run | `npx ts-node` |
| `go build ./...` | Compile everything (checks types) | `tsc --noEmit` |
| `go test ./...` | Run tests | `npm test` |
| `go vet ./...` | Find suspicious code | a basic linter |
| `go mod tidy` | Clean up dependencies | `npm prune` |
| `go doc <pkg>.<Name>` | Show docs in the terminal | |
| `go fmt ./...` | Format code | `prettier --write` |
| `go tool pprof` | CPU and memory profiles | Chrome DevTools profiler |

## Task

`Taskfile.yml` holds the common commands, like the `scripts` in `package.json`. Run `task` to list them.

```bash
task build      # binaries go to ./bin
task test
task lint
task check      # lint + race tests, the same as CI
```

## golangci-lint

`golangci-lint` runs many linters at once. The config is `.golangci.yml`, with a comment for each linter. When a linter complains, read its message carefully: most of them teach you a Go idiom. Do not disable a check before you understand it.

- `task fmt` formats code with gofumpt (a stricter gofmt) and goimports.
- `task lint` runs the linters.

## Editor

Install the VS Code Go extension (`golang.go`). It uses `gopls`, the official language server. Turn on "format on save". Useful commands: "Go: Generate Unit Tests For Function", "Go: Add Tags To Struct Fields", and Ctrl+Click into the standard library. Reading the standard library source is a very good way to learn idiomatic Go.

## CI

`.github/workflows/ci.yml` runs on every push and PR: golangci-lint, `go vet` and `go test -race`.
