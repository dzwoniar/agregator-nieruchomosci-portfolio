"""Measure local batch completion and filtered catalog response times."""

import concurrent.futures
import math
import os
import time

import psycopg
from psycopg.types.json import Jsonb

from check_searches import browser, cards, csrf, request, scope_for

def percentile95(samples):
    return sorted(samples)[math.ceil(len(samples) * .95) - 1]


def measure_batches(conn, scopes):
    payload = [
        dict(external_id=f"perf-{n}", revision=1, op="upsert", district="Wola",
             price_grosz=65000000, area_cm2=500000, rooms=2,
             street_code="PERF", building_id="1", unit_id=str(n))
        for n in range(250)
    ]
    samples = []
    for run in range(33):
        client = browser()
        token = csrf(request(client, "/"))
        request(client, "/wyszukiwania", dict(name="Benchmark", district="Wola", csrf=token))
        scope = scope_for(client)
        scopes.append(scope)
        start = time.perf_counter()
        batch = conn.execute("""
            INSERT INTO import_batches (session_id, source_id, batch_id, content_hash, items)
            VALUES (%s, 'bench', 'benchmark', 'benchmark', %s) RETURNING id
        """, (scope, Jsonb(payload))).fetchone()[0]
        while True:
            status = conn.execute("SELECT status FROM import_batches WHERE id = %s", (batch,)).fetchone()[0]
            if status == "completed":
                break
            if status == "failed" or time.perf_counter() - start > 20:
                raise RuntimeError(f"Benchmark batch {batch}: {status}")
            time.sleep(.025)
        elapsed = time.perf_counter() - start
        count = conn.execute("SELECT count(*) FROM notifications WHERE session_id = %s", (scope,)).fetchone()[0]
        assert count == 250, count
        if run >= 3:
            samples.append(elapsed)
    return samples


def measure_catalog(conn, scopes):
    clients = [browser() for _ in range(5)]
    path = "/?district=Wola&max_price=680000&rooms=2"
    for client in clients:
        request(client, "/")
        scope = scope_for(client)
        scopes.append(scope)
        conn.execute("""
            WITH cards AS (
                INSERT INTO canonical_properties (session_id, id)
                SELECT %s, 'load:' || n FROM generate_series(1, 9999) AS n RETURNING session_id, id
            )
            INSERT INTO listings (session_id, property_id, source_id, external_id, canonical_id,
                district, price_grosz, area_cm2, rooms, source_record)
            SELECT session_id, id, 'load-test', id, id, 'Wola', 67000000, 500000, 2, '{}'::jsonb
            FROM cards
        """, (scope,))
        assert len(cards(request(client, path))) == 20

    def read_pages(client):
        durations = []
        for _ in range(20):
            start = time.perf_counter()
            page = request(client, path)
            durations.append(time.perf_counter() - start)
            assert len(cards(page)) == 20
        return durations

    with concurrent.futures.ThreadPoolExecutor(max_workers=5) as pool:
        return [duration for runs in pool.map(read_pages, clients) for duration in runs]


def main():
    scopes = []
    with psycopg.connect(os.environ["DATABASE_URL"], autocommit=True) as conn:
        try:
            batches = measure_batches(conn, scopes)
            batch_p95 = percentile95(batches)
            print(f"250 normalized records to committed alerts: {len(batches)} runs, p95={batch_p95:.3f}s", flush=True)
            pages = measure_catalog(conn, scopes)
        finally:
            conn.execute("DELETE FROM demo_sessions WHERE id = ANY(%s)", (scopes,))
    page_p95 = percentile95(pages)
    print(f"10,000 cards × 5 sessions, 20 cards/page: {len(pages)} HTTP requests, p95={page_p95:.3f}s")
    assert batch_p95 <= 3, batch_p95
    assert page_p95 <= .5, page_p95


if __name__ == "__main__":
    main()
