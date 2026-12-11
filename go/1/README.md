# Go

Go code follows the standards the Go project itself publishes, most of which its own tools enforce. This convention adds a few rules of its own, for portability and longevity: tests are required, code is pure Go, and dependencies are kept few.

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


This folder is version 1 of the Go convention, versioned as described in the [top-level README](../../README.md#versions).
