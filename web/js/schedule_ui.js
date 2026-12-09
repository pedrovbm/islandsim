let stylesInjected = false;
let citizenHooked = false;

function esc(str) {
  return String(str ?? "")
    .replace(/&/g, "&")
    .replace(/</g, "<")
    .replace(/>/g, ">");
}

function ensureStyles() {
  if (stylesInjected || document.getElementById("schedule-ui-styles")) {
    stylesInjected = true;
    return;
  }
  const style = document.createElement("style");
  style.id = "schedule-ui-styles";
  style.textContent = `
    .c-sched-row {
      display: flex;
      flex-wrap: wrap;
      gap: 4px;
      margin-top: 4px;
      margin-bottom: 4px;
    }
    .c-sched-pill {
      display: inline-flex;
      align-items: center;
      gap: 4px;
      padding: 2px 7px;
      border-radius: 999px;
      font-size: 10px;
      background: rgba(15, 23, 42, 0.85);
      border: 1px solid rgba(148, 163, 184, 0.28);
      color: #cbd5e1;
    }
    .c-sched-pill.indoors {
      border-color: rgba(56, 189, 248, 0.5);
      color: #7dd3fc;
    }
    .c-sched-pill.gen {
      border-color: rgba(45, 212, 191, 0.45);
      color: #5eead4;
    }
  `;
  document.head.appendChild(style);
  stylesInjected = true;
}

export function mountCitizenScheduleObserver() {
  if (citizenHooked) return;
  citizenHooked = true;
  ensureStyles();

  const origFetch = window.fetch.bind(window);
  window.fetch = async (...args) => {
    const res = await origFetch(...args);
    try {
      const url = typeof args[0] === "string" ? args[0] : (args[0] && args[0].url) || "";
      if (url.includes("/api/citizen") && res.ok) {
        res
          .clone()
          .json()
          .then((d) => {
            setTimeout(() => updateCitizenScheduleUI(d), 0);
          })
          .catch(() => {});
      }
    } catch (_) {}
    return res;
  };
}

function updateCitizenScheduleUI(d) {
  const subEl = document.getElementById("c-sub");
  const needsEl = document.getElementById("c-needs");
  if (!subEl) return;

  let row = document.getElementById("c-schedule-row");
  if (!d || !d.alive) {
    if (row) row.remove();
    return;
  }

  if (!row) {
    row = document.createElement("div");
    row.id = "c-schedule-row";
    row.className = "c-sched-row";
    const anchor = document.getElementById("c-faith-badge") || subEl;
    anchor.insertAdjacentElement("afterend", row);
  }

  const gen = d.generation || 1;
  const phase = d.schedulePhase || "Workday";
  const phaseIcon = phase === "Leisure Day" ? "🎭" : phase === "Rest Day" ? "🌙" : "⚒";
  const placeBadge = d.indoors
    ? `<span class="c-sched-pill indoors">🏠 Inside ${esc(d.indoorPlace || "Building")}</span>`
    : d.inVehicle
      ? `<span class="c-sched-pill">🚗 Commuting</span>`
      : d.onBoat
        ? `<span class="c-sched-pill">⛵ At Sea</span>`
        : `<span class="c-sched-pill">🚶 Outdoors</span>`;

  row.innerHTML =
    `<span class="c-sched-pill gen">Gen ${gen}</span>` +
    `<span class="c-sched-pill">${phaseIcon} ${esc(phase)}</span>` +
    placeBadge;

  if (needsEl && typeof d.leisure === "number" && !document.getElementById("c-leisure-bar")) {
    const pct = Math.max(0, Math.min(100, Math.round(d.leisure)));
    const bar = document.createElement("div");
    bar.id = "c-leisure-bar";
    bar.className = "bar-row";
    bar.innerHTML =
      `<span>Leisure</span>` +
      `<div class="bar-track"><div class="bar-fill" style="width:${pct}%;background:#e879f9"></div></div>` +
      `<span>${pct}</span>`;
    needsEl.insertBefore(bar, needsEl.firstChild);
  }
}