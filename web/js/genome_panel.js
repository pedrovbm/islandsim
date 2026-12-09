const GENES = [
  { key: "innovation", hKey: "inn", label: "Innovation", color: "#38bdf8" },
  { key: "tradition", hKey: "trad", label: "Tradition", color: "#f59e0b" },
  { key: "savings", hKey: "sav", label: "Savings", color: "#4ade80" },
  { key: "leisure", hKey: "leis", label: "Leisure", color: "#f472b6" },
  { key: "family", hKey: "fam", label: "Family", color: "#fb923c" },
  { key: "civic", hKey: "civ", label: "Civic Duty", color: "#a3e635" },
  { key: "mobility", hKey: "mob", label: "Mobility", color: "#2dd4bf" },
];

let stylesInjected = false;

function esc(str) {
  return String(str ?? "")
    .replace(/&/g, "&")
    .replace(/</g, "<")
    .replace(/>/g, ">");
}

export function ensureGenomePanelStyles() {
  if (stylesInjected || document.getElementById("genome-panel-styles")) {
    stylesInjected = true;
    return;
  }
  const style = document.createElement("style");
  style.id = "genome-panel-styles";
  style.textContent = `
    .evo-archetype {
      background: linear-gradient(135deg, rgba(14, 116, 144, 0.34), rgba(88, 28, 135, 0.32));
      border: 1px solid rgba(56, 189, 248, 0.42);
      border-radius: 8px;
      padding: 9px 11px;
      margin-bottom: 10px;
    }
    .evo-arch-label {
      font-size: 10px;
      text-transform: uppercase;
      letter-spacing: 0.06em;
      color: #94a3b8;
    }
    .evo-arch-name {
      font-size: 14px;
      font-weight: 700;
      color: #f8fafc;
      margin-top: 2px;
    }
    .evo-kpi-grid {
      display: grid;
      grid-template-columns: repeat(3, 1fr);
      gap: 6px;
      margin-bottom: 10px;
    }
    .evo-gene-row {
      display: grid;
      grid-template-columns: 74px 1fr 48px;
      align-items: center;
      gap: 8px;
      margin-bottom: 7px;
      font-size: 11px;
    }
    .evo-track {
      position: relative;
      height: 8px;
      background: rgba(51, 65, 85, 0.78);
      border-radius: 999px;
      overflow: visible;
    }
    .evo-fill {
      height: 100%;
      border-radius: 999px;
    }
    .evo-founder-mark {
      position: absolute;
      top: -2px;
      width: 2px;
      height: 12px;
      background: #f8fafc;
      border-radius: 1px;
      opacity: 0.85;
    }
    .evo-delta {
      text-align: right;
      font-size: 10.5px;
      font-weight: 600;
      font-variant-numeric: tabular-nums;
    }
    .evo-delta.pos { color: #4ade80; }
    .evo-delta.neg { color: #f87171; }
    .evo-delta.flat { color: #94a3b8; }
    .evo-chart-box {
      background: rgba(15, 23, 42, 0.75);
      border: 1px solid rgba(148, 163, 184, 0.2);
      border-radius: 8px;
      padding: 8px 10px;
      margin-top: 10px;
    }
    .evo-legend {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      margin-top: 6px;
      font-size: 10px;
      color: #cbd5e1;
    }
    .evo-legend-item {
      display: inline-flex;
      align-items: center;
      gap: 4px;
    }
    .evo-dot {
      width: 7px;
      height: 7px;
      border-radius: 50%;
      display: inline-block;
    }
  `;
  document.head.appendChild(style);
  stylesInjected = true;
}

export function ensureGenomeTabDOM(drawer, tabChronicle) {
  ensureGenomePanelStyles();

  const existingBtn = drawer.querySelector('.tab-btn[data-tab="evolution"]');
  if (!existingBtn) {
    const chronBtn = drawer.querySelector('.tab-btn[data-tab="chronicle"]');
    if (chronBtn && chronBtn.parentElement) {
      const btn = document.createElement("button");
      btn.className = "tab-btn";
      btn.dataset.tab = "evolution";
      btn.textContent = "Evolution";
      chronBtn.parentElement.insertBefore(btn, chronBtn);
    }
  }

  let tabEvo = document.getElementById("tab-evolution");
  if (!tabEvo && tabChronicle && tabChronicle.parentElement) {
    tabEvo = document.createElement("div");
    tabEvo.id = "tab-evolution";
    tabEvo.className = "hidden";
    tabChronicle.parentElement.insertBefore(tabEvo, tabChronicle);
  }
  return tabEvo;
}

function buildDriftSVG(history) {
  const w = 300;
  const h = 92;
  const pad = 6;
  const pts = history.length < 2 ? [history[0], history[0]].filter(Boolean) : history;
  if (!pts.length) {
    return `<div style="color:#64748b;font-size:11px;padding:10px 0">Collecting generational samples...</div>`;
  }

  const lines = GENES.slice(0, 5)
    .map((g) => {
      const coords = pts
        .map((sample, i) => {
          const x = (i / Math.max(1, pts.length - 1)) * w;
          const v = Math.max(0, Math.min(1, sample[g.hKey] ?? 0.5));
          const y = h - pad - v * (h - pad * 2);
          return `${x.toFixed(1)},${y.toFixed(1)}`;
        })
        .join(" ");
      return `<polyline points="${coords}" fill="none" stroke="${g.color}" stroke-width="1.7" stroke-linejoin="round" opacity="0.9"/>`;
    })
    .join("");

  const midY = (h / 2).toFixed(1);
  return (
    `<svg viewBox="0 0 ${w} ${h}" style="width:100%;height:96px;display:block" preserveAspectRatio="none">` +
    `<line x1="0" y1="${midY}" x2="${w}" y2="${midY}" stroke="rgba(148,163,184,0.22)" stroke-dasharray="3,3" stroke-width="1"/>` +
    lines +
    `</svg>`
  );
}

export function renderGenomeTab(container, data) {
  if (!container) return;

  const g = data.genome || {};
  const avg = g.averages || {};
  const fnd = g.founders || {};
  const hist = g.driftHistory || [];

  const archHTML =
    `<div class="evo-archetype">` +
    `<div class="evo-arch-label">Evolved Society Archetype</div>` +
    `<div class="evo-arch-name">${esc(g.archetype || "Balanced Adaptive Society")}</div>` +
    `</div>`;

  const kpiHTML =
    `<div class="evo-kpi-grid">` +
    `<div class="kpi-box"><div class="kpi-label">Max Gen</div><div class="kpi-val" style="color:#38bdf8">Gen ${g.maxGen || 1}</div></div>` +
    `<div class="kpi-box"><div class="kpi-label">Avg Gen</div><div class="kpi-val">${(g.avgGen || 1).toFixed(1)}</div></div>` +
    `<div class="kpi-box"><div class="kpi-label">Avg Fitness</div><div class="kpi-val" style="color:#4ade80">${(g.avgFitness || 0).toFixed(1)}</div></div>` +
    `</div>`;

  const barsHTML =
    `<div class="section-label" style="margin-bottom:6px">Policy Genome vs. Gen-1 Founders (white tick)</div>` +
    GENES.map((gene) => {
      const curr = avg[gene.key] ?? 0.5;
      const base = fnd[gene.key] ?? 0.5;
      const pct = Math.round(curr * 100);
      const fndPct = Math.round(base * 100);
      const diff = Math.round((curr - base) * 100);
      const dCls = diff > 0 ? "pos" : diff < 0 ? "neg" : "flat";
      const dText = diff > 0 ? `+${diff}%` : `${diff}%`;

      return (
        `<div class="evo-gene-row">` +
        `<span style="color:#cbd5e1">${gene.label}</span>` +
        `<div class="evo-track" title="Current ${pct}% · Founders ${fndPct}%">` +
        `<div class="evo-fill" style="width:${pct}%;background:${gene.color}"></div>` +
        `<div class="evo-founder-mark" style="left:${fndPct}%"></div>` +
        `</div>` +
        `<span class="evo-delta ${dCls}">${pct}% (${dText})</span>` +
        `</div>`
      );
    }).join("");

  const legendHTML =
    `<div class="evo-legend">` +
    GENES.slice(0, 5)
      .map((gene) => `<span class="evo-legend-item"><span class="evo-dot" style="background:${gene.color}"></span>${gene.label}</span>`)
      .join("") +
    `</div>`;

  const chartHTML =
    `<div class="evo-chart-box">` +
    `<div class="section-label" style="margin:0 0 6px">Multi-Generation Trait Drift (${hist.length} samples)</div>` +
    buildDriftSVG(hist) +
    legendHTML +
    `</div>`;

  container.innerHTML = archHTML + kpiHTML + barsHTML + chartHTML;
}