const ERA_META = [
  { id: 0, name: "Tribal", short: "Tribal", color: "#d97706" },
  { id: 1, name: "Agrarian", short: "Agrar.", color: "#65a30d" },
  { id: 2, name: "Medieval", short: "Mediev.", color: "#a855f7" },
  { id: 3, name: "Industrial", short: "Indust.", color: "#f59e0b" },
  { id: 4, name: "Modern", short: "Modern", color: "#38bdf8" },
  { id: 5, name: "Future", short: "Future", color: "#2dd4bf" },
];

const CAT_COLORS = {
  survival: "#4ade80",
  food: "#a3e635",
  civic: "#fb923c",
  maritime: "#38bdf8",
  industry: "#f59e0b",
  science: "#c084fc",
  culture: "#f472b6",
};

let activeFilter = "all";
let activeView = "tree"; // "tree" | "timeline"
let stylesInjected = false;

function esc(str) {
  return String(str ?? "")
    .replace(/&/g, "&")
    .replace(/</g, "<")
    .replace(/>/g, ">");
}

export function ensureTechPanelStyles() {
  if (stylesInjected || document.getElementById("tech-panel-styles")) {
    stylesInjected = true;
    return;
  }
  const style = document.createElement("style");
  style.id = "tech-panel-styles";
  style.textContent = `
    .tech-stepper {
      display: grid;
      grid-template-columns: repeat(6, 1fr);
      gap: 4px;
      margin-bottom: 10px;
    }
    .era-step {
      background: rgba(15, 23, 42, 0.72);
      border: 1px solid rgba(148, 163, 184, 0.22);
      border-radius: 7px;
      padding: 6px 3px;
      text-align: center;
      font-size: 10px;
      color: #64748b;
      transition: border-color 0.2s, background 0.2s;
    }
    .era-step.done {
      color: #cbd5e1;
      border-color: rgba(74, 222, 128, 0.45);
      background: rgba(20, 83, 45, 0.28);
    }
    .era-step.current {
      color: #f8fafc;
      font-weight: 600;
      border-color: var(--era-col, #38bdf8);
      background: rgba(30, 58, 138, 0.42);
      box-shadow: 0 0 0 1px var(--era-col, #38bdf8) inset;
    }
    .era-step-sub {
      font-size: 9px;
      margin-top: 2px;
      opacity: 0.85;
    }
    .tech-banner {
      border-radius: 8px;
      padding: 8px 10px;
      font-size: 11.5px;
      line-height: 1.4;
      margin-bottom: 10px;
      border: 1px solid rgba(56, 189, 248, 0.35);
      background: rgba(15, 23, 42, 0.78);
      color: #e2e8f0;
    }
    .tech-banner.warn {
      border-color: rgba(245, 158, 11, 0.55);
      background: rgba(120, 53, 15, 0.28);
      color: #fde68a;
    }
    .tech-banner.danger {
      border-color: rgba(239, 68, 68, 0.6);
      background: rgba(127, 29, 29, 0.3);
      color: #fecaca;
    }
    .tech-banner.done {
      border-color: rgba(45, 212, 191, 0.6);
      background: rgba(17, 94, 89, 0.3);
      color: #ccfbf1;
    }
    .tech-banner-title {
      font-size: 10px;
      text-transform: uppercase;
      letter-spacing: 0.06em;
      opacity: 0.78;
      margin-bottom: 2px;
    }
    .tech-toolbar {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 6px;
      margin-bottom: 8px;
      flex-wrap: wrap;
    }
    .tech-mode-group {
      display: flex;
      gap: 4px;
    }
    .tech-filters {
      display: flex;
      flex-wrap: wrap;
      gap: 4px;
      margin-bottom: 10px;
    }
    .tech-pill {
      background: rgba(30, 41, 59, 0.8);
      border: 1px solid rgba(148, 163, 184, 0.24);
      color: #cbd5e1;
      border-radius: 999px;
      padding: 3px 8px;
      font-size: 10.5px;
      cursor: pointer;
    }
    .tech-pill:hover {
      border-color: #38bdf8;
      color: #f8fafc;
    }
    .tech-pill.active {
      background: rgba(14, 165, 233, 0.25);
      border-color: #38bdf8;
      color: #f8fafc;
      font-weight: 600;
    }
    .tech-era-hdr {
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: 11px;
      font-weight: 600;
      letter-spacing: 0.04em;
      text-transform: uppercase;
      margin: 12px 0 6px;
      padding-bottom: 4px;
      border-bottom: 1px solid rgba(148, 163, 184, 0.2);
    }
    .tech-card {
      background: rgba(15, 23, 42, 0.72);
      border: 1px solid rgba(148, 163, 184, 0.18);
      border-left: 3px solid #475569;
      border-radius: 7px;
      padding: 7px 9px;
      margin-bottom: 6px;
      font-size: 11.5px;
    }
    .tech-card.unlocked {
      border-left-color: #4ade80;
      background: rgba(20, 83, 45, 0.18);
    }
    .tech-card.active {
      border-left-color: #38bdf8;
      background: rgba(14, 116, 144, 0.2);
    }
    .tech-card.locked {
      opacity: 0.62;
    }
    .tech-card-top {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 6px;
    }
    .tech-name {
      font-weight: 600;
      color: #f8fafc;
      display: flex;
      align-items: center;
      gap: 5px;
    }
    .tech-cat-dot {
      width: 7px;
      height: 7px;
      border-radius: 50%;
      display: inline-block;
      flex-shrink: 0;
    }
    .tech-badge {
      font-size: 10px;
      padding: 1px 6px;
      border-radius: 999px;
      white-space: nowrap;
      background: rgba(51, 65, 85, 0.7);
      color: #cbd5e1;
    }
    .tech-badge.unlocked {
      background: rgba(34, 197, 94, 0.22);
      color: #86efac;
    }
    .tech-badge.active {
      background: rgba(56, 189, 248, 0.22);
      color: #7dd3fc;
    }
    .tech-unlocks {
      color: #94a3b8;
      font-size: 10.8px;
      margin-top: 3px;
    }
    .tech-meta {
      display: flex;
      flex-wrap: wrap;
      gap: 4px;
      margin-top: 5px;
      font-size: 10px;
      color: #94a3b8;
    }
    .tech-prereq {
      padding: 1px 5px;
      border-radius: 4px;
      background: rgba(51, 65, 85, 0.55);
      color: #94a3b8;
    }
    .tech-prereq.met {
      background: rgba(34, 197, 94, 0.16);
      color: #86efac;
    }
    .tech-prog-track {
      height: 5px;
      background: rgba(51, 65, 85, 0.75);
      border-radius: 999px;
      overflow: hidden;
      margin-top: 6px;
    }
    .tech-prog-fill {
      height: 100%;
      background: linear-gradient(90deg, #0ea5e9, #38bdf8);
      border-radius: 999px;
    }
    .tech-timeline {
      list-style: none;
      margin: 0;
      padding: 0;
    }
    .tech-tl-item {
      border-left: 2px solid #38bdf8;
      padding: 4px 0 8px 10px;
      margin-left: 4px;
      position: relative;
      font-size: 11.5px;
    }
    .tech-tl-item::before {
      content: "";
      position: absolute;
      left: -5px;
      top: 7px;
      width: 8px;
      height: 8px;
      border-radius: 50%;
      background: var(--era-col, #38bdf8);
    }
    .tech-tl-meta {
      font-size: 10px;
      color: #94a3b8;
    }
    .kpi-box.clickable {
      cursor: pointer;
    }
    .kpi-box.clickable:hover {
      border-color: #38bdf8;
    }
  `;
  document.head.appendChild(style);
  stylesInjected = true;
}

export function ensureTechTabDOM(drawer, tabChronicle) {
  ensureTechPanelStyles();

  const existingBtn = drawer.querySelector('.tab-btn[data-tab="tech"]');
  if (!existingBtn) {
    const firstTab = drawer.querySelector(".tab-btn");
    if (firstTab && firstTab.parentElement) {
      const btn = document.createElement("button");
      btn.className = "tab-btn";
      btn.dataset.tab = "tech";
      btn.textContent = "Tech Tree";
      firstTab.parentElement.insertBefore(btn, firstTab.nextSibling);
    }
  }

  let tabTech = document.getElementById("tab-tech");
  if (!tabTech && tabChronicle && tabChronicle.parentElement) {
    tabTech = document.createElement("div");
    tabTech.id = "tab-tech";
    tabTech.className = "hidden";
    tabChronicle.parentElement.insertBefore(tabTech, tabChronicle);
  }
  return tabTech;
}

export function bindTechTabEvents(tabTech, getLastData) {
  if (!tabTech || tabTech.dataset.bound === "1") return;
  tabTech.dataset.bound = "1";

  tabTech.addEventListener("click", (e) => {
    const modeBtn = e.target.closest("[data-tech-view]");
    if (modeBtn) {
      activeView = modeBtn.dataset.techView;
      const data = getLastData();
      if (data) renderTechTab(tabTech, data);
      return;
    }
    const filterBtn = e.target.closest("[data-tech-filter]");
    if (filterBtn) {
      activeFilter = filterBtn.dataset.techFilter;
      const data = getLastData();
      if (data) renderTechTab(tabTech, data);
    }
  });
}

function bottleneckTone(text, unlockedCount, totalCount) {
  if (unlockedCount >= totalCount && totalCount > 0) return "done";
  const lower = String(text || "").toLowerCase();
  if (lower.includes("crisis") || lower.includes("extinct")) return "danger";
  if (lower.includes("fading") || lower.includes("stagnation") || lower.includes("idle")) return "warn";
  return "";
}

function renderCard(t, nameByID, unlockedSet) {
  const stateCls = t.unlocked ? "unlocked" : t.available ? "active" : "locked";
  const catCol = CAT_COLORS[t.cat] || "#94a3b8";

  let badge = `<span class="tech-badge">Locked</span>`;
  if (t.unlocked) {
    badge = `<span class="tech-badge unlocked">✓ Y${t.year}</span>`;
  } else if (t.available) {
    badge = t.pct > 0
      ? `<span class="tech-badge active">${t.pct}%</span>`
      : `<span class="tech-badge active">Ready</span>`;
  }

  let prereqHTML = "";
  if (t.prereqs && t.prereqs.length) {
    const chips = t.prereqs
      .map((pid) => {
        const met = unlockedSet.has(pid);
        const label = nameByID.get(pid) || pid;
        return `<span class="tech-prereq${met ? " met" : ""}">${met ? "✓ " : ""}${esc(label)}</span>`;
      })
      .join("");
    prereqHTML = `<div class="tech-meta"><span>Requires</span>${chips}</div>`;
  }

  let footerHTML = "";
  if (t.unlocked) {
    footerHTML = `<div class="tech-meta" style="color:#86efac">Discovered Year ${t.year} by ${esc(t.discoverer || "Citizens")}${t.originIsland ? ` on Island #${t.originIsland}` : ""}</div>` +
      (t.knownOn?.length ? `<div class="tech-meta">Known on ${t.knownOn.map(id => `Island #${id}`).join(", ")}</div>` : "");
  } else if (t.available) {
    footerHTML =
      `<div class="tech-prog-track"><div class="tech-prog-fill" style="width:${t.pct}%"></div></div>` +
      `<div class="tech-meta"><span>${t.researching ? "Studied today" : "No study today"}${t.readyOn?.length ? ` · Ready on ${t.readyOn.map(id => `Island #${id}`).join(", ")}` : ""}</span><span>${t.progress} / ${t.cost}</span></div>`;
  }

  return (
    `<div class="tech-card ${stateCls}">` +
    `<div class="tech-card-top">` +
    `<span class="tech-name"><span class="tech-cat-dot" style="background:${catCol}" title="${esc(t.cat)}"></span>${esc(t.name)}</span>` +
    badge +
    `</div>` +
    `<div class="tech-unlocks">${esc(t.unlocks)}</div>` +
    prereqHTML +
    (t.requiredEra ? `<div class="tech-meta">Previous era requirement · All ${esc(t.requiredEra)} discoveries</div>` : "") +
    (t.eraBlockedOn?.length ? `<div class="tech-meta">Previous era incomplete on ${t.eraBlockedOn.map(id => `Island #${id}`).join(", ")}</div>` : "") +
    footerHTML +
    `</div>`
  );
}

export function renderTechTab(container, data) {
  if (!container) return;

  const techs = data.techs || [];
  const stats = data.stats || {};
  const currEra = stats.era || 0;
  const totalCount = techs.length || stats.techTotal || 0;

  const unlockedSet = new Set();
  const nameByID = new Map();
  const unlockedByEra = [0, 0, 0, 0, 0, 0];
  const totalByEra = [0, 0, 0, 0, 0, 0];

  for (let i = 0; i < techs.length; i++) {
    const t = techs[i];
    nameByID.set(t.id, t.name);
    if (t.era >= 0 && t.era < 6) {
      totalByEra[t.era]++;
      if (t.unlocked) unlockedByEra[t.era]++;
    }
    if (t.unlocked) unlockedSet.add(t.id);
  }

  const unlockedCount = unlockedSet.size;

  // 1. 6-Era Progress Stepper
  const stepperHTML =
    `<div class="tech-stepper">` +
    ERA_META.map((em) => {
      const cls = em.id < currEra ? "done" : em.id === currEra ? "current" : "";
      let sub = `${unlockedByEra[em.id]}/${totalByEra[em.id]}`;
      if (em.id === currEra + 1) {
        sub = `${unlockedByEra[em.id]}/2 unlock`;
      }
      return (
        `<div class="era-step ${cls}" style="--era-col:${em.color}" title="${em.name} Era (${unlockedByEra[em.id]}/${totalByEra[em.id]} techs)">` +
        `<div>${em.short}</div>` +
        `<div class="era-step-sub">${sub}</div>` +
        `</div>`
      );
    }).join("") +
    `</div>`;

  // 2. Research Pulse / Bottleneck Banner
  const bottleneck = data.techBottleneck || "Waiting for citizen inspiration";
  const tone = bottleneckTone(bottleneck, unlockedCount, totalCount);
  const bannerHTML =
    `<div class="tech-banner ${tone}">` +
    `<div class="tech-banner-title">Research Pulse · ${unlockedCount}/${totalCount} Discovered (${esc(stats.eraName || "Tribal")} Era)</div>` +
    `<div>${esc(bottleneck)}</div>` +
    `</div>`;

  // 3. View Mode Toggle (Tree vs Timeline)
  const toolbarHTML =
    `<div class="tech-toolbar">` +
    `<div class="tech-mode-group">` +
    `<button class="tech-pill${activeView === "tree" ? " active" : ""}" data-tech-view="tree">Discovery Graph</button>` +
    `<button class="tech-pill${activeView === "timeline" ? " active" : ""}" data-tech-view="timeline">Era Timeline (${unlockedCount})</button>` +
    `</div>` +
    `<span style="font-size:10.5px;color:#94a3b8">Topics require direct prerequisites and all discoveries from the previous era</span>` +
    `</div>`;

  // 4. Timeline View
  if (activeView === "timeline") {
    const unlockedList = techs
      .filter((t) => t.unlocked)
      .sort((a, b) => (b.year - a.year) || (b.era - a.era));

    let tlBody = `<div style="color:#64748b;font-size:11.5px;padding:6px 0">No discoveries made yet. Citizens are still surviving in the Tribal Era.</div>`;
    if (unlockedList.length) {
      tlBody =
        `<ul class="tech-timeline">` +
        unlockedList
          .map((t) => {
            const em = ERA_META[t.era] || ERA_META[0];
            return (
              `<li class="tech-tl-item" style="--era-col:${em.color}">` +
              `<div class="tech-tl-meta">Year ${t.year} · <span style="color:${em.color}">${esc(t.eraName)} Era</span> · ${esc(t.cat)}</div>` +
              `<div style="font-weight:600;color:#f8fafc">${esc(t.name)}</div>` +
              `<div style="color:#94a3b8;font-size:10.8px">${esc(t.unlocks)}</div>` +
              `<div style="color:#86efac;font-size:10px;margin-top:2px">Discovered by ${esc(t.discoverer || "Citizens")}</div>` +
              `</li>`
            );
          })
          .join("") +
        `</ul>`;
    }

    container.innerHTML = stepperHTML + bannerHTML + toolbarHTML + tlBody;
    return;
  }

  // 5. Discovery Graph View with Filter Pills
  const filterDefs = [
    { id: "all", label: "All" },
    { id: "active", label: "Active" },
    { id: "unlocked", label: `Unlocked (${unlockedCount})` },
    ...ERA_META.map((em) => ({ id: `era:${em.id}`, label: em.short })),
  ];

  const filtersHTML =
    `<div class="tech-filters">` +
    filterDefs
      .map(
        (f) =>
          `<button class="tech-pill${activeFilter === f.id ? " active" : ""}" data-tech-filter="${f.id}">${esc(f.label)}</button>`
      )
      .join("") +
    `</div>`;

  // Highlight in-progress sparks at the top when viewing "All"
  let activeSparksHTML = "";
  if (activeFilter === "all") {
    const sparks = techs
      .filter((t) => t.available && t.pct > 0)
      .sort((a, b) => b.pct - a.pct);
    if (sparks.length) {
      activeSparksHTML =
        `<div class="tech-era-hdr" style="color:#38bdf8;margin-top:4px">` +
        `<span>Active Breakthroughs</span><span>${sparks.length} in progress</span>` +
        `</div>` +
        sparks.map((t) => renderCard(t, nameByID, unlockedSet)).join("");
    }
  }

  const matchesFilter = (t) => {
    if (activeFilter === "all") return true;
    if (activeFilter === "active") return t.available;
    if (activeFilter === "unlocked") return t.unlocked;
    if (activeFilter.startsWith("era:")) {
      return t.era === Number(activeFilter.slice(4));
    }
    return true;
  };

  let groupsHTML = "";
  for (let eIdx = 0; eIdx < ERA_META.length; eIdx++) {
    const em = ERA_META[eIdx];
    const list = techs.filter((t) => t.era === em.id && matchesFilter(t));
    if (!list.length) continue;

    groupsHTML +=
      `<div class="tech-era-hdr" style="color:${em.color}">` +
      `<span>Era ${em.id} · ${em.name}</span>` +
      `<span>${unlockedByEra[em.id]}/${totalByEra[em.id]}</span>` +
      `</div>` +
      list.map((t) => renderCard(t, nameByID, unlockedSet)).join("");
  }

  if (!groupsHTML) {
    groupsHTML = `<div style="color:#64748b;font-size:11.5px;padding:6px 0">No technologies match this filter yet.</div>`;
  }

  container.innerHTML = stepperHTML + bannerHTML + toolbarHTML + filtersHTML + activeSparksHTML + groupsHTML;
}