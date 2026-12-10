# Last-Modified Tracking

By default the driver keeps a `last_modified` property current as part of
its write paths:

- `Create` stamps `created_at` unconditionally, and `last_modified` whenever
  tracking is on (`gremlin/driver/create.go`).
- `driver.Save` on an existing vertex refreshes `last_modified` before the
  write; it does not re-stamp `created_at`.
- `Query.Update` / `Query.Updates` and `RemoveProperty` /
  `RemoveProperties` refresh `last_modified` in the same traversal as the
  write — and only after every property key has validated, so a rejected
  update writes nothing, not even the stamp
  (`gremlin/driver/query.go`).

A model changes that behavior by implementing
`gsmtypes.LastModifiedPropertyType`: return a property name to rename the
tracked property, or the empty string to stop the driver stamping anything.
The name is resolved once from a zero value of the type and cached, so the
implementation must be static — a constant that does not depend on receiver
state.

_Requires GSM v0.6.5 and a driver opened as described in
[Getting Started](../getting-started.md)._

## Renaming to `updated_at`

Renaming is a two-method job for a model that embeds `gsmtypes.Vertex`: the
embedded `LastModified` field is tagged `last_modified`, and the driver
stamps that field before writing, so a bare rename would still store
`last_modified` — alongside a zero `updated_at` — on every create and save.
Redirect the stamp into your custom field and the embedded field stays zero,
which the write path skips:

<<< ../../examples/guides/lastmodified.go#renamed-tracking

<<< ../../examples/guides/lastmodified.go#retitle-article

After each of the three write paths, a raw read of the stored vertex shows
`updated_at` and `created_at` present and **no** `last_modified` property —
after create, after `Save`, and after a targeted `Update`. The stored
`updated_at` matches the in-memory stamp at the server's millisecond
precision.

## Disabling tracking

Returning `""` turns automatic tracking off entirely: the driver never
writes a last-modified property on its own, and only values you set
explicitly are persisted.

<<< ../../examples/guides/lastmodified.go#disabled-tracking

No `last_modified` property is ever stored — through create, `Save`, and a
targeted `Update` — while `created_at` is still stamped on create.

## Zero-value writes and the v0.6.5 fix

Both recipes above rely on one write-path rule: a zero `last_modified` field
that is **not** the tracked property is skipped on struct-based writes
(`gremlin/driver/utils.go`). Driver versions before v0.6.5 wrote that
embedded zero out as `0001-01-01T00:00:00Z` on every save, which made
tracking impossible to disable for models embedding `gsmtypes.Vertex`. In
v0.6.5 the field is skipped.

The one exemption: a `SerializerType` field tagged `last_modified` is
always written, zero included, because its zero value's serialization may be
a meaningful sentinel.

## Where to next

- [Writes](../concepts/writes.md) — every write path and when each one
  stamps.
- [Interfaces & Extensibility](../concepts/interfaces.md) — the interface
  definitions and the pointer-embed trap.
- [Serialization](serialization.md) — the serializer exemption above in
  detail.
