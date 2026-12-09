# Unmapped Properties

A vertex can carry properties that no field of your model claims — written
by another service, an older schema version, or raw Gremlin. Ordinary models
never see them: the driver's load path projects each result onto the mapped
fields and the rest is dropped. A model implements
`gsmtypes.UnmappedPropertiesType` to keep them: the driver hands every
leftover property to `SetUnmappedProperties` after loading.

## Capturing the leftovers

<<< ../../examples/guides/unmapped.go#deployment-model

The contract, point by point:

- Implement it on a **pointer** receiver. The driver asserts the interface
  on the pointer it loaded and collects into that; a value receiver would
  still satisfy the check, but its map assignment lands on a copy and the
  leftovers are lost.
- The collector receives the keys the mapped fields did not consume. The
  embedded `id`, the named fields, and `created_at` / `last_modified` are
  mapped fields, so they are not among the leftovers. The live test found
  one more wrinkle: the value map's `label` key is not a mapped field
  either, and it **does** arrive in the leftovers.
- The driver passes a fresh map on every load, so implementations typically
  just store it.

There is also a fetch guarantee behind the collection: a model that
implements the interface is fetched with the full value map instead of a
list of mapped property names, so no leftover can be missed by the fetch
itself. (ID lookups always fetch the full value map, for every model.)

## Writing a property outside the struct

A property can be added outside the model's field set with raw Gremlin —
the same traversal API the rest of this site uses for raw reads — and the
next model load will capture it:

<<< ../../examples/guides/unmapped.go#track-deployment

This is live-verified, not just compiled: the package's test runs exactly
`TrackDeployment` against a Gremlin server and asserts that the loaded
model's unmapped properties equal `{"region": "eu-west-1", "label":
"deployment"}` — the raw property and the label key in, the mapped fields
(id, `name`, `created_at`, `last_modified`) out. The raw write uses
gremlingo's `.Property()` step on the created vertex's ID, the same step
the [Gremlin-to-GSM conversion guide](../gremlin-to-gsm.md) uses in its raw
chains.

## The `,unmapped` tag option (source-cited)

The inverse knob lives on the struct tags: a field tagged
`gremlin:"notes,unmapped"` is excluded from property mapping in both
directions — the driver skips it when building the write map and when
building the load plan (`gremlin/driver/schema.go`). Use it to keep a Go
field that must never touch the graph. This page's live tests do not cover
the tag option; the claim above is cited from the source.

## Where to next

- [Interfaces & Extensibility](../concepts/interfaces.md) — where
  `UnmappedPropertiesType` sits among the driver's interfaces.
- [Queries](../concepts/queries.md) — the load paths that hand you a
  collected model.
- [Raw Gremlin & Debugging](../concepts/raw-and-debugging.md) — the raw
  traversal API used to write properties outside the struct.
