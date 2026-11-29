import logging
import os
import time

import psycopg
from psycopg.rows import dict_row
from psycopg.types.json import Jsonb


class RevisionConflict(Exception):
    code = "revision_conflict"


class IdentityConflict(Exception):
    code = "identity_conflict"


def claim(conn):
    with conn.transaction():
        conn.execute("""
            UPDATE import_batches SET status = 'failed', lease_until = NULL, lease_token = NULL,
                finished_at = now(), error_code = 'attempts_exhausted'
            WHERE status = 'processing' AND lease_until <= now() AND attempts = 4
        """)
        return conn.execute("""
            WITH next_batch AS (
                SELECT id FROM import_batches
                WHERE attempts < 4 AND (status = 'pending'
                    OR (status = 'processing' AND lease_until <= now()))
                ORDER BY id
                LIMIT 1 FOR UPDATE SKIP LOCKED
            )
            UPDATE import_batches AS batch
            SET status = 'processing', attempts = attempts + 1,
                lease_until = now() + interval '10 seconds', lease_token = gen_random_uuid()
            FROM next_batch WHERE batch.id = next_batch.id
            RETURNING batch.id, batch.attempts, batch.session_id, batch.lease_token
        """).fetchone()


def assign_card(conn, session_id, source, item, previous):
    key = [item.get(field) for field in ("street_code", "building_id", "unit_id")]
    identity = ["Warszawa", *key] if all(key) else None
    if previous and previous["canonical_id"]:
        current_key = previous["identity_key"]
        if current_key is not None and identity != current_key:
            raise IdentityConflict(item["external_id"])
        conflict = conn.execute("""
            SELECT EXISTS (
                SELECT 1 FROM listings WHERE session_id = %s AND canonical_id = %s AND property_id <> %s
                    AND (rooms <> %s OR abs(area_cm2::numeric - %s) > 10000)
            ) AS present
        """, (session_id, previous["canonical_id"], previous["property_id"], item["rooms"], item["area_cm2"])).fetchone()
        if conflict["present"]:
            raise IdentityConflict(item["external_id"])
        return previous["canonical_id"], identity, previous["match_reason"], False

    reason = "missing_identity"
    if identity:
        candidates = conn.execute("""
            SELECT canonical_id, bool_and(rooms = %s AND abs(area_cm2::numeric - %s) <= 10000) AS compatible
            FROM listings WHERE session_id = %s AND identity_key = %s
            GROUP BY canonical_id
        """, (item["rooms"], item["area_cm2"], session_id, identity)).fetchall()
        compatible = [row["canonical_id"] for row in candidates if row["compatible"]]
        if len(compatible) == 1:
            return compatible[0], identity, "verified_identity", False
        if len(compatible) > 1:
            reason = "ambiguous"
        elif candidates:
            reason = "conflicting_attributes"
        else:
            reason = "distinct"

    card_id = f"{source}:{item['external_id']}"
    conn.execute("INSERT INTO canonical_properties (session_id, id) VALUES (%s, %s)", (session_id, card_id))
    return card_id, identity, reason, True


def apply_observation(conn, session_id, source, item):
    external_id = item["external_id"]
    previous = conn.execute("""
        SELECT property_id, revision, source_record, canonical_id, identity_key, match_reason,
            district, price_grosz, area_cm2, rooms
        FROM listings
        WHERE session_id = %s AND source_id = %s AND external_id = %s
    """, (session_id, source, external_id)).fetchone()
    if previous and item["revision"] <= previous["revision"]:
        if item["revision"] == previous["revision"] and item != previous["source_record"]:
            raise RevisionConflict(external_id)
        return

    active = item["op"] == "upsert"
    created = False
    if active:
        card_id, key, reason, created = assign_card(conn, session_id, source, item, previous)
    elif previous:
        card_id, key, reason = previous["canonical_id"], previous["identity_key"], previous["match_reason"]
    else:
        card_id, key, reason = None, None, None

    fields = previous if previous and not active else item
    listing = conn.execute("""
        INSERT INTO listings (session_id, property_id, source_id, external_id, revision,
            active, district, price_grosz, area_cm2, rooms, source_record, canonical_id, identity_key, match_reason)
        VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)
        ON CONFLICT (session_id, source_id, external_id) DO UPDATE SET revision = EXCLUDED.revision,
            active = EXCLUDED.active, source_record = EXCLUDED.source_record,
            district = EXCLUDED.district, price_grosz = EXCLUDED.price_grosz,
            area_cm2 = EXCLUDED.area_cm2, rooms = EXCLUDED.rooms,
            canonical_id = EXCLUDED.canonical_id, identity_key = EXCLUDED.identity_key,
            match_reason = EXCLUDED.match_reason
        RETURNING property_id
    """, (
        session_id, f"{source}/{external_id}", source, external_id, item["revision"],
        active, fields.get("district"), fields.get("price_grosz"), fields.get("area_cm2"),
        fields.get("rooms"), Jsonb(item), card_id, key, reason,
    )).fetchone()
    old_price = previous["price_grosz"] if previous else None
    if active and old_price != item["price_grosz"]:
        conn.execute("""
            INSERT INTO listing_prices (session_id, listing_id, revision, price_grosz, previous_price_grosz)
            VALUES (%s, %s, %s, %s, %s)
        """, (session_id, listing["property_id"], item["revision"], item["price_grosz"], old_price))
    return card_id if created else None


def match_new_cards(conn, session_id, card_ids):
    conn.execute("""
        INSERT INTO notifications (session_id, property_id, search_names, price_grosz)
        SELECT card.session_id, card.canonical_id, array_agg(search.name ORDER BY search.id), card.price_grosz
        FROM active_property_cards AS card
        JOIN saved_searches AS search ON search.session_id = card.session_id
            AND (search.district = '' OR search.district = card.district)
            AND (search.max_price_grosz = 0 OR search.max_price_grosz >= card.price_grosz)
            AND (search.rooms = 0 OR search.rooms = card.rooms)
        WHERE card.session_id = %s AND card.canonical_id = ANY(%s)
        GROUP BY card.session_id, card.canonical_id, card.price_grosz
        ON CONFLICT (session_id, property_id) DO NOTHING
    """, (session_id, card_ids))


def process(conn, claim_ticket):
    batch_id, attempt = claim_ticket["id"], claim_ticket["attempts"]
    session_id, token = claim_ticket["session_id"], claim_ticket["lease_token"]
    try:
        with conn.transaction():
            # The same row lock serializes saved searches and scenario steps.
            session = conn.execute(
                "SELECT next_step FROM demo_sessions WHERE id = %s FOR UPDATE", (session_id,)
            ).fetchone()
            if session is None:
                return
            batch = conn.execute("""
                SELECT source_id, items, demo_step FROM import_batches
                WHERE id = %s AND lease_token = %s AND status = 'processing'
                    AND lease_until > clock_timestamp()
                FOR UPDATE
            """, (batch_id, token)).fetchone()
            if batch is None or (batch["demo_step"] is not None and batch["demo_step"] != session["next_step"]):
                return
            new_cards = []
            for item in batch["items"]:
                card_id = apply_observation(conn, session_id, batch["source_id"], item)
                if card_id is not None:
                    new_cards.append(card_id)
            if new_cards and session_id > 0:
                match_new_cards(conn, session_id, new_cards)
            if batch["demo_step"] is not None:
                conn.execute("UPDATE demo_sessions SET next_step = next_step + 1 WHERE id = %s AND next_step = %s",
                             (session_id, batch["demo_step"]))
            conn.execute("""
                UPDATE import_batches SET status = 'completed', lease_until = NULL, lease_token = NULL,
                    finished_at = now(), error_code = NULL WHERE id = %s
            """, (batch_id,))
    except (RevisionConflict, IdentityConflict) as error:
        conn.execute("""
            UPDATE import_batches SET status = 'failed', lease_until = NULL, lease_token = NULL,
                finished_at = now(), error_code = %s
            WHERE id = %s AND lease_token = %s AND status = 'processing'
        """, (error.code, batch_id, token))
        logging.warning("batch_id=%s attempt=%s %s external_id=%s", batch_id, attempt, error.code, error)
    else:
        logging.info("batch_id=%s attempt=%s completed", batch_id, attempt)


def main():
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
    with psycopg.connect(os.environ["DATABASE_URL"], autocommit=True, row_factory=dict_row) as conn:
        conn.execute("SET statement_timeout = '5s'")
        while True:
            ticket = claim(conn)
            if ticket is None:
                time.sleep(0.25)
                continue
            try:
                process(conn, ticket)
            except (psycopg.errors.SerializationFailure, psycopg.errors.DeadlockDetected,
                    psycopg.errors.QueryCanceled):
                logging.warning("batch_id=%s attempt=%s retry after lease", ticket["id"], ticket["attempts"])


if __name__ == "__main__":
    main()
