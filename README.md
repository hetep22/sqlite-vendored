# sqlite-vendored

A Go module that pins [`modernc.org/sqlite`](https://gitlab.com/cznic/sqlite), a pure-Go (cgo-free)
SQLite driver for `database/sql`, and vendors it, together with all of its dependencies, into
`vendor/` so it builds with no network access and no C toolchain.

| Module | Version | License file |
|---|---|---|
| github.com/dustin/go-humanize | v1.1.0 | `vendor/github.com/dustin/go-humanize/LICENSE` |
| github.com/google/uuid | v1.6.0 | `vendor/github.com/google/uuid/LICENSE` |
| github.com/mattn/go-isatty | v0.0.24 | `vendor/github.com/mattn/go-isatty/LICENSE` |
| github.com/ncruces/go-strftime | v1.1.0 | `vendor/github.com/ncruces/go-strftime/LICENSE` |
| github.com/remyoudompheng/bigfft | v0.0.0-20230129092748-24d4a6f8daec | `vendor/github.com/remyoudompheng/bigfft/LICENSE` |
| golang.org/x/sys | v0.49.0 | `vendor/golang.org/x/sys/LICENSE` |
| modernc.org/libc | v1.80.1 | `vendor/modernc.org/libc/LICENSE` |
| modernc.org/mathutil | v1.7.1 | `vendor/modernc.org/mathutil/LICENSE` |
| modernc.org/memory | v1.12.1 | `vendor/modernc.org/memory/LICENSE` |
| modernc.org/sqlite | v1.64.0 | `vendor/modernc.org/sqlite/LICENSE` |

Bundled SQLite version: 3.54.1. `vendor/` is ~141 MB because it contains the
pre-translated SQLite sources for every supported GOOS/GOARCH, so one checkout
cross-compiles anywhere (tested: linux/amd64, darwin/arm64, windows/amd64).

## Usage

```go
db, err := sqlitevendored.Open("file:app.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
// or: sql.Open("sqlite", dsn) after importing _ "modernc.org/sqlite"
```

## Build / test offline

```sh
CGO_ENABLED=0 GOFLAGS=-mod=vendor GOPROXY=off go test ./...
```

## Updating

```sh
go get modernc.org/sqlite@latest
go mod tidy
go mod vendor
```
