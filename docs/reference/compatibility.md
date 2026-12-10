# Version notes

This site documents **GraphStructManager v0.6.5**, the current release of
`github.com/jbrusegaard/graph-struct-manager`, against **TinkerPop 3.7.4**.

## Compatibility at a glance

| Component | What this site covers |
| --- | --- |
| GSM | v0.6.5 |
| Go | 1.27 or later |
| Gremlin server (TinkerPop) | 3.7.4 |
| Server used for live examples | TinkerTransactionGraph (in-memory, TinkerPop 3.7+) |
| Other backends described | JanusGraph, AWS Neptune — per the driver's documentation |

Newer TinkerPop releases may change server behavior. The notes below are where
this site knows the behavior differs.

## TinkerPop 3.8.x

Two changes on TinkerPop 3.8.x are documented here as **forward-looking**, never
as v0.6.5 behavior:

- `elementMap()` collapses multi-valued SET-cardinality properties to the last
  value written. GSM v0.6.5's `RawQuery.Next` reads through `elementMap()`; on
  TinkerPop 3.7.4 multi-valued properties arrive intact.
- TinkerPop 3.8 removed the server-side `has` form that accepted a traversal as
  a property value.

GSM's 3.8.x support re-routes `RawQuery.Next` through the typed value-map
projection and adds a client-side guard for traversal values. Those behaviors
belong to the release that targets 3.8, not to v0.6.5 — see
[Raw Gremlin & Debugging](../concepts/raw-and-debugging.md) and
[Queries](../concepts/queries.md) for the pages' own notes.

## Stability

GSM is pre-1.0: methods and types may change in minor releases. This site tracks
the latest release; when a new GSM version ships, the examples are updated,
re-run against the server, and the version notes on this page and the pages that
depend on them are rewritten.

## Staying current

- Library releases: <https://github.com/jbrusegaard/graph-struct-manager/releases>
- Module docs: <https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager>
