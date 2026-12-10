# IDs

Every vertex GSM creates has a graph ID. `driver.Create` assigns one —
normally the server picks it, according to its ID strategy — and writes it
back onto your struct. If you need to control the ID at creation time, the
supported mechanism is `Config.IDGenerator`; an ID you set on the struct
before `Create` is not used on that path.

## The model

<<< ../../examples/guides/ids.go#invoice-model

## An ID set on the struct is ignored by `Create`

<<< ../../examples/guides/ids.go#preset-id

On v0.6.5 the create path never carries a struct-supplied ID into the
write: `createVertex` converts the struct to its property map and then drops
the `id` entry from it before building the `AddV` traversal, so the vertex
is created with whatever ID the server's strategy assigns, and that assigned
ID is written back over the struct's field (GSM `gremlin/driver/create.go`,
`createVertex`; the `id` field itself comes from the embedded
`gsmtypes.Vertex`, `gsmtypes/types.go`).

After `InvoiceWithPresetID`, the struct carries a different — server-assigned
— ID, **no vertex exists** under the pre-picked ID, and the assigned ID
finds the vertex through the by-ID lookup below.

_Requires GSM v0.6.5 and a driver opened as described in
[Getting Started](../getting-started.md)._

The ID field is not inert outside `Create`, though: `driver.Save` updates
the vertex at the struct's ID when one is set, and creates when it is not
(GSM `gremlin/driver/driver.go`, `Save`) — the usual load-modify-save flow
depends on the ID that `Create` writes back.

## Controlling IDs: Config.IDGenerator

<<< ../../examples/guides/ids.go#id-generator

`IDGenerator` is set once on the driver's `Config` when it is opened, and
the driver consults it on every create it runs: the value the generator
returns becomes the vertex's ID property, and a generator that returns
`nil` leaves the ID to the server (GSM `gremlin/driver/driver.go` and
`gremlin/driver/create.go`, `createVertex`).

Two practical notes:

- The ID must be one the server accepts. The server the examples run against
  uses a UUID ID strategy and rejects generated IDs in other formats, so the
  example hands out random UUIDs.
- When the graph's IDs are UUIDs, gremlingo hands the assigned ID back as a
  UUID value rather than as the string you generated — compare the two in
  their string form.

Each vertex created on the generator driver carries its generated ID, and a
driver whose generator returns `nil` still gets a server-assigned ID.

## Finding vertices by ID

<<< ../../examples/guides/ids.go#id-lookup

`ID` starts the traversal at that one ID instead of scanning the label —
the optimized path for a known ID — and a miss returns the
`gsmtypes.ErrNotFound` sentinel covered by the
[Error Handling](errors.md) guide. `IDs` starts the traversal at exactly
the supplied IDs; both stay label-scoped, so they only match vertices of
the model's label (GSM `gremlin/driver/query.go`, `ID` / `IDs`). `IDs` is a
`Find`-family query: a miss returns an empty slice and a nil error, not the
sentinel.

## Where to next

- [Writes](../concepts/writes.md) — `Create` and the `Save` branch on the
  graph ID.
- [Queries](../concepts/queries.md) — the rest of the query builder,
  including fetching by ID.
- [Error Handling](errors.md) — the `gsmtypes.ErrNotFound` sentinel that a
  missed ID lookup returns.
