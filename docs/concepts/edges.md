# Edges

This page covers the edge side of the driver: edge models built on
`gsmtypes.Edge`, creating and updating edges with `driver.CreateEdge` /
`driver.SaveEdge`, edge queries with `driver.Edge[T]` and the `From` / `To`
traversal anchors, deleting an edge, and the constraints that come with
Gremlin edge properties.

Every Go example on this page is embedded from source that compiles against
the published module — the site documents **v0.6.5** — and the sources live in
the [`examples/edges`
directory](https://github.com/jbrusegaard/graph-struct-manager-docs/tree/main/examples/edges)
of the documentation repository. The package's live tests run every example
against a Gremlin server and pin the documented behavior, including the
constraints called out below.

## Edge models

An edge model is a struct that embeds `gsmtypes.Edge` instead of
`gsmtypes.Vertex`. The embedded edge type supplies the ID and the `created_at`
/ `last_modified` fields, and the gremlin tags map the other fields to edge
properties. Two things follow from the embedded type: the driver detects the
model as an edge, so `driver.Edge[T]` queries traverse `g.E()` instead of
`g.V()`, and the struct's snake-cased name — `SubscribesTo` — becomes the
default edge label, `subscribes_to`.

<<< ../../examples/edges/edges.go#edge-model

`driver.Edge[E]` is the query builder for edge models — the counterpart of
`driver.Model[T]` for vertices — and it fails fast with an error when `E` does
not implement `gsmtypes.EdgeType`, rather than letting a vertex-shaped query
reach the server. The package's live test pins the fail-fast for a vertex
type.

## Creating edges

`driver.CreateEdge` writes one edge between two existing vertices and takes
the endpoints in either form: a GSM vertex struct — the driver reads its graph
ID — or a raw vertex ID. Any other non-nil value is treated as a vertex ID.
An endpoint that is nil, or a vertex struct that has no ID yet, fails the call
before anything is written, and when an endpoint is missing on the server the
error names both candidate vertices.

<<< ../../examples/edges/edges.go#create-edge

As with vertices, `CreateEdge` stamps `created_at` and `last_modified` on the
struct before the write, runs the `BeforeCreate` / `AfterCreate` hooks, and
writes the generated edge ID back to the edge struct — a model can rename or
disable the tracked properties the same way it does for vertices (the
[Interfaces & Extensibility](interfaces.md#last-modified-tracking) page). The
package's live test pins the ID write-back, the stamped timestamps, and both
endpoint forms.

## Saving and updating

`driver.SaveEdge` is the branch on the edge ID: no ID yet, it creates the edge
between `from` and `to` (exactly like `CreateEdge`); ID set, it updates that
edge's properties.

<<< ../../examples/edges/edges.go#save-edge-update

The update path matches the edge by its ID and label, writes the struct's
mapped properties, refreshes `last_modified`, and runs the update hooks. It
never touches the endpoints: Gremlin cannot re-point an existing edge, so
moving a subscription from one topic to another means deleting the edge and
creating a new one. The `from` and `to` arguments are read on the create path
only — passing different endpoints to an update has no effect, which the
package's live test pins.

## Querying from and to

`From` and `To` scope an edge query to the edges leaving or arriving at one
vertex. Each takes the same endpoint forms as `CreateEdge` — a GSM vertex
struct or a raw vertex ID.

<<< ../../examples/edges/edges.go#from-to

The anchor also changes where the traversal starts: `From` walks
`g.V(id).OutE()` and `To` walks `g.V(id).InE()` — the vertex's own adjacency
list — instead of scanning every edge of the label, so this is also the fast
way to list one vertex's edges.

Two combinations the query builder rejects up front, both pinned by the
package's live test:

- `From` / `To` are only supported on edge queries — they error on a query
  for a vertex model, though `driver.Model` of an edge type does not: schema
  detection makes it an edge query.
- `From` / `To` cannot be combined with `PreQuery` in either order — either
  sequence errors.

`Preload` is not supported on edge queries either. Preloading walks the
`gremlinEdge`-tagged relation fields of vertex models — for loading a person's
topics through their edges, see the
[Relations & Preload](relations.md) page.

## Between a specific pair

Combining `From` with `To` matches the edges that leave one vertex and arrive
at the other — the edges between one specific pair.

<<< ../../examples/edges/edges.go#between-pair

`Take` returns the first matched edge, or the sentinel `gsmtypes.ErrNotFound`
when the pair has no edge — the same not-found contract as vertex lookups,
which the live test pins for both the hit and the miss.

## Deleting

`Query.Delete` drops every edge the query matches, so the conditions are the
blast radius. Scoping with `From` / `To` limits the delete to the edges
between the pair.

<<< ../../examples/edges/edges.go#delete-unsubscribe

An edge can also be dropped by its graph ID with raw Gremlin —
`db.G().E(id).Drop().Iterate()` — which is what the example package's own
cleanup does, and what "re-pointing" an edge comes down to: drop the old edge
ID, then create the new one.

## Edge properties

Gremlin edge properties are single-valued, and the driver honors that: it
writes edge properties without a cardinality argument — the driver's source
comment puts this down to TinkerPop rejecting cardinality arguments on edge
properties.

A slice field on an edge model is written as a single list-valued property —
one value whose value is the list — and whether that is accepted depends on
the backend. On the TinkerGraph backend this site documents, the write
succeeds and the property reads back as one list value; the package's live
test pins that round-trip, including the single-value count. AWS Neptune does
not accept list-valued edge properties, so an edge model carrying slices is
not portable across backends — keep edge properties to scalars if the same
model has to run on both.

## Where to next

- [Relations & Preload](relations.md) — `gremlinEdge`-tagged fields and
  `Preload` for loading related vertices through edges.
- [Writes](writes.md) — the vertex write paths (`Create`, `Save`, targeted
  property updates) and their slice behavior.
- [Queries](queries.md) — the query builder shared by vertex and edge
  models: `Where`, ordering, paging, and the rest.
