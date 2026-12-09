# Writes

This page covers the write side of the driver: `driver.Create` and
`driver.Save` for storing whole models, the targeted `Query.Update` /
`Query.Updates` property writes, `RemoveProperty` / `RemoveProperties`, and
`Query.Delete` — plus the two behaviors that surprise people most: how slice
properties are written on the different paths, and when `last_modified` is
refreshed.

Every Go example on this page is embedded from source that compiles against
the published module — the site documents **v0.6.5** — and the sources live in
the [`examples/writes`
directory](https://github.com/jbrusegaard/graph-struct-manager-docs/tree/main/examples/writes)
of the documentation repository. The package's live tests run every example
against a Gremlin server and pin the documented behavior, including the
caveats called out below.

## Creating

`driver.Create` always adds a new vertex — it never updates. On success the
struct carries the server-assigned graph ID, and the driver stamps
`created_at` — plus `last_modified` when tracking is on (see
[Last-modified tracking](#last-modified-tracking) below) — before the write.

<<< ../../examples/writes/writes.go#create

A custom ID you set on the struct before `Create` is ignored: the driver
drops the `id` field from the write, and only the `IDGenerator` configured on
the driver can supply one — see the [IDs](../guides/ids.md) guide.

Slice fields need care on this path — see
[Slice properties](#slice-properties) below. The `BeforeCreate` /
`AfterCreate` hooks run around the write; hooks are covered on the
[Transactions & Hooks](transactions-hooks.md) page.

## Saving

`driver.Save` is the branch on the graph ID: no ID yet, it creates the vertex
(and assigns the ID); ID set, it updates that vertex in place.

<<< ../../examples/writes/writes.go#save-create-vs-update

The update path writes **every** mapped field of the struct, including zero
values — a zero `Age` overwrites the stored value rather than being skipped.
Two exceptions: fields tagged `omitempty` whose value is zero, and unset
(nil) pointer fields, are left out of the write. The path also refreshes
`last_modified` (when tracking is on — see
[Last-modified tracking](#last-modified-tracking) below) and runs the update
hooks.

That whole-struct write is the difference from the targeted updates below:
`Update` / `Updates` touch only the properties you name.

## Updating properties

`Update` is a shorthand for `Updates` with a single key. Both write only the
named properties on every vertex the query matches — every other property on
the vertex is left untouched — and refresh `last_modified` as part of the
same traversal.

<<< ../../examples/writes/writes.go#update-single

<<< ../../examples/writes/writes.go#updates-map

Keys must match the model's `gremlin` tags. Validation happens up front: if
any key is unknown — or is `id` — the call fails with an error naming the key
and **nothing** is written, not even the valid keys. The package's live test
pins this for both `Updates` and `RemoveProperties`.

Values implementing `gsmtypes.SerializerType` are serialized before being
written, matching the save path — see the
[Serialization](../guides/serialization.md) guide. Pointer values are
unwrapped: the value behind the pointer is written, so a `*[]string` replaces
the slice per element like a plain slice does. A nil pointer behaves like the
plain nil it stands in for: a nil pointer to a slice field drops the
property, and a nil pointer to a scalar field writes a single null value —
the live test pins both directions.

> **Note — set semantics.** The doc comments on `Update` / `Updates` say
> slices "will be updated as `Cardinality.Set`" and maps "as
> `Cardinality.Set` with keys as the value of the property". The code does
> neither on the default driver: slice elements are written with
> `Cardinality.List` (`Cardinality.Set` applies only when the driver is
> configured for Neptune), and a map value is written as a **single property
> value** — the whole map replaces the old value, with no per-key semantics.
> The package's live tests pin both behaviors.

## Slice properties

How a slice is stored depends on which write path you use, and the
difference is observable.

On the default driver — the one this site documents, configured without
`Config.Driver` set to Neptune — `Create` and the `Save` update path write a
slice field as a **single property value holding the whole list**. Only a
driver configured for Neptune writes slices per element on those paths.

`Query.Update` / `Query.Updates` work differently on every driver: they drop
the existing property in the same traversal and rewrite it **per element**,
so the property becomes an ordinary multi-valued list and stale elements can't
survive the update.

The consequence: after `Create` with `Tags: []string{"alpha", "beta"}`, a
filter like `Where("tags", comparator.EQ, "alpha")` matches nothing, because
the stored value is one list, not two elements. After an `Update` of the same
value, it matches. A `Save` with the ID set then flips the property back to
the whole-list form. The package's live test pins every step of that cycle.

## Removing properties

`RemoveProperty` drops the property — the key and all of its values — from
every vertex the query matches; `RemoveProperties` does the same for several
names in one traversal. Every other property is left untouched. Names are
validated up front like update keys: an unknown name or `id` fails the call
and removes nothing.

<<< ../../examples/writes/writes.go#remove-property

<<< ../../examples/writes/writes.go#remove-properties

Updating with nil is removal-adjacent but not the same mechanism. Passing nil
to `Update` takes two different paths depending on the field: a nil slice
value — or a nil pointer to a slice — makes the driver drop the property in
the same traversal, exactly like `RemoveProperty`; a nil scalar is written as
a single null value, and on the Gremlin 3.7.4 server this site documents, a
property written with a null value ends up removed. In observable terms both
routes end with the property gone and the field reading as zero, but only
the slice path is dropped by the driver itself — the null path's outcome is
the backend's.

## Deleting

`Query.Delete` drops every element the query matches. The conditions are the
blast radius: `Delete` on a query with no `Where` drops the entire label.

<<< ../../examples/writes/writes.go#delete

## Last-modified tracking

The write paths keep `last_modified` current as part of the write itself:

- `Create` stamps `created_at` unconditionally, and `last_modified` too when
  tracking is on.
- `Save` on an existing vertex refreshes `last_modified`; the driver does not
  re-stamp `created_at`.
- `Update` / `Updates` and `RemoveProperty` / `RemoveProperties` refresh
  `last_modified` in the same traversal as the write — even a failed,
  rejected validation writes nothing, stamp included.

A model can rename the tracked property or disable tracking entirely by
implementing `gsmtypes.LastModifiedPropertyType` — return a property name to
rename it, or the empty string to stop the driver stamping anything. The
[Interfaces & Extensibility](interfaces.md#last-modified-tracking) page and
the [Last-Modified Tracking](../guides/last-modified.md) guide cover the
mechanics. Renaming is safe for models that embed `gsmtypes.Vertex`: a zero
`last_modified` field that is not the tracked property is skipped on
struct-based writes, so a renamed or disabled model never persists a
`0001-01-01T00:00:00Z` timestamp.

## Where to next

- [Edges](edges.md) — the same write methods on edge models, with their own
  constraints.
- [Transactions & Hooks](transactions-hooks.md) — the `BeforeCreate` …
  `AfterUpdate` hooks that run around `Create` and `Save`.
- [IDs](../guides/ids.md) — `IDGenerator` and why a custom ID on the struct
  is ignored by `Create`.
- [Serialization](../guides/serialization.md) — how `SerializerType` values
  are written by the update paths.
- [Queries](queries.md) — scoping the writes with `Where`, `IDs`, and the
  rest of the query builder.
