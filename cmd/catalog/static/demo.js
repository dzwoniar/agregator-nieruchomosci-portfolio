async function refreshDemo() {
  if (document.hidden) {
    setTimeout(refreshDemo, 2000);
    return;
  }
  try {
    const response = await fetch("/demo/status", { cache: "no-store" });
    if (response.status === 401) return;
    if (response.ok) {
      const current = document.getElementById("demo-panel");
      const next = new DOMParser()
        .parseFromString(await response.text(), "text/html")
        .getElementById("demo-panel");
      if (next && next.dataset.demoStep !== current.dataset.demoStep &&
          !document.activeElement.closest("form")) {
        window.location.reload();
        return;
      }
      if (next && !current.contains(document.activeElement) &&
          next.innerHTML !== current.innerHTML) {
        current.replaceWith(next);
      }
    }
  } catch {
    // The next refresh retries temporary connection failures.
  }
  setTimeout(refreshDemo, 2000);
}

setTimeout(refreshDemo, 2000);
