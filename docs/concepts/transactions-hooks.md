# Transactions & Hooks

`Transaction` runs a unit of work — any number of creates, saves, and updates
— atomically against the graph. Hooks let a model type run its own logic at
the driver's fixed write and read points: validate and enrich a vertex before
it is stored, or derive state after it is loaded. This page covers both.

Every Go example on this page is embedded from source that compiles against
the published module — the site documents **v0.6.5** — and the sources live in
the [`examples/transactions`
directory](https://github.com/jbrusegaard/graph-struct-manager-docs/tree/main/examples/transactions)
of the documentation repository. The package's live tests run every example
against a Gremlin server and pin the documented behavior; the claims that
rest on the driver source instead are called out in the next section.

## A transaction-capable graph is required

Transaction support is a property of the backing graph, not of the driver:
`Begin` and `Transaction` only work when the server's graph is
transaction-capable. According to the driver's documentation, a plain
`TinkerGraph` does not support transactions; `TinkerTransactionGraph`
(TinkerPop 3.7+), JanusGraph, and Neptune do. The dev server the
documentation repository's `docker-compose.yml` starts is configured with
`TinkerTransactionGraph`, so this page's transaction behaviors — commits,
error and panic rollbacks, manual `Begin`/`Commit`, and the sentinel and
`InTransaction()` rules — and its hook examples have all been verified live
against it. Which code paths run which hooks — the update path, the query
builder's `Update`/`Updates`, edge operations — is verified against the
driver source instead.

## The models

The examples use the same domain the rest of the site uses: a `Person`, the
`"graphs"` topic, and a weighted `subscribes_to` edge. `Person` also carries
the two hook-relevant fields this page explains — a stored `Slug` and an
untagged `DisplayName`.

<<< ../../examples/transactions/transactions.go#person-model

## Committing and rolling back

`Transaction` takes a callback and hands it a second `*GremlinDriver` bound to
the transaction. That driver works with the package-level functions
unchanged — `driver.Create`, `driver.CreateEdge`, `driver.Model[T]` all take
it — so transactional code looks like ordinary driver code. Returning `nil`
commits everything the callback wrote; returning an error rolls the whole
transaction back.

<<< ../../examples/transactions/transactions.go#transaction-commit

The package's live test pins the commit side: after `Subscribe` returns, the
person, the topic, and the weighted `subscribes_to` edge are all readable —
the three writes became visible together.

A callback that returns an error discards its writes, including ones that
already ran inside the transaction:

<<< ../../examples/transactions/transactions.go#transaction-rollback

A panicking callback is rolled back too, and the panic itself propagates to
the caller — `Transaction` rolls back on panic and re-panics; it does not
recover. The rolled-back struct still carries the ID the transaction assigned
it, but no vertex exists at that ID. The package's live tests pin both the
error and the panic side with a raw count at the assigned ID: zero person
vertices in each case.

## Manual control: Begin, Commit, Rollback

`Begin` returns the transaction-bound driver directly, for workflows that
span several calls rather than one callback. With manual control the caller
owns the bookkeeping: every failure path needs an explicit `Rollback`, and
`Commit` is what makes the writes durable.

<<< ../../examples/transactions/transactions.go#manual-begin-commit

The driver reports its state with `InTransaction()`, and two sentinel errors
cover the misuse cases — `ErrNestedTransaction` when `Begin` is called on a
driver that is already bound to a transaction (which includes calling
`Transaction` inside one), and `ErrNotInTransaction` when `Commit` or
`Rollback` is called on a driver that was never bound. Only the bound driver
reports `InTransaction() == true`; the original driver stays `false` for the
life of the transaction. The package's live tests pin all of it: the rename
survives the commit, the bound driver reports `true` while the original stays
`false`, and both sentinels fire — nested `Begin` / `Transaction`, and
`Commit` / `Rollback` without a bound transaction.

## Hooks

A hook is an interface implemented on your vertex or edge type — the driver
type-checks each value against them, so there is nothing to register. The
driver runs them at fixed points around its operations:

- **`BeforeCreate` / `AfterCreate`** run around `driver.Create`, and around
  `driver.Save` when the value has no ID yet — `Save` routes an ID-less value
  to `Create`, so the create hooks fire there.
- **`BeforeUpdate` / `AfterUpdate`** run around the vertex update path —
  `Save` on a value that already has an ID. The query builder's `Update` and
  `Updates` write properties directly and do not run these hooks.
- **`AfterFind`** runs on loaded rows: once per result from `Find`, and once
  for the single row returned by `Take` and `ID`.

The before-hooks can abort: returning an error from `BeforeCreate` or
`BeforeUpdate` cancels the operation, and the error reaches the caller with
nothing written. The after-hooks cannot undo anything — by the time they run,
the write or the read has already happened — but their errors still propagate
to the caller. Edges run the create and update hooks through `CreateEdge` and
`SaveEdge` as well.

### Writing with BeforeCreate

`BeforeCreate` runs before the driver serializes the struct, which gives it
two powers: it can abort the create by returning an error, and the fields it
sets are stored with the vertex.

<<< ../../examples/transactions/transactions.go#hook-before-create

The package's live test pins both powers: the slug the hook derives is
stored on the vertex and readable back, and an empty name aborts the create
— no ID is assigned and no vertex is written. It also pins that
`driver.Save` with an empty ID runs the same hooks, because it routes
through `Create`.

### Reading with AfterFind

`AfterFind` runs after a result has been unloaded into the struct. It is the
place for derived, loaded-only state — and because a field without a gremlin
tag is never written to the graph, the field it fills stays out of the stored
vertex.

<<< ../../examples/transactions/transactions.go#hook-after-find

The package's live test pins the call sites: `Find` fills the derived field on
every row, and `Take` and `ID` fill it for their single row.

## Where to next

- [Writes](writes.md) — `Create`, `Save`, and the update methods the
  transaction callback wraps.
- [Models](models.md) — struct tags and vertex models, including which fields
  the driver writes.
- [Edges](edges.md) — `CreateEdge`, the other write the examples run inside
  their transactions.
