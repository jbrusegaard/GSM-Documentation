# Gremlin to GSM

The typed builders — documented across the
[Queries](concepts/queries.md) page — cover GSM's surface, but plenty of
people arrive here holding Gremlin they already have. This page converts it,
pattern by pattern: every section pairs the raw Gremlin traversal with the
GSM code that does the same job.

Every Go example on this page is embedded from source that compiles against
the published module; the site documents **v0.6.5**. The sources live in the
[`examples/gremlin2gsm`
directory](https://github.com/jbrusegaard/GSM-Documentation/tree/main/examples/gremlin2gsm)
of the documentation repository; see [How these docs are verified](reference/verification.md)
for how the examples are compiled and tested.

Most patterns are honest apples-to-apples conversions: patterns 1–6, 8, and
9 are compared one-to-one against the same seeded data, and the same inputs
produce the same results on both sides. Patterns 7 and 10 create their own
fixtures — the raw `addV` chain builds vertices where `CreateEdge` attaches
to existing ones, and the two delete paths work on separate throwaway
vertices — so they are verified on their own terms rather than as a matched
pair.

## The patterns' models

All the patterns share one small domain: people, topics, and
`subscribes_to` edges between them. The people are alice (28,
alice@example.com), bob (35), and carol (19); alice and carol subscribe to
the "graphs" topic over edges with weights 1.5 and 3.0.

<<< ../examples/gremlin2gsm/gremlin2gsm.go#models

The `Topics` relation field is used by pattern 8 only: a `gremlinEdge`
field is not a vertex property — it is never stored, and only `Preload`
fills it — so the other patterns never see it. See
[Relations & Preload](concepts/relations.md) for the tag itself.

## See the query plans

The card below applies the patterns to the same small domain. Pick a query
to see which vertices and edges its traversal visits.

<QueryGraph />

## 1. Label and traversal basics

`driver.Model[T]` scopes a query to the model's label and starts it at
`g.V()`: the raw side's `hasLabel("person")` is the label scoping GSM adds
for you, and `Find()` returns every matching row. A model's label is its
`Label()` method when it has one, and the snake-cased struct name
otherwise — `Person` is `person`, `SubscribesTo` is `subscribes_to`.

::: code-group

```groovy [Raw Gremlin]
g.V().hasLabel("person")
```

<<< ../examples/gremlin2gsm/gremlin2gsm.go#pattern-label-scan [GSM]

:::

## 2. Equality filter

`Where` adds a property condition — a gremlin property name, a comparator
operator, and a value — and `comparator.EQ` becomes a `has(key, value)`
step. `Take` returns the first result, or the `gsmtypes.ErrNotFound`
sentinel when there is none, which you match with `errors.Is`. The raw side
stops the stream with `.limit(1)`; a typed `Take` miss returns the sentinel,
while a raw miss surfaces the server's error instead.

::: code-group

```groovy [Raw Gremlin]
g.V().hasLabel("person").has("email", "alice@example.com").limit(1)
```

<<< ../examples/gremlin2gsm/gremlin2gsm.go#pattern-equality [GSM]

:::

## 3. Comparators

The comparator operators map onto the matching Gremlin predicates:
`comparator.GT` becomes `has(age, gt(…))`, `IN` becomes `within`, and
`CONTAINS` becomes `containing`.

One caveat: `CONTAINS` matches only with a string value — given anything
else the driver adds no step at all, so the condition silently drops instead
of matching nothing.

::: code-group

```groovy [Raw Gremlin]
g.V().hasLabel("person").has("age", gt(25))
g.V().hasLabel("person").has("name", within("alice", "carol"))
g.V().hasLabel("person").has("name", containing("li"))
```

<<< ../examples/gremlin2gsm/gremlin2gsm.go#pattern-comparators [GSM]

:::

## 4. Limit and range

`OrderBy` fixes the order and `Range` slices the result stream — the lower
bound is inclusive, the upper bound exclusive, so `Range(0, 2)` keeps
positions 0 and 1. `Limit(n)` is the raw `limit(n)`'s counterpart, and
`Offset(n)` skips results before the limit applies. The paging steps interact
rather than compose cleanly (`Range` is ignored when `Offset` was set first);
the full rules are on the [Queries](concepts/queries.md) page.

::: code-group

```groovy [Raw Gremlin]
g.V().hasLabel("person").order().by("name").range(0, 2)
```

<<< ../examples/gremlin2gsm/gremlin2gsm.go#pattern-range [GSM]

:::

## 5. Ordering

`OrderBy` takes a gremlin property name and `driver.Asc` or `driver.Desc`.
A query carries a single ordering — a second `OrderBy` call replaces the
first and logs a warning.

::: code-group

```groovy [Raw Gremlin]
g.V().hasLabel("person").order().by("name")
```

<<< ../examples/gremlin2gsm/gremlin2gsm.go#pattern-order [GSM]

:::

## 6. Count

`Count()` returns the number of matching vertices. One caveat: `Count`
counts the stream the query's paging steps produce — a `Count()` after
`Limit(5)` returns 5, not the label's full population.

::: code-group

```groovy [Raw Gremlin]
g.V().hasLabel("person").count()
```

<<< ../examples/gremlin2gsm/gremlin2gsm.go#pattern-count [GSM]

:::

## 7. Creating edges

In raw Gremlin, creating vertices and the edge between them is one
`addV` / `addE` chain with anonymous steps tying the endpoints together. In
GSM the vertices already exist, and `driver.CreateEdge` attaches the edge
between them, taking each endpoint as a GSM struct — the driver reads its
graph ID off it — or as a raw ID. The generated edge ID is written back to
the edge struct.

::: code-group

```groovy [Raw Gremlin]
g.addV("person").property("name", "erin").as("erin").
  addV("topic").property("title", "gremlin").as("t").
  addE("subscribes_to").from("erin").to("t").
  property("weight", 1.5)
```

<<< ../examples/gremlin2gsm/gremlin2gsm.go#pattern-create-edge [GSM]

:::

The two sides start differently by design: the raw chain creates its
vertices inline, while `driver.CreateEdge` attaches an edge to vertices that
already exist. In ordinary Go code the GSM path is the one that fits — the
endpoint models are in hand, and the edge follows them.

## 8. Walking adjacency and projecting values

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

```groovy [Raw Gremlin]
g.V().hasLabel("person").has("name", "alice").out("subscribes_to").values("title")
```

<<< ../examples/gremlin2gsm/gremlin2gsm.go#pattern-preload [GSM]

:::

The equivalence is in the titles, not the shapes: the raw walk returns a
flat list of strings, while `Preload` loads topic models. Reach for the raw
step when you want scalars, and for the relation when you want to keep
working in models.

## 9. Sub-traversals: project counts onto rows

The raw side is `project(...)`: named result fields, each filled by a
`by(...)` modulator — here a sub-traversal counting the person's
`subscribes_to` edges. On the GSM side, a `gremlinSubTraversal`-tagged
field names the slot, and `AddSubTraversal` attaches the traversal under
that name; it runs once per result row, and the field is never stored as a
property. Both sides produce the same per-person counts; the raw slot is
`subscribed`, while the tag here is `subscribed_count`.

::: code-group

```groovy [Raw Gremlin]
g.V().hasLabel("person").
  project("name", "subscribed").
  by("name").
  by(out("subscribes_to").count())
```

<<< ../examples/gremlin2gsm/gremlin2gsm.go#pattern-sub-traversal [GSM]

:::

## 10. Deleting

`Delete` drops every element the query matches — the conditions are the
blast radius, and a `Delete` on a query with no conditions drops the entire
label. Both sides delete outright — the query's conditions are the blast
radius either way.

::: code-group

```groovy [Raw Gremlin]
g.V().hasLabel("person").has("name", "dave").drop()
```

<<< ../examples/gremlin2gsm/gremlin2gsm.go#pattern-delete [GSM]

:::

## When raw Gremlin is still the right tool

The patterns above cover the shapes GSM's builders reach. These four stay
raw — or half-raw — when they don't, and each is covered in depth on
[Raw Gremlin & Debugging](concepts/raw-and-debugging.md). They are
compile-checked illustrations rather than part of the pattern tests:

<<< ../examples/gremlin2gsm/gremlin2gsm.go#raw-toolkit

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

Typed reads fetch rows through the `valueMap` projection the driver appends
when a query loads rows; `RawQuery.Next` reads through Gremlin's
`elementMap()` instead. On TinkerPop 3.7.4 both deliver multi-valued
properties intact.

> **Forward-looking (not v0.6.5 behavior):** TinkerPop 3.8.x changes how
> `elementMap()` collapses multi-valued SET-cardinality properties; GSM's
> 3.8.x support re-routes `RawQuery.Next` through the typed value-map
> projection. That behavior is outside this site's coverage — see
> [Version notes](reference/compatibility.md).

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

<script setup>
import QueryGraph from './components/QueryGraph.vue'
</script>
