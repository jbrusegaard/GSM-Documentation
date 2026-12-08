# Getting Started

GraphStructManager (GSM) is a type-safe query builder for Gremlin graph
databases in Go. This guide walks through the full first cycle: connect to a
server, define a model, create a vertex, and query it back. Every Go example
on this page is embedded from source that compiles against the published
module, and the create and query functions those examples define are
exercised end-to-end against a live Gremlin server — the sources live in the
[`examples/gettingstarted`
directory](https://github.com/jbrusegaard/graph-struct-manager-docs/tree/main/examples/gettingstarted)
of the documentation repository.

The site documents **v0.6.5**, the current release of
`github.com/jbrusegaard/graph-struct-manager`.

## Install

GSM requires Go 1.27 or later and pulls in the
[gremlin-go](https://github.com/apache/tinkerpop/tree/master/gremlin-go)
driver for talking to your database.

```console
$ go get github.com/jbrusegaard/graph-struct-manager
```

The package you will use most is `gremlin/driver`, imported as `driver`;
model support types live in `gsmtypes` and comparison operators in
`comparator`.

## Connect

A driver is opened against a Gremlin server's WebSocket endpoint. The driver
appends the `/gremlin` path itself, so you pass the bare `ws://` URL:

```go
--8<-- "examples/gettingstarted/gettingstarted.go:connect"
```

`driver.Open` takes an optional `driver.Config` for things like authentication,
connection tuning, and custom ID generators; with no configuration it defaults
to the generic Gremlin database driver, which is all this guide needs. Call
`Close` when you are done — it releases the remote connection.

## Define your first model

A model is a Go struct that embeds `gsmtypes.Vertex`. The embedded struct
supplies the vertex `ID` and the `created_at` / `last_modified` timestamps,
and the `gremlin` tags map the remaining fields to vertex properties:

```go
--8<-- "examples/gettingstarted/gettingstarted.go:model"
```

You do not need to register the model anywhere. The driver reads the struct
tags the first time it is used: queries for `Person` are scoped to that
model's vertex label (by default the snake-cased struct name, `person`; a
`Label() string` method on the model overrides it), and only tagged fields
are read from or written to the graph.

## Create

`driver.Create` stores a value as a new vertex. The graph server assigns the
ID, and `Create` sets it on your struct, so the returned value is ready to
keep or drop later:

```go
--8<-- "examples/gettingstarted/gettingstarted.go:create-person"
```

## Find

`driver.Model[Person](db)` returns a query builder for the model. Conditions
are added with `Where`, using operators from the `comparator` package, and a
query is finished with a terminal call such as `Take` (the first match) or
`Find` (all matches):

```go
--8<-- "examples/gettingstarted/gettingstarted.go:find-person"
```

`Take` returns the `gsmtypes.ErrNotFound` sentinel when nothing matches, so
"missing" is distinguishable from a failed query with a plain `errors.Is`
check.

Multiple conditions chain, and results can be ordered with `OrderBy` —
`driver.Asc` and `driver.Desc` set the direction:

```go
--8<-- "examples/gettingstarted/gettingstarted.go:list-people"
```

## Run it locally

The documentation repository bundles a minimal [TinkerPop
Gremlin-server](https://tinkerpop.apache.org/) 3.7.4 setup backed by an
in-memory graph, so you can run these examples without installing anything
but Docker. From the repository root:

```console
$ docker compose up -d
```

This starts a server on `ws://localhost:8182` — the URL used in
`Connect` above. The examples module contains a live test that exercises the
create and query functions from this page against it end to end; point it at
any server with `GSM_TEST_URL` (defaults to `ws://localhost:8182`):

```console
$ cd examples
$ GSM_LIVE=1 go test ./gettingstarted/ -v
```

The tests skip unless `GSM_LIVE=1` is set, so a plain `go test ./...` stays
safe without a server.

## Where to next

- [Models & Tags](concepts/models.md) — struct tags, custom labels, and how
  models map onto vertices.
- [Queries](concepts/queries.md) — the full query builder: filtering,
  pagination, and selects.
- [Writes](concepts/writes.md) — updates, deletes, and upsert-style saving.
- [Edges](concepts/edges.md) — connecting vertices with typed edges.
