"""Browser-facing demo scenarios using two separate cookie jars."""

import concurrent.futures
import re

from check_searches import advance, browser, cards, clone_browser, csrf, request, scope_for, sql, wait_for_step


def main():
    a, b = browser(), browser()
    start_a, start_b = request(a, "/"), request(b, "/")
    token_a, token_b = csrf(start_a), csrf(start_b)
    assert cards(start_a) == cards(start_b) == ["A-101"]
    fields = dict(district="Wola", max_price=700000, rooms=2, csrf=token_a)
    request(a, "/wyszukiwania", dict(fields, name="Wola do 700 tys."))
    request(a, "/wyszukiwania", dict(fields, name="Drugi filtr"))
    request(a, "/demo/import", dict(step=0, csrf=token_b), expected=403)
    request(a, "/demo/import", dict(step=1, csrf=token_a), expected=409)

    def submit_same_step(_):
        request(clone_browser(a), "/demo/import", dict(step=0, csrf=token_a))

    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:
        list(pool.map(submit_same_step, range(2)))
    assert 'data-unread="0"' in wait_for_step(a, 1)
    assert 'data-demo-step="0"' in request(b, "/demo/status")
    request(b, "/publikacje/agency-b/B-501", expected=404)
    request(b, "/mieszkania/agency-b:B-502", expected=404)
    detail = request(a, "/mieszkania/A-101")
    assert "15 000 zł" in detail and "/publikacje/agency-b/B-501" in detail
    assert "agency-b:B-502" in cards(request(a, "/"))
    assert "675 000 zł" in request(a, "/publikacje/agency-b/B-501")

    advance(a, 1, token_a)
    request(a, "/demo/import", dict(step=1, csrf=token_a))
    assert 'data-unread="1"' in wait_for_step(a, 2)
    inbox = request(a, "/alerty")
    assert inbox.count("data-alert-id=") == 1
    assert "Wola do 700 tys." in inbox and "Drugi filtr" in inbox and "680 000 zł" in inbox
    alert_id = re.search(r'data-alert-id="([0-9]+)"', inbox).group(1)
    assert "data-alert-id=" not in request(b, "/alerty")
    request(b, f"/alerty/{alert_id}/otworz", dict(csrf=token_b), expected=404)
    request(b, "/mieszkania/agency-a:A-201", expected=404)
    for _ in range(2):
        assert "680 000 zł" in request(a, f"/alerty/{alert_id}/otworz", dict(csrf=token_a))
    assert 'data-unread="0"' in request(a, "/demo/status")
    assert "Odczytany" in request(a, "/alerty")

    advance(b, 0, token_b)
    advance(a, 2, token_a)
    assert "675 000 zł → 665 000 zł" in request(a, "/mieszkania/A-101")
    assert "675 000 zł" in request(b, "/publikacje/agency-b/B-501")
    advance(a, 3, token_a)
    detail = request(a, "/mieszkania/A-101")
    assert 'class="price">690 000 zł' in detail and ">Wycofana<" in detail
    advance(a, 4, token_a)
    assert "Archiwum" in request(a, "/mieszkania/A-101") and "A-101" not in cards(request(a, "/"))
    assert "A-101" in cards(request(b, "/"))
    assert request(a, "/alerty").count("data-alert-id=") == 1

    c = browser()
    token_c = csrf(request(c, "/"))
    scope_a, scope_c = scope_for(a), scope_for(c)
    sql(f"""
        INSERT INTO import_batches (session_id, source_id, batch_id, content_hash, items, demo_step,
            status, attempts, error_code, finished_at)
        SELECT {scope_c}, source_id, batch_id, content_hash, items, demo_step,
            'failed', 4, 'attempts_exhausted', now()
        FROM import_batches WHERE session_id = {scope_a} AND demo_step = 0;
    """)
    assert "Ponów import" in request(c, "/demo/status")
    advance(c, 0, token_c)
    assert "15 000 zł" in request(c, "/mieszkania/A-101")
    print("Verified isolated imports, grouped sources, replay, one alert, read state, archives and retry.")


if __name__ == "__main__":
    main()
