# Raw Gremlin & Debugging

The model query builders cover most reads, but three escape hatches stay
available when you need something else: a `RawQuery` for untyped,
label-scoped queries, `PreQuery` to start a typed query somewhere other
than `V()`, and `db.G()` for plain Gremlin traversals. This page also
covers the debugging knobs — `GSM_DEBUG`, `GSM_LOG_LEVEL`, and `NO_COLOR` —
and how to hand the driver your own logger.

Every Go example on this page is embedded from source that compiles against
the published module; the site documents **v0.6.5**. The sources live in the
[`examples/raw`
directory](https://github.com/jbrusegaard/GSM-Documentation/tree/main/examples/raw)
of the documentation repository; see [How these docs are verified](../reference/verification.md)
for how the examples are compiled and tested.

## The examples' models

All the examples share these models: `Person` carries a `Label()` method,
so this package's people are stored under their own `raw_person` label and
the label-scoped raw reads see only them.

<<< ../../examples/raw/raw.go#models

## Raw queries

A raw query starts at `db.Label`, which takes an explicit label. A raw query
carries no model — no struct, no tags — so you name the label on every call,
and the builder is small: `Where`, `Has`, and `Limit` narrow and cap the
traversal, and `Next` or `ToList` runs it.

<<< ../../examples/raw/raw.go#raw-query

`Next` returns the first result as a `*gremlingo.Result` holding the element
map of the matched vertex — its `id`, `label`, and properties, with scalar
values in their gremlin wire types. `ToList` returns every result instead,
as gremlingo vertices whose properties arrive as a list of gremlingo
property objects.
A miss on `Next` is an error: a raw query wraps the gremlin failure
(`raw query next label …: …`) rather than returning the
`gsmtypes.ErrNotFound` sentinel the typed queries use.

One subtlety about reuse: after `Next` or `ToList` returns, the query's
stored traversal is cleared. Running the same `RawQuery` object again
restarts from the bare label scan — the `Has` and `Where` steps are not
re-applied, so build a fresh query per call the way the examples do.

> **Forward-looking (not v0.6.5 behavior):** this site documents GSM v0.6.5
> against TinkerPop 3.7.4, where `RawQuery.Next` reads through
> `elementMap()` and delivers multi-valued properties intact. TinkerPop 3.8.x
> changes how `elementMap()` collapses multi-valued SET-cardinality
> properties; GSM's 3.8.x support re-routes `Next` through the typed
> value-map projection instead. Both are outside this site's coverage — see
> [Version notes](../reference/compatibility.md).

## Narrowing a raw query

`Has` adds a property condition — the value, a `P` predicate here, is passed
to the server's `has` step as-is — and `Where` attaches any anonymous
Gremlin step as a `where` condition. Both only extend the traversal; nothing
runs until `Next` or `ToList` is called.

<<< ../../examples/raw/raw.go#raw-where

> **Forward-looking (not v0.6.5 behavior):** TinkerPop 3.8 removed the
> server-side `has` form that accepted a traversal as a property value, and
> GSM's 3.8.x support adds a client-side guard that rejects traversal values,
> pointing at `Where` instead. Neither behavior exists in the version this
> site documents — see [Version notes](../reference/compatibility.md).

## Starting a typed query somewhere else: PreQuery

`PreQuery` is a builder step on the typed query, not on `RawQuery`: it
replaces the query's default `V()` start with the traversal you hand it.
The example starts at a topic and walks its incoming `subscribes_to` edges
to the people subscribed — while the query still applies its own label
filter, value-map read, and hooks, and still loads `Person` structs.

<<< ../../examples/raw/raw.go#pre-query

A nil traversal is ignored, and `PreQuery` cannot be combined with the edge
endpoint steps `From` / `To` — the query builder rejects both orderings
before anything is sent. See [Edges](edges.md) for `From` / `To` themselves.

## The db.G() escape hatch

`db.G()` hands out the driver's traversal source — the same source the model
queries start from — for plain gremlingo traversals. The results are raw
gremlingo results: no label scoping, no struct loading, no hooks. Dropping a
vertex or edge by ID often reads most naturally as a one-line traversal on
`db.G()`.

<<< ../../examples/raw/raw.go#g-escape

Traversals you build and run yourself on `db.G()` are gremlingo's: GSM
never sees them, so they load no hooks and `GSM_DEBUG` does not dump them
(see below).

## When to drop to raw

The builders stay the better tool whenever they reach — the raw paths skip
the value-map read, the hooks, and the error mapping that make model queries
predictable. In rough order of how much you give up:

- A raw predicate inside a typed query needs no escape hatch at all:
  `WhereTraversal` attaches one — see
  [Queries](queries.md).
- A query whose natural start is not `V()` but somewhere in the graph is a
  `PreQuery` away from staying fully typed.
- `db.G()` is for one-off traversals — cleanup, counts, quick probes — where
  loading structs would be ceremony.
- `RawQuery` is for untyped reads of a whole label: element-level results,
  no model at all.

## Inspecting queries with GSM_DEBUG

Set `GSM_DEBUG` to exactly `true` and the driver logs every traversal it is
about to send, one `INFO` line per query. Example output:

```console
2026-12-09 11:13:32 INFO Opening driver with url: ws://localhost:8182/gremlin
2026-12-09 11:13:45 INFO Running Query: g.V().hasLabel('raw_person').has('name','dbg-alice').elementMap()
2026-12-09 11:13:45 INFO Running Query: g.V(ef1736e2-524b-471a-b8e3-de7ec5093644).in('subscribes_to').hasLabel('raw_person').valueMap(true,'id','last_modified','created_at','name','age').by(choose(count(local).is(eq(1)),unfold(),identity()))
```

The logged string is the exact traversal the server receives: it is
translated from the same bytecode the driver serializes and sends, so it
includes the steps GSM adds internally — value-map projections, preloads,
and cardinality writes, among others. The model-query line above ends in
the `valueMap` projection the driver appends when a query loads rows. The dump covers
every path the driver runs queries through: model and edge queries, create
and save, and raw queries. Traversals you run yourself on `db.G()` are
outside it.

Three details worth knowing:

- `GSM_DEBUG` is read once, when the driver is opened. Setting it later in
  the process changes nothing for drivers already open.
- Only the exact string `true` enables it; `1`, `TRUE`, or any other value
  leaves it off.
- The line is an `INFO` record, so `GSM_LOG_LEVEL=warn` (below) hides it.
  A traversal that fails to translate logs a warning instead —
  `failed to translate traversal bytecode: …` — and the query still runs.

## Log levels and color: GSM_LOG_LEVEL and NO_COLOR

The default logger is configured by two environment variables, read when
the driver is opened. `GSM_LOG_LEVEL` takes `debug`, `info`, `warn`,
`error`, or `fatal`; anything else — including an unset variable — falls
back to `info`. The `fatal` level sits above `error` and has no emit method,
so selecting it suppresses every standard record. Lines are formatted as
`<time> <LEVEL> <message>`, colorized when the output is a terminal and
`NO_COLOR` is unset — any non-empty value of `NO_COLOR` turns color off,
and piping the output to a file turns it off automatically.

## Custom loggers

`driver.Config.Logger` takes over the driver's logging completely: the
`GSM_LOG_LEVEL` and `NO_COLOR` knobs configure only the default logger, and
a custom one never sees them. Any type implementing the `Logger` interface's
four printf methods — `Debugf`, `Infof`, `Warnf`, `Errorf` — can be passed;
the example captures the lines the driver logs, starting with the
`Opening driver with url: …` line the driver logs when it opens.

<<< ../../examples/raw/raw.go#custom-logger

If your application already runs on `log/slog`, you do not have to write the
adapter yourself: `gsmlog.NewSlogLogger` (GSM's `log` package, imported as
`gsmlog`) wraps a `*slog.Logger` into the driver's `Logger` interface, keeping
your handlers, attributes, and output destination. Passing it nil falls back
to `slog.Default()`.

## Where to next

- [Queries](queries.md) — the typed query builders, including
  `WhereTraversal`.
- [Edges](edges.md) — edge queries and the `From` / `To` endpoints that
  `PreQuery` cannot be combined with.
- [Logger](../guides/logger.md) and
  [Environment Variables](../reference/environment.md) — the logging and
  environment references.
