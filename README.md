# GraphStructManager documentation

Source of the documentation site for
[GraphStructManager](https://github.com/jbrusegaard/graph-struct-manager) —
a type-safe, chainable query builder for Gremlin graph databases in Go.

**Read the documentation: <https://jbrusegaard.github.io/GSM-Documentation/>**

## Repository layout

- `docs/` — the VitePress site: getting started, concept guides, a
  Gremlin-to-GSM conversion guide, and the reference pages.
- `examples/` — a Go module holding the site's embedded examples. Every Go
  block on the site is a snippet of this source, not a copy, and the module's
  tests run the examples against a live Gremlin server.
- `scripts/check_snippets.py` — fails the build if a page contains a
  hand-written Go block or a snippet directive that does not resolve.
- `.github/workflows/deploy.yml` — builds the site and publishes it to GitHub
  Pages on every push to `main`.

## Local development

Requires Node 24 and pnpm 12:

```console
$ pnpm install
$ pnpm run docs:dev       # live-reload dev server
$ pnpm run docs:build     # production build (also validates links)
$ pnpm run docs:preview   # serve the production build
```

## Running the example tests

The live suite needs Go 1.27+ and Docker; a plain `go test ./...` runs without
a server and proves the examples compile.

```console
$ docker compose up -d
$ cd examples
$ GSM_LIVE=1 go test -p 1 ./... -count=1
```

Publisher instructions are in [PUBLISHING.md](PUBLISHING.md).
