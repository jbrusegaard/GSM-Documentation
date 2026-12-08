# GraphStructManager

Type-safe, chainable query builder for Gremlin graph databases in Go.
Define your graph models as Go structs and query them through a chainable
builder instead of writing Gremlin by hand.

[Get started](getting-started.md){ .md-button .md-button--primary }
[Gremlin → GSM](gremlin-to-gsm.md){ .md-button }

## A 60-second example

The code on this page is embedded from source that compiles against the
published module; the [Getting Started](getting-started.md) guide walks
through installing it and running these examples against a local Gremlin
server.

First, a model: a Go struct that embeds `gsmtypes.Vertex` (which supplies the
vertex ID and timestamps), with `gremlin` tags mapping the remaining fields to
vertex properties:

```go
--8<-- "examples/gettingstarted/gettingstarted.go:model"
```

Open a driver against a Gremlin server's WebSocket endpoint:

```go
--8<-- "examples/gettingstarted/gettingstarted.go:connect"
```

Store a new person — the server assigns the ID, and `Create` sets it on your
struct:

```go
--8<-- "examples/gettingstarted/gettingstarted.go:create-person"
```

And query it back: `Where` takes a condition built from the `comparator`
package's operators, and `Take` returns the first match:

```go
--8<-- "examples/gettingstarted/gettingstarted.go:find-person"
```