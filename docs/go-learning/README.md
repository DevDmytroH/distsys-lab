# Go for a TypeScript engineer

Read these notes in order. Each note compares Go with TypeScript, shows the idiomatic Go way, and ends with exercises in this repo.

| # | Note | Read before |
|---|---|---|
| 1 | [From TypeScript to Go](01-ts-to-go.md) | anything else |
| 2 | [Packages, modules and project layout](02-packages-and-layout.md) | you add a new package |
| 3 | [Errors](03-errors.md) | course module 1 |
| 4 | [Testing](04-testing.md) | course module 1 |
| 5 | [Concurrency](05-concurrency.md) | course module 3 (replication) |
| 6 | [Tooling](06-tooling.md) | your first commit |
| 7 | [Production practices](07-production-practices.md) | you add a second server or background loop |
| 8 | [Function design and clean code](08-function-design.md) | course module 1, and again before Raft |

## Outside resources

- [A Tour of Go](https://go.dev/tour/). Do it first. It takes about 3 hours.
- [Effective Go](https://go.dev/doc/effective_go) and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments). These two documents define "idiomatic Go".
- [Go by Example](https://gobyexample.com/). Short, runnable examples per topic.
- *Learning Go*, 2nd edition, by Jon Bodner. The best book for an engineer who already knows another language.
- [100 Go Mistakes](https://100go.co/). Read it after a month of Go.

## How to use Claude in this repo

Claude acts as a tutor here (see `CLAUDE.md`). Ask it to explain, review or give a hint. It does not write the distributed-systems code for you unless you ask for it.
