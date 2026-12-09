const TYPE_META = {
  Animism: { icon: "🌿", color: "#4ade80" },
  Polytheism: { icon: "⚡", color: "#f59e0b" },
  Monotheism: { icon: "✦", color: "#38bdf8" },
  Philosophy: { icon: "◈", color: "#c084fc" },
};

let activeFilter = "all";
let stylesInjected = false;
let citizenHooked = false;

function esc(str) {
  return String(str ?? "")
    .replace(/&/g, "&")
    .replace(/</g, "<")
    .replace(/>/g, ">");
}

export function ensureReligionPanelStyles() {
  if (stylesInjected || document.getElementById("religion-panel-styles")) {
    stylesInjected = true;
    return;
  }
  const style = document.createElement("style");
  style.id = "religion-panel-styles";
  style.textContent = `
    .rel-summary-grid {
      display: grid;
      grid-template-columns: repeat(3, 1fr);
      gap: 6px;
      margin-bottom: 10px;
    }
    .rel-share-wrap {
      margin-bottom: 10px;
    }
    .rel-share-bar {
      display: flex;
      height: 10px;
      border-radius: 999px;
      overflow: hidden;
      background: rgba(51, 65, 85, 0.75);
      border: 1px solid rgba(148, 163, 184, 0.22);
    }
    .rel-share-seg {
      height: 100%;
      min-width: 2px;
      transition: width 0.25s ease;
    }
    .rel-share-legend {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      margin-top: 6px;
      font-size: 10.5px;
      color: #cbd5e1;
    }
    .rel-legend-item {
      display: inline-flex;
      align-items: center;
      gap: 4px;
    }
    .rel-dot {
      width: 8px;
      height: 8px;
      border-radius: 50%;
      display: inline-block;
      flex-shrink: 0;
    }
    .rel-filters {
      display: flex;
      flex-wrap: wrap;
      gap: 4px;
      margin-bottom: 10px;
    }
    .rel-pill {
      background: rgba(30, 41, 59, 0.8);
      border: 1px solid rgba(148, 163, 184, 0.24);
      color: #cbd5e1;
      border-radius: 999px;
      padding: 3px 8px;
      font-size: 10.5px;
      cursor: pointer;
    }
    .rel-pill:hover {
      border-color: #c084fc;
      color: #f8fafc;
    }
    .rel-pill.active {
      background: rgba(192, 132, 252, 0.22);
      border-color: #c084fc;
      color: #f8fafc;
      font-weight: 600;
    }
    .rel-card {
      background: rgba(15, 23, 42, 0.74);
      border: 1px solid rgba(148, 163, 184, 0.2);
      border-left: 3px solid var(--rel-col, #c084fc);
      border-radius: 7px;
      padding: 8px 10px;
      margin-bottom: 7px;
      font-size: 11.5px;
    }
    .rel-card.extinct {
      opacity: 0.64;
      border-left-style: dashed;
    }
    .rel-card-top {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 6px;
    }
    .rel-name {
      font-weight: 600;
      color: #f8fafc;
      display: flex;
      align-items: center;
      gap: 5px;
    }
    .rel-type-badge {
      font-size: 10px;
      padding: 1px 6px;
      border-radius: 999px;
      background: rgba(51, 65, 85, 0.72);
      color: #e2e8f0;
      white-space: nowrap;
    }
    .rel-tenet {
      color: #cbd5e1;
      font-style: italic;
      font-size: 11px;
      margin-top: 4px;
    }
    .rel-origin {
      color: #94a3b8;
      font-size: 10.5px;
      margin-top: 4px;
      line-height: 1.35;
    }
    .rel-stats-row {
      display: flex;
      flex-wrap: wrap;
      gap: 10px;
      margin-top: 6px;
      font-size: 10.5px;
      color: #9fb7d3;
    }
    .rel-prog-track {
      height: 5px;
      background: rgba(51, 65, 85, 0.75);
      border-radius: 999px;
      overflow: hidden;
      margin-top: 6px;
    }
    .rel-prog-fill {
      height: 100%;
      background: var(--rel-col, #c084fc);
      border-radius: 999px;
    }
    .rel-section-hdr {
      font-size: 10.5px;
      font-weight: 600;
      letter-spacing: 0.05em;
      text-transform: uppercase;
      color: #94a3b8;
      margin: 10px 0 6px;
      padding-bottom: 3px;
      border-bottom: 1px solid rgba(148, 163, 184, 0.2);
    }
    .c-faith-badge {
      display: inline-flex;
      align-items: center;
      gap: 5px;
      margin-top: 5px;
      margin-bottom: 4px;
      padding: 2px 8px;
      border-radius: 999px;
      font-size: 10.5px;
      background: rgba(15, 23, 42, 0.85);
      border: 1px solid rgba(148, 163, 184, 0.28);
      color: #e2e8f0;
    }
  `;
  document.head.appendChild(style);
  stylesInjected = true;
}

export function ensureReligionTabDOM(drawer, tabChronicle) {
  ensureReligionPanelStyles();

  const existingBtn = drawer.querySelector('.tab-btn[data-tab="faith"]');
  if (!existingBtn) {
    const chronBtn = drawer.querySelector('.tab-btn[data-tab="chronicle"]');
    if (chronBtn && chronBtn.parentElement) {
      const btn = document.createElement("button");
      btn.className = "tab-btn";
      btn.dataset.tab = "faith";
      btn.textContent = "Faiths";
      chronBtn.parentElement.insertBefore(btn, chronBtn);
    }
  }

  let tabFaith = document.getElementById("tab-faith");
  if (!tabFaith && tabChronicle && tabChronicle.parentElement) {
    tabFaith = document.createElement("div");
    tabFaith.id = "tab-faith";
    tabFaith.className = "hidden";
    tabChronicle.parentElement.insertBefore(tabFaith, tabChronicle);
  }
  return tabFaith;
}

export function bindReligionTabEvents(tabFaith, getLastData) {
  if (!tabFaith || tabFaith.dataset.bound === "1") return;
  tabFaith.dataset.bound = "1";

  tabFaith.addEventListener("click", (e) => {
    const pill = e.target.closest("[data-rel-filter]");
    if (!pill) return;
    activeFilter = pill.dataset.relFilter;
    const data = getLastData();
    if (data) renderReligionTab(tabFaith, data);
  });
}

// Non-invasively displays the citizen's emergent faith inside #citizen-card without editing web/app.js.
export function mountCitizenFaithObserver() {
  if (citizenHooked) return;
  citizenHooked = true;
  ensureReligionPanelStyles();

  const origFetch = window.fetch.bind(window);
  window.fetch = async (...args) => {
    const res = await origFetch(...args);
    try {
      const url = typeof args[0] === "string" ? args[0] : (args[0] && args[0].url) || "";
      if (url.includes("/api/citizen") && res.ok) {
        res
          .clone()
          .json()
          .then((d) => updateCitizenFaithBadge(d))
          .catch(() => {});
      }
    } catch (_) {}
    return res;
  };
}

function updateCitizenFaithBadge(d) {
  const subEl = document.getElementById("c-sub");
  if (!subEl) return;

  let badge = document.getElementById("c-faith-badge");
  if (!d || !d.alive) {
    if (badge) badge.remove();
    return;
  }

  if (!badge) {
    badge = document.createElement("div");
    badge.id = "c-faith-badge";
    badge.className = "c-faith-badge";
    subEl.insertAdjacentElement("afterend", badge);
  }

  if (d.religionName) {
    const col = d.religionColor || "#c084fc";
    const meta = TYPE_META[d.religionType] || { icon: "✦" };
    badge.style.borderColor = col;
    badge.innerHTML =
      `<span class="rel-dot" style="background:${esc(col)}"></span>` +
      `<span>${meta.icon} <strong>${esc(d.religionName)}</strong></span>` +
      `<span style="color:#94a3b8">· ${esc(d.religionType || "Faith")}</span>`;
  } else {
    badge.style.borderColor = "rgba(148, 163, 184, 0.25)";
    badge.innerHTML = `<span class="rel-dot" style="background:#64748b"></span><span style="color:#94a3b8">Unaffiliated / Secular</span>`;
  }
}

function renderReligionCard(r, totalPop) {
  const isExtinct = Boolean(r.extinctYear);
  const pct = totalPop > 0 && !isExtinct ? Math.round((r.followers / totalPop) * 100) : 0;
  const meta = TYPE_META[r.type] || { icon: "✦", color: r.color || "#c084fc" };
  const statusBadge = isExtinct
    ? `<span class="rel-type-badge" style="color:#fca5a5">Extinct Y${r.extinctYear}</span>`
    : `<span class="rel-type-badge" style="color:${esc(r.color)}">${meta.icon} ${esc(r.type)}</span>`;

  const barHTML = !isExtinct
    ? `<div class="rel-prog-track"><div class="rel-prog-fill" style="width:${pct}%"></div></div>`
    : "";

  return (
    `<div class="rel-card${isExtinct ? " extinct" : ""}" style="--rel-col:${esc(r.color || "#c084fc")}">` +
    `<div class="rel-card-top">` +
    `<span class="rel-name"><span class="rel-dot" style="background:${esc(r.color || "#c084fc")}"></span>${esc(r.name)}</span>` +
    statusBadge +
    `</div>` +
    `<div class="rel-tenet">“${esc(r.tenet)}”</div>` +
    `<div class="rel-origin">Founded Year ${r.foundedYear} on Island #${r.homeIsland} by <strong>${esc(r.founderName)}</strong> while ${esc(r.origin)}.</div>` +
    `<div class="rel-stats-row">` +
    `<span>Followers: <strong style="color:#f8fafc">${r.followers}</strong>${!isExtinct ? ` (${pct}%)` : ""}</span>` +
    `<span>Peak: ${r.peakFollowers}</span>` +
    `<span>Sacred Sites: ${r.sites}</span>` +
    `</div>` +
    barHTML +
    `</div>`
  );
}

export function renderReligionTab(container, data) {
  if (!container) return;

  const rels = data.religions || [];
  const totalPop = (data.stats && data.stats.pop) || 0;
  const secular = data.secularCount ?? totalPop;
  const living = rels.filter((r) => !r.extinctYear);
  const extinct = rels.filter((r) => Boolean(r.extinctYear));
  const secularPct = totalPop > 0 ? Math.round((secular / totalPop) * 100) : 100;

  const summaryHTML =
    `<div class="rel-summary-grid">` +
    `<div class="kpi-box"><div class="kpi-label">Living Faiths</div><div class="kpi-val" style="color:#c084fc">${living.length}</div></div>` +
    `<div class="kpi-box"><div class="kpi-label">Secular</div><div class="kpi-val" style="color:#94a3b8">${secular} (${secularPct}%)</div></div>` +
    `<div class="kpi-box"><div class="kpi-label">Extinct</div><div class="kpi-val" style="color:#f87171">${extinct.length}</div></div>` +
    `</div>`;

  let segs = "";
  let legend = "";
  if (totalPop > 0) {
    for (const r of living) {
      if (r.followers <= 0) continue;
      const pct = (r.followers / totalPop) * 100;
      segs += `<div class="rel-share-seg" style="width:${pct.toFixed(2)}%;background:${esc(r.color)}" title="${esc(r.name)}: ${r.followers} (${Math.round(pct)}%)"></div>`;
      legend += `<span class="rel-legend-item"><span class="rel-dot" style="background:${esc(r.color)}"></span>${esc(r.name)} (${Math.round(pct)}%)</span>`;
    }
    if (secular > 0) {
      const spct = (secular / totalPop) * 100;
      segs += `<div class="rel-share-seg" style="width:${spct.toFixed(2)}%;background:#475569" title="Secular: ${secular} (${Math.round(spct)}%)"></div>`;
      legend += `<span class="rel-legend-item"><span class="rel-dot" style="background:#475569"></span>Secular (${Math.round(spct)}%)</span>`;
    }
  }

  const shareHTML =
    `<div class="rel-share-wrap">` +
    `<div class="rel-share-bar">${segs}</div>` +
    `<div class="rel-share-legend">${legend || '<span style="color:#64748b">No living citizens</span>'}</div>` +
    `</div>`;

  const filterDefs = [
    { id: "all", label: `All (${rels.length})` },
    { id: "living", label: `Living (${living.length})` },
    { id: "extinct", label: `Extinct (${extinct.length})` },
    { id: "Animism", label: "Animism" },
    { id: "Polytheism", label: "Polytheism" },
    { id: "Monotheism", label: "Monotheism" },
    { id: "Philosophy", label: "Philosophy" },
  ];

  const filtersHTML =
    `<div class="rel-filters">` +
    filterDefs
      .map(
        (f) =>
          `<button class="rel-pill${activeFilter === f.id ? " active" : ""}" data-rel-filter="${esc(f.id)}">${esc(f.label)}</button>`
      )
      .join("") +
    `</div>`;

  const matches = (r) => {
    if (activeFilter === "all") return true;
    if (activeFilter === "living") return !r.extinctYear;
    if (activeFilter === "extinct") return Boolean(r.extinctYear);
    return r.type === activeFilter;
  };

  const filteredLiving = living.filter(matches);
  const filteredExtinct = extinct.filter(matches);

  let bodyHTML = "";
  if (rels.length === 0) {
    bodyHTML =
      `<div class="tech-banner" style="margin-top:4px">` +
      `<div class="tech-banner-title">No Organized Faiths Yet</div>` +
      `<div>Citizens begin unaffiliated. Spiritual or philosophical movements emerge organically when individuals experience awe, hardship, or deep inquiry.</div>` +
      `</div>`;
  } else {
    if (filteredLiving.length) {
      bodyHTML +=
        `<div class="rel-section-hdr">Living Movements (${filteredLiving.length})</div>` +
        filteredLiving.map((r) => renderReligionCard(r, totalPop)).join("");
    }
    if (filteredExtinct.length) {
      bodyHTML +=
        `<div class="rel-section-hdr">Extinct Traditions (${filteredExtinct.length})</div>` +
        filteredExtinct.map((r) => renderReligionCard(r, totalPop)).join("");
    }
    if (!bodyHTML) {
      bodyHTML = `<div style="color:#64748b;font-size:11.5px;padding:6px 0">No movements match this filter yet.</div>`;
    }
  }

  container.innerHTML = summaryHTML + shareHTML + filtersHTML + bodyHTML;
}