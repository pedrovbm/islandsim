const STATE_STYLE = {
  Alliance: { color: "#4ade80", bg: "rgba(34, 197, 94, 0.18)", icon: "🤝" },
  "Trade Pact": { color: "#38bdf8", bg: "rgba(56, 189, 248, 0.18)", icon: "⛵" },
  Neutral: { color: "#94a3b8", bg: "rgba(100, 116, 139, 0.22)", icon: "⚖" },
  Rivalry: { color: "#f59e0b", bg: "rgba(245, 158, 11, 0.2)", icon: "⚡" },
  "At War": { color: "#f87171", bg: "rgba(239, 68, 68, 0.24)", icon: "⚔" },
};

let activeView = "live"; // "live" | "history"
let stylesInjected = false;

function esc(str) {
  return String(str ?? "")
    .replace(/&/g, "&")
    .replace(/</g, "<")
    .replace(/>/g, ">");
}

export function ensureDiplomacyStyles() {
  if (stylesInjected || document.getElementById("diplomacy-panel-styles")) {
    stylesInjected = true;
    return;
  }
  const style = document.createElement("style");
  style.id = "diplomacy-panel-styles";
  style.textContent = `
    .chron-item.cat-war {
      border-left-color: #ef4444 !important;
      background: rgba(127, 29, 29, 0.22);
    }
    .dip-climate {
      border-radius: 8px;
      padding: 8px 11px;
      margin-bottom: 10px;
      border: 1px solid rgba(56, 189, 248, 0.35);
      background: rgba(15, 23, 42, 0.78);
    }
    .dip-climate.peace {
      border-color: rgba(74, 222, 128, 0.48);
      background: rgba(20, 83, 45, 0.24);
    }
    .dip-climate.tense {
      border-color: rgba(245, 158, 11, 0.5);
      background: rgba(120, 53, 15, 0.24);
    }
    .dip-climate.war {
      border-color: rgba(239, 68, 68, 0.65);
      background: rgba(127, 29, 29, 0.32);
    }
    .dip-climate-lbl {
      font-size: 10px;
      text-transform: uppercase;
      letter-spacing: 0.06em;
      color: #94a3b8;
    }
    .dip-climate-val {
      font-size: 14px;
      font-weight: 700;
      color: #f8fafc;
      margin-top: 2px;
    }
    .dip-kpi-grid {
      display: grid;
      grid-template-columns: repeat(3, 1fr);
      gap: 6px;
      margin-bottom: 10px;
    }
    .dip-tabs {
      display: flex;
      gap: 5px;
      margin-bottom: 10px;
    }
    .dip-pill {
      background: rgba(30, 41, 59, 0.8);
      border: 1px solid rgba(148, 163, 184, 0.24);
      color: #cbd5e1;
      border-radius: 999px;
      padding: 3px 9px;
      font-size: 10.5px;
      cursor: pointer;
    }
    .dip-pill.active {
      background: rgba(56, 189, 248, 0.22);
      border-color: #38bdf8;
      color: #f8fafc;
      font-weight: 600;
    }
    .dip-sec-hdr {
      font-size: 10.5px;
      font-weight: 600;
      letter-spacing: 0.05em;
      text-transform: uppercase;
      color: #94a3b8;
      margin: 10px 0 6px;
      padding-bottom: 3px;
      border-bottom: 1px solid rgba(148, 163, 184, 0.2);
    }
    .war-card {
      background: rgba(15, 23, 42, 0.8);
      border: 1px solid rgba(239, 68, 68, 0.45);
      border-left: 3px solid #ef4444;
      border-radius: 7px;
      padding: 8px 10px;
      margin-bottom: 8px;
      font-size: 11.5px;
    }
    .war-card.ended {
      border-color: rgba(148, 163, 184, 0.24);
      border-left-color: #64748b;
      opacity: 0.8;
    }
    .war-parties {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 6px;
      font-weight: 700;
      color: #f8fafc;
    }
    .war-party {
      display: inline-flex;
      align-items: center;
      gap: 4px;
    }
    .war-dot {
      width: 8px;
      height: 8px;
      border-radius: 50%;
      display: inline-block;
      flex-shrink: 0;
    }
    .war-cause {
      font-size: 10.5px;
      color: #fca5a5;
      margin-top: 3px;
    }
    .war-bar-wrap {
      position: relative;
      height: 7px;
      border-radius: 999px;
      background: rgba(51, 65, 85, 0.8);
      overflow: hidden;
      margin: 6px 0;
    }
    .war-bar-mid {
      position: absolute;
      left: 50%;
      top: 0;
      bottom: 0;
      width: 1px;
      background: rgba(248, 250, 252, 0.65);
    }
    .war-bar-fill {
      position: absolute;
      top: 0;
      bottom: 0;
    }
    .war-meta {
      display: flex;
      flex-wrap: wrap;
      gap: 9px;
      font-size: 10.5px;
      color: #94a3b8;
      margin-top: 4px;
    }
    .war-atomic {
      display: inline-block;
      padding: 1px 6px;
      border-radius: 999px;
      font-size: 9.5px;
      font-weight: 700;
      background: rgba(239, 68, 68, 0.28);
      color: #fde047;
      border: 1px solid rgba(250, 204, 21, 0.55);
    }
    .rel-row-card {
      background: rgba(15, 23, 42, 0.72);
      border: 1px solid rgba(148, 163, 184, 0.18);
      border-radius: 7px;
      padding: 7px 9px;
      margin-bottom: 6px;
      font-size: 11px;
    }
    .rel-row-top {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 6px;
    }
    .rel-state-chip {
      font-size: 10px;
      padding: 1px 7px;
      border-radius: 999px;
      font-weight: 600;
      white-space: nowrap;
    }
    .rel-row-sub {
      display: flex;
      justify-content: space-between;
      font-size: 10px;
      color: #94a3b8;
      margin-top: 4px;
    }
  `;
  document.head.appendChild(style);
  stylesInjected = true;
}

export function ensureDiplomacyTabDOM(drawer, tabChronicle) {
  ensureDiplomacyStyles();

  const existingBtn = drawer.querySelector('.tab-btn[data-tab="diplomacy"]');
  if (!existingBtn) {
    const chronBtn = drawer.querySelector('.tab-btn[data-tab="chronicle"]');
    if (chronBtn && chronBtn.parentElement) {
      const btn = document.createElement("button");
      btn.className = "tab-btn";
      btn.dataset.tab = "diplomacy";
      btn.textContent = "Diplomacy";
      chronBtn.parentElement.insertBefore(btn, chronBtn);
    }
  }

  // Also inject a "War" category filter into Chronicle filters if missing.
  const chronFilters = document.getElementById("chron-filters");
  if (chronFilters && !chronFilters.querySelector('.filter-pill[data-cat="war"]')) {
    const pill = document.createElement("button");
    pill.className = "filter-pill";
    pill.dataset.cat = "war";
    pill.textContent = "War";
    chronFilters.appendChild(pill);
  }

  let tabDip = document.getElementById("tab-diplomacy");
  if (!tabDip && tabChronicle && tabChronicle.parentElement) {
    tabDip = document.createElement("div");
    tabDip.id = "tab-diplomacy";
    tabDip.className = "hidden";
    tabChronicle.parentElement.insertBefore(tabDip, tabChronicle);
  }
  return tabDip;
}

export function bindDiplomacyTabEvents(tabDip, getLastData) {
  if (!tabDip || tabDip.dataset.bound === "1") return;
  tabDip.dataset.bound = "1";

  tabDip.addEventListener("click", (e) => {
    const pill = e.target.closest("[data-dip-view]");
    if (!pill) return;
    activeView = pill.dataset.dipView;
    const data = getLastData();
    if (data) renderDiplomacyTab(tabDip, data);
  });
}

function climateTone(climate) {
  const c = String(climate || "").toLowerCase();
  if (c.includes("war") || c.includes("atomic")) return "war";
  if (c.includes("rivalry") || c.includes("tense")) return "tense";
  if (c.includes("peace") || c.includes("unified")) return "peace";
  return "";
}

function renderWarCard(w) {
  const score = Math.max(-100, Math.min(100, w.warScore || 0));
  const halfW = Math.abs(score) * 0.5;
  const barStyle =
    score >= 0
      ? `left:50%;width:${halfW}%;background:${esc(w.attackerColor || "#ef4444")}`
      : `left:${50 - halfW}%;width:${halfW}%;background:${esc(w.defenderColor || "#38bdf8")}`;

  const atomicTag = w.atomicUsed ? ` <span class="war-atomic">☢ ATOMIC</span>` : "";
  const years = w.active ? `Y${w.startYear}–Present` : `Y${w.startYear}–Y${w.endYear || w.startYear}`;

  return (
    `<div class="war-card${w.active ? "" : " ended"}">` +
    `<div class="war-parties">` +
    `<span class="war-party"><span class="war-dot" style="background:${esc(w.attackerColor)}"></span>${esc(w.attackerName)}</span>` +
    `<span style="color:#94a3b8;font-size:10px">vs</span>` +
    `<span class="war-party">${esc(w.defenderName)}<span class="war-dot" style="background:${esc(w.defenderColor)}"></span></span>` +
    `</div>` +
    `<div class="war-cause">Cause: ${esc(w.cause)} · ${years}${atomicTag}</div>` +
    (w.active
      ? `<div class="war-bar-wrap" title="War Score: ${score > 0 ? "+" : ""}${score}"><div class="war-bar-fill" style="${barStyle}"></div><div class="war-bar-mid"></div></div>`
      : `<div style="color:#cbd5e1;font-size:10.8px;margin-top:4px">${esc(w.outcome || "Concluded")}</div>`) +
    `<div class="war-meta">` +
    `<span>Battles: ${w.battles || 0}</span>` +
    `<span>Casualties: <strong style="color:#fca5a5">${w.casualties || 0}</strong></span>` +
    (w.islandsTaken ? `<span>Islands Taken: <strong style="color:#fde68a">${w.islandsTaken}</strong></span>` : "") +
    (w.buildingsLost ? `<span>Bldgs Lost: ${w.buildingsLost}</span>` : "") +
    `</div>` +
    `</div>`
  );
}

function renderRelationRow(r) {
  const st = STATE_STYLE[r.state] || STATE_STYLE.Neutral;
  const sc = Math.max(-100, Math.min(100, r.score || 0));
  const halfW = Math.abs(sc) * 0.5;
  const barStyle =
    sc >= 0
      ? `left:50%;width:${halfW}%;background:#4ade80`
      : `left:${50 - halfW}%;width:${halfW}%;background:#ef4444`;
  const truce = r.truceUntil ? ` · Truce until Y${r.truceUntil}` : "";

  return (
    `<div class="rel-row-card">` +
    `<div class="rel-row-top">` +
    `<span class="war-party">` +
    `<span class="war-dot" style="background:${esc(r.aColor)}"></span><strong>${esc(r.aName)}</strong>` +
    `<span style="color:#64748b">↔</span>` +
    `<span class="war-dot" style="background:${esc(r.bColor)}"></span><strong>${esc(r.bName)}</strong>` +
    `</span>` +
    `<span class="rel-state-chip" style="color:${st.color};background:${st.bg}">${st.icon} ${esc(r.state)}</span>` +
    `</div>` +
    `<div class="war-bar-wrap" style="height:5px;margin:5px 0 3px"><div class="war-bar-fill" style="${barStyle}"></div><div class="war-bar-mid"></div></div>` +
    `<div class="rel-row-sub">` +
    `<span>Standing: <strong style="color:${sc >= 0 ? "#86efac" : "#fca5a5"}">${sc > 0 ? "+" : ""}${sc}</strong></span>` +
    `<span>Since Y${r.sinceYear}${truce}</span>` +
    `</div>` +
    `</div>`
  );
}

export function renderDiplomacyTab(container, data) {
  if (!container) return;

  const dip = data.diplomacy || {};
  const climate = dip.worldClimate || "Unified Homeland";
  const tone = climateTone(climate);
  const relations = dip.relations || [];
  const wars = dip.wars || [];
  const activeWars = wars.filter((w) => w.active);
  const pastWars = wars.filter((w) => !w.active);

  const climateHTML =
    `<div class="dip-climate ${tone}">` +
    `<div class="dip-climate-lbl">Archipelago Diplomatic Climate</div>` +
    `<div class="dip-climate-val">${esc(climate)}${dip.atomicStrikes ? ` · ☢ ${dip.atomicStrikes} Atomic Strike${dip.atomicStrikes > 1 ? "s" : ""}` : ""}</div>` +
    `</div>`;

  const kpiHTML =
    `<div class="dip-kpi-grid">` +
    `<div class="kpi-box"><div class="kpi-label">Active Wars</div><div class="kpi-val" style="color:${activeWars.length ? "#f87171" : "#4ade80"}">${activeWars.length}</div></div>` +
    `<div class="kpi-box"><div class="kpi-label">Alliances / Pacts</div><div class="kpi-val" style="color:#38bdf8">${dip.alliances || 0} / ${dip.tradePacts || 0}</div></div>` +
    `<div class="kpi-box"><div class="kpi-label">Total War Dead</div><div class="kpi-val" style="color:${dip.totalWarDead ? "#fca5a5" : "#94a3b8"}">${dip.totalWarDead || 0}</div></div>` +
    `</div>`;

  const navHTML =
    `<div class="dip-tabs">` +
    `<button class="dip-pill${activeView === "live" ? " active" : ""}" data-dip-view="live">Relations & Active (${relations.length})</button>` +
    `<button class="dip-pill${activeView === "history" ? " active" : ""}" data-dip-view="history">War Archive (${wars.length})</button>` +
    `</div>`;

  let bodyHTML = "";
  if (activeView === "history") {
    if (!wars.length) {
      bodyHTML =
        `<div class="tech-banner" style="border-color:rgba(74,222,128,0.45)">` +
        `<div class="tech-banner-title">No Wars Recorded</div>` +
        `<div>Not a single war has been fought in this civilization's history.</div>` +
        `</div>`;
    } else {
      if (activeWars.length) {
        bodyHTML += `<div class="dip-sec-hdr" style="color:#fca5a5">Active Conflicts (${activeWars.length})</div>` + activeWars.map(renderWarCard).join("");
      }
      if (pastWars.length) {
        bodyHTML += `<div class="dip-sec-hdr">Historical Wars (${pastWars.length})</div>` + pastWars.map(renderWarCard).join("");
      }
    }
  } else {
    if (activeWars.length) {
      bodyHTML += `<div class="dip-sec-hdr" style="color:#fca5a5">Active Conflicts (${activeWars.length})</div>` + activeWars.map(renderWarCard).join("");
    }
    if (!relations.length) {
      bodyHTML +=
        `<div class="tech-banner">` +
        `<div class="tech-banner-title">Single Unified Nation</div>` +
        `<div>Diplomacy, trade alliances, rivalries, and wars activate once outer island colonies declare independence and multiple nations coexist.</div>` +
        `</div>`;
    } else {
      bodyHTML += `<div class="dip-sec-hdr">Bilateral Relations (${relations.length})</div>` + relations.map(renderRelationRow).join("");
    }
  }

  container.innerHTML = climateHTML + kpiHTML + navHTML + bodyHTML;
}