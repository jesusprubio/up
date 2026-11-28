@README.md
@CONTRIBUTING.md

## Layout

- `main.go`: CLI wiring (flags → probes → report printing, signals, stdin),
  protocol selection (`selectProtocols`), help text (`appDesc`) and exit codes.
- `internal/options.go`: command line flags and their `-h` usage text.
- `internal/protocol.go`: supported protocols (`HTTP`, `TCP`, `DNS`), each
  implements the `Protocol` interface.
- `internal/probe.go`: runs a protocol `Count` times and sends a `Report` per
  attempt to a channel.
- `internal/report.go`: output formats (human, JSON lines, grepable).
- `internal/summary.go`: per protocol aggregation (`-sum`) and the "up"
  verdict used for the exit status.
- `internal/servers.go`: public servers used when no target is given.
- `internal/stdin.go`: reads targets from standard input.
- `internal/guide.md`: embedded guide for scripts and AI agents (`up guide`).
- `testdata/`: sample target lists for the stdin examples in the README.

Adding a protocol touches `protocol.go`, `servers.go`, `selectProtocols` in
`main.go` and the `-p` usage in `options.go`.

## Conventions

- Before finishing a change run `make vet` and `make test`, as CI does.
  `make vet` needs the linters installed with `make dep`.
- Lines up to 80 chars (`make fmt` uses golines).
- Wrap errors with context: `fmt.Errorf("doing x: %w", err)`.
- Tests live next to the code (`*_test.go`) and use table-driven subtests.
- Some tests hit real network services (DNS, HTTP); they can fail in sandboxed
  environments without direct Internet access. CI on GitHub is the reference.
- The Go version is in `go.mod` and in `go-version` of both workflows
  (`ci.yml`, `release.yml`); keep the three in sync.

## Running the CLI

Read `go run . guide` first (source in `internal/guide.md`). Two gotchas:

- `go run` exits with `1` on any failure; build it (`make build`, then
  `dist/up`) to check the real exit status (`2` means no responses).
- To avoid depending on the network, point it to local targets, e.g.
  `-p tcp 127.0.0.1:<port>` or a local HTTP server.

## Documentation

When a change affects user facing behavior update the docs in the same change.
Each fact has one source of truth in the code; link to it instead of repeating
it:

| Change | Update |
| --- | --- |
| Flags, defaults | `README.md` (Use), `internal/guide.md` |
| Protocols, public servers | the `-p` usage; `README.md` only links them |
| Output formats, fields | `appDesc`, `README.md` (Output), `guide.md` |
| Exit codes | `appDesc`, `README.md` (Output), `guide.md` |
| Release platforms, packages | `INSTALL.md` (from `.goreleaser.yml`) |
| Make targets, tooling | `CONTRIBUTING.md` |
| Code layout, conventions | this file |

This file imports `README.md` and `CONTRIBUTING.md`: don't copy their content
here.
