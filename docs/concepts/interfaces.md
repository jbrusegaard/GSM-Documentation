# Interfaces & Extensibility

Most models need no extensibility at all: embedding `gsmtypes.Vertex`,
tagging fields, and accepting the default label and last-modified tracking
covers the common case. Everything beyond that is driven by small interfaces
from `gsmtypes`. The driver resolves them on first use and caches the result
for the life of the process — the same reflection pass that reads struct tags.

| Interface | Method | Customizes |
| --- | --- | --- |
| `gsmtypes.VertexType` | `GetVertexID`, `SetVertexID`, `GetVertexCreatedAt`, `SetVertexCreatedAt`, `GetVertexLastModified`, `SetVertexLastModified` | Vertex models — supplied by embedding `gsmtypes.Vertex` |
| `gsmtypes.EdgeType` | `GetEdgeID`, `SetEdgeID`, `GetEdgeCreatedAt`, `SetEdgeCreatedAt`, `GetEdgeLastModified`, `SetEdgeLastModified` | Edge models — supplied by embedding `gsmtypes.Edge` |
| `gsmtypes.CustomLabelType` | `Label() string` | The label the model is stored and queried under |
| `gsmtypes.LastModifiedPropertyType` | `LastModifiedProperty() string` | Renames or disables the tracked last-modified property |
| `gsmtypes.SerializerType` | `SerializeGremlinValue() (string, error)` | How a field type is stored as a Gremlin property |
| `gsmtypes.DeserializerType` | `DeserializeGremlinValue(value any) error` | How a stored value is converted back into the field |
| `gsmtypes.UnmappedPropertiesType` | `SetUnmappedProperties(map[string]any)` | Captures stored properties no mapped field claims |

Every Go example on this page is embedded from source that compiles against
the published module. The sources live in the
[`examples/interfaces`
directory](https://github.com/jbrusegaard/GSM-Documentation/tree/main/examples/interfaces)
of the documentation repository; see [How these docs are verified](../reference/verification.md)
for how the examples are compiled and tested.

## Vertex and edge models

`driver.Create` and `driver.Save` check that a vertex model satisfies
`gsmtypes.VertexType`, and the edge entry points check `gsmtypes.EdgeType`;
a model that does not satisfy them is rejected with an error, not a panic.
Embedding `gsmtypes.Vertex` or `gsmtypes.Edge` by value supplies all of
these methods, so the check rejects only models that hand-roll the interface.
Pointer-embedding is a separate trap — the check passes, but the driver
misreads the model:

<<< ../../examples/interfaces/interfaces.go#pointer-embed

`PointerPerson` compiles and even passes the `VertexType` check — methods
promoted from the embedded pointer satisfy it at the type level — but the
field collection the driver builds for reads and writes only recurses
through *value*-embedded structs, so the shape misbehaves in three ways:

- The embedded `ID` and timestamps are never written: a created vertex
  stores only the non-embedded fields, with no `created_at` or
  `last_modified`.
- On load, the embedded pointer is never allocated or populated, so the
  result keeps a nil `*gsmtypes.Vertex` and touching `.ID` on it dereferences
  nil.
- With the pointer nil at call time, `Create` panics: the interface check
  passes, then the driver's first write to the embedded struct (stamping
  `created_at`) dereferences the nil pointer. Updates also fail, because the
  write-path map never contains an `id` to update by.

Embed `gsmtypes.Vertex` (or `gsmtypes.Edge`) by value.

## Custom labels

A model implements `gsmtypes.CustomLabelType` by declaring a single
`Label() string` method. A non-empty return wins over the snake-cased struct
name; an empty one falls back to it:

<<< ../../examples/interfaces/interfaces.go#custom-label-iface

`User` vertices are stored under `portal_user`, and every query for the model
is scoped to that label. Both receiver forms work — the driver checks the
pointer method set — and embedding `gsmtypes.Vertex` never blocks a custom
label: its own default `Label()` returns the empty string, which is exactly
the "fall back to the struct name" signal.
[Models & Tags](models.md) covers the full resolution order.

## Custom serialization

A field's type can customize how its value is stored. A type nested inside a
property — a map or a nested struct, for example — implements
`gsmtypes.SerializerType` to choose the stored form (usually a JSON string)
it is written as, and `gsmtypes.DeserializerType` to convert that stored
value back when results are loaded. A JSON-backed map alias is the classic
pair:

<<< ../../examples/interfaces/interfaces.go#serializer-type

Detection happens on the field's type, and the driver applies the pair
wherever a value crosses the wire:

- **Writes** — `driver.Create`, `driver.Save`, and `Query.Update` /
  `Query.Updates` serialize tagged fields (or supplied values) before
  writing them.
- **Queries** — `Query.Where` serializes condition values too, so an
  equality check compares against the stored representation instead of the
  Go value.
- **Reads** — `Find`, `Take`, `ID`, and `Preload` pass each stored value to
  `DeserializeGremlinValue` on fields whose type implements it.

The full cycle:

<<< ../../examples/interfaces/interfaces.go#serializer-roundtrip

`RoundTripServer` creates the vertex — the `attributes` property is stored
as the JSON string `{"env":"prod"}` — then reads it back by ID, and the
loaded `Attributes` field is a real map again.

A few rules worth knowing:

- `DeserializeGremlinValue` must use a pointer receiver. The driver invokes
  it through a pointer so the implementation can populate the field; a
  value-receiver method still satisfies the interface check, but its writes
  land on a copy and the field silently keeps its zero value.
  `SerializeGremlinValue` has no such constraint — it only reads, so value
  and pointer receivers are both detected.
- Pointer fields work as well: a nil `*Attributes` is skipped on write, and
  a pointer field is allocated before the deserializer runs on read.
- `omitempty` is evaluated against the field's original value — before
  serialization and before any pointer dereference — so the rules from
  [Models & Tags](models.md#field-omission-with-omitempty) apply unchanged.
- A serialization or deserialization error aborts the operation and is
  returned wrapped with the property name, so you can tell which field
  failed.

## Last-modified tracking

By default the driver refreshes a `last_modified` property with the current
UTC time whenever the model is created, saved through `driver.Save`, or
updated with `Query.Update`, `Query.Updates`, or
`Query.RemoveProperties`. A model implements
`gsmtypes.LastModifiedPropertyType` to change that: return a property name
to rename the tracked property, or the empty string to disable tracking
entirely — the driver then never writes a last-modified property on its own,
and only values you set explicitly are persisted.

The name is resolved once from a zero value of the type and cached, so the
implementation must be static: return a constant that does not depend on
receiver state.

Renaming to `updated_at` is a two-method job when the model embeds
`gsmtypes.Vertex`: the embedded `LastModified` field is tagged
`last_modified`, and the driver stamps that field before writing, so a bare
rename would still store `last_modified` — alongside a zero `updated_at` —
on every create and save. Redirect the stamp into your custom field and the
embedded field stays zero, which the write path skips:

<<< ../../examples/interfaces/interfaces.go#lastmodified-iface

`Post` vertices are created and saved with `updated_at` stamped and no
`last_modified` property at all.

## Unmapped properties

Properties that exist on a vertex but match no mapped field are invisible to
the model — unless the model implements
`gsmtypes.UnmappedPropertiesType`. After loading, the driver hands every
such leftover property to `SetUnmappedProperties`:

<<< ../../examples/interfaces/interfaces.go#unmapped-iface

A few details of the contract:

- Implement it on a pointer receiver: the driver collects into the pointer
  it loaded, and a value receiver would only mutate a copy.
- A model that implements the interface is fetched with the full value map
  instead of a list of mapped property names, so no leftover can be missed
  by the fetch itself.
- The collector receives the properties the mapped fields did not consume —
  the embedded `id`, `created_at`, and `last_modified` are mapped fields, so
  they are not among the leftovers.
- The value map's `label` key also arrives as a leftover — it is not a mapped
  field either; see the [Unmapped Properties](../guides/unmapped-properties.md)
  guide.
- The driver passes a fresh map on every load, so implementations typically
  just store it.

## Where to next

- [Models & Tags](models.md) — the struct side: tags, labels, `omitempty`.
- [Serialization](../guides/serialization.md) — the serialization guide.
- [Unmapped Properties](../guides/unmapped-properties.md) — the unmapped
  properties guide.
- [Last-Modified Tracking](../guides/last-modified.md) — the last-modified
  guide.
- [Queries](queries.md) and [Writes](writes.md) — the APIs these interfaces
  hook into.
