# Serialization

A vertex property holds one serializable value, and GSM writes a tagged
field as that value. `gsmtypes.SerializerType` lets a field type choose its
stored form — for a map or nested struct, typically a JSON string — before
it is written, and `gsmtypes.DeserializerType` converts the stored value
back into the field when results are loaded. Implementing both on the same
type gives the field a full JSON round-trip through the graph.

_Requires GSM v0.6.5 and a driver opened as described in
[Getting Started](../getting-started.md)._

## The serializer pair

<<< ../../examples/guides/serialization.go#attributes

Detection happens on the field's type when the driver builds its schema, and
the receiver rules differ between the two halves:

- `SerializeGremlinValue` may be declared on a value **or** a pointer
  receiver — the driver checks both (`driver/schema.go`,
  `typeImplementsSerializer`). Serialization only reads the value, so a
  value receiver loses nothing.
- `DeserializeGremlinValue` must use a **pointer** receiver — the driver
  checks only the pointer type (`typeImplementsDeserializer`) and invokes
  the method through a pointer so the implementation can populate the
  field. A value-receiver method still satisfies the interface check, but
  its writes land on a copy and the field silently keeps its zero value.

## Where the pair runs

The serializer is applied wherever a value crosses the wire:

- **Writes** — `driver.Create` and `driver.Save` serialize tagged fields
  before writing them; `Query.Update` / `Query.Updates` serialize the
  supplied values before writing them.
- **Queries** — `Query.Where` serializes condition values too, so an
  equality check compares against the stored representation rather than the
  Go value.
- **Reads** — every load path (`Find`, `Take`, `ID`, `Preload`) passes each
  stored value to `DeserializeGremlinValue` on fields whose type implements
  it.

A serialization or deserialization error aborts the operation and is
returned wrapped with the property name, so you can tell which field failed.

## A JSON round-trip, end to end

<<< ../../examples/guides/serialization.go#service-model

<<< ../../examples/guides/serialization.go#roundtrip

After `RoundTripService` runs, the loaded `Attributes` field equals the map
it was created with (`{"env": "prod"}`), while a raw read of the stored
vertex shows the `attributes` property as the JSON string `{"env":"prod"}`
— the map is stored as a string, never as a structured property.

A few more rules worth knowing:

- Pointer fields work as well: a nil `*Attributes` is skipped on write, and
  a pointer field is allocated before the deserializer runs on read.
- `omitempty` is evaluated against the field's original value — before
  serialization and before any pointer dereference.
- The zero value of a serializer field is **not** skipped on writes, even
  for the special `last_modified` property — for serializer types, the zero
  value's serialization is the type's own contract. See
  [Last-Modified Tracking](last-modified.md).

## Where to next

- [Interfaces & Extensibility](../concepts/interfaces.md) — the full
  interface reference, including the receiver and pointer-embed details.
- [Models & Tags](../concepts/models.md) — struct tags and `omitempty`.
- [Custom Labels](labels.md) — the label a serialized model is stored
  under.
