# Models & Tags

A model is a plain Go struct. The driver reads it with reflection, maps its
tagged fields to Gremlin properties, and scopes queries to the model's label
— no schema registration and no code generation. This page covers the anatomy
of a model struct, how its label is resolved, what `omitempty` does, and the
full tag family.

Every Go example on this page is embedded from source that compiles against
the published module; the sources live in the
[`examples/models`
directory](https://github.com/jbrusegaard/graph-struct-manager-docs/tree/main/examples/models)
of the documentation repository. The package also carries a live test that
round-trips the `Member` model below against a Gremlin server and checks the
stored property keys.

## Struct anatomy

A vertex model embeds `gsmtypes.Vertex` and tags the fields that map to vertex
properties:

<<< ../../examples/models/models.go#basic-model

Three details of that shape are worth calling out:

- The embedded `gsmtypes.Vertex` supplies the `ID` plus the `created_at` and
  `last_modified` timestamps — all three are gremlin-tagged inside `gsmtypes`
  itself. On create the graph server assigns the vertex ID (unless a custom ID
  generator is configured), `driver.Create` writes it back onto your struct,
  and the driver stamps `created_at` — plus `last_modified` unless tracking is
  renamed or disabled for the model, which
  [Last-Modified Tracking](../guides/last-modified.md) covers.
- The `gremlin` tag value is the property name as stored in the graph: the
  `Name` field above is stored as `name`.
- Fields without one of the gremlin tags are invisible to the driver — they
  are never written to or loaded from properties.

Edge models look the same with `gsmtypes.Edge` embedded instead of
`gsmtypes.Vertex`, and are created with `driver.CreateEdge` — see
[Edges](edges.md).

## Label resolution

Every query is scoped to a label. The driver resolves it in a fixed order:

1. A `Label() string` method on the model wins — whether it is declared on a
   value or a pointer receiver — as long as it returns a non-empty string.
2. Otherwise the label is the snake-cased struct name: `Person` becomes
   `person`, `UserProfile` becomes `user_profile`.

The default `Label()` on `gsmtypes.Vertex` returns the empty string, so
embedding it never blocks the snake-case fallback:

<<< ../../examples/models/models.go#custom-label

`TopicMember` vertices are stored under `member`. `driver.Model[TopicMember]`
queries and `driver.Create` pick that label up automatically; raw queries name
their label explicitly instead — see
[Raw Gremlin & Debugging](raw-and-debugging.md). Note that
`TopicMember`'s custom label deliberately collides with `Member`'s default
`member` label on this page — don't mix the two in one graph.

## omitempty

Add `,omitempty` to a tag to skip a field while it still holds its zero
value:

<<< ../../examples/models/models.go#omitempty-model

Creating a `Member` without a `Nickname` writes no `nickname` property at all.
The live test for this package creates exactly such a member, reads the stored
vertex back with a raw read, and asserts the key is absent.

The precise rules:

- The check is the field's Go zero value: `""`, `0`, `false`, a zero
  `time.Time`, and nil pointers, slices, and maps all count as empty.
- A non-nil pointer to a zero value counts as set and is written — the check
  looks at the field itself, not at what it points to. A `*string` pointing at
  `""` is therefore persisted, while a nil `*string` is skipped (nil pointers
  are skipped even without `omitempty`).
- Unlike `encoding/json`, which writes zero struct fields, GSM also omits zero
  struct values such as a zero `time.Time`.
- `omitempty` only affects writes. On load, a property that is not there
  simply leaves the field at its zero value.

## The tag family

Besides `gremlin`, the driver recognizes two more tags. All of them are read
together with the `gremlin` tag the first time the type is seen.

| Tag | Role |
| --- | --- |
| `gremlin:"name"` | Maps the field to the vertex property `name`. |
| `gremlin:"name,omitempty"` | As above, but skips the field while it holds its zero value. |
| `gremlin:"name,unmapped"` | Excludes the field from property mapping. |
| `gremlin:"-"` | Ignores the field entirely. |
| `gremlinEdge:"label[,direction]"` | Declares a relationship to other models instead of a property. |
| `gremlinSubTraversal:"name"` | Marks a field to be filled by a traversal attached to the query. |

A `gremlinEdge` tag holds the edge label and an optional direction — `out`
(the default), `in`, or `both`:

<<< ../../examples/models/models.go#edge-tag

The field is never stored as a property. It is filled on demand:
`driver.Model[Topic](db).Preload("Subs")` takes the Go field name and issues
the edge traversal for you — see [Relations & Preload](relations.md).

The `gremlinSubTraversal` tag works the other way around: you supply the
traversal and attach it to the query under the tag's name.

<<< ../../examples/models/models.go#subtraversal-tag

`driver.Model[Post](db).AddSubTraversal("comment_count", countTraversal)`
merges the traversal's result into each row under `comment_count` and loads it
into the field. Like `gremlinEdge` fields, these fields are never written as
properties. A field may carry both a `gremlin` tag and a
`gremlinSubTraversal` tag; when a result contains both keys, the subtraversal
value wins. Properties that match no mapped field at all can be captured by
models implementing the unmapped-properties interface — see
[Unmapped Properties](../guides/unmapped-properties.md).

## How the driver reads models

The first time the driver sees a type it reflects over the struct — recursing
through embedded structs and parsing every tag — and stores the result in a
`sync.Map` keyed by `reflect.Type`. Reflection and tag parsing happen once per
type, not per query, create, or result row.

The cached schema carries everything the driver needs: the resolved label, the
fields to write and to load, the list of properties fetched for loaded models,
and whether the type models an edge — that is, whether it implements
`gsmtypes.EdgeType`. The cache is never invalidated within a process, so a
changed tag or `Label()` method takes effect after the next restart.

## Where to next

- [Queries](queries.md) — filter, order, and page queries against models.
- [Writes](writes.md) — create, update, and upsert-style saving.
- [Edges](edges.md) — first-class edge models and `CreateEdge`.
- [Relations & Preload](relations.md) — loading `gremlinEdge` fields with
  `Preload`.
- [Custom Labels](../guides/labels.md) — label strategies in depth.
