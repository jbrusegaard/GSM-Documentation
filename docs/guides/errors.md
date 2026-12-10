# Error Handling

Typed lookups in GSM separate "nothing matched" from "the query failed"
with a sentinel: `gsmtypes.ErrNotFound`. `Take` and `ID` — the two single
result lookups — return it when the traversal produces no result, and its
message is `"vertex/edge not found"` (GSM `gsmtypes/errors.go`). The
pattern this page documents is the sentinel plus a wrapped context: match
with `errors.Is`, and wrap with `%w` when you add your own context so the
sentinel stays matchable one level up.

_Requires GSM v0.6.5 and a driver opened as described in
[Getting Started](../getting-started.md)._

## The model

<<< ../../examples/guides/errors.go#account-model

## Wrapped context on both lookup paths

<<< ../../examples/guides/errors.go#fetch-account

<<< ../../examples/guides/errors.go#take-account

Both helpers return whatever the lookup failed with, wrapped: on a miss the
error is the sentinel with the call-site context wrapped around it, so
`errors.Is(err, gsmtypes.ErrNotFound)` still matches it. The driver
itself maps a no-results gremlin failure (`E0903: there are no results
left`) onto the sentinel before it reaches you (GSM
`gremlin/driver/query.go`, `Take` / `ID`).

A string-equality pattern — comparing `err.Error()` against `"no more
results"` — does not work on v0.6.5: the error you get is the sentinel,
whose message is `"vertex/edge not found"`. Use `errors.Is`.

## Distinguishing a miss from a failure

<<< ../../examples/guides/errors.go#exists-check

`AccountExists` shows the branch worth writing: `errors.Is` matches the
sentinel and turns "not there" into `false` without an error, while any
other failure — a connection problem, a server error — is returned as-is
instead of being swallowed.

## What a miss does not do

- `Find` on a query that matches nothing returns an **empty slice and a
  nil error** — only `Take` and `ID` map a miss to the sentinel (GSM
  `gremlin/driver/query.go`, `Find`).
- The raw paths wrap the gremlin failure instead: a miss on `RawQuery.Next`
  comes back wrapped (`raw query next label …: …`), never as the sentinel —
  see [Raw Gremlin & Debugging](../concepts/raw-and-debugging.md).

## What a miss means

- `errors.Is(err, gsmtypes.ErrNotFound)` is the check for both `Take` and
  `ID` misses; the bare sentinel's message is `"vertex/edge not found"`.
- With `%w` wraps, the sentinel still matches while your context prefix
  stays in the message.
- `err.Error() == "no more results"` never matches on v0.6.5.
- `Find` on an empty result set returns zero rows and a nil error.

## Where to next

- [Queries](../concepts/queries.md) — `Take`, `ID`, and the rest of the
  builder; `Take` and `ID` misses return the sentinel.
- [Raw Gremlin & Debugging](../concepts/raw-and-debugging.md) — the raw
  paths and their wrapped errors.
- [Transactions & Hooks](../concepts/transactions-hooks.md) — the separate
  sentinel errors transactions report.
