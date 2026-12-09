# Relations & Preload

A relation field points at another vertex model through the edges between
them. This page covers declaring relations with the `gremlinEdge` struct tag
— edge label and direction — and loading them with `Preload`: plain
relations, nested dot-separated paths, the reverse direction, and
`PreloadDedup` for relationships that can reach the same vertex more than
once.

Every Go example on this page is embedded from source that compiles against
the published module — the site documents **v0.6.5** — and the sources live in
the [`examples/relations`
directory](https://github.com/jbrusegaard/graph-struct-manager-docs/tree/main/examples/relations)
of the documentation repository. The package's live tests run every example
against a Gremlin server and pin the documented behavior, including the
caveats called out below.

## Declaring relations

A `gremlinEdge` tag declares a relation to another GSM vertex struct. The tag
value is the edge label, and an optional direction follows after a comma —
`out` (the default), `in`, or `both`. `Person.Topics` follows outgoing
`subscribes_to` edges; `Topic.Subscribers` walks the same `subscribes_to`
label in the `in` direction; `Topic.Posts` follows outgoing `contains`
edges. The related type is the field's element type — a struct, a pointer to
struct, or a slice of either.

```go
--8<-- "examples/relations/relations.go:edge-tag"
```

Relation fields are not vertex properties. The driver skips
`gremlinEdge`-tagged fields when it writes a vertex, so they never appear on
the vertex in the graph — setting `Topics` in memory before a `Create` has
no effect on what is stored — and a plain query without `Preload` returns
them empty, because there is no property to fetch. The package's live test
pins the never-persisted side with a raw property read.

Preload only walks edges that already exist: it reads, it never writes. A
vertex whose relation has no edges loads with an empty relation and no error.
Creating the edges themselves is ordinary edge work — see the
[Edges](edges.md) page; the `SubscribesTo` edge model there is the same one
this package uses, and its `subscribes_to` label is the label the tags name.

## Preloading a relation

`Preload` takes Go struct field names — not gremlin property names — and
attaches the relation's subtraversal to the query. Nothing is sent to the
server until the query runs.

```go
--8<-- "examples/relations/relations.go:preload-slice"
```

`Preload` works with `Find`, `Take`, and `ID` alike — all three attach the
relation's subtraversals to the traversal they build. A slice field loads
**all** related vertices; a struct or pointer field loads the **first**
related vertex, and a pointer field stays nil when there is no edge. The
package's tests pin the slice side through Find, Take, and ID.

Invalid preloads fail at execution, not at compile time: an unknown field
name, or one that exists but has no `gremlinEdge` tag, is reported as an
error returned by `Find` / `Take` / `ID` before any request is sent. The
package's live test pins both errors through all three run methods.

## Loading nested relations

A dot-separated path loads a relation of a relation, and the intermediate
levels are preloaded implicitly:

```go
--8<-- "examples/relations/relations.go:preload-nested"
```

Each level of the path is fetched once per vertex at the level above, so a
shared topic's posts are loaded into *each* person's copy of the topic —
the live test pins this per-parent fan-out. Because the levels multiply, deep
paths on dense graphs do a lot of traversal work; keep preloaded paths
shallow and narrow.

Paths merge across calls: `Preload("Topics").Preload("Topics.Posts")` builds
one nested traversal for `Topics`, loading the same data as the single
dotted call — the live test pins the merged result.

## Loading the other direction

The `in` direction walks the edges arriving at the vertex, so a topic can
load the people subscribed to it without any outgoing edges of its own:

```go
--8<-- "examples/relations/relations.go:preload-in-direction"
```

The live test pins the direction: the subscribers come back over the
`subscribes_to` edges arriving at the topic.

## Deduplicating reachable-twice relations

A relationship can reach the same vertex more than once — through parallel
edges between the same pair, or through a `both` direction tag.
`PreloadDedup` behaves like `Preload` but removes duplicate related vertices
from the loaded slice, deduplicated by vertex identity.

```go
--8<-- "examples/relations/relations.go:preload-dedup"
```

Dedup applies to the relationship at the **end** of each path:
`PreloadDedup("Topics.Posts")` deduplicates the `Posts` slice on each topic,
not the `Topics` slice on each person.

The package's live test pins both sides of the parallel-edge scenario:
`driver.CreateEdge` allows two `subscribes_to` edges between the same pair of
vertices, and a plain `Preload("Topics")` then loads the topic twice — while
`PreloadDedup("Topics")` loads it once.

## Where to next

- [Edges](edges.md) — edge models and `CreateEdge`: the edges a relation
  walks.
- [Queries](queries.md) — the query builder `Preload` rides on: `Where`,
  `Find` / `Take` / `ID`, and paging.
- [Models](models.md) — struct tags and vertex models, the other half of the
  tag story.
