import os
import subprocess
import sys
import time
import unittest
from pathlib import Path

import psycopg
from psycopg.rows import dict_row
from psycopg.types.json import Jsonb

from worker import claim, process


class ImportTransactions(unittest.TestCase):
    def setUp(self):
        self.conn = psycopg.connect(os.environ["DATABASE_URL"], autocommit=True, row_factory=dict_row)
        self.addCleanup(self.conn.close)
        self.addCleanup(self.conn.execute, "DELETE FROM import_batches WHERE source_id = 'test-worker'")
        self.addCleanup(self.conn.execute, "DELETE FROM canonical_properties WHERE id LIKE 'test-worker:%'")
        self.addCleanup(self.conn.execute, "DELETE FROM listings WHERE source_id = 'test-worker'")
        self.addCleanup(self.conn.execute, "DELETE FROM listing_prices WHERE listing_id LIKE 'test-worker/%'")

    def enqueue(self, name, items):
        row = self.conn.execute("""
            INSERT INTO import_batches (source_id, batch_id, content_hash, items)
            VALUES ('test-worker', %s, %s, %s) RETURNING id
        """, (name, name.encode(), Jsonb(items))).fetchone()
        return row["id"]

    def status(self, batch_id):
        return self.conn.execute(
            "SELECT status FROM import_batches WHERE id = %s", (batch_id,)
        ).fetchone()["status"]

    def listings(self):
        return self.conn.execute("""
            SELECT external_id, revision, active FROM listings
            WHERE source_id = 'test-worker' ORDER BY external_id
        """).fetchall()

    def test_conflict_rolls_back_an_earlier_write_in_the_batch(self):
        original = dict(external_id="base", revision=1, op="upsert", district="Wola",
                        price_grosz=69000000, area_cm2=500000, rooms=2)
        self.enqueue("initial", [original])
        process(self.conn, claim(self.conn))
        conflict = self.enqueue("conflict", [
            dict(original, external_id="new"), dict(original, price_grosz=69500000)
        ])
        process(self.conn, claim(self.conn))
        self.assertEqual(self.status(conflict), "failed")
        self.assertEqual(self.listings(), [dict(external_id="base", revision=1, active=True)])

    def test_reclaim_rejects_stale_ticket_and_older_revision(self):
        batch = self.enqueue("withdraw", [dict(external_id="base", revision=3, op="withdraw")])
        stale_ticket = claim(self.conn)
        self.conn.execute("UPDATE import_batches SET lease_until = now() WHERE id = %s", (batch,))
        valid_ticket = claim(self.conn)
        process(self.conn, stale_ticket)
        self.assertEqual(self.listings(), [])
        process(self.conn, valid_ticket)
        self.assertEqual(self.status(batch), "completed")
        self.enqueue("late", [dict(external_id="base", revision=2, op="upsert", district="Wola",
                                   price_grosz=69000000, area_cm2=500000, rooms=2)])
        process(self.conn, claim(self.conn))
        self.assertEqual(self.listings(), [dict(external_id="base", revision=3, active=False)])

    def test_grouping_checks_every_publication_and_refuses_ambiguity(self):
        listing = dict(external_id="first", revision=1, op="upsert", district="Wola",
                       price_grosz=69000000, area_cm2=500000, rooms=2,
                       street_code="DEMO", building_id="1", unit_id="1")
        for item in [
            listing,
            dict(listing, external_id="duplicate", area_cm2=509000),
            dict(listing, external_id="incompatible", area_cm2=518000),
            dict(listing, external_id="ambiguous", area_cm2=510000),
            dict(listing, external_id="missing-unit", unit_id=""),
            dict(listing, external_id="neighbor", unit_id="2"),
        ]:
            self.enqueue(item["external_id"], [item])
            process(self.conn, claim(self.conn))
        assignments = {
            row["external_id"]: (row["canonical_id"], row["match_reason"])
            for row in self.conn.execute("""
                SELECT external_id, canonical_id, match_reason FROM listings
                WHERE source_id = 'test-worker'
            """)
        }
        self.assertEqual(assignments, {
            "first": ("test-worker:first", "distinct"),
            "duplicate": ("test-worker:first", "verified_identity"),
            "incompatible": ("test-worker:incompatible", "conflicting_attributes"),
            "ambiguous": ("test-worker:ambiguous", "ambiguous"),
            "missing-unit": ("test-worker:missing-unit", "missing_identity"),
            "neighbor": ("test-worker:neighbor", "distinct"),
        })

        changed = self.enqueue("identity-change", [dict(listing, revision=2, unit_id="3")])
        process(self.conn, claim(self.conn))
        self.assertEqual(self.status(changed), "failed")
        unchanged = self.conn.execute(
            "SELECT revision, canonical_id FROM listings WHERE property_id = 'test-worker/first'"
        ).fetchone()
        self.assertEqual(unchanged, dict(revision=1, canonical_id="test-worker:first"))

    def test_restarted_worker_recovers_a_batch_after_lease_expiration(self):
        session_id = self.conn.execute("""
            INSERT INTO demo_sessions (token_hash) VALUES (sha256(gen_random_uuid()::text::bytea)) RETURNING id
        """).fetchone()["id"]
        self.addCleanup(self.conn.execute, "DELETE FROM demo_sessions WHERE id = %s", (session_id,))
        self.conn.execute("SELECT seed_demo_catalog(%s)", (session_id,))
        self.conn.execute("INSERT INTO saved_searches (session_id, name) VALUES (%s, 'Crash check')", (session_id,))
        item = dict(external_id="after-crash", revision=1, op="upsert", district="Wola",
                    price_grosz=69000000, area_cm2=500000, rooms=2)
        batch = self.conn.execute("""
            INSERT INTO import_batches (session_id, source_id, batch_id, content_hash, items, demo_step)
            VALUES (%s, 'test-worker', 'crash', 'crash', %s, 0) RETURNING id
        """, (session_id, Jsonb([item]))).fetchone()["id"]

        def wait_for(status, timeout):
            deadline = time.monotonic() + timeout
            while time.monotonic() < deadline:
                if self.status(batch) == status:
                    return
                time.sleep(.05)
            self.fail(f"batch {batch}: expected {status}, got {self.status(batch)}")

        def stop(process):
            if process.poll() is None:
                process.kill()
            process.wait(timeout=5)

        path = Path(__file__).resolve().parent
        holder = subprocess.Popen([sys.executable, "-c", """
import os, time, psycopg
from psycopg.rows import dict_row
from worker import claim
with psycopg.connect(os.environ['DATABASE_URL'], autocommit=True, row_factory=dict_row) as conn:
    claim(conn)
    time.sleep(60)
"""], cwd=path)
        try:
            wait_for("processing", 5)
        finally:
            stop(holder)
        self.assertEqual(self.conn.execute(
            "SELECT count(*) AS total FROM notifications WHERE session_id = %s", (session_id,)
        ).fetchone()["total"], 0)

        replacement = subprocess.Popen([sys.executable, "-u", "worker.py"], cwd=path)
        try:
            wait_for("completed", 20)
        finally:
            stop(replacement)
        self.assertEqual(self.conn.execute(
            "SELECT attempts FROM import_batches WHERE id = %s", (batch,)
        ).fetchone()["attempts"], 2)
        self.assertEqual(self.conn.execute(
            "SELECT count(*) AS total FROM notifications WHERE session_id = %s", (session_id,)
        ).fetchone()["total"], 1)


if __name__ == "__main__":
    unittest.main()
