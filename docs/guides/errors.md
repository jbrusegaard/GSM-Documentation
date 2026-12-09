# Error Handling

Typed lookups in GSM separate "nothing matched" from "the query failed"
with a sentinel: `gsmtypes.ErrNotFound`. `Take` and `ID` — the two single
result lookups — return it when the traversal produces no result, and its
message is `"vertex/edge not found"` (GSM `gsmtypes/errors.go`). The
pattern this page documents is the sentinel plus a wrapped context: match
with `errors.Is`, and wrap with `%w` when you add your own context so the
sentinel stays matchable one level up.

## The model

<<< ../../examples/guides/errors.go#account-model

## Wrapped context on both lookup paths

<<< ../../examples/guides/errors.go#fetch-account

<<< ../../examples/guides/errors.go#take-account

Both helpers return whatever the lookup failed with, wrapped: on a miss
that is the sentinel wearing the call-site context, so
`errors.Is(err, gsmtypes.ErrNotFound)` still matches it. The driver
itself maps a no-results gremlin failure (`E0903: there are no results
left`) onto the sentinel before it reaches you (GSM
`gremlin/driver/query.go`, `Take` / `ID`).

Older documentation and tutorials may show a string-equality pattern that
compares `err.Error()` against `"no more results"`; that pattern does not
work on v0.6.5 — the error you get is the sentinel, whose message is
`"vertex/edge not found"`, and `errors.Is` is the check to use.

## Caller side: a miss is an answer, a failure is not

<<< ../../examples/guides/errors.go#exists-check

`AccountExists` shows the branch worth writing: `errors.Is` matches the
sentinel and turns "not there" into `false` without an error, while any
other failure — a connection problem, a server error — is returned as-is
instead of being swallowed.

## What a miss does NOT do

- `Find` on a query that matches nothing returns an **empty slice and a
  nil error** — only `Take` and `ID` map a miss to the sentinel (GSM
  `gremlin/driver/query.go`, `Find`).
- The raw paths wrap the gremlin failure instead: a miss on `RawQuery.Next`
  comes back wrapped (`raw query next label …: …`), never as the sentinel —
  see [Raw Gremlin & Debugging](../concepts/raw-and-debugging.md).

## What the live test pins

`TestErrNotFoundPattern` in the example package runs against a live Gremlin
server and pins both legs of the pattern for a missing vertex, on **both**
lookup paths:

- for `ID` on a nonexistent ID and for `Take` on a query that matches
  nothing, the returned error **matches** `errors.Is(err,
  gsmtypes.ErrNotFound)` — true — and its message is the sentinel's
  `"vertex/edge not found"`;
- the string-equality pattern is **false**: `err.Error() == "no more
  results"` does not hold;
- through the `%w` wraps, `FetchAccount` and `AccountByName` misses still
  match the sentinel while keeping their context prefix;
- `AccountExists` answers `false` for a missing ID with no error, `true`
  for one that exists;
- and `Find` on the same empty query returns zero results with a nil error.

## Where to next

- [Queries](../concepts/queries.md) — `Take`, `ID`, and the rest of the
  builder; `Take` and `ID` misses return the sentinel.
- [Raw Gremlin & Debugging](../concepts/raw-and-debugging.md) — the raw
  paths and their wrapped errors.
- [Transactions & Hooks](../concepts/transactions-hooks.md) — the separate
  sentinel errors transactions report.
