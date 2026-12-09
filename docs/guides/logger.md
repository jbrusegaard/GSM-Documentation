# Logger

The driver reports through a small printf-style interface — `Logger` in the
GSM `log` package, four methods: `Debugf`, `Infof`, `Warnf`, `Errorf` (GSM
`log/log.go`). Any type implementing those four methods can be passed as
`driver.Config.Logger` and takes over the driver's logging completely: when
you supply one, the default logger is never built (GSM
`gremlin/driver/driver.go`, `Open`).

Without a custom logger, the default is built from `GSM_LOG_LEVEL` when the
driver opens — `debug`, `info`, `warn`, `error`, or `fatal`, falling back to
`info` for anything else, including an unset variable (GSM `log/log.go`,
`levelFromEnv` / `InitializeLogger`). Those environment knobs — along with
`NO_COLOR` — configure the default logger **only**; a custom `Logger`
receives the driver's records as-is, and filtering is your logger's job.
The full `GSM_LOG_LEVEL` / `GSM_DEBUG` / `NO_COLOR` tables live on
[Raw Gremlin & Debugging](../concepts/raw-and-debugging.md).

## What the driver actually logs

The call sites in the published v0.6.5 source:

- **INFO** `Opening driver with url: …` — once per `driver.Open`, before
  the connection is made (GSM `gremlin/driver/driver.go`).
- **INFO** `Running Query: …` — the translated traversal, logged before
  every traversal the driver runs, but only on drivers opened with
  `GSM_DEBUG` set to exactly `true`; the variable is read once, when the
  driver opens (GSM `gremlin/driver/debug.go`).
- **WARN** — builder misuse (a `Range` after an `Offset`, a second `Select`
  or `OrderBy`), properties that held several values for a single-valued
  field, and traversals that fail to translate (GSM
  `gremlin/driver/query.go`, `gremlin/driver/debug.go`).
- **ERROR** — transaction failures: a failed rollback or a failed close of
  a transaction-bound driver (GSM `gremlin/driver/transaction.go`,
  `gremlin/driver/driver.go`).

`Debugf` is part of the interface, but the driver has no `Debugf` call
sites in v0.6.5 — a source-only observation; the driver's own output is
INFO and WARN as listed above.

## The *slog* adapter

If your application already runs on `log/slog`, you do not have to write
the adapter: `log.NewSlogLogger` wraps a `*slog.Logger` into the driver's
`Logger` interface, keeping your handlers, attributes, and output
destination — including any level filtering your handler applies. Passing
it `nil` falls back to `slog.Default()` (GSM `log/log.go`,
`NewSlogLogger`).

<<< ../../examples/guides/logger.go#slog-logger

## A stdlib wrapper

The interface is four printf methods, so anything with them works. A thin
wrapper over the standard library's `*log.Logger` is usually all it takes:

<<< ../../examples/guides/logger.go#stdlib-logger

## What the live tests pin

The example package's live tests run both adapters against a live Gremlin
server:

- each adapter captured the driver's `Opening driver with url:` line when
  the driver opened — the opening line is logged on every open, with or
  without `GSM_DEBUG`;
- with `GSM_DEBUG=true` at open time, the driver's `Running Query:` dump
  for the queries the tests ran appeared in the captured output; a driver
  opened without it captured **no** `Running Query:` lines;
- `NewSlogLogger(nil)` routed the driver's logs into whatever the test set
  as `slog.Default()`.

## Where to next

- [Raw Gremlin & Debugging](../concepts/raw-and-debugging.md) —
  `GSM_DEBUG`, `GSM_LOG_LEVEL`, and `NO_COLOR` in full, and the capture
  precedent for a hand-rolled logger.
- [Transactions & Hooks](../concepts/transactions-hooks.md) — the failure
  paths whose ERROR records these are.
