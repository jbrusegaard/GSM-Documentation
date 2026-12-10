# Errors

The driver reports failures through three sentinel errors — one shared
lookup sentinel in the `gsmtypes` package and two transaction sentinels in
the driver package — plus ad-hoc errors created at each failure site.
Sentinels carry identity — match them with `errors.Is`. Everything else is
an ad-hoc error created where the failure happens: a context wrap or a
plain `errors.New`, with no identity to match on. The
[Error Handling](../guides/errors.md) guide documents the handling pattern
— sentinel plus wrapped call-site context; this page is the enumeration.

| Sentinel                   | Message                              | Returned by                        | Declared at                          |
| -------------------------- | ------------------------------------- | ----------------------------------- | ------------------------------------- |
| `gsmtypes.ErrNotFound`     | `"vertex/edge not found"`             | `Query.Take`, `Query.ID`            | GSM `gsmtypes/errors.go`              |
| `driver.ErrNestedTransaction` | `"nested transactions are not supported"` | `Begin`, `Transaction`        | GSM `gremlin/driver/transaction.go` |
| `driver.ErrNotInTransaction`  | `"driver is not in a transaction"`    | `Commit`, `Rollback`                | GSM `gremlin/driver/transaction.go` |

## gsmtypes.ErrNotFound

The lookup sentinel: a single-result query that matches nothing returns
it, separating "no result" from "the query failed" (GSM
`gsmtypes/errors.go`). Two call sites return it, and both reach it the
same way — the Gremlin server's no-results failure (`E0903: there are no
results left`, an internal driver-level value) is recognized and mapped
onto the sentinel before it reaches the caller (GSM `gremlin/driver/query.go`,
`isGremlinNotFoundErr`):

- `Take` — the first result of a filtered query (GSM
  `gremlin/driver/query.go`, `Take`).
- `ID` — the by-graph-ID lookup (GSM `gremlin/driver/query.go`, `ID`).

What does **not** return it:

- `Find` on a query that matches nothing returns an empty slice and a nil
  error — only the two single-result lookups map a miss to the sentinel
  (GSM `gremlin/driver/query.go`, `Find`).
- The raw paths wrap the Gremlin failure instead: a miss on `RawQuery.Next`
  comes back wrapped (`raw query next label …: …`), never as the sentinel
  (GSM `gremlin/driver/raw_query.go`; see
  [Raw Gremlin & Debugging](../concepts/raw-and-debugging.md)).

## The transaction sentinels

Two sentinels cover transaction misuse (GSM
`gremlin/driver/transaction.go`); [Transactions &
Hooks](../concepts/transactions-hooks.md) covers the transaction API they
belong to.

- `ErrNestedTransaction` — returned by `Begin` when called on a driver
  already bound to an open transaction. `Transaction` starts with `Begin`,
  so calling it inside a transaction-bound driver returns this sentinel
  too (GSM `gremlin/driver/transaction.go`, `Begin` / `Transaction`).
- `ErrNotInTransaction` — returned by `Commit` and `Rollback` when called
  on a driver that was never bound to a transaction, meaning it did not
  come from `Begin` or `Transaction` (GSM `gremlin/driver/transaction.go`,
  `Commit` / `Rollback`).

The bound driver reports `InTransaction() == true`; the driver you began
from stays `false` for the life of the transaction.

## What else the driver can return

There are no typed error types — no custom error struct in `gsmtypes`,
`gremlin/driver`, `log`, or `comparator`. Everything besides the three
sentinels above is an ad-hoc error created where the failure happens:
plain `errors.New` values for invalid use (a value that does not implement
`VertexType` / `EdgeType`, a gremlin result that is not a map, a preload
path that does not resolve) and `fmt.Errorf` wraps that add context at
each boundary — `query take: …`, `query id lookup: …`, `create vertex: …`,
`failed to begin transaction: …`, `raw query next label …: …` (GSM
`gremlin/driver/` — `query.go`, `create.go`, `edge.go`, `transaction.go`,
`raw_query.go`, `preload.go`, `utils.go`). These carry context, not
identity: treat them as opaque failures and match on their messages when
you must branch on one.

## Package reference

- [gsmtypes on pkg.go.dev](https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager/gsmtypes)
  — `ErrNotFound`.
- [gremlin/driver on pkg.go.dev](https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager/gremlin/driver)
  — the transaction sentinels.
