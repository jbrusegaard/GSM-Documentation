# Custom Labels

Every query the driver runs is scoped to a label, and by default the label
is the snake-cased struct name — `Person` becomes `person`,
`CatalogItem` would become `catalog_item`. When that default does not fit
your graph — the label already exists, or the domain vocabulary differs
from the type name — implement `gsmtypes.CustomLabelType`: a single
`Label() string` method. A non-empty return wins over the snake-cased
struct name; an empty one falls back to it.

_Requires GSM v0.6.5 and a driver opened as described in
[Getting Started](../getting-started.md)._

## Overriding the label

<<< ../../examples/guides/labels.go#product-model

Two details about resolution:

- Both receiver forms work. The driver checks the pointer method set, so a
  value-receiver `Label()` counts the same as a pointer one.
- Embedding `gsmtypes.Vertex` never blocks a custom label: its own default
  `Label()` returns the empty string, which is exactly the "fall back to
  the struct name" signal.

The full resolution order lives on the [Models & Tags](../concepts/models.md)
page.

## Querying under the custom label

You do not have to repeat the label anywhere in your queries —
`driver.Model` resolves it from the type and adds the label step to every
query and write the model is used for:

<<< ../../examples/guides/labels.go#product-usage

After `AddProduct`, exactly one vertex named `widget-a` exists under the
`product` label — and none under the default `catalog_item` label.
`driver.GetLabel[CatalogItem]()` returns `product`, and `FindProduct`
locates the item through an ordinary model query, with no `HasLabel` step
in the code.

Raw Gremlin does not go through the driver's schema, so a raw traversal
names its label explicitly — see
[Raw Gremlin & Debugging](../concepts/raw-and-debugging.md).

One naming caution: labels are global to the graph, not to the type. If two
models return the same label, their vertices and queries mix under it — pick
a label nothing else in your graph claims.

Changing a model's `Label()` changes where new vertices are written and
queried; vertices already created under the old label stay where they are,
so plan a label change as a migration.

## Where to next

- [Models & Tags](../concepts/models.md) — label resolution and the tag
  family.
- [Queries](../concepts/queries.md) — what the label-scoped query builder
  does beyond scoping.
- [Serialization](serialization.md) — custom field storage for the model.
