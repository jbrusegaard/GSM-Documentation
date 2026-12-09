# Queries

A query is a chain of steps that the driver translates into one Gremlin
traversal. This page covers filtering with `Where` and the comparator
operators, custom traversal conditions, field selection, ordering and
paging, running a query with `Find` / `Take` / `Count`, lookups by graph ID,
sub-traversals, and reusable scopes.

Every Go example on this page is embedded from source that compiles against
the published module — the site documents **v0.6.5** — and the sources live in
the [`examples/queries`
directory](https://github.com/jbrusegaard/graph-struct-manager-docs/tree/main/examples/queries)
of the documentation repository. The package's live tests run every example
against a Gremlin server and pin the documented behavior, including the
caveats called out below.

## Starting a query

`driver.Model[T]` returns a `*driver.Query[T]` for a model type, and
`driver.Edge[T]` returns the same builder for edge models, failing fast when
the type does not implement `gsmtypes.EdgeType`. Both scope the query to the
model's label and start it at the right element source: `g.V()` for vertex
models, `g.E()` for edge models. Every builder method returns the query, so
steps chain — nothing is sent to the server until you run the query.

<<< ../../examples/queries/queries.go#models

`driver.Model[Person]` therefore queries vertices labeled `person`, and
`driver.Edge[SubscribesTo]` queries edges labeled `subscribes_to`.

## Filtering

`Where` adds a condition: a gremlin property name, a comparator operator, and
a value.

<<< ../../examples/queries/queries.go#where-eq

The `comparator` package supplies the operators — `EQ`, `NEQ`, `GT`, `GTE`,
`LT`, `LTE`, `IN`, `CONTAINS`, and `WITHOUT` — and each maps onto its
Gremlin equivalent: `EQ` becomes a `has(field, value)` step, the ordering
operators become the matching `P` predicate, and `IN` / `WITHOUT` become
`within` / `without`. A slice passed to `IN` or `WITHOUT` is expanded into
its elements; a non-slice value is treated as a one-element list.
`CONTAINS` carries one caveat: it applies only when the value is a string —
a non-string value adds no condition, and the query runs without error. Two
special cases: `Where("id", comparator.EQ, x)` matches on the graph ID
rather than a property, and a value implementing `gsmtypes.SerializerType`
is serialized first, so the condition compares against the stored
representation of a custom-serialized property.

Chained conditions are combined with AND — a result must satisfy every
`Where` on the query:

<<< ../../examples/queries/queries.go#where-chain

For anything the comparator operators do not cover, `WhereTraversal`
attaches a raw Gremlin step instead. The traversal is not interpreted by the
driver; it is appended to the query verbatim as a `where(...)` step.

<<< ../../examples/queries/queries.go#where-traversal

> **Forward-looking (not v0.6.5 behavior):** raw queries also expose
> `Has(key, value)` — see
> [Raw Gremlin & Debugging](raw-and-debugging.md). On v0.6.5 the value is
> passed through to the server's `has` step as-is. TinkerPop 3.8 removed the
> server-side form that accepted a traversal as a property value, and
> GSM's unreleased 3.8.x work adds a client-side guard that rejects
> traversal values there; neither the removal nor the guard exists in the
> version this site documents.

## Selecting fields

By default a model query fetches every property the model's schema knows
about. `Select` replaces that fetch list with the fields you name; the
vertex ID is always included.

<<< ../../examples/queries/queries.go#select

Fields that are not fetched never leave the server, so they stay at their
zero values on the loaded structs.

One caveat about `Select`'s warning: the driver logs "Select was already
defined secondary select will override original select!" — but the check
that produces it is inverted relative to that message. The warning fires
only when the query started with *no* pre-selected fields, which happens
for models that collect unmapped properties and for models with no tagged
fields at all; for an ordinary tagged model it never fires, not even when
`Select` is called repeatedly and silently replaces the previous
selection. The package's live test pins both directions.

## Label scoping

Every query is scoped to one label by default. `Labels` replaces it —
including a label set by the model's `Label()` method — and accepts several
labels, so one query can read vertices stored under different labels.

<<< ../../examples/queries/queries.go#labels

## Deduplicating

`Dedup` collapses repeated results, keeping one row per distinct vertex:

<<< ../../examples/queries/queries.go#dedup

Vertex lookups by ID can surface the same vertex more than once — passing
the same ID twice is enough — and the live test shows the difference: the
unduplicated query returns one row per ID occurrence, `Dedup` returns one
row per vertex.

## Ordering, limits, and paging

`OrderBy` takes a gremlin property name and `driver.Asc` or `driver.Desc`.
A query carries a single ordering; a second `OrderBy` call replaces the
first and logs a warning.

<<< ../../examples/queries/queries.go#order-by

`Limit` caps how many results come back:

<<< ../../examples/queries/queries.go#limit

`Offset` skips results, and `Range` slices the result stream — the lower
bound is inclusive, the upper bound exclusive, so `Range(1, 3)` returns
positions 1 and 2. The two are mutually exclusive: when `Offset` was set
first, `Range` is ignored — the driver logs "Range should not be used with
offset! It will be ignored." and drops the range rather than combining the
two. The live test pins this. For skip-and-take paging, use `Offset` with
`Limit`.

<<< ../../examples/queries/queries.go#offset-range

The steps are applied in a fixed order — ordering, then offset, then limit,
then range — and `Count` counts the stream those steps produce, not the
label. A `Count()` after `Limit(5)` returns 5, not the total number of
matches; the same holds for `Offset` and `Range`. The live test pins this.

## Running a query

<<< ../../examples/queries/queries.go#find-take-count

- `Find` executes the query and returns **all** matching results. Each
  loaded row also runs the model's `AfterFind` hook — see
  [Transactions & Hooks](transactions-hooks.md).
- `Take` returns the **first** result the traversal produces — combine it
  with `OrderBy` when you need a defined pick — and returns the
  `gsmtypes.ErrNotFound` sentinel when there is no result, which you match
  with `errors.Is` — see the
  [Error Handling](../guides/errors.md) guide.
- `Count` returns the number of matching vertices, subject to the paging
  caveat above.

## Fetching by ID

`ID` loads a single vertex by its graph ID. The traversal starts at that ID
instead of scanning the label for a matching property, which is the
optimized path for a known ID; a miss returns `gsmtypes.ErrNotFound`.

<<< ../../examples/queries/queries.go#id-lookup

`IDs` narrows a query to a set of graph IDs the same way — the traversal
starts at exactly those vertices — and accumulates across calls.

<<< ../../examples/queries/queries.go#ids-filter

Graph IDs and ID generators are covered by the
[IDs](../guides/ids.md) guide.

## Sub-traversals

A `gremlinSubTraversal` field is filled by a traversal you supply instead of
by a stored property — the field is never written back as one. `AddSubTraversal`
attaches the traversal to the query under the tag's name, and it runs once
per result row, with its value merged into that row.

<<< ../../examples/queries/queries.go#sub-traversal

The key you pass must match the `gremlinSubTraversal` tag on the field.
`AddSubTraversals` attaches several traversals at once from a map with the
same semantics. The live test subscribes two of the three people to the
"graphs" topic and asserts the per-row counts.

## Scopes

A scope is a plain function that receives the query, applies steps, and
returns the query — the unit of reusable query logic. `QueryScope[T]` is
that function type, and `Scopes` applies scopes in order.

<<< ../../examples/queries/queries.go#scopes

Nil scopes — and scopes that return nil — are ignored, so one bad scope
cannot drop the rest of the chain; the live test asserts this.

## A note on numbers in string fields

Field types and stored types do not have to agree exactly. When a numeric
property lands in a Go string field, the driver renders it as its decimal
text — the stored `28` loads as `"28"`, not as a single-character rune
conversion — and floats render as their shortest round-trip decimal. The
exception is `byte`, which converts as a character: `byte('A')` loads as
`"A"`.

<<< ../../examples/queries/queries.go#age-view

The reverse is deliberately not silent: a string property loaded into an
integer field leaves the field at its zero value rather than parsing the
digits. The live test pins the numeric direction against the server.

## Where to next

- [Writes](writes.md) — create, update, and delete, including the query's
  own `Delete`.
- [Edges](edges.md) — edge models and `From` / `To` endpoint queries.
- [Relations & Preload](relations.md) — loading `gremlinEdge` fields.
- [Raw Gremlin & Debugging](raw-and-debugging.md) — `RawQuery`, `PreQuery`,
  and the `db.G()` escape hatch.
- [Comparator Operators](../reference/operators.md) and
  [Errors](../reference/errors.md) — the full operator and error references.
