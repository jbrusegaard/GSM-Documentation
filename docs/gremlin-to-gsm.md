# Gremlin to GSM

The typed builders — documented across the
[concepts](concepts/queries.md) — cover GSM's surface, but plenty of people
arrive here holding Gremlin they already have. This page converts it,
pattern by pattern: every section pairs the raw Gremlin traversal with the
GSM code that does the same job.

Every Go example on this page is embedded from source that compiles against
the published module — the site documents **v0.6.5** — and the sources live
in the [`examples/gremling2gsm`
directory](https://github.com/jbrusegaard/graph-struct-manager-docs/tree/main/examples/gremling2gsm)
of the documentation repository. The package's live tests are the bridge
between the two tabs: each raw traversal and its GSM counterpart run
against the same seeded data, and the tests assert the two agree — the same
result IDs for the vertex patterns, the same count and projected values
for the rest. Where the two sides cannot be compared one-to-one, the
section says so plainly.

## The patterns' models

All the patterns share one small domain: people, topics, and
`subscribes_to` edges between them. The people are alice (28,
alice@example.com), bob (35), and carol (19); alice and carol subscribe to
the "graphs" topic over edges with weights 1.5 and 3.0.

<<< ../examples/gremling2gsm/gremling2gsm.go#models

The `Topics` relation field is used by pattern 8 only: a `gremlinEdge`
field is not a vertex property — it is never stored, and only `Preload`
fills it — so the other patterns never see it. See
[Relations & Preload](concepts/relations.md) for the tag itself.

## 1. Label and traversal basics

`driver.Model[T]` scopes a query to the model's label and starts it at
`g.V()`: the raw side's `hasLabel("person")` is the label scoping GSM adds
for you, and `Find()` returns every matching row. A model's label is its
`Label()` method when it has one, and the snake-cased struct name
otherwise — `Person` is `person`, `SubscribesTo` is `subscribes_to`.

::: code-group

```text [Raw Gremlin]
g.V().hasLabel("person")
```

<<< ../examples/gremling2gsm/gremling2gsm.go#pattern-label-scan [GSM]

:::

## 2. Equality filter

`Where` adds a property condition — a gremlin property name, a comparator
operator, and a value — and `comparator.EQ` becomes a `has(key, value)`
step. `Take` returns the first result, or the `gsmtypes.ErrNotFound`
sentinel when there is none, which you match with `errors.Is`.

::: code-group

```text [Raw Gremlin]
g.V().hasLabel("person").has("email", "alice@example.com")
```

<<< ../examples/gremling2gsm/gremling2gsm.go#pattern-equality [GSM]

:::

## 3. Comparators

The comparator operators map onto the matching Gremlin predicates:
`comparator.GT` becomes `has(age, gt(…))`, `IN` becomes `within`, and
`CONTAINS` becomes `containing`.

One caveat, pinned by the Queries package's live test: `CONTAINS` matches
only with a string value — given anything else the driver adds no step at
all, so the condition silently drops instead of matching nothing.

::: code-group

```text [Raw Gremlin]
g.V().hasLabel("person").has("age", gt(25))
g.V().hasLabel("person").has("name", within("alice", "carol"))
g.V().hasLabel("person").has("name", containing("li"))
```

<<< ../examples/gremling2gsm/gremling2gsm.go#pattern-comparators [GSM]

:::

## 4. Limit and range

`OrderBy` fixes the order and `Range` slices the result stream — the lower
bound is inclusive, the upper bound exclusive, so `Range(0, 2)` keeps
positions 0 and 1. `Limit(n)` is the counterpart of the raw `limit(n)`, and
`Offset` skips results before them; the paging steps have their own rules
(`Range` is ignored when `Offset` was set first), covered on the
[Queries](concepts/queries.md) page.

::: code-group

```text [Raw Gremlin]
g.V().hasLabel("person").order().by("name").range(0, 2)
```

<<< ../examples/gremling2gsm/gremling2gsm.go#pattern-range [GSM]

:::

## 5. Ordering

`OrderBy` takes a gremlin property name and `driver.Asc` or `driver.Desc`.
A query carries a single ordering — a second `OrderBy` call replaces the
first and logs a warning.

::: code-group

```text [Raw Gremlin]
g.V().hasLabel("person").order().by("name")
```

<<< ../examples/gremling2gsm/gremling2gsm.go#pattern-order [GSM]

:::

## 6. Count

`Count()` returns the number of matching vertices. One caveat, pinned by
the Queries package's live test: `Count` counts the stream the query's
paging steps produce — a `Count()` after `Limit(5)` returns 5, not the
label total.

::: code-group

```text [Raw Gremlin]
g.V().hasLabel("person").count()
```

<<< ../examples/gremling2gsm/gremling2gsm.go#pattern-count [GSM]

:::

## 7. Creating edges

In raw Gremlin, creating vertices and the edge between them is one
`addV` / `addE` chain with anonymous steps tying the endpoints together. In
GSM the vertices already exist, and `driver.CreateEdge` attaches the edge
between them, taking each endpoint as a GSM struct — the driver reads its
graph ID off it — or as a raw ID. The generated edge ID is written back to
the edge struct.

::: code-group

```text [Raw Gremlin]
g.addV("person").property("name", "erin").as("erin").
  addV("topic").property("title", "gremlin").as("t").
  addE("subscribes_to").from("erin").to("t").
  property("weight", 1.5)
```

<<< ../examples/gremling2gsm/gremling2gsm.go#pattern-create-edge [GSM]

:::

The live test runs both sides: the chain above executes against the server
and creates its edge, and `CreateEdge` creates another between seeded
vertices. For each, raw reads scoped to this test's vertices confirm the
edge exists under the `subscribes_to` label with its weight — the
round-trip is what the test pins.

## 8. Walking out, in, or both

A raw `out(...)` step walks the adjacency, and `values(...)` then projects
a scalar off each neighbor. GSM has no scalar-projection step for this —
there is no builder method that returns a bare list of property values
along edges. The typed answer is a **relation**: declare the edge with a
`gremlinEdge` tag (pattern 8's `Person.Topics` does) and load the adjacent
vertices as models with `Preload`. If the adjacency is a *condition* rather
than something to read, `WhereTraversal` attaches the raw step to an
otherwise typed query — see [Queries](concepts/queries.md). And when you
want the scalars themselves rather than models, `db.G()` is the tool.

::: code-group

```text [Raw Gremlin]
g.V().hasLabel("person").has("name", "alice").out("subscribes_to").values("title")
```

<<< ../examples/gremling2gsm/gremling2gsm.go#pattern-preload [GSM]

:::

The live test still compares the two sides: it runs the raw traversal and
the `Preload` query against the same data and asserts the preloaded topics
carry exactly the titles the raw walk returned. That equivalence is the
honest fallback — the GSM side answers with topic models, not a list of
strings.

## 9. Sub-traversals: project counts onto rows

The raw side is `project(...)`: named result fields, each filled by a
`by(...)` modulator — here a sub-traversal counting the person's
`subscribes_to` edges. On the GSM side, a `gremlinSubTraversal`-tagged
field names the slot, and `AddSubTraversal` attaches the traversal under
that name; it runs once per result row, and the field is never stored as a
property. The live test asserts both sides produce the same per-person
counts.

::: code-group

```text [Raw Gremlin]
g.V().hasLabel("person").
  project("name", "subscribed").
  by("name").
  by(out("subscribes_to").count())
```

<<< ../examples/gremling2gsm/gremling2gsm.go#pattern-sub-traversal [GSM]

:::

## 10. Deleting

`Delete` drops every element the query matches — the conditions are the
blast radius, and a `Delete` on a query with no conditions drops the entire
label. The live test runs both drops against a throwaway vertex and
asserts each leaves nothing behind.

::: code-group

```text [Raw Gremlin]
g.V().hasLabel("person").has("name", "dave").drop()
```

<<< ../examples/gremling2gsm/gremling2gsm.go#pattern-delete [GSM]

:::

## When raw Gremlin is still the right tool

The patterns above cover the shapes GSM's builders reach. These four stay
raw — or half-raw — when they don't, and each is covered in depth on
[Raw Gremlin & Debugging](concepts/raw-and-debugging.md). They are
compile-verified illustrations rather than part of the pattern-matching
tests:

<<< ../examples/gremling2gsm/gremling2gsm.go#raw-toolkit

In rough order of how much you give up:

- A raw predicate inside a typed query needs no escape hatch at all:
  `WhereTraversal` attaches one, and the query keeps its label scoping,
  value-map read, and hooks.
- A query whose natural start is not `V()` but somewhere in the graph is a
  `PreQuery` away from staying fully typed.
- `db.G()` is for one-off traversals — cleanup, counts, quick probes —
  where loading structs would be ceremony.
- `RawQuery` is for untyped reads of a whole label: element-level results,
  no model at all.

## A note on valueMap and elementMap

Typed reads fetch rows through the `valueMap` projection the driver
appends when a query loads rows. The raw side's `RawQuery.Next` reads the
first result through a different step — Gremlin's `elementMap()`
(`raw_query.go:57`). The marked note below is where that distinction
becomes consequential.

> **Forward-looking (not v0.6.5 behavior):** on the published v0.6.5,
> `RawQuery.Next` reads the first result through Gremlin's `elementMap()`
> step (`raw_query.go:57`). Against the TinkerPop 3.7.4 server this site
> documents, that delivers multi-valued properties intact — the Raw page's
> live test pins exactly this. On 3.8.x servers, `elementMap()` collapses
> multi-valued SET-cardinality properties to the last value written, and
> GSM's unreleased 3.8.x work addresses that by re-routing `Next` through
> the same value-map projection the typed read path uses (branch commit
> `42f8134` — on no release). Neither the collapse nor the fix is behavior
> of the version this site documents; see
> [Raw Gremlin & Debugging](concepts/raw-and-debugging.md) for the full
> note.

## Where to next

- [Queries](concepts/queries.md) — the typed query builders behind
  patterns 2–6 and 9, including `WhereTraversal`.
- [Edges](concepts/edges.md) and
  [Relations & Preload](concepts/relations.md) — `CreateEdge` and the
  `gremlinEdge` / `Preload` answer to pattern 8.
- [Comparator Operators](reference/operators.md) — the full operator
  table behind pattern 3.
- [Raw Gremlin & Debugging](concepts/raw-and-debugging.md) — the escape
  hatches and the `GSM_DEBUG` dump for inspecting what the driver actually
  sends.
