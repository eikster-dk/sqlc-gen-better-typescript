# Reproduction: time columns map to native `Date`

Test: [`../../timestamp_mapping_repro_test.go`](../../timestamp_mapping_repro_test.go)
(`TestEffect4_Repro_TimeColumnsMapToNativeDate`).

## Setup

The test builds the Effect v4 output for this schema and query (expressed as
sqlc models in the test):

```sql
CREATE TABLE events (
  event_day   date        NOT NULL,
  local_at    timestamp   NOT NULL,
  occurred_at timestamptz NOT NULL
);

-- name: ListEventsSince :many
SELECT event_day, local_at, occurred_at FROM events WHERE occurred_at >= $1;
```

Run it with:

```sh
go test ./cmd/effect/internal/effect4/ -run Repro -v
```

## Observed (current behaviour, asserted by the test)

`date`, `timestamp` and `timestamptz` all map to `Schema.Date` (native JS
`Date`) for both params and results, via `sqlTypeToEffectSchemaBase` in
`cmd/effect/internal/effect4/schema_mapping.go`. There is no option to change
this.

```ts
export const ListEventsSinceParams = Schema.Struct({
  since: Schema.Date,
})

// response row
event_day: Schema.Date,
local_at: Schema.Date,
occurred_at: Schema.Date,
```

Effect code that models time with `DateTime` (and lints against native `Date`)
has to convert by hand (`.toISOString()`, `DateTime.fromDateUnsafe`) or cast
columns to `::text` in SQL.

## Expected

An opt-in plugin option, for example `timestamp: "date" | "datetime"`
(default `"date"`, so existing output is unchanged), that emits Effect
`DateTime` schemas for time columns:

- `timestamptz` → a `DateTime.Utc` schema decoded from the driver's `Date`
- `timestamp` and `date` → a matching `DateTime` type

The exact Effect v4 schema for decoding `DateTime.Utc` from a `Date` should be
checked against the `effect` version pinned in `examples/effect-v4`. When the
option exists, this test should be updated to cover both modes and the README
type table should document the mapping.
