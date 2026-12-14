# Contributing

Use Go 1.27+ and Node.js 26 with npm. The pure Go SQLite driver works with CGO disabled.
`make web` installs locked dependencies, checks the TypeScript sources and
bundles React into `internal/handlers/assets/ui/app.js`. Run it again after
editing `web/src` or the shared translation file `internal/handlers/assets/messages.json`.
`make run`, `make build` and `make test` include that step automatically.
A clean Go-only build serves the HTML fallback.

```bash
STATUSDROP_DEV_MODE=true STATUSDROP_HOST=127.0.0.1 make run
```

Before a pull request: `make test`, `gofmt -l .` empty and `go vet ./...`.
The release scripts have their own tests:
`python3 -m unittest discover -s scripts/tests`.

Commits follow Conventional Commits. Black-box tests live in `tests/`.
