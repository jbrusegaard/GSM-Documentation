# Comparator Operators

`Where` filters a query with three arguments — a gremlin property name, a
comparator, and the value to compare against. The comparators are the nine
constants of the GSM `comparator` package, each a value of the string-typed
`comparator.Comparator` (GSM `comparator/comparatorConstants.go`). This page
lists every constant, a one-line use, and the driver's translation into
Gremlin steps (GSM `gremlin/driver/query.go`, `addQueryConditions`).

Two behaviors apply to every constant:

- Values implementing `gsmtypes.SerializerType` are serialized first, so
  the condition compares against the stored representation of a
  custom-serialized property (GSM `gremlin/driver/query.go`, `Where`).
- In addition to the constants, the driver matches the bare lowercase
  strings `"eq"`, `"neq"`, `"gt"`, `"gte"`, `"lt"`, and `"lte"` — `Where`
  takes the `comparator.Comparator` string type, so these are passed as
  `comparator.Comparator("eq")` and the like (GSM
  `gremlin/driver/query.go`, `addQueryConditions`). There are no string
  aliases for `CONTAINS`, `IN`, or `WITHOUT`.

## The nine constants

| Constant     | Value        | One-line `Where`                            | Driver translation                                                                                       |
| ------------ | ------------ | ------------------------------------------- | ------------------------------------------------------------------------------------------------------ |
| `EQ`         | `"="`        | `Where("name", comparator.EQ, "alice")`     | `Has(field, value)` — a plain `has` step. The field `id` is the exception: it becomes `HasId(value)` and matches the graph ID rather than a property |
| `NEQ`        | `"!="`       | `Where("status", comparator.NEQ, "open")`   | `Has(field, P.Neq(value))`                                                                              |
| `GT`         | `">"`        | `Where("age", comparator.GT, 21)`           | `Has(field, P.Gt(value))`                                                                               |
| `GTE`        | `">="`       | `Where("age", comparator.GTE, 21)`          | `Has(field, P.Gte(value))`                                                                              |
| `LT`         | `"<"`        | `Where("age", comparator.LT, 65)`           | `Has(field, P.Lt(value))`                                                                               |
| `LTE`        | `"<="`       | `Where("age", comparator.LTE, 65)`          | `Has(field, P.Lte(value))`                                                                              |
| `CONTAINS`   | `"contains"` | `Where("bio", comparator.CONTAINS, "graph")`| `Has(field, TextP.Containing(value))` — applied only when the value is a string. A non-string value adds no condition, and the query runs without error |
| `IN`         | `"in"`       | `Where("name", comparator.IN, names)`       | `Has(field, P.Within(values))`. A slice value is expanded element by element; a single value is treated as a one-element set |
| `WITHOUT`    | `"without"`  | `Where("name", comparator.WITHOUT, names)`  | `Has(field, P.Without(values))`. The same slice handling as `IN`                                        |

## Values outside the operator set

Any comparator value outside the nine constants and the six lowercase
aliases adds no condition: the `Where` is ignored, the query runs
unfiltered, and no error is returned (GSM `gremlin/driver/query.go`,
`addQueryConditions` has no fallback case). Pin it with a field/value pair
you know matches nothing.

Empty slices have set semantics: `IN` with an empty slice matches nothing;
`WITHOUT` with an empty slice matches everything.

Slice-valued properties hold several values per vertex; how `EQ` matches
against them follows Gremlin's own multi-valued property rules — see
[Writes](../concepts/writes.md) for how slices are stored.

## EQ and GTE in context

<<< ../../examples/queries/queries.go#where-eq

<<< ../../examples/queries/queries.go#where-chain

`FindByName` shows `EQ` against a property; `AdultsNamed` chains it with a
`GTE` on `age` — chained conditions are combined with AND.

## GT, IN, and CONTAINS in context

<<< ../../examples/gremlin2gsm/gremlin2gsm.go#pattern-comparators

`OlderThanAge` compares with `GT`, `NamedEither` passes a slice to `IN`,
and `NamedWith` gives `CONTAINS` the string value it applies to. For
comparisons no constant covers, `WhereTraversal` attaches a raw Gremlin
step instead — see [Queries](../concepts/queries.md).

## Package reference

- [comparator on pkg.go.dev](https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager/comparator)
  — the operator constants.
- [gremlin/driver on pkg.go.dev](https://pkg.go.dev/github.com/jbrusegaard/graph-struct-manager/gremlin/driver)
  — `Where` and the translation the driver applies.
