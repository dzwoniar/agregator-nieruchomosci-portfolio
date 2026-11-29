# Verification for v0.1.0

The checks use synthetic Warsaw listings. The release targets a local portfolio demo served on loopback.

## Performance

Measurements used Windows 11 build 26200 on an Intel Core i7-8550U with 15.9 GiB RAM, Go 1.25.12, Python 3.14 and PostgreSQL 17.9. The Go process, worker, database and test client ran locally.

| Path | Scenario | Target | Observed p95 |
| --- | --- | --- | --- |
| Queue entry to committed listings and alerts | 30 measured batches after 3 warm-ups. Each batch contains 250 normalized records and matches 250 alerts. Timing includes the queue and worker transaction. The test enqueues normalized data directly. | ≤ 3 s | **0.594 s** |
| Filtered catalog HTTP response | 100 requests from 5 concurrent sessions with 10,000 cards each and pages of 20. Timing includes loopback HTTP and server rendering. | ≤ 500 ms | **203 ms** |
| Demo import to visible matching alert | 30 fresh browser contexts after 3 warm-ups; two fixture records, one matching alert. Timing starts with the import click and ends when the inbox count updates. | ≤ 6 s | **4.638 s** |

The first catalog load test returned HTTP 503 at the three-second application deadline. The previous view ranked publications and then sorted the selected cards. The release adds a session recency index, selects the representative publication for each candidate card, and uses the same view for alert matching. The repeated load test met the catalog target.

## Reproduce the checks

Start Compose with `docker compose up --build --wait`. The GitHub Actions workflow runs the fresh-start check, the two-session HTTP scenario, cursor and saved-search checks, and the worker tests against PostgreSQL. The worker suite deliberately kills a process after claim and verifies that its replacement commits exactly one alert after the lease expires.

Run the load test on a machine that can spare five local client sessions and their temporary data:

```sh
docker compose run --rm -T --no-deps --volume "$PWD/scripts:/checks:ro" --env CATALOG_TEST_URL=http://catalog:8080 worker python -B /checks/benchmark.py
```

Browser checks are optional developer tools. Run these commands from the repository root in a Bash-compatible shell:

```sh
npm install --prefix .qa playwright@1.65.1 axe-core@4.14.1
node .qa/node_modules/playwright/cli.js install chromium firefox
export PLAYWRIGHT_MODULE="$PWD/.qa/node_modules/playwright"
export AXE_MODULE="$PWD/.qa/node_modules/axe-core/axe.min.js"
node scripts/browser-qa.mjs verify
node scripts/browser-qa.mjs latency
node scripts/browser-qa.mjs capture
```

The browser script can use an installed Chrome through `CATALOG_CHROME_PATH`. The capture command writes a screenshot and a WebM recording into the ignored `demo-media` folder by default.

## Browser and accessibility checks

Playwright 1.65.1 scenarios passed in Chromium 158 and Firefox 159 at 360 px and 1440 px. The checks cover saving a search, importing two feeds, viewing a grouped card, opening an alert, keyboard focus, no horizontal overflow, and the JavaScript-disabled form flow (Chromium). axe-core 4.14.1 reported no selected WCAG 2.0/2.1 A/AA and 2.2 AA violations in Chromium across the catalog, card, and inbox. Running axe inside the bundled Firefox process crashed its page, so Firefox was checked without axe; manual screen-reader testing remains open.

## Acceptance still to verify

- The independent usability target requires at least two of three people outside the project to finish the demo in three minutes. This has yet to be observed.
- Manual screen-reader testing remains open. Automated accessibility checks cover the main routes and viewport widths.
