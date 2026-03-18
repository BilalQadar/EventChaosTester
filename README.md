# EventChaosTester

A CLI tool for engineers that generates and emits event payloads to test how systems behave under real-world conditions — duplicates, missing fields, random data, and more.

It models the pipeline your system lives in:

```
config → generate → mutate → emit → transport
```

---

## What it does

1. **Loads a rules file** — a JSON config that describes the event shape, test fixtures, and what chaos to inject
2. **Generates events** — picks a fixture, builds the payload (fixture values, random strings, or static values)
3. **Mutates events** — applies probabilistic chaos: duplicate events, remove fields, etc.
4. **Emits events** — immediately or with a delay between each, to a transport of your choice

---

## Installation

```bash
git clone https://github.com/your-org/EventChaosTester
cd EventChaosTester
go build -o chaos ./cmd/cli
```

---

## Usage

```bash
./chaos [flags]
```

| Flag | Default | Description |
|---|---|---|
| `-config` | `rules/rules.json` | Path to the rules file |
| `-transport` | `memory` | Output transport: `memory` or `kafka` |
| `-brokers` | `localhost:9092` | Comma-separated Kafka broker addresses (kafka only) |

### Examples

Print events to stdout (no Kafka needed):
```bash
./chaos -config rules/rules.json
```

Emit to a local Kafka broker:
```bash
docker-compose up -d
./chaos -transport kafka
```

Emit to a remote cluster:
```bash
./chaos -transport kafka -brokers "broker1:9092,broker2:9092" -config rules/my-event.json
```

---

## Rules file

The rules file is a JSON document that describes one event type end-to-end.

```json
{
  "name": "subscription_created",
  "topic": "billing.subscription.events",
  "emit": { ... },
  "fixtures": [ ... ],
  "key": { ... },
  "payload": [ ... ],
  "mutations": [ ... ]
}
```

### Top-level fields

| Field | Type | Description |
|---|---|---|
| `name` | string | Human-readable name for the event type |
| `topic` | string | Kafka topic to emit to |
| `emit` | object | Controls how many events are sent and at what pace |
| `fixtures` | array | Rows of known-good data used to build events |
| `key` | object | How to build the Kafka message key |
| `payload` | array | The fields that make up the event payload |
| `mutations` | array | Chaos operations applied after generation |

---

### `emit`

Controls emission timing and volume.

```json
"emit": {
  "mode": "immediate",
  "waitMs": 0,
  "count": 10
}
```

| Field | Type | Description |
|---|---|---|
| `mode` | string | `immediate` — send all at once. `interval` — wait between each event |
| `waitMs` | int | Milliseconds to wait between events (interval mode only) |
| `count` | int | Number of events to generate. Defaults to the number of fixtures if omitted or 0 |

---

### `fixtures`

An array of objects containing known-good values. Each generated event picks one fixture at random. Fields referenced by `"kind": "fixture"` in the payload are pulled from the chosen fixture row.

```json
"fixtures": [
  { "account_id": 1234, "price": 10.10 },
  { "account_id": 5678, "price": 24.99 }
]
```

---

### `key`

Defines the Kafka message key.

```json
"key": {
  "name": "account_id",
  "type": "int",
  "kind": "fixture"
}
```

| Field | Type | Description |
|---|---|---|
| `name` | string | Field name to look up in the fixture |
| `type` | string | `int` or `string` (informational) |
| `kind` | string | Must be `fixture` |

---

### `payload`

An array of field definitions. Each field resolves its value using a `kind` strategy.

```json
"payload": [
  { "name": "account_id", "type": "int",    "required": true,  "kind": "fixture" },
  { "name": "price",      "type": "float",  "required": true,  "kind": "fixture" },
  { "name": "ref",        "type": "string", "required": false, "kind": "random_string" },
  { "name": "source",     "type": "string", "required": true,  "kind": "static", "value": "billing-service" }
]
```

| Field | Type | Description |
|---|---|---|
| `name` | string | Key name in the emitted payload |
| `type` | string | `int`, `float`, or `string` (informational) |
| `required` | bool | If `true` and the value cannot be resolved, generation fails. If `false`, the field is silently omitted on error |
| `kind` | string | Value strategy — see table below |
| `value` | any | Only used when `kind` is `static` |

**Kind strategies:**

| Kind | Behaviour |
|---|---|
| `fixture` | Reads the value from the currently selected fixture row by field `name` |
| `random_string` | Generates a random 8-character alphanumeric string at runtime |
| `static` | Uses the literal `value` field from the config — same value on every event |

---

### `mutations`

An array of chaos operations applied to the generated event batch in order. Each mutation fires per-event according to its `probability`.

```json
"mutations": [
  { "type": "duplicate_event", "probability": 0.2 },
  { "type": "remove_field",    "field": "account_name", "probability": 0.1 }
]
```

| Field | Type | Description |
|---|---|---|
| `type` | string | The mutation to apply — see table below |
| `field` | string | Field name to target (used by `remove_field`) |
| `probability` | float | Chance of the mutation firing for each event: `0.0` = never, `1.0` = always |

**Mutation types:**

| Type | Behaviour |
|---|---|
| `duplicate_event` | Appends an exact copy of the event after the original |
| `remove_field` | Deletes the named field from the event payload |

---

## Full example

`rules/rules.json`:

```json
{
  "name": "subscription_created",
  "topic": "billing.subscription.events",
  "emit": {
    "mode": "immediate",
    "count": 5
  },
  "fixtures": [
    { "account_id": 1234,   "price": 10.10 },
    { "account_id": 123245, "price": 10.75 },
    { "account_id": 9780,   "price": 11.00 }
  ],
  "key": {
    "name": "account_id",
    "type": "int",
    "kind": "fixture"
  },
  "payload": [
    { "name": "account_id",   "type": "int",    "required": true,  "kind": "fixture" },
    { "name": "price",        "type": "float",  "required": true,  "kind": "fixture" },
    { "name": "account_name", "type": "string", "required": false, "kind": "random_string" }
  ],
  "mutations": [
    { "type": "duplicate_event", "probability": 0.2 },
    { "type": "remove_field", "field": "account_name", "probability": 0.1 }
  ]
}
```

Example output (memory transport):

```
emitting 5 events (topic=billing.subscription.events mode=immediate transport=memory)
key=9780   payload={"account_id":9780,"account_name":"UJIjToWP","price":11}
key=9780   payload={"account_id":9780,"account_name":"UJIjToWP","price":11}   ← duplicate
key=1234   payload={"account_id":1234,"account_name":"Qc9OsOA6","price":10.1}
key=123245 payload={"account_id":123245,"price":10.75}                         ← account_name removed
key=1234   payload={"account_id":1234,"account_name":"mP3xKv8Z","price":10.1}
```

---

## Local Kafka setup

A `docker-compose.yml` is included for local testing:

```bash
docker-compose up -d
./chaos -transport kafka
```

Kafka will be available at `localhost:9092`.
