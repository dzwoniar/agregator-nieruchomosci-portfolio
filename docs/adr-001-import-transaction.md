# ADR 001 Scope and atomicity of an import

**Status** Accepted for the portfolio release

## Context

An import can add a new apartment, change the active source for an existing one, and match saved searches. The browser needs a consistent answer about all three. Two tabs can submit the same step, and the worker can stop after claiming a batch.

## Decision

Go validates the fixture and queues a batch in PostgreSQL. The worker claims it with a leased token, then locks the session row before writing. This is the same row that serializes creation of saved searches. Publication changes, new alerts, and advancement of the demo step commit in one transaction. A unique key prevents multiple alerts for one new property in a session. Alert matching uses the same active-card view that the catalog reads.

The schema scopes batch IDs, property identities, and foreign keys to the browser session. The CLI operates in a reserved scope. It can replay a fixture without affecting someone else's demo or alert inbox.

## Alternatives and consequences

- A separate message broker would provide independent delivery and scaling. This local workload would still need a strategy to keep a broker acknowledgment consistent with the PostgreSQL commit.
- An in-memory queue would make setup smaller and lose pending work when the Go process exits.
- PostgreSQL provides a single transaction boundary and a small deployment. Queue reads and imports share database resources. Reconsider a separate broker when measured lock or queue pressure affects catalog reads, or when independent consumers need their own delivery and replay.

The automated checks include a real process kill after claim, recovery after the lease expires, and a replay with one resulting alert.
