# Go

Go code follows the standards the Go project itself publishes, most of which its own tools enforce.

## Overview

This convention adds a few rules of its own to the Go project's standards, for portability and longevity: tests are required, code is pure Go, and dependencies are kept few.

## Problem

Tools that check and support the other conventions here need to be written in something. Go fits the conventions' own principles: it has published standards and tools that enforce most of them, and a pure Go program builds for any platform and runs as a single file with nothing else to install, so it doesn't tie anyone to a particular machine or setup.

## Scope

In scope is Go code in repositories that follow this convention. The rules below are kept brief, since the Go project's own standards cover most of what matters.

## Rules

- **Formatting:** whatever `gofmt` produces, with no exceptions. See [Effective Go: Formatting](https://go.dev/doc/effective_go#formatting).
- **Correctness:** [`go vet`](https://pkg.go.dev/cmd/vet) passes.
- **Style and idioms:** [Effective Go](https://go.dev/doc/effective_go), and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments), which supplements it. Effective Go dates from 2009 and doesn't cover generics or modules; for those, the [release notes](https://go.dev/doc/devel/release) and the [module documentation](https://go.dev/doc/modules/) are the reference.
- **Layout:** [Organizing a Go module](https://go.dev/doc/modules/layout). For example, a repository that's only a program keeps `main.go` at the module root; one that mixes a program with other content, or with importable packages, keeps it under `cmd/<name>/`. Either way, supporting packages go under `internal/`. The popular `golang-standards/project-layout` repository isn't an official standard and isn't adopted here.
- **Go version:** `go.mod` states the version the code needs, in its `go` line, and it's a version the Go project still supports.
- **Tests:** required. Every package has tests, using the standard [`testing`](https://pkg.go.dev/testing) package, and `go test ./...` passes.
- **Pure Go:** no cgo (Go calling C code), so a program builds for any platform from any machine and runs as a single file with nothing else to install. It builds for Linux and macOS (`darwin`), each on `amd64` and `arm64`.
- **Dependencies:** the standard library first; an outside module only when it saves real work, since each one is code that can change or disappear. `go.mod` and `go.sum` are committed, and `go mod tidy` leaves them unchanged.

## Checking

All of these must pass, from the module root. `gofmt -l` lists files it would change and `go mod tidy -diff` shows changes it would make, so both must show none. The block is safe to paste into zsh or bash.

```sh
test -z "$(gofmt -l .)" && echo "gofmt: ok"
go vet ./... && echo "go vet: ok"
go test ./...
go mod tidy -diff && echo "go mod tidy: ok"
for os in linux darwin; do
  for arch in amd64 arm64; do
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build ./... && echo "build $os/$arch: ok"
  done
done
```

## Status

Active. This folder is version 1 of the Go convention, versioned as described in the [top-level README](../../README.md#how-the-conventions-are-designed). This README follows [git/readmes/1](../../git/readmes/1/).
