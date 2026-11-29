# Public portfolio deployment

## What runs

Browser → Render Web Service (Go catalog + supervised Python worker) → Render PostgreSQL

The supervisor starts the Go server first. Go applies the embedded migrations and serves /healthz. Only after that health check succeeds does the supervisor start the Python worker. If either process exits, the container exits and Render restarts the service. SIGTERM stops both child processes.

Local Compose continues to use separate Go and Python containers. Co-locating them is only a free portfolio-hosting compromise because Render does not offer a free background-worker service. The CI workflow builds Dockerfile.render so the deployed image stays checked on every change.

## Create the hosted demo

1. Sign in to Render and create a Blueprint from https://github.com/dzwoniar/agregator-nieruchomosci-portfolio.
2. Review render.yaml: it creates one Frankfurt web service and one Frankfurt PostgreSQL 17 instance on free plans.
3. Apply the Blueprint. Render supplies DATABASE_URL; CATALOG_SECURE_COOKIE=1 enables secure session cookies behind HTTPS.
4. Wait until the web service is Live and /healthz passes, then open its onrender.com URL. The first request after idle may take about a minute.
5. Follow the README demo steps. Every anonymous browser session gets its own synthetic baseline, saved searches, imports, and alert inbox.

No portal credentials, seller contact data, or production feeds are required.

## Free-plan limits

- The web service sleeps after 15 minutes idle and may take about one minute to wake.
- Free web services can restart and have only 0.1 CPU and 512 MB RAM.
- Free Postgres has 1 GB storage, no backups, and expires 30 days after creation. Recreate the Blueprint before expiry if the review URL must remain available; the seeded synthetic baseline is recreated by the app.
- The worker shares the web service's CPU and lifecycle. Alert latency and availability do not meet production SLAs.
- Render's free plan is for testing and hobby projects, not production. See [official limits](https://render.com/docs/free), [web service port requirements](https://render.com/docs/web-services#port-binding), and the [Blueprint reference](https://render.com/docs/blueprint-spec).

This configuration does not scrape live portals. A live source requires verified access terms and an explicit field/retention contract first.\n