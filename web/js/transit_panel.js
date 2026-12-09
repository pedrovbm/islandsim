const SHIP_TIERS = [
  { tier: 1, name: "Canoe", era: "Tribal" },
  { tier: 2, name: "Sailboat", era: "Agrarian" },
  { tier: 3, name: "Caravel", era: "Medieval" },
  { tier: 4, name: "Steamship", era: "Industrial" },
  { tier: 5, name: "Cargo Ship", era: "Modern" },
  { tier: 6, name: "Hydrofoil", era: "Future" },
];

const AIR_TIERS = [
  { tier: 1, name: "Prop Plane", era: "Modern" },
  { tier: 2, name: "Jetliner", era: "Modern" },
  { tier: 3, name: "VTOL", era: "Future" },
  { tier: 4, name: "Shuttle", era: "Future" },
];

let stylesInjected = false;

function esc(str) {
  return String(str ?? "")
    .replace(/&/g, "&")
    .replace(/</g, "<")
    .replace(/>/g, ">");
}

export function ensureTransitStyles() {
  if (stylesInjected || document.getElementById("transit-panel-styles")) {
    stylesInjected = true;
    return;
  }
  const style = document.createElement("style");
  style.id = "transit-panel-styles";
  style.textContent = `
    .tr-kpi-grid {
      display: grid;
      grid-template-columns: repeat(3, 1fr);
      gap: 6px;
      margin-bottom: 10px;
    }
    .tr-ladder {
      display: grid;
      gap: 4px;
      margin-bottom: 10px;
    }
    .tr-ladder.cols-6 { grid-template-columns: repeat(6, 1fr); }
    .tr-ladder.cols-4 { grid-template-columns: repeat(4, 1fr); }
    .tr-step {
      background: rgba(15, 23, 42, 0.72);
      border: 1px solid rgba(148, 163, 184, 0.2);
      border-radius: 6px;
      padding: 5px 3px;
      text-align: center;
      font-size: 9.5px;
      color: #64748b;
    }
    .tr-step.unlocked {
      color: #cbd5e1;
      border-color: rgba(56, 189, 248, 0.45);
      background: rgba(14, 116, 144, 0.22);
    }
    .tr-step.current {
      color: #f8fafc;
      font-weight: 700;
      border-color: #2dd4bf;
      background: rgba(17, 94, 89, 0.42);
      box-shadow: 0 0 0 1px #2dd4bf inset;
    }
    .tr-step-sub {
      font-size: 8.5px;
      opacity: 0.78;
      margin-top: 2px;
    }
    .tr-sec-hdr {
      font-size: 10.5px;
      font-weight: 600;
      letter-spacing: 0.05em;
      text-transform: uppercase;
      color: #94a3b8;
      margin: 10px 0 6px;
      padding-bottom: 3px;
      border-bottom: 1px solid rgba(148, 163, 184, 0.2);
    }
    .tr-row {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 6px;
      background: rgba(15, 23, 42, 0.72);
      border: 1px solid rgba(148, 163, 184, 0.18);
      border-left: 3px solid var(--tr-col, #38bdf8);
      border-radius: 6px;
      padding: 6px 8px;
      margin-bottom: 5px;
      font-size: 11px;
      color: #e2e8f0;
    }
    .tr-badge {
      font-size: 9.5px;
      padding: 1px 6px;
      border-radius: 999px;
      background: rgba(51, 65, 85, 0.75);
      color: #cbd5e1;
      white-space: nowrap;
    }
    .tr-badge.war {
      background: rgba(239, 68, 68, 0.24);
      color: #fca5a5;
    }
    .tr-badge.orbital {
      background: rgba(45, 212, 191, 0.24);
      color: #99f6e4;
    }
  `;
  document.head.appendChild(style);
  stylesInjected = true;
}

export function ensureTransitTabDOM(drawer, tabChronicle) {
  ensureTransitStyles();

  const existingBtn = drawer.querySelector('.tab-btn[data-tab="transit"]');
  if (!existingBtn) {
    const chronBtn = drawer.querySelector('.tab-btn[data-tab="chronicle"]');
    if (chronBtn && chronBtn.parentElement) {
      const btn = document.createElement("button");
      btn.className = "tab-btn";
      btn.dataset.tab = "transit";
      btn.textContent = "Transit";
      chronBtn.parentElement.insertBefore(btn, chronBtn);
    }
  }

  let tabTransit = document.getElementById("tab-transit");
  if (!tabTransit && tabChronicle && tabChronicle.parentElement) {
    tabTransit = document.createElement("div");
    tabTransit.id = "tab-transit";
    tabTransit.className = "hidden";
    tabChronicle.parentElement.insertBefore(tabTransit, tabChronicle);
  }
  return tabTransit;
}

export function renderTransitTab(container, data) {
  if (!container) return;

  const tr = data.transit || {};
  const s = data.stats || {};
  const shipTier = tr.shipTier || 0;
  const airTier = tr.airTier || 0;
  const ships = tr.ships || [];
  const aircraft = tr.aircraft || [];

  const kpiHTML =
    `<div class="tr-kpi-grid">` +
    `<div class="kpi-box"><div class="kpi-label">Active Ships</div><div class="kpi-val" style="color:#38bdf8">${tr.activeShips || 0}</div></div>` +
    `<div class="kpi-box"><div class="kpi-label">Active Flights</div><div class="kpi-val" style="color:#2dd4bf">${tr.activeAircraft || 0}</div></div>` +
    `<div class="kpi-box"><div class="kpi-label">Road / Hover</div><div class="kpi-val" style="color:#f59e0b">${s.vehicles || 0}${tr.hoverVehicles ? ` (${tr.hoverVehicles}H)` : ""}</div></div>` +
    `</div>`;

  const shipLadder =
    `<div class="tr-sec-hdr">Maritime Fleet Evolution · ${esc(tr.shipTierName || "None")}</div>` +
    `<div class="tr-ladder cols-6">` +
    SHIP_TIERS.map((st) => {
      const cls = st.tier === shipTier ? "current" : st.tier < shipTier ? "unlocked" : "";
      return `<div class="tr-step ${cls}"><div>${st.name}</div><div class="tr-step-sub">${st.era}</div></div>`;
    }).join("") +
    `</div>`;

  const airLadder =
    `<div class="tr-sec-hdr">Aviation & Orbital Craft · ${esc(tr.airTierName || "None")}</div>` +
    `<div class="tr-ladder cols-4">` +
    AIR_TIERS.map((at) => {
      const cls = at.tier === airTier ? "current" : at.tier < airTier ? "unlocked" : "";
      return `<div class="tr-step ${cls}"><div>${at.name}</div><div class="tr-step-sub">${at.era}</div></div>`;
    }).join("") +
    `</div>`;

  const roadHTML =
    `<div class="tr-sec-hdr">Street Hierarchy · ${esc(tr.roadLevelName || "Dirt Footpaths")}</div>` +
    `<div class="tr-kpi-grid">` +
    `<div class="kpi-box"><div class="kpi-label">Main Avenues</div><div class="kpi-val">${tr.mainAvenues || 0}</div></div>` +
    `<div class="kpi-box"><div class="kpi-label">Side Streets</div><div class="kpi-val">${tr.sideStreets || 0}</div></div>` +
    `<div class="kpi-box"><div class="kpi-label">Downtown Plazas</div><div class="kpi-val" style="color:#94a3b8">${tr.downtownPlazas || 0}</div></div>` +
    `</div>`;

  let shipsHTML = `<div class="tr-sec-hdr">Live Maritime Voyages (${ships.length})</div>`;
  if (!ships.length) {
    shipsHTML += `<div style="color:#64748b;font-size:11px;padding:3px 0">No autonomous vessels at sea. Build Coastal Docks after unlocking Sailing.</div>`;
  } else {
    shipsHTML += ships
      .map((sh) => {
        const isWar = sh.r === "warship";
        const badgeCls = isWar ? "war" : "";
        const roleTxt = isWar ? "⚔ Warship" : sh.r === "trade" ? "⛵ Trade" : "⚓ Ferry";
        return (
          `<div class="tr-row" style="--tr-col:${esc(sh.c || "#38bdf8")}">` +
          `<span><strong>${esc(sh.l || "Vessel")}</strong> <span style="color:#94a3b8;font-size:10px">(Isle #${sh.oi}→#${sh.di})</span></span>` +
          `<span class="tr-badge ${badgeCls}">${roleTxt}</span>` +
          `</div>`
        );
      })
      .join("");
  }

  let airHTML = `<div class="tr-sec-hdr">Live Air & Orbital Traffic (${aircraft.length})</div>`;
  if (!aircraft.length) {
    airHTML += `<div style="color:#64748b;font-size:11px;padding:3px 0">No active flights. Unlock Powered Flight & build Airports or Orbital Spaceports.</div>`;
  } else {
    airHTML += aircraft
      .map((ac) => {
        const badgeCls = ac.r === "sortie" ? "war" : ac.r === "orbital" ? "orbital" : "";
        const roleTxt =
          ac.r === "orbital"
            ? "🚀 Orbital"
            : ac.r === "sortie"
              ? "⚔ Sortie"
              : `✈ Alt ${Math.round(ac.z || 0)}m`;
        return (
          `<div class="tr-row" style="--tr-col:${esc(ac.c || "#2dd4bf")}">` +
          `<span><strong>${esc(ac.l || "Flight")}</strong></span>` +
          `<span class="tr-badge ${badgeCls}">${roleTxt}</span>` +
          `</div>`
        );
      })
      .join("");
  }

  container.innerHTML = kpiHTML + shipLadder + airLadder + roadHTML + shipsHTML + airHTML;
}