# Contributing

Go 1.27+. No CGO — SQLite driver is pure Go.

```bash
cp .env.example .env
make run
```

Before PR: `make test`, `gofmt -l .` empty, `go vet ./...`. Commits follow
Conventional Commits. Tests live in `tests/` as black-box.
