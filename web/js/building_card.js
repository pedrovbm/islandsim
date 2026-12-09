export function createBuildingCard(panel) {
  const name = panel.querySelector("#b-name");
  const subtitle = panel.querySelector("#b-sub");
  const body = panel.querySelector("#b-details");
  let selected = 0;
  let nextRefresh = 0;
  let request = null;

  function close() {
    selected = 0;
    request?.abort();
    request = null;
    panel.classList.add("hidden");
  }

  async function refresh() {
    if (!selected || request || performance.now() < nextRefresh) return;
    nextRefresh = performance.now() + 1250;
    const active = new AbortController();
    request = active;
    try {
      const res = await fetch(`/api/building?id=${selected}`, { signal: active.signal });
      if (!res.ok) throw new Error(`Building lookup returned ${res.status}`);
      const building = await res.json();
      if (request !== active) return;
      name.textContent = building.name;
      subtitle.textContent = `Island ${building.islandId} · Level ${building.level}${building.onFire ? " · On fire" : ""}`;
      const rows = building.details.flatMap(detail => {
        const term = document.createElement("dt");
        const value = document.createElement("dd");
        term.textContent = detail.label;
        value.textContent = detail.value;
        return [term, value];
      });
      body.replaceChildren(...rows);
    } catch {
      if (request === active) subtitle.textContent = "Building details are unavailable";
    } finally {
      if (request === active) request = null;
    }
  }

  panel.querySelector("#b-close").addEventListener("click", close);
  return {
    close,
    refresh,
    open(id) {
      request?.abort();
      request = null;
      selected = id;
      nextRefresh = 0;
      name.textContent = "Building details";
      subtitle.textContent = "Loading…";
      body.replaceChildren();
      panel.classList.remove("hidden");
      refresh();
    },
  };
}
