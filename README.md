# Agregator Nieruchomości

A property listing aggregator for Warsaw's secondary market. It normalizes two independent feeds, groups publications for the same apartment, and alerts a buyer when a new apartment matches a saved search.

![A property card showing two sources priced at 690,000 PLN and 675,000 PLN](docs/demo-card.png)

## Run locally

With Docker and Docker Compose available, run:

```sh
docker compose up --build
```

Open [the local catalog](http://127.0.0.1:8080). The database is migrated on startup and contains one synthetic listing, **A-101**, a 50 m², two-room apartment in Wola priced at **690 000 zł**. The server queries PostgreSQL on each catalog request. The container marks itself healthy once the server can reach the database.

Use `docker compose down` to stop the demo. The database volume survives shutdown.

## Hosted portfolio demo

The repository includes a Render Blueprint for a public review deployment. It runs the Go catalog and Python worker under one small process supervisor, with a Render PostgreSQL database. This is a portfolio configuration; local development and CI still run the catalog and worker as separate services.

Render's free web service sleeps after 15 minutes without a request and takes about a minute to wake. Its free PostgreSQL database expires 30 days after creation. The public demo therefore uses synthetic data and is not a production service. See [deployment details](docs/deploy.md) and the [Render free-plan limits](https://render.com/docs/free).

## Try the demo

1. Open the catalog and save a search for Wola, 2 rooms, up to 700,000 PLN.
2. Click **Importuj następną paczkę**. The CSV feed puts B-501 on [the A-101 property card](http://127.0.0.1:8080/mieszkania/A-101), showing 690,000 and 675,000 PLN. Neighboring B-502 remains on its own card.
3. Import the second batch. The JSON feed adds A-201 and A-202. Only A-201 matches the saved search. Open **Alerty** to see the matched search and price, then open the card to mark the alert as read.
4. Import the remaining batches to see a price reduction, the remaining source take over, and a fully withdrawn card move to the archive under its original URL.

Go validates each batch before queueing it in PostgreSQL. The Python worker applies revisions, matches new cards against saved searches, and advances the scenario in one transaction. A repeated click refers to the same step. A withdrawal retains its revision so an older record cannot restore it. The import panel and unread count use a small local script to refresh every two seconds in a visible tab.

Grouping requires a complete synthetic unit key, equal room counts, and at most 1 m² of difference against every known publication on the card. Uncertain listings stay separate. Source previews expose public demo attributes and keep matching keys private. Migrated listings carry their latest known price as the starting point of history.

### Why uncertain matches stay separate

The costs of a wrong match are asymmetric. Combining two different homes can hide an offer and mix their price histories; leaving one home on two cards keeps a duplicate visible for review. This demo therefore groups only when its synthetic unit key is complete and the room count and area also agree. Production matching should relax that rule only after evaluation against a labeled set of real, authorized listings.

## Filter and save searches

Filter the catalog by district, inclusive maximum in PLN, and exact room count. The results use a 20-card cursor and the cheapest active publication for both filtering and display. Apply the filters, then name and save them. Each browser session can keep three searches, edit them, or delete them. PostgreSQL retains the searches across app restarts. The anonymous session expires after 24 hours of inactivity.

Each browser session starts from its own copy of the baseline and owns its searches, imports, property cards and inbox. A separate browser profile can play the demo from the beginning. The fixture CLI is retained for local worker debugging in a separate scope. Set `CATALOG_SECURE_COOKIE=1` when running behind a trusted HTTPS reverse proxy.

Watch the [94-second five-step walkthrough](docs/walkthrough.webm) or inspect the [grouped property card](docs/demo-card.png).

## How the system works

```mermaid
flowchart LR
    A["Synthetic JSON feed"] --> G["Go adapters"]
    B["Synthetic CSV feed"] --> G
    G --> Q["PostgreSQL import queue"]
    Q --> W["Python worker"]
    W --> T["One transaction: publications, alerts, demo step"]
    T --> V["Go catalog, cards and inbox"]
```

The feeds are documented by their [JSON](cmd/catalog/fixtures/a-new.json) and [CSV](cmd/catalog/fixtures/b-new.csv) fixtures. Engineering notes include the [import transaction decision](docs/adr-001-import-transaction.md) and the [verification report](docs/verification.md). Product requirements are in the [SaaS PRD](PRD-agregator-nieruchomosci.md); the narrower scope of this [portfolio implementation](PRD-AgregatorNieruchomosci.md) and its [implementation plan](PLAN-WDROZENIA-AgregatorNieruchomosci.md) explain which production assumptions remain unbuilt.

The [usability test plan](docs/usability-test-plan.md) defines how to evaluate the demo with people outside the project and how to record the results without collecting unnecessary personal data.

The next validation gate is tracked in [issue #1](https://github.com/dzwoniar/agregator-nieruchomosci-portfolio/issues/1): test with independent users and confirm an authorized feed before building a live adapter.

## Checks

```sh
docker build --target test .
```

The test image runs a formatting check, `go vet`, and the Go tests. With a local Go toolchain, the equivalent code checks are:

```sh
gofmt -l ./cmd
go vet ./...
go test ./...
```

With the demo running, these checks exercise real HTTP requests through the app and real PostgreSQL data:

```sh
CATALOG_TEST_COMPOSE=1 python3 scripts/check_demo.py
CATALOG_TEST_COMPOSE=1 python3 scripts/check_searches.py
```

See the [release verification report](docs/verification.md) for the measurements, browser checks, and repeatable benchmark commands.
