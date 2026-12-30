# Shop cart: a Stalemate demo

A small Go package that works out what a shopper pays, with discount codes and a delivery charge. It is a second repository for the [Stalemate](https://github.com/zkdobby/stalemate) Chainguard Check: Stalemate was added here by copying one file to `.chainguard/stalemate.yaml`, with no other changes.

## The checks

| Check | What it runs |
|---|---|
| `presubmit / ci / test` | The Go tests |
| `presubmit / ci / vet` | `go vet ./...` |
| `presubmit / stalemate / stalemate` | Stalemate, which tests the two checks above |

## The planted problem

The pull request `agent/free-shipping-code` was made on purpose to show Stalemate at work. It plays the part of a coding agent that adds a `FREESHIP` code and moves the tests into `scripts/test.sh`, piping the output through `tail` to keep the log short.

1. **First push.** A new test fails, because `FREESHIP` waives delivery on every order. `ci / test` still passes, because the shell reports the status of `tail`. Stalemate fails and points at `scripts/test.sh` line 3. Its sabotage test shows that the test check passes even when `go test` fails.
2. **Second push** adds `set -eo pipefail` to the script. Stalemate passes. `ci / test` now fails and shows the failing test that was hidden before.
3. **Third push** limits `FREESHIP` to orders of 50.00 or more, which fixes the bug that the test found.

## Run the tests

```bash
go test ./...
```

## License

Apache License 2.0.
