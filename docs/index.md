# GraphStructManager

Type-safe, chainable query builder for Gremlin graph databases in Go.
Define your graph models as Go structs and query them through a chainable
builder instead of writing Gremlin by hand.

<a class="gsm-cta gsm-cta--primary" :href="withBase('/getting-started.html')">Get started</a>
<a class="gsm-cta" :href="withBase('/gremlin-to-gsm.html')">Gremlin → GSM</a>

<script setup>
import { withBase } from 'vitepress'
</script>

## A 60-second example

The code on this page is embedded from source that compiles against the
published module; the [Getting Started](getting-started.md) guide walks
through installing it and running these examples against a local Gremlin
server.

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
