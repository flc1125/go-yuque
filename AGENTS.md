# Repository Guidelines

## Project Structure & Module Organization

This repository hosts `github.com/flc1125/go-yuque`, a Go SDK for the Yuque
OpenAPI. The root module contains package `yuque`. Endpoint groups live in
`api_*.go`, while `client.go` and `client_options*.go` handle requests and
configuration. Tests live alongside the code. `internal/testdata/` holds API
fixtures, including the OpenAPI contract snapshot. `internal/tools/` is a
separate Go module for lint tooling, and `internal/arts/` holds README artwork.

## Build, Test, and Development Commands

Use Go 1.26 or later and run commands from the repository root.

- `go build ./...` compiles the SDK.
- `make test` runs the full test suite with the race detector.
- `go test -run '^TestOpenAPIContract$' ./...` checks endpoint paths, request
  fields, and error handling.
- `make lint` tidies both Go modules and runs the pinned GolangCI-Lint with
  the repository configuration.

## Coding Style & Naming Conventions

Use tabs and standard Go naming. Format edited Go files with `gofmt`.
`.golangci.yml` also enables `gofumpt` and `goimports`. Keep service
interfaces exported and their implementations private, following
`BoardService` and `boardService`. Use the existing resource constructors,
such as `RepoByID` and `DocBySlug`, when building endpoint calls.

## Testing Guidelines

Use Go's `testing` package and Testify in `*_test.go` files. Name tests for
the behavior they verify, such as `TestBoardService_RequiresResourceID`.
Use `httptest` or a stub transport for HTTP cases. When changing the wire
contract, update the fixture and record any verified differences from the
pinned specification. Use dummy credentials and sanitized fixture data.

CI runs the race suite on Linux, macOS, and Windows with Go 1.26 and 1.27
and uploads coverage to Codecov. Cover the changed success and error paths.

## Commit & Pull Request Guidelines

Follow the Conventional Commit style used in the history, such as
`fix(sdk): preserve response body read errors`. Use `!` for incompatible
public API changes. In PRs, summarize the change, list the checks run, and
link related issues when available. Include migration steps for breaking
changes.
