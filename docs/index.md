---
layout: home

hero:
  name: GraphStructManager
  text: Type-safe Gremlin queries in Go
  tagline: Define your graph models as Go structs and query them through a chainable builder — no hand-written Gremlin, no schema registration.
  actions:
    - theme: brand
      text: Get Started
      link: /getting-started
    - theme: alt
      text: Gremlin to GSM
      link: /gremlin-to-gsm
    - theme: alt
      text: API Reference
      link: /reference/api

features:
  - icon: 🧱
    title: Models are structs
    details: Embed gsmtypes.Vertex (or Edge) and tag fields with gremlin:"…"; the driver reflects once per type and remembers the schema.
  - icon: 🔗
    title: Chainable queries
    details: Filter with Where, order with OrderBy, page with Offset and Limit — every step returns the query, and nothing runs until Find or Take.
  - icon: ✅
    title: Behavior you can verify
    details: Every Go snippet is embedded from compiling source; example behavior is exercised against a live Gremlin server where testable.
---

These docs use **GSM** — short for GraphStructManager — throughout. The site
documents **v0.6.5** against TinkerPop 3.7.4; see
[Version notes](reference/compatibility.md) for compatibility.

[![Go 1.27+](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/doc/go1.27)
[![GSM v0.6.5](https://img.shields.io/badge/GSM-v0.6.5-blue?style=flat-square)](https://github.com/jbrusegaard/graph-struct-manager/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-green?style=flat-square)](https://github.com/jbrusegaard/graph-struct-manager/blob/main/LICENSE)
[![Deploy docs](https://github.com/jbrusegaard/GSM-Documentation/actions/workflows/deploy.yml/badge.svg?branch=main)](https://github.com/jbrusegaard/GSM-Documentation/actions/workflows/deploy.yml)

## Quick start

```console
$ go get github.com/jbrusegaard/graph-struct-manager
```

The package you will use most is `gremlin/driver`; the [Getting
Started](getting-started.md) guide takes you from a fresh module to a working
query.

## A 60-second example

The code below is embedded from source that compiles against the published
module; the create and query functions are exercised end-to-end against a
live Gremlin server — see [How these docs are verified](reference/verification.md).

First, the `Person` model:

<<< ../examples/gettingstarted/gettingstarted.go#model

Open a driver against a Gremlin server's WebSocket endpoint:

<<< ../examples/gettingstarted/gettingstarted.go#connect

Store a new person — the server assigns the ID, and `Create` sets it on your
struct:

<<< ../examples/gettingstarted/gettingstarted.go#create-person

And query it back: `Where` takes a condition built from the `comparator`
package's operators, and `Take` returns the first match:

<<< ../examples/gettingstarted/gettingstarted.go#find-person

## Learn more

- [Getting Started](getting-started.md) — install, connect, define, create, query.
- [Gremlin to GSM](gremlin-to-gsm.md) — convert Gremlin you already have, pattern by pattern.
- [Concepts](concepts/models.md) — models, queries, writes, edges, relations, transactions.
- [Guides](guides/errors.md) — task recipes for the behaviors that bite.
- [API Reference](reference/api.md) — the package-level reference on pkg.go.dev.
