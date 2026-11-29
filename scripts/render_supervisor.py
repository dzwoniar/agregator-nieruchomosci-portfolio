"""Run the Go catalog and Python import worker in one portfolio web instance."""

import os
import signal
import subprocess
import sys
import time
from urllib.error import URLError
from urllib.request import urlopen


children = []
stopping = False


def stop_children():
    for child in children:
        if child.poll() is None:
            child.terminate()
    for child in children:
        try:
            child.wait(timeout=8)
        except subprocess.TimeoutExpired:
            child.kill()
            child.wait()


def request_shutdown(_signum, _frame):
    global stopping
    stopping = True


def wait_for_catalog(server, timeout_seconds=60):
    port = os.environ.get("PORT", "10000")
    url = f"http://127.0.0.1:{port}/healthz"
    deadline = time.monotonic() + timeout_seconds
    last_error = "no response"
    while time.monotonic() < deadline:
        if server.poll() is not None:
            raise RuntimeError(f"catalog exited with status {server.returncode}")
        try:
            with urlopen(url, timeout=1) as response:
                if response.status == 200:
                    return
                last_error = f"health returned HTTP {response.status}"
        except (OSError, URLError) as error:
            last_error = type(error).__name__
        time.sleep(0.25)
    raise TimeoutError(f"catalog did not become healthy: {last_error}")


def main():
    signal.signal(signal.SIGTERM, request_shutdown)
    signal.signal(signal.SIGINT, request_shutdown)

    server = subprocess.Popen(["/usr/local/bin/catalog"])
    children.append(server)
    try:
        wait_for_catalog(server)
        worker = subprocess.Popen(
            [sys.executable, "-u", "/app/worker/worker.py"],
            cwd="/app/worker",
        )
        children.append(worker)

        while not stopping:
            for child in children:
                code = child.poll()
                if code is not None:
                    raise RuntimeError(f"{child.args[0]} exited with status {code}")
            time.sleep(0.25)
    finally:
        stop_children()


if __name__ == "__main__":
    try:
        main()
    except Exception as error:
        print(f"portfolio supervisor failed: {error}", file=sys.stderr, flush=True)
        raise
