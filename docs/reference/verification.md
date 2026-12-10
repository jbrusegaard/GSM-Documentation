# How these docs are verified

Documentation that lies is worse than no documentation. This page explains
what is checked for every example on this site and how to reproduce the
checks yourself.

## The pipeline

Every Go block shown on the site comes from a file under
[`examples/`](https://github.com/jbrusegaard/GSM-Documentation/tree/main/examples) —
never transcribed into the page. Each fence is a snippet directive
(`<<< path#region`) that points at a `// #region` marker in Go source.

On every change to the site:

1. **Compilation.** Every example compiles as part of the examples module
   (`go build ./...` and `go vet ./...` in `examples/`).
2. **Embedding check.** `scripts/check_snippets.py` fails the build if a docs
   page contains a hand-written Go block or a directive whose region does not
   exist. Dead links are checked by the VitePress build itself.
3. **Live suite.** The examples run against a TinkerPop 3.7.4 server. Live
   tests own the behavior claims they can reach; when a behavior cannot be
   exercised from a test — internal code paths, timing, backend differences —
   the claim is verified against the published v0.6.5 source instead, and the
   guide says so.

## Reproducing the live suite

```console
$ docker compose up -d
$ cd examples
$ GSM_LIVE=1 go test -p 1 ./... -count=1
```

The suite runs serially (`-p 1`) because the live tests share one server. Without
`GSM_LIVE=1` the tests skip with `set GSM_LIVE=1 and docker compose up -d`, so
a plain `go test ./...` needs no server and still proves everything compiles.

## What is covered where

| Area | Examples embedded | Live coverage |
| --- | --- | --- |
| Getting Started | yes | the create → query round trip |
| Concepts | yes | per-page tests for the documented write/query paths |
| Guides | yes | per-guide tests for serializer, label, ID, logger, and error behavior |
| Gremlin to GSM | raw `text` blocks + GSM regions | patterns 1–6, 8, and 9 compared one-to-one; patterns 7 and 10 on their own terms |
| Reference | prose only | statements verified against the v0.6.5 source |

If a claim on this site looks wrong, it is a bug in one of these three
layers — and the layer is identified on the page: examples run, source
verified, or both.
