const GOV_ICONS = {
  "Tribal Band": "⛺",
  "Civic Council": "🏛",
  Republic: "⚖",
  Kingdom: "👑",
  Empire: "🦅",
  Monarchy: "👑",
  Theocracy: "✦",
  "Crime Syndicate": "☠",
  "Cooperative Utopia": "🌐",
};

const STATUS_COLORS = {
  Utopia: "#2dd4bf",
  Thriving: "#4ade80",
  Stable: "#38bdf8",
  Unrest: "#f59e0b",
  Lawless: "#ef4444",
  Fallen: "#64748b",
};

let activeFilter = "living";
let stylesInjected = false;
let citizenHooked = false;

function esc(str) {
  return String(str ?? "")
    .replace(/&/g, "&")
    .replace(/</g, "<")
    .replace(/>/g, ">");
}

export function ensurePolityPanelStyles() {
  if (stylesInjected || document.getElementById("polity-panel-styles")) {
    stylesInjected = true;
    return;
  }
  const style = document.createElement("style");
  style.id = "polity-panel-styles";
  style.textContent = `
    .pol-summary-grid {
      display: grid;
      grid-template-columns: repeat(3, 1fr);
      gap: 6px;
      margin-bottom: 10px;
    }
    .pol-share-wrap {
      margin-bottom: 10px;
    }
    .pol-share-bar {
      display: flex;
      height: 10px;
      border-radius: 999px;
      overflow: hidden;
      background: rgba(51, 65, 85, 0.75);
      border: 1px solid rgba(148, 163, 184, 0.22);
    }
    .pol-share-seg {
      height: 100%;
      min-width: 2px;
      transition: width 0.25s ease;
    }
    .pol-legend {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      margin-top: 6px;
      font-size: 10.5px;
      color: #cbd5e1;
    }
    .pol-legend-item {
      display: inline-flex;
      align-items: center;
      gap: 4px;
    }
    .pol-dot {
      width: 8px;
      height: 8px;
      border-radius: 50%;
      display: inline-block;
      flex-shrink: 0;
    }
    .pol-filters {
      display: flex;
      flex-wrap: wrap;
      gap: 4px;
      margin-bottom: 10px;
    }
    .pol-pill {
      background: rgba(30, 41, 59, 0.8);
      border: 1px solid rgba(148, 163, 184, 0.24);
      color: #cbd5e1;
      border-radius: 999px;
      padding: 3px 9px;
      font-size: 10.5px;
      cursor: pointer;
    }
    .pol-pill:hover {
      border-color: #38bdf8;
      color: #f8fafc;
    }
    .pol-pill.active {
      background: rgba(56, 189, 248, 0.22);
      border-color: #38bdf8;
      color: #f8fafc;
      font-weight: 600;
    }
    .pol-card {
      background: rgba(15, 23, 42, 0.76);
      border: 1px solid rgba(148, 163, 184, 0.2);
      border-left: 3px solid var(--pol-col, #38bdf8);
      border-radius: 7px;
      padding: 8px 10px;
      margin-bottom: 8px;
      font-size: 11.5px;
    }
    .pol-card.fallen {
      opacity: 0.62;
      border-left-style: dashed;
    }
    .pol-top {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 6px;
    }
    .pol-name {
      font-weight: 700;
      color: #f8fafc;
      display: flex;
      align-items: center;
      gap: 5px;
    }
    .pol-badge {
      font-size: 10px;
      padding: 1px 6px;
      border-radius: 999px;
      background: rgba(51, 65, 85, 0.75);
      color: #e2e8f0;
      white-space: nowrap;
    }
    .pol-sub {
      display: flex;
      flex-wrap: wrap;
      gap: 6px;
      margin-top: 4px;
      font-size: 10.8px;
      color: #cbd5e1;
    }
    .pol-meta-grid {
      display: grid;
      grid-template-columns: repeat(4, 1fr);
      gap: 5px;
      margin-top: 7px;
      padding-top: 6px;
      border-top: 1px solid rgba(148, 163, 184, 0.14);
      font-size: 10px;
      color: #94a3b8;
    }
    .pol-meta-val {
      color: #f8fafc;
      font-weight: 600;
      font-size: 11px;
    }
    .pol-stab-track {
      height: 5px;
      background: rgba(51, 65, 85, 0.78);
      border-radius: 999px;
      overflow: hidden;
      margin-top: 6px;
    }
    .pol-stab-fill {
      height: 100%;
      border-radius: 999px;
    }
    .c-polity-badge {
      display: inline-flex;
      align-items: center;
      gap: 5px;
      margin-top: 4px;
      margin-bottom: 2px;
      padding: 2px 8px;
      border-radius: 999px;
      font-size: 10.5px;
      background: rgba(15, 23, 42, 0.85);
      border: 1px solid rgba(56, 189, 248, 0.4);
      color: #e2e8f0;
    }
  `;
  document.head.appendChild(style);
  stylesInjected = true;
}

export function ensurePolityTabDOM(drawer, tabChronicle) {
  ensurePolityPanelStyles();

  const existingBtn = drawer.querySelector('.tab-btn[data-tab="nations"]');
  if (!existingBtn) {
    const chronBtn = drawer.querySelector('.tab-btn[data-tab="chronicle"]');
    if (chronBtn && chronBtn.parentElement) {
      const btn = document.createElement("button");
      btn.className = "tab-btn";
      btn.dataset.tab = "nations";
      btn.textContent = "Nations";
      chronBtn.parentElement.insertBefore(btn, chronBtn);
    }
  }

  let tabNations = document.getElementById("tab-nations");
  if (!tabNations && tabChronicle && tabChronicle.parentElement) {
    tabNations = document.createElement("div");
    tabNations.id = "tab-nations";
    tabNations.className = "hidden";
    tabChronicle.parentElement.insertBefore(tabNations, tabChronicle);
  }
  return tabNations;
}

export function bindPolityTabEvents(tabNations, getLastData) {
  if (!tabNations || tabNations.dataset.bound === "1") return;
  tabNations.dataset.bound = "1";

  tabNations.addEventListener("click", (e) => {
    const pill = e.target.closest("[data-pol-filter]");
    if (!pill) return;
    activeFilter = pill.dataset.polFilter;
    const data = getLastData();
    if (data) renderPolityTab(tabNations, data);
  });
}

// Non-invasively displays the citizen's Nation & Ruler title inside #citizen-card.
export function mountCitizenPolityObserver() {
  if (citizenHooked) return;
  citizenHooked = true;
  ensurePolityPanelStyles();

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
            setTimeout(() => updateCitizenPolityBadge(d), 0);
          })
          .catch(() => {});
      }
    } catch (_) {}
    return res;
  };
}

function updateCitizenPolityBadge(d) {
  const subEl = document.getElementById("c-sub");
  if (!subEl) return;

  let badge = document.getElementById("c-polity-badge");
  if (!d || !d.alive || !d.polityName) {
    if (badge) badge.remove();
    return;
  }

  if (!badge) {
    badge = document.createElement("div");
    badge.id = "c-polity-badge";
    badge.className = "c-polity-badge";
    subEl.insertAdjacentElement("afterend", badge);
  }

  const col = d.polityColor || "#38bdf8";
  const icon = GOV_ICONS[d.polityGov] || "⚑";
  const rulerTag = d.leaderTitle
    ? ` · <strong style="color:#fde68a">★ ${esc(d.leaderTitle)}</strong>`
    : "";

  badge.style.borderColor = col;
  badge.innerHTML =
    `<span class="pol-dot" style="background:${esc(col)}"></span>` +
    `<span>${icon} <strong>${esc(d.polityName)}</strong></span>` +
    `<span style="color:#94a3b8">(${esc(d.polityGov || "Polity")})</span>` +
    rulerTag;
}

function renderPolityCard(p, totalPop) {
  const isFallen = Boolean(p.fallenYear);
  const gov = p.displayGov || p.gov || "Polity";
  const icon = GOV_ICONS[gov] || "⚑";
  const statusCol = STATUS_COLORS[p.status] || "#94a3b8";
  const popPct = totalPop > 0 && !isFallen ? Math.round((p.pop / totalPop) * 100) : 0;
  const islandsStr = (p.islands && p.islands.length)
    ? p.islands.map((id) => `#${id}`).join(", ")
    : `#${p.capitalIsland}`;

  const leaderLine = p.leaderName
    ? `<span><strong>${esc(p.leaderTitle || "Leader")}:</strong> ${esc(p.leaderName)}</span>`
    : `<span style="color:#64748b">No active ruler</span>`;

  const relLine = p.stateReligionName
    ? ` · <span style="color:#c084fc">State Faith: ${esc(p.stateReligionName)}</span>`
    : "";

  const statusBadge = isFallen
    ? `<span class="pol-badge" style="color:#fca5a5">Fallen Y${p.fallenYear}</span>`
    : `<span class="pol-badge" style="color:${statusCol}">${esc(p.status || "Stable")}</span>`;

  const stabColor = p.stability >= 70 ? "#4ade80" : p.stability >= 45 ? "#38bdf8" : "#f87171";

  return (
    `<div class="pol-card${isFallen ? " fallen" : ""}" style="--pol-col:${esc(p.color || "#38bdf8")}">` +
    `<div class="pol-top">` +
    `<span class="pol-name"><span class="pol-dot" style="background:${esc(p.color || "#38bdf8")}"></span>${esc(p.name)}</span>` +
    statusBadge +
    `</div>` +
    `<div class="pol-sub">` +
    `<span>${icon} ${esc(gov)}</span>` +
    `<span>· Islands ${esc(islandsStr)}</span>` +
    `<span>· Est. Y${p.foundedYear}</span>` +
    `</div>` +
    `<div class="pol-sub">${leaderLine}${relLine}</div>` +
    `<div class="pol-meta-grid">` +
    `<div><div>Pop</div><div class="pol-meta-val">${p.pop}${!isFallen ? ` (${popPct}%)` : ""}</div></div>` +
    `<div><div>Treasury</div><div class="pol-meta-val" style="color:#facc15">${p.treasury}c</div></div>` +
    `<div><div>Happy</div><div class="pol-meta-val" style="color:#f472b6">${p.avgHappiness}%</div></div>` +
    `<div><div>Crime</div><div class="pol-meta-val" style="color:${p.crimeRate >= 12 ? "#f87171" : "#cbd5e1"}">${(p.crimeRate || 0).toFixed(1)}</div></div>` +
    `</div>` +
    (!isFallen
      ? `<div class="pol-stab-track" title="Stability ${p.stability}%"><div class="pol-stab-fill" style="width:${p.stability}%;background:${stabColor}"></div></div>`
      : "") +
    `</div>`
  );
}

export function renderPolityTab(container, data) {
  if (!container) return;

  const polities = data.polities || [];
  const totalPop = (data.stats && data.stats.pop) || 0;
  const living = polities.filter((p) => !p.fallenYear);
  const fallen = polities.filter((p) => Boolean(p.fallenYear));
  const governedIslands = living.reduce((acc, p) => acc + (p.islands ? p.islands.length : 0), 0);

  const summaryHTML =
    `<div class="pol-summary-grid">` +
    `<div class="kpi-box"><div class="kpi-label">Active Nations</div><div class="kpi-val" style="color:#38bdf8">${living.length}</div></div>` +
    `<div class="kpi-box"><div class="kpi-label">Islands Ruled</div><div class="kpi-val" style="color:#4ade80">${governedIslands}</div></div>` +
    `<div class="kpi-box"><div class="kpi-label">Fallen States</div><div class="kpi-val" style="color:#f87171">${fallen.length}</div></div>` +
    `</div>`;

  let segs = "";
  let legend = "";
  if (totalPop > 0) {
    for (const p of living) {
      if (p.pop <= 0) continue;
      const pct = (p.pop / totalPop) * 100;
      segs += `<div class="pol-share-seg" style="width:${pct.toFixed(2)}%;background:${esc(p.color)}" title="${esc(p.name)}: ${p.pop} (${Math.round(pct)}%)"></div>`;
      legend += `<span class="pol-legend-item"><span class="pol-dot" style="background:${esc(p.color)}"></span>${esc(p.name)} (${Math.round(pct)}%)</span>`;
    }
  }

  const shareHTML =
    `<div class="pol-share-wrap">` +
    `<div class="pol-share-bar">${segs}</div>` +
    `<div class="pol-legend">${legend || '<span style="color:#64748b">No living citizens</span>'}</div>` +
    `</div>`;

  const filterDefs = [
    { id: "living", label: `Active (${living.length})` },
    { id: "all", label: `All (${polities.length})` },
    { id: "fallen", label: `Fallen (${fallen.length})` },
  ];

  const filtersHTML =
    `<div class="pol-filters">` +
    filterDefs
      .map(
        (f) =>
          `<button class="pol-pill${activeFilter === f.id ? " active" : ""}" data-pol-filter="${f.id}">${esc(f.label)}</button>`
      )
      .join("") +
    `</div>`;

  const list =
    activeFilter === "living"
      ? living
      : activeFilter === "fallen"
        ? fallen
        : polities;

  const cardsHTML = list.length
    ? list.map((p) => renderPolityCard(p, totalPop)).join("")
    : `<div style="color:#64748b;font-size:11.5px;padding:6px 0">No nations in this category yet.</div>`;

  container.innerHTML = summaryHTML + shareHTML + filtersHTML + cardsHTML;
}