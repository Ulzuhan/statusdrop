# Contributing

Go 1.27+. No CGO: the SQLite driver is pure Go.

```bash
STATUSDROP_DEV_MODE=true STATUSDROP_HOST=127.0.0.1 make run
```

Before a pull request: `make test`, `gofmt -l .` empty and `go vet ./...`.
The release scripts have their own tests:
`python3 -m unittest discover -s scripts/tests`.

Commits follow Conventional Commits. Black-box tests live in `tests/`.
