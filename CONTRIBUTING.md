# Contributing to justi

Thanks for helping out. Bug reports and ideas go in
[GitHub issues](https://github.com/ProductionPanic/justi/issues). For
anything bigger than a small fix, open an issue first so we can agree on the
approach before you write the code.

## Building and testing

You need Go 1.24 or newer, and [just](https://github.com/casey/just) to try
it out (the tests don't need it).

```bash
git clone https://github.com/ProductionPanic/justi.git
cd justi
go build ./cmd/justi   # builds ./justi
go test ./...
go vet ./...
gofmt -l .             # should print nothing
```

CI runs the same checks on Linux, macOS and Windows for every pull request.

justi has no dependencies outside the Go standard library, terminal handling
included (`term_*.go`). Keep it that way.

## Pull requests

- Keep a pull request to one change, with tests.
- Run `go test ./...`, `go vet ./...` and `gofmt` before pushing.
- Update the README when you change behaviour users can see.

## Releases

Pushing a `v*` tag (for example `v0.2.0`) builds binaries for Linux, macOS and
Windows with [GoReleaser](https://goreleaser.com), attaches them to a GitHub
release and updates the cask in
[ProductionPanic/homebrew-tap](https://github.com/ProductionPanic/homebrew-tap).

By contributing you agree that your contributions are licensed under the
[MIT License](LICENSE).
