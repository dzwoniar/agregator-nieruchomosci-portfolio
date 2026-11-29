"""HTTP regression checks against the catalog prepared by the CI fixtures."""

import concurrent.futures
import base64
import hashlib
import http.cookiejar
import os
import re
import subprocess
import time
from html import unescape
from pathlib import Path
from urllib.error import HTTPError
from urllib.parse import urlencode
from urllib.request import HTTPCookieProcessor, build_opener


BASE = os.environ.get("CATALOG_TEST_URL", "http://127.0.0.1:8080")


def browser():
    return build_opener(HTTPCookieProcessor(http.cookiejar.CookieJar()))


def request(client, path, fields=None, expected=200):
    data = urlencode(fields).encode() if fields is not None else None
    try:
        response = client.open(BASE + path, data=data, timeout=10)
    except HTTPError as error:
        response = error
    with response:
        page = response.read().decode()
        assert response.code == expected, f"{path}: HTTP {response.code}, expected {expected}: {page[:200]}"
        return page


def csrf(page):
    return re.search(r'name="csrf" value="([^"]+)"', page).group(1)


def cards(page):
    return re.findall(r'data-property-id="([^"]+)"', page)


def compose(*args):
    subprocess.run(["docker", "compose", *args], check=True, timeout=40)


def sql(statement):
    if os.environ.get("CATALOG_TEST_COMPOSE") == "1":
        return subprocess.check_output(
            ["docker", "compose", "exec", "-T", "db", "psql", "-XAt", "-v", "ON_ERROR_STOP=1",
             "-U", "catalog", "-d", "catalog"],
            input=statement, encoding="utf-8", timeout=20,
        )
    import psycopg

    with psycopg.connect(os.environ["DATABASE_URL"], autocommit=True) as conn:
        cursor = conn.execute(statement)
        return "\n".join(str(row[0]) for row in cursor) if cursor.description else ""


def clone_browser(client):
    copy = browser()
    source = next(h.cookiejar for h in client.handlers if isinstance(h, HTTPCookieProcessor))
    target = next(h.cookiejar for h in copy.handlers if isinstance(h, HTTPCookieProcessor))
    for cookie in source:
        target.set_cookie(cookie)
    return copy


def scope_for(client):
    jar = next(h.cookiejar for h in client.handlers if isinstance(h, HTTPCookieProcessor))
    cookie = next(c.value for c in jar if c.name == "catalog_session")
    digest = hashlib.sha256(base64.urlsafe_b64decode(cookie + "=")).hexdigest()
    return int(sql(f"SELECT id FROM demo_sessions WHERE token_hash = decode('{digest}', 'hex');"))


def advance(client, step, token):
    request(client, "/demo/import", dict(step=step, csrf=token))
    wait_for_step(client, step + 1)


def wait_for_step(client, step):
    for _ in range(80):
        panel = request(client, "/demo/status")
        if f'data-demo-step="{step}"' in panel:
            return panel
        time.sleep(.2)
    raise AssertionError(f"scenario did not reach step {step}: {panel[:300]}")


def main():
    a, b = browser(), browser()
    filters = dict(district="Wola", max_price="700000", rooms="2")
    path = "/?" + urlencode(filters)
    token_a = csrf(request(a, "/"))
    for step in range(2):
        advance(a, step, token_a)
    scope = scope_for(a)
    sql(f"SET catalog.test_session = '{scope}';\n" + Path("scripts/search-fixtures.sql").read_text(encoding="utf-8"))
    original = request(a, path)
    assert set(cards(original)) == {"A-101", "agency-a:A-201", "test:boundary"}
    assert "Brak mieszka" in request(a, "/?district=Wola&max_price=1")
    request(a, "/?max_price=0", expected=400)
    request(a, "/?after=invalid!", expected=400)

    token_a, token_b = csrf(original), csrf(request(b, "/"))
    fields = dict(filters, name="Moja Wola", csrf=token_a)
    request(a, "/wyszukiwania", dict(fields, csrf=token_b), expected=403)
    saved = request(a, "/wyszukiwania", fields)
    saved_id = re.search(r'data-search-id="([0-9]+)"', saved).group(1)
    assert "Moja Wola" in request(a, path)
    assert "Moja Wola" not in request(b, path)
    request(b, f"/?edit={saved_id}", expected=404)
    request(b, f"/wyszukiwania/{saved_id}", dict(fields, csrf=token_b), expected=404)
    request(b, f"/wyszukiwania/{saved_id}/usun", dict(csrf=token_b), expected=404)
    assert "Edytuj wyszukiwanie" in request(a, f"/?edit={saved_id}")
    updated = request(a, f"/wyszukiwania/{saved_id}", dict(fields, name="Wola po zmianie", max_price="690000"))
    assert "Wola po zmianie" in updated and "test:boundary" not in cards(updated)

    def save(name):
        # Every concurrent request starts with the same authenticated cookie.
        client = clone_browser(a)
        try:
            with client.open(BASE + "/wyszukiwania", data=urlencode(dict(fields, name=name)).encode(), timeout=10) as response:
                return response.code
        except HTTPError as error:
            error.close()
            return error.code

    with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:
        assert sorted(pool.map(save, ["Drugi", "Trzeci", "Czwarty"])) == [200, 200, 409]
    assert request(a, path).count("data-search-id=") == 3

    first = request(a, "/?district=Mokot%C3%B3w")
    link = unescape(re.search(r'rel="next" href="([^"]+)"', first).group(1))
    rest = request(a, link)
    assert len(cards(first)) == 20 and len(cards(rest)) == 3
    assert not set(cards(first)) & set(cards(rest)) and 'rel="next"' not in rest

    if os.environ.get("CATALOG_TEST_COMPOSE") == "1":
        compose("restart", "catalog")
        compose("up", "--detach", "--no-deps", "--wait", "--wait-timeout", "30", "catalog")
        assert "Wola po zmianie" in request(a, path)

    request(a, f"/wyszukiwania/{saved_id}/usun", dict(csrf=token_a))
    assert "Wola po zmianie" not in request(a, path)

    if os.environ.get("CATALOG_TEST_COMPOSE") == "1":
        sql(f"UPDATE demo_sessions SET last_seen_at = now() - interval '25 hours' WHERE id = {scope};")
        request(a, "/wyszukiwania", fields, expected=403)
        renewed = request(a, path)
        assert "Poprzednia sesja wygas" in renewed and "data-search-id=" not in renewed

    print("Verified filter boundaries, cursor pagination, CRUD, CSRF, session isolation and concurrent save limit.")


if __name__ == "__main__":
    main()
