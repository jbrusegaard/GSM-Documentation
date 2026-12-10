# API Reference

The type-level reference is generated from the source and published on
pkg.go.dev. The pages on this site explain behavior; pkg.go.dev holds the
signatures.

## Packages

| Package | Covers |
| --- | --- |
| [`gremlin/driver`](https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager/gremlin/driver) | Models, queries, writes, edges, transactions, hooks, and `driver.Open` |
| [`gsmtypes`](https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager/gsmtypes) | Embedded `Vertex` / `Edge` types, the extensibility interfaces, and `ErrNotFound` |
| [`comparator`](https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager/comparator) | The nine comparison operators used by `Where` |
| [`log`](https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager/log) | The `Logger` interface, the default logger, and the `log/slog` adapter |

## Reading the reference

Start with the package entry point you use: most programs need only

- `driver.Open` — open a connection,
- `driver.Model[T]` / `driver.Edge[E]` — build queries,
- `driver.Create` / `driver.CreateEdge` — write elements.

The site's [Getting Started](../getting-started.md) walks that cycle,
[Queries](../concepts/queries.md) explains the builder, and
[Writes](../concepts/writes.md) and [Edges](../concepts/edges.md) cover the write
paths. When a signature detail matters, pkg.go.dev is the authority; when the
question is "which method do I reach for," the concept pages are.

## Source

- Library repository: <https://github.com/jbrusegaard/graph-struct-manager>
- Documentation repository: <https://github.com/jbrusegaard/GSM-Documentation>
