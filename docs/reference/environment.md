# Environment Variables

The driver reads three environment variables. This page is the reference
for all three; [Raw Gremlin & Debugging](../concepts/raw-and-debugging.md)
covers the same variables in narrative form, including a captured
`GSM_DEBUG` output.

| Variable        | Accepted values                                            | Default                                | Read                                                    | Controls                                     |
| --------------- | ---------------------------------------------------------- | -------------------------------------- | -------------------------------------------------------- | --------------------------------------------- |
| `GSM_DEBUG`     | exactly `true`; any other value leaves it off              | unset — off                            | once per driver, when `driver.Open` runs                 | traversal dumps                               |
| `GSM_LOG_LEVEL` | `debug`, `info`, `warn`, `error`, `fatal`                  | `info`                                 | when the default logger is built — at driver open        | the default logger's minimum level            |
| `NO_COLOR`      | any non-empty value turns color off                        | unset — color on when stdout is a terminal | when the default color handler is built — at driver open | colorized output of the default logger        |

## GSM_DEBUG

Set `GSM_DEBUG` to exactly `true` and the driver logs every traversal it
is about to send, one `INFO` line per query, as
`Running Query: <translated traversal>`. The check is `== "true"`: `1`,
`TRUE`, or any other value leaves it off (GSM `gremlin/driver/debug.go`,
`debugEnabledFromEnv`).

The variable is read once, when the driver is opened, and stored on the
driver (GSM `gremlin/driver/debug.go`;
`gremlin/driver/driver.go`, `Open`). Setting it later in the process
changes nothing for drivers already open.

The logged string is translated from the bytecode the Gremlin driver
tracks, so it is the exact traversal the server receives — including the
steps GSM adds internally, such as value-map projections, preloads, and
cardinality writes. The dump covers every path the driver runs queries
through; traversals you run yourself on `db.G()` are outside it. The line
is an `INFO` record, so `GSM_LOG_LEVEL=warn` hides it, and a traversal
that fails to translate logs a warning —
`failed to translate traversal bytecode: …` — while the query still runs
(GSM `gremlin/driver/debug.go`, `logTraversal`).

## GSM_LOG_LEVEL

`GSM_LOG_LEVEL` selects the default logger's minimum level and accepts
five values (GSM `log/log.go`, `levelFromEnv`):

| Value   | Effect                                                        |
| ------- | ------------------------------------------------------------- |
| `debug` | every record passes — the v0.6.5 driver emits `INFO`, `WARN`, and `ERROR` only |
| `info`  | the default: `INFO`, `WARN`, and `ERROR` records               |
| `warn`  | `WARN` and `ERROR` records — `GSM_DEBUG` dumps are hidden      |
| `error` | `ERROR` records only                                           |
| `fatal` | a level above `error` with no emit method: every standard record is suppressed |

Anything else — including an unset variable — falls back to `info`
(GSM `log/log.go`, `levelFromEnv`). The variable is read when the default
logger is built, which is at driver open (GSM `gremlin/driver/driver.go`,
`Open`).

## NO_COLOR

`NO_COLOR` controls the default logger's colorized output. The check is
emptiness: any non-empty value turns color off, whatever the value is —
`0` and `false` included — and an empty value is indistinguishable from
unset (GSM `log/color_handler.go`, `NewColorHandler`). Color is enabled
only when the output is a terminal and `NO_COLOR` is unset, so piping the
output to a file turns it off automatically (GSM `log/color_handler.go`;
`log/log.go`, `InitializeLogger`).

## The variables configure the default logger only

`GSM_LOG_LEVEL` and `NO_COLOR` apply to the default logger alone. A
`driver.Config.Logger` takes over the driver's logging completely and
never sees them — see the
[Logger](../guides/logger.md) guide and
[Config](config.md). `GSM_DEBUG` is different: it stores a flag on the
driver, so the dumps go through whichever logger the driver has.

## Package reference

- [gremlin/driver on pkg.go.dev](https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager/gremlin/driver)
  — `Open` and the debug flag.
- [log on pkg.go.dev](https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager/log)
  — the default logger, its levels, and the color handler.
