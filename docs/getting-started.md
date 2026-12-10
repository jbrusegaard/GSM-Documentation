# Getting Started

GraphStructManager (GSM) is a type-safe query builder for Gremlin graph
databases in Go. This guide walks through the full first cycle: connect to a
server, define a model, create a vertex, and query it back. Every Go example
is embedded from source that compiles against the published module; the
create and query functions are exercised end-to-end against a live Gremlin
server — see [How these docs are verified](reference/verification.md). The
sources live in the [`examples/gettingstarted`
directory](https://github.com/jbrusegaard/GSM-Documentation/tree/main/examples/gettingstarted)
of the documentation repository.

The site documents **v0.6.5**, the current release of
`github.com/jbrusegaard/graph-struct-manager`.

## Before you begin

- **Go 1.27 or later**, with a Go module to work in (the [Install](#install)
  section below creates one).
- **A reachable Gremlin server.** The examples use a local server on
  `ws://localhost:8182`; [Run it locally](#run-it-locally) starts one with
  Docker. `driver.Open` connects immediately, so a missing server fails the
  connection with `connect to gremlin endpoint …`.

## Install

GSM pulls in the
[gremlin-go](https://github.com/apache/tinkerpop/tree/master/gremlin-go)
driver for talking to your database. Start a module if you do not have one:

```console
$ mkdir gsmstart && cd gsmstart
$ go mod init example.com/gsmstart
$ go get github.com/jbrusegaard/graph-struct-manager
```

The package you will use most is `gremlin/driver`, imported as `driver`;
model support types live in `gsmtypes` and comparator operators live in
`comparator`. An example import block therefore looks like:

- `github.com/jbrusegaard/graph-struct-manager/gremlin/driver` (alias `driver`)
- `github.com/jbrusegaard/graph-struct-manager/gsmtypes`
- `github.com/jbrusegaard/graph-struct-manager/comparator`

## Connect

A driver is opened against a Gremlin server's WebSocket endpoint. The driver
appends the `/gremlin` path itself, so you pass the bare `ws://` URL:

<<< ../examples/gettingstarted/gettingstarted.go#connect

`driver.Open` takes an optional `driver.Config` for things like authentication,
connection tuning, and custom ID generators; with no configuration it defaults
to the generic Gremlin database driver, which is all this guide needs.

## Define your first model

A model is a Go struct that embeds `gsmtypes.Vertex`. The embedded struct
supplies the vertex `ID` and the `created_at` / `last_modified` timestamps,
and the `gremlin` tags map the remaining fields to vertex properties:

<<< ../examples/gettingstarted/gettingstarted.go#model

You do not need to register the model anywhere. The driver reads the struct
tags the first time it is used: queries for `Person` are scoped to that
model's vertex label (by default the snake-cased struct name, `person`; a
`Label() string` method on the model overrides it), and only tagged fields
are read from or written to the graph.

## Create

`driver.Create` stores a value as a new vertex. The graph server assigns the
ID, and `Create` sets it on your struct, so the returned value is ready to
keep or drop later:

<<< ../examples/gettingstarted/gettingstarted.go#create-person

## Find

`driver.Model[Person](db)` returns a query builder for the model. Conditions
are added with `Where`, using operators from the `comparator` package, and a
query is finished with a terminal call such as `Take` (the first match) or
`Find` (all matches):

<<< ../examples/gettingstarted/gettingstarted.go#find-person

`Take` returns the `gsmtypes.ErrNotFound` sentinel when nothing matches, so
"missing" is distinguishable from a failed query with a plain `errors.Is`
check.

Multiple conditions chain, and results can be ordered with `OrderBy` —
`driver.Asc` and `driver.Desc` set the direction:

<<< ../examples/gettingstarted/gettingstarted.go#list-people

## Closing the driver

`driver.Open` holds a WebSocket connection to the server. Call the driver's
`Close` method when your work with it is done, after the queries or
transactions that use it have finished; it releases the remote connection.
In code that opens a driver per request, a `defer db.Close()` right after a
successful `driver.Open` is the usual shape.

## See the query at work

The graph below shows what the query calls on this page visit. Pick a query
and watch which vertices each step touches.

<QueryGraph :presets="['find-all', 'filter-gt', 'take-alice', 'range']" compact />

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
safe without a server. When you are done, stop the server:

```console
$ docker compose down
```

## Where to next

- [Models & Tags](concepts/models.md) — struct tags, custom labels, and how
  models map onto vertices.
- [Queries](concepts/queries.md) — the full query builder: filtering,
  pagination, and selects.
- [Writes](concepts/writes.md) — updates, deletes, and upsert-style saving.
- [Edges](concepts/edges.md) — connecting vertices with typed edges.

<script setup>
import QueryGraph from './components/QueryGraph.vue'
</script>
