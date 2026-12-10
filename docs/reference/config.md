# Config

`driver.Open` takes the server URL and one optional `Config` value:

`driver.Open(url string, config ...Config) (*GremlinDriver, error)`

Only the first `Config` argument is used; any further arguments are
ignored (GSM `gremlin/driver/driver.go`, `Open`).

The `Config` struct has four fields (GSM `gremlin/driver/driver.go`,
`Config`). All of them are optional; the table below summarizes, and the
sections that follow give the detail.

| Field                    | Type                                          | Default                                                  | Purpose                                                    |
| ------------------------ | --------------------------------------------- | -------------------------------------------------------- | ---------------------------------------------------------- |
| `Driver`                 | `DatabaseDriver` (`Gremlin` / `Neptune`)      | `Gremlin` with no `Config`; `""` (non-Neptune) when a `Config` is passed unset | Selects the property-cardinality behavior for slice values |
| `IDGenerator`            | `func() any`                                  | `nil` — the server assigns IDs                           | Supplies element IDs at create time                        |
| `GremlinConnectionSettings` | `func(*gremlingo.DriverRemoteConnectionSettings)` | `nil` — plain connection                              | Auth, TLS, and connection tuning for the Gremlin connection |
| `Logger`                 | GSM's `log.Logger` (interface)                | `nil` — builds the default logger                        | Replaces the driver's default logger                       |

## Driver

`DatabaseDriver` is a string type with two constants, `Gremlin`
(`"gremlin"`) and `Neptune` (`"neptune"`) (GSM `gremlin/driver/driver.go`).
The value changes how the driver writes slice-valued properties: on
Neptune, each slice element is written as a separate set-cardinality
property (GSM `gremlin/driver/create.go`, `handlePropertyUpdate`;
`gremlin/driver/query.go`, `applyPropertyUpdate` uses set rather than list
cardinality for slice fields on Neptune). Any other value — including the
empty string — follows the non-Neptune path: single-cardinality writes for
creates, list cardinality for slice updates.

## IDGenerator

`IDGenerator` is consulted on every create the driver runs — vertices and
edges — and the value it returns becomes the element's ID: the vertex ID
on vertex creates, the edge ID on edge creates. A generator that returns
`nil` leaves the ID to the server (GSM `gremlin/driver/create.go`,
`createVertex`; `gremlin/driver/edge.go`, `createEdge`, the create path
behind `CreateEdge` and an ID-less `SaveEdge`). The guide
[IDs](../guides/ids.md) covers the mechanism and its constraints in full:

<<< ../../examples/guides/ids.go#id-generator

`OpenInvoiceDriver` sets it at open time; the transaction-bound driver
returned by `Begin` carries the same generator (GSM
`gremlin/driver/transaction.go`, `Begin`).

## GremlinConnectionSettings

`GremlinConnectionSettings` is a function of type
`func(*gremlingo.DriverRemoteConnectionSettings)` that `Open` hands to
gremlingo's `NewDriverRemoteConnection` (GSM `gremlin/driver/driver.go`,
`Open`). This is the hook for everything gremlingo configures on the
remote connection: authentication (`AuthInfo`), TLS (`TlsConfig`), and
connection tuning — timeouts, keep-alive, buffer sizes, and the connection
pool. Left `nil`, `Open` connects plainly to `<url>/gremlin`; supplied,
the function receives the settings struct before the connection is made,
and a failure to connect is returned wrapped (`connect to gremlin endpoint
…: …`).

## Logger

`Logger` replaces the driver's logging for the driver being opened. Any
type implementing the four printf methods — `Debugf`, `Infof`, `Warnf`,
`Errorf` (GSM `log/log.go`, `Logger`) can be passed; when the field is
`nil`, the driver builds the default logger, which is configured by the
`GSM_LOG_LEVEL` and `NO_COLOR` environment variables. A custom logger
receives the driver's records as-is and never sees those variables. The
[Logger](../guides/logger.md) guide covers both adapters — `gsmlog.NewSlogLogger`
(GSM's `log` package, imported as `gsmlog`) for `log/slog` setups and
hand-rolled wrappers — in full. See also
[Environment Variables](environment.md).

## Defaults and the zero value

Calling `Open` with no `Config` at all uses the package default:
`Driver: Gremlin`, and `IDGenerator`, `GremlinConnectionSettings`, and
`Logger` all `nil` (GSM `gremlin/driver/driver.go`, `defaultDriverConfig`).
A `Config` that is passed is used as written — there is no field-level
filling in, so a passed `Config` that leaves `Driver` unset carries the
empty string, which follows the non-Neptune path described above. The
getting-started page's [minimal open](../getting-started.md) relies on the
no-`Config` form.

## Package reference

- [gremlin/driver on pkg.go.dev](https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager/gremlin/driver)
  — `Open`, `Config`, and the driver constants.
- [log on pkg.go.dev](https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager/log)
  — the `Logger` interface and the default logger.
