(() => {
  const PROF_COLORS = [
    "#f9a8d4", // 0: Child
    "#4ade80", // 1: Forager
    "#facc15", // 2: Farmer
    "#fb923c", // 3: Builder
    "#38bdf8", // 4: Trader
    "#c084fc", // 5: Scholar
    "#94a3b8", // 6: Idle
    "#ef4444", // 7: Criminal
    "#2563eb", // 8: Police
    "#f59e0b", // 9: Priest
    "#14b8a6", // 10: Explorer
    "#ffffff", // 11: Doctor
    "#dc2626", // 12: Firefighter
    "#a3e635", // 13: Teacher
    "#eab308", // 14: Engineer
    "#6366f1", // 15: Office Worker
  ];

  const drawer = document.getElementById("analytics-drawer");
  const btnAnalytics = document.getElementById("btn-analytics");
  const btnChronicle = document.getElementById("btn-chronicle");
  const btnClose = document.getElementById("drawer-close");
  const eventFeed = document.getElementById("event-feed");
  const tabOverview = document.getElementById("tab-overview");
  const tabWildlife = document.getElementById("tab-wildlife");
  const wildlifeCensus = document.getElementById("wildlife-census");
  const wildlifeHistory = document.getElementById("wildlife-history");
  const wildlifeSpecies = document.getElementById("wildlife-species");
  const wildlifeIsland = document.getElementById("wildlife-island");
  let wildlifeRequest = null;
  let wildlifeFetchAt = -Infinity;
  const tabChronicle = document.getElementById("tab-chronicle");
  const chronFilters = document.getElementById("chron-filters");
  const eraBadgeEl = document.getElementById("era-badge");
  const cultureEl = document.getElementById("culture");
  const coloniesEl = document.getElementById("colonies");

  let tabTech = null;
  let techPanel = null;
  let tabFaith = null;
  let religionPanel = null;
  let tabEvo = null;
  let genomePanel = null;
  let tabNations = null;
  let polityPanel = null;
  let tabDiplomacy = null;
  let diplomacyPanel = null;
  let tabTransit = null;
  let transitPanel = null;
  let activeTab = "overview";
  let activeCat = "all";
  let lastData = null;

  function esc(str) {
    return String(str ?? "")
      .replace(/&/g, "&")
      .replace(/</g, "<")
      .replace(/>/g, ">");
  }

  function formatCompact(n) {
    if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
    if (n >= 10_000) return `${(n / 1_000).toFixed(1)}k`;
    return Math.round(n).toLocaleString();
  }

  function isOpen() {
    return !drawer.classList.contains("hidden");
  }

  function syncButtons() {
    const open = isOpen();
    btnAnalytics.classList.toggle(
      "active",
      open &&
        (activeTab === "overview" ||
          activeTab === "wildlife" ||
          activeTab === "tech" ||
          activeTab === "faith" ||
          activeTab === "evolution" ||
          activeTab === "nations" ||
          activeTab === "diplomacy" ||
          activeTab === "transit")
    );
    btnChronicle.classList.toggle("active", open && activeTab === "chronicle");
    drawer.querySelectorAll(".tab-btn").forEach((b) => {
      b.classList.toggle("active", b.dataset.tab === activeTab);
    });
    tabOverview.classList.toggle("hidden", activeTab !== "overview");
    if (tabTech) tabTech.classList.toggle("hidden", activeTab !== "tech");
    if (tabFaith) tabFaith.classList.toggle("hidden", activeTab !== "faith");
    if (tabEvo) tabEvo.classList.toggle("hidden", activeTab !== "evolution");
    if (tabNations) tabNations.classList.toggle("hidden", activeTab !== "nations");
    if (tabDiplomacy) tabDiplomacy.classList.toggle("hidden", activeTab !== "diplomacy");
    if (tabTransit) tabTransit.classList.toggle("hidden", activeTab !== "transit");
    tabWildlife.classList.toggle("hidden", activeTab !== "wildlife");
    tabChronicle.classList.toggle("hidden", activeTab !== "chronicle");
  }

  function openDrawer(tab) {
    if (isOpen() && activeTab === tab) {
      drawer.classList.add("hidden");
      syncButtons();
      return;
    }
    activeTab = tab;
    drawer.classList.remove("hidden");
    syncButtons();
    fetchAnalytics();
  }

  btnAnalytics.addEventListener("click", () => openDrawer("overview"));
  btnChronicle.addEventListener("click", () => openDrawer("chronicle"));
  eventFeed.addEventListener("click", () => {
    activeTab = "chronicle";
    drawer.classList.remove("hidden");
    syncButtons();
    fetchAnalytics();
  });
  btnClose.addEventListener("click", () => {
    drawer.classList.add("hidden");
    syncButtons();
  });

  drawer.addEventListener("click", (e) => {
    const tabBtn = e.target.closest(".tab-btn");
    if (tabBtn && tabBtn.dataset.tab) {
      activeTab = tabBtn.dataset.tab;
      syncButtons();
      if (lastData) renderAll(lastData);
      return;
    }
    const jump = e.target.closest("[data-open-tab]");
    if (jump && jump.dataset.openTab) {
      activeTab = jump.dataset.openTab;
      syncButtons();
      if (lastData) renderAll(lastData);
    }
  });

  if (chronFilters) {
    chronFilters.addEventListener("click", (e) => {
      const pill = e.target.closest(".filter-pill");
      if (!pill || !pill.dataset.cat) return;
      activeCat = pill.dataset.cat;
      chronFilters.querySelectorAll(".filter-pill").forEach((p) => {
        p.classList.toggle("active", p.dataset.cat === activeCat);
      });
      if (lastData) renderChronicle(lastData.chronicle);
    });
  }

  import("/js/tech_panel.js")
    .then((mod) => {
      techPanel = mod;
      tabTech = mod.ensureTechTabDOM(drawer, tabChronicle);
      mod.bindTechTabEvents(tabTech, () => lastData);
      syncButtons();
      if (lastData) mod.renderTechTab(tabTech, lastData);
    })
    .catch((err) => console.error("Failed to load /js/tech_panel.js:", err));

  import("/js/religion_panel.js")
    .then((mod) => {
      religionPanel = mod;
      tabFaith = mod.ensureReligionTabDOM(drawer, tabChronicle);
      mod.bindReligionTabEvents(tabFaith, () => lastData);
      mod.mountCitizenFaithObserver();
      syncButtons();
      if (lastData) mod.renderReligionTab(tabFaith, lastData);
    })
    .catch((err) => console.error("Failed to load /js/religion_panel.js:", err));

  import("/js/genome_panel.js")
    .then((mod) => {
      genomePanel = mod;
      tabEvo = mod.ensureGenomeTabDOM(drawer, tabChronicle);
      syncButtons();
      if (lastData) mod.renderGenomeTab(tabEvo, lastData);
    })
    .catch((err) => console.error("Failed to load /js/genome_panel.js:", err));

  import("/js/polity_panel.js")
    .then((mod) => {
      polityPanel = mod;
      tabNations = mod.ensurePolityTabDOM(drawer, tabChronicle);
      mod.bindPolityTabEvents(tabNations, () => lastData);
      mod.mountCitizenPolityObserver();
      syncButtons();
      if (lastData) mod.renderPolityTab(tabNations, lastData);
    })
    .catch((err) => console.error("Failed to load /js/polity_panel.js:", err));

  import("/js/diplomacy_panel.js")
    .then((mod) => {
      diplomacyPanel = mod;
      tabDiplomacy = mod.ensureDiplomacyTabDOM(drawer, tabChronicle);
      mod.bindDiplomacyTabEvents(tabDiplomacy, () => lastData);
      syncButtons();
      if (lastData) mod.renderDiplomacyTab(tabDiplomacy, lastData);
    })
    .catch((err) => console.error("Failed to load /js/diplomacy_panel.js:", err));

  import("/js/transit_panel.js")
    .then((mod) => {
      transitPanel = mod;
      tabTransit = mod.ensureTransitTabDOM(drawer, tabChronicle);
      syncButtons();
      if (lastData) mod.renderTransitTab(tabTransit, lastData);
    })
    .catch((err) => console.error("Failed to load /js/transit_panel.js:", err));

  import("/js/schedule_ui.js")
    .then((mod) => {
      mod.mountCitizenScheduleObserver();
    })
    .catch((err) => console.error("Failed to load /js/schedule_ui.js:", err));

  if (eraBadgeEl) {
    eraBadgeEl.style.cursor = "pointer";
    eraBadgeEl.title = "Click to open Tech Tree & Era Timeline";
    eraBadgeEl.addEventListener("click", () => openDrawer("tech"));
  }

  if (cultureEl) {
    cultureEl.style.cursor = "pointer";
    cultureEl.title = "Click to open Emergent Faiths";
    cultureEl.addEventListener("click", () => openDrawer("faith"));
  }

  if (coloniesEl) {
    coloniesEl.style.cursor = "pointer";
    coloniesEl.title = "Click to open Nations & Governance";
    coloniesEl.addEventListener("click", () => openDrawer("nations"));
  }

  window.addEventListener("sim:tick", (ev) => {
    const s = ev.detail && ev.detail.stats;
    if (eraBadgeEl && s && s.techTotal) {
      eraBadgeEl.textContent = `${s.eraName} Era · ${s.techCount}/${s.techTotal}`;
    }
  });

  function buildSparkSVG(values, color, id) {
    const w = 160;
    const h = 36;
    const pad = 3;
    const pts = values.length < 2 ? [values[0] || 0, values[0] || 0] : values;

    let min = Infinity;
    let max = -Infinity;
    for (let i = 0; i < pts.length; i++) {
      if (pts[i] < min) min = pts[i];
      if (pts[i] > max) max = pts[i];
    }
    const flat = max === min;
    const span = flat ? 1 : max - min;

    const coords = pts.map((v, i) => {
      const x = (i / (pts.length - 1)) * w;
      const y = flat
        ? max === 0
          ? h - pad
          : h / 2
        : h - pad - ((v - min) / span) * (h - pad * 2);
      return [x.toFixed(1), y.toFixed(1)];
    });

    const line = coords.map((c) => c.join(",")).join(" ");
    const area = `0,${h} ${line} ${w},${h}`;

    return (
      `<svg class="spark-svg" viewBox="0 0 ${w} ${h}" preserveAspectRatio="none">` +
      `<defs><linearGradient id="g-${id}" x1="0" y1="0" x2="0" y2="1">` +
      `<stop offset="0%" stop-color="${color}" stop-opacity="0.34"/>` +
      `<stop offset="100%" stop-color="${color}" stop-opacity="0.02"/>` +
      `</linearGradient></defs>` +
      `<polygon points="${area}" fill="url(#g-${id})"/>` +
      `<polyline points="${line}" fill="none" stroke="${color}" stroke-width="1.8" stroke-linejoin="round"/>` +
      `</svg>`
    );
  }

  function renderSparkCard(cfg, history) {
    const vals = history.map((h) => h[cfg.key]);
    const curr = vals.length ? vals[vals.length - 1] : 0;
    const min = vals.length ? Math.min(...vals) : 0;
    const max = vals.length ? Math.max(...vals) : 0;

    return (
      `<div class="spark-card${cfg.wide ? " wide" : ""}">` +
      `<div class="spark-top">` +
      `<span class="spark-title">${cfg.title}</span>` +
      `<span class="spark-val">${cfg.fmt(curr)}</span>` +
      `</div>` +
      buildSparkSVG(vals, cfg.color, cfg.key) +
      `<div class="spark-range">` +
      `<span>Low ${cfg.fmt(min)}</span><span>High ${cfg.fmt(max)}</span>` +
      `</div>` +
      `</div>`
    );
  }

  function pressureBar(label, val, color) {
    const pct = Math.max(0, Math.min(100, Math.round(val || 0)));
    return (
      `<div class="bar-row">` +
      `<span>${label}</span>` +
      `<div class="bar-track"><div class="bar-fill" style="width:${pct}%;background:${color}"></div></div>` +
      `<span>${pct}%</span>` +
      `</div>`
    );
  }

  function renderOverview(data) {
    const s = data.stats;
    const tr = data.transit || {};
    const warVal = s.activeWars > 0 ? `${s.activeWars} War${s.activeWars > 1 ? "s" : ""}` : s.alliances > 0 ? `${s.alliances} Allied` : "Peace";
    const warCol = s.activeWars > 0 ? "#f87171" : "#4ade80";

    document.getElementById("kpi-strip").innerHTML =
      `<div class="kpi-box clickable" data-open-tab="tech" title="Open Tech Tree"><div class="kpi-label">Techs (${esc(s.eraName)})</div><div class="kpi-val" style="color:#c084fc">${s.techCount || 0}/${s.techTotal || 34}</div></div>` +
      `<div class="kpi-box clickable" data-open-tab="nations" title="Open Nations & Governance"><div class="kpi-label">Nations</div><div class="kpi-val" style="color:#38bdf8">${s.polityCount || 1}</div></div>` +
      `<div class="kpi-box clickable" data-open-tab="diplomacy" title="Open Diplomacy & Wars"><div class="kpi-label">Diplomacy</div><div class="kpi-val" style="color:${warCol}">${warVal}</div></div>` +
      `<div class="kpi-box clickable" data-open-tab="faith" title="Open Emergent Faiths"><div class="kpi-label">Living Faiths</div><div class="kpi-val" style="color:#f59e0b">${s.religionCount || 0}</div></div>` +
      `<div class="kpi-box clickable" data-open-tab="evolution" title="Open Evolution & Policy Genome"><div class="kpi-label">Evolution</div><div class="kpi-val" style="color:#2dd4bf">Gen ${s.maxGen || 1}</div></div>` +
      `<div class="kpi-box clickable" data-open-tab="transit" title="Open Sea, Air & Street Transit"><div class="kpi-label">Sea / Air</div><div class="kpi-val" style="color:#7dd3fc">${s.ships || 0} / ${s.aircraft || 0}</div></div>`;

    const charts = [
      { key: "pop", title: "Population", color: "#38bdf8", wide: true, fmt: (v) => String(Math.round(v)) },
      { key: "gdp", title: "PIB (GDP)", color: "#4ade80", fmt: formatCompact },
      { key: "gini", title: "Gini Inequality", color: "#fb923c", fmt: (v) => v.toFixed(2) },
      { key: "crime", title: "Crime / 100", color: "#ef4444", fmt: (v) => v.toFixed(1) },
      { key: "faith", title: "Avg Faith", color: "#c084fc", fmt: (v) => `${Math.round(v)}%` },
      { key: "happy", title: "Happiness", color: "#f472b6", fmt: (v) => `${Math.round(v)}%` },
      { key: "life", title: "Avg Lifespan", color: "#facc15", fmt: (v) => (v ? `${v.toFixed(1)}y` : "-") },
    ];

    const hist = data.history || [];
    document.getElementById("spark-grid").innerHTML = charts
      .map((cfg) => renderSparkCard(cfg, hist))
      .join("");

    const total = s.pop || 0;
    const profs = data.professions || [];
    const profEl = document.getElementById("prof-breakdown");

    let html = "";
    if (data.diplomacy && (data.diplomacy.activeWars > 0 || (data.polities && data.polities.length > 1))) {
      const dip = data.diplomacy;
      const borderCol = dip.activeWars > 0 ? "rgba(239,68,68,0.65)" : "rgba(74,222,128,0.45)";
      html +=
        `<div class="tech-banner" data-open-tab="diplomacy" style="cursor:pointer;margin-bottom:8px;border-color:${borderCol}">` +
        `<div class="tech-banner-title">World Climate (Click for Diplomacy & Wars)</div>` +
        `<div><strong>${esc(dip.worldClimate)}</strong> · ${dip.activeWars || 0} Active War${dip.activeWars === 1 ? "" : "s"} · ${dip.alliances || 0} Alliance${dip.alliances === 1 ? "" : "s"} · ${dip.tradePacts || 0} Trade Pact${dip.tradePacts === 1 ? "" : "s"}</div>` +
        `</div>`;
    }

    if (data.techBottleneck) {
      html +=
        `<div class="tech-banner" data-open-tab="tech" style="cursor:pointer;margin-bottom:8px">` +
        `<div class="tech-banner-title">Research Status (Click for Tech Tree)</div>` +
        `<div>${esc(data.techBottleneck)}</div>` +
        `</div>`;
    }

    if (tr.roadLevelName) {
      html +=
        `<div class="tech-banner" data-open-tab="transit" style="cursor:pointer;margin-bottom:8px;border-color:rgba(125,211,252,0.4)">` +
        `<div class="tech-banner-title">Transport Network (Click for Transit Tab)</div>` +
        `<div>${esc(tr.roadLevelName)} · Sea: <strong>${esc(tr.shipTierName || "None")}</strong> · Air: <strong>${esc(tr.airTierName || "None")}</strong></div>` +
        `</div>`;
    }

    const livingPols = (data.polities || []).filter((p) => !p.fallenYear);
    if (livingPols.length > 0) {
      const polLine = livingPols
        .slice(0, 3)
        .map((p) => `<span style="color:${esc(p.color)};font-weight:600">${esc(p.name)}</span> (${esc(p.displayGov || p.gov)})`)
        .join(" · ");
      html +=
        `<div class="tech-banner" data-open-tab="nations" style="cursor:pointer;margin-bottom:8px;border-color:rgba(56,189,248,0.4)">` +
        `<div class="tech-banner-title">Archipelago Nations (Click for Nations Tab)</div>` +
        `<div>${polLine}</div>` +
        `</div>`;
    }

    if (data.genome && data.genome.archetype) {
      html +=
        `<div class="tech-banner" data-open-tab="evolution" style="cursor:pointer;margin-bottom:8px;border-color:rgba(45,212,191,0.4)">` +
        `<div class="tech-banner-title">Evolved Culture · Gen ${data.genome.maxGen || 1} (Click for Evolution)</div>` +
        `<div>${esc(data.genome.archetype)} · Avg Fitness ${(data.genome.avgFitness || 0).toFixed(1)}</div>` +
        `</div>`;
    }

    const choices = data.citizenChoices;
    if (choices) {
      html += `<div class="section-label">Citizen decisions</div>` +
        `<div class="kpi-strip">` +
        `<div class="kpi-box"><div class="kpi-label">Voyages planned</div><div class="kpi-val">${choices.voyagePlans}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Departures / returns</div><div class="kpi-val">${choices.voyageDepartures} / ${choices.voyageReturns}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Landings / chose to return</div><div class="kpi-val">${choices.voyageOutcome?.landed ?? 0} / ${choices.voyageOutcome?.declined ?? 0}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">No route / abandoned</div><div class="kpi-val">${choices.voyageOutcome?.noRoute ?? 0} / ${choices.voyageOutcome?.abandoned ?? 0}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Settlers moved</div><div class="kpi-val">${choices.settlersMoved}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Deaths in feuds</div><div class="kpi-val">${choices.feudDeaths}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Friendship ties</div><div class="kpi-val">${choices.friendshipTies}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Rivalry ties</div><div class="kpi-val">${choices.rivalryTies}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Learning episodes, living citizens</div><div class="kpi-val">${choices.learningEpisodes}</div></div>` +
        `</div>`;
      const founders = Object.entries(choices.founders || {});
      if (founders.length) {
        html += `<div class="section-label">Settlement founders</div><ul>` + founders.map(([island, founder]) =>
          `<li>${esc(founder.name)} · Island #${esc(island)} · Year ${founder.year} · from Island #${founder.originIslandId}</li>`
        ).join("") + "</ul>";
      }
    }

    const livingRels = (data.religions || []).filter((r) => !r.extinctYear);
    if (livingRels.length > 0) {
      const topSummary = livingRels
        .slice(0, 3)
        .map((r) => {
          const pct = total ? Math.round((r.followers / total) * 100) : 0;
          return `<span style="color:${esc(r.color)};font-weight:600">${esc(r.name)}</span> (${pct}%)`;
        })
        .join(" · ");
      html +=
        `<div class="tech-banner" data-open-tab="faith" style="cursor:pointer;margin-bottom:10px;border-color:rgba(192,132,252,0.4)">` +
        `<div class="tech-banner-title">Emergent Faiths (Click for Faiths Tab)</div>` +
        `<div>${topSummary}</div>` +
        `</div>`;
    }

    if (!profs.length) {
      html += `<div style="color:#64748b;font-size:11.5px">No living citizens</div>`;
    } else {
      html += profs
        .map((p) => {
          const pct = total ? Math.round((p.count / total) * 100) : 0;
          const col = PROF_COLORS[p.code] || "#e2e8f0";
          return (
            `<div class="prof-row">` +
            `<span class="prof-dot" style="background:${col}"></span>` +
            `<span>${esc(p.name)}</span>` +
            `<div class="bar-track"><div class="bar-fill" style="width:${pct}%;background:${col}"></div></div>` +
            `<span class="prof-count">${p.count} (${pct}%)</span>` +
            `</div>`
          );
        })
        .join("");
    }

    const d = (data.demands || []).find((x) => x.islandId === 1) || (data.demands || [])[0];
    if (d) {
      const researchHubs = (d.campfires || 0) + (d.schools || 0) + (d.universities || 0) + (d.labs || 0);
      const leisureVenues = (d.parks || 0) + (d.taverns || 0) + (d.theaters || 0) + (d.malls || 0) + (d.stadiums || 0);
      const powerPlants = (d.powerPlants || 0) + (d.fusions || 0);
      const transitHubs = (d.docks || 0) + (d.airports || 0) + (d.spaceports || 0);

      html +=
        `<div class="section-label" style="margin-top:14px">Main Island 6-Era Infrastructure</div>` +
        `<div class="kpi-strip">` +
        `<div class="kpi-box"><div class="kpi-label">Homes / Arc.</div><div class="kpi-val">${d.residential}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Empty homes / free beds</div><div class="kpi-val">${d.vacantHomes || 0} / ${d.openBeds || 0}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Waste waiting</div><div class="kpi-val">${d.wasteBacklog || 0}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Awaiting burial</div><div class="kpi-val">${d.pendingBurials || 0}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Workshops</div><div class="kpi-val">${d.workshops || 0}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Farm Plots</div><div class="kpi-val" style="color:#a3e635">${d.farms || 0}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Research Hubs</div><div class="kpi-val" style="color:#c084fc">${researchHubs}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Leisure</div><div class="kpi-val" style="color:#f472b6">${leisureVenues}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">City Hall</div><div class="kpi-val">${d.cityHalls}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Hospitals</div><div class="kpi-val">${d.hospitals}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Police / Fire</div><div class="kpi-val">${d.police} / ${d.fireStations}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Power / Fusion</div><div class="kpi-val">${powerPlants}${d.fusions ? ` (${d.fusions}F)` : ""}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Oil / Gas</div><div class="kpi-val">${d.oilRigs || 0} / ${d.gasStations || 0}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Factories</div><div class="kpi-val">${d.factories}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Offices / Guild</div><div class="kpi-val">${d.offices} / ${d.guildHalls || 0}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Ports / Air</div><div class="kpi-val">${transitHubs}${d.airports ? ` (${d.airports}A)` : ""}${d.spaceports ? ` (${d.spaceports}S)` : ""}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Markets / Malls</div><div class="kpi-val">${d.markets} / ${d.malls || 0}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Theaters / Stad.</div><div class="kpi-val">${d.theaters || 0} / ${d.stadiums || 0}</div></div>` +
        `<div class="kpi-box"><div class="kpi-label">Sacred Sites</div><div class="kpi-val">${d.shrines}</div></div>` +
        `</div>` +
        `<div class="section-label" style="margin-top:12px">Main Island Society Demands</div>` +
        pressureBar("Housing", d.housingPressure, "#fb923c") +
        pressureBar("Food", d.foodPressure, "#facc15") +
        pressureBar("Leisure", d.leisurePressure, "#f472b6") +
        pressureBar("Health", d.healthPressure, "#4ade80") +
        pressureBar("Safety", d.safetyPressure, "#ef4444") +
        pressureBar("Fire Risk", d.firePressure, "#f97316") +
        pressureBar("Education", d.educationPressure, "#a3e635") +
        pressureBar("Power", d.powerPressure, "#38bdf8") +
        pressureBar("Fuel", d.fuelPressure, "#f59e0b");
    }

    const populatedIslands = (data.demands || []).filter(island => island.pop > 0);
    if (populatedIslands.length > 1) {
      html += `<div class="section-label" style="margin-top:12px">Settlements</div>` +
        populatedIslands.map(island => `<div>Island ${island.islandId} · ${island.pop} residents · ${island.schools || 0} schools · ${island.workshops || 0} workshops</div>`).join("");
    }

    profEl.innerHTML = html;
  }

  function renderWildlife(data) {
    const rows = data.wildlife || [];
    const population = row => row.wild + row.companions + row.feral;
    const totals = rows.reduce((sum, row) => sum + population(row), 0);
    const present = rows.filter(row => population(row) > 0).length;
    const groups = { mammal: "Mammals", bird: "Birds", reptile: "Reptiles", fish: "Fish" };
    const summary = `<p class="wildlife-summary"><strong>${formatCompact(totals)}</strong> animals across <strong>${present}</strong> living species</p>`;
    const tables = Object.entries(groups).map(([type, label]) => {
      const entries = rows.filter(row => row.class === type).map(row => {
        const { species, diet, wild, companions, feral, female, male, juveniles, expecting, domesticGeneration } = row;
        const life = population(row) === 0 ? "Absent" :
          `${female} F · ${male} M · ${juveniles} young` +
          (expecting ? ` · ${expecting} expecting` : "") +
          (domesticGeneration ? ` · Domestic gen. ${domesticGeneration}` : "");
        return `<tr><th scope="row">${esc(species)}<small>${esc(diet)} · ${life}</small></th>` +
          `<td>${formatCompact(wild)}</td><td>${formatCompact(companions)}</td><td>${formatCompact(feral)}</td></tr>`;
      }).join("");
      if (!entries) return "";
      return `<table class="wildlife-table"><caption>${label}</caption><thead><tr>` +
        `<th scope="col">Species</th><th scope="col">Wild</th><th scope="col">Tame</th><th scope="col">Feral</th>` +
        `</tr></thead><tbody>${entries}</tbody></table>`;
    }).join("");
    const incidents = (data.demands || []).filter(({ wildlife }) =>
      wildlife && (wildlife.attacks || wildlife.cropsEaten || wildlife.structuresLost));
    const reports = incidents.map(({ islandId, wildlife: incident }) =>
      `<tr><th scope="row">Island ${islandId}</th><td>${incident.attacks || 0}</td>` +
      `<td>${incident.fatalities || 0}</td><td>${formatCompact(incident.cropsEaten || 0)}</td>` +
      `<td>${incident.structuresLost || 0}</td></tr>`).join("");
    wildlifeCensus.innerHTML = summary + (reports ? `<table class="wildlife-table"><caption>Wildlife incidents</caption>` +
      `<thead><tr><th scope="col">Island</th><th scope="col">Attacks</th><th scope="col">Deaths</th>` +
      `<th scope="col">Crop loss</th><th scope="col">Buildings lost</th></tr></thead><tbody>${reports}</tbody></table>` : "") + tables;
  }

  function renderWildlifeChart(populations) {
    const canvas = document.getElementById("wildlife-sparkline");
    const scale = window.devicePixelRatio || 1;
    const w = canvas.clientWidth || 320, h = 112;
    canvas.width = w * scale;
    canvas.height = h * scale;
    const context = canvas.getContext("2d");
    context.scale(scale,scale);
    const top = 18, bottom = h-20, left = 43, right = w-7;
    const peak = Math.max(1,...populations.map(point => point.count));
    context.font = "10px system-ui";
    context.fillStyle = "#9baec3";
    context.fillText(formatCompact(peak),2,top+4);
    context.fillText("0",2,bottom+4);
    context.fillText(`Year ${populations[0].year}`,left,h-3);
    context.textAlign = "right";
    if (populations.length > 1) context.fillText(`Year ${populations.at(-1).year}`,right,h-3);
    context.strokeStyle = "#3a5166";
    context.beginPath();
    context.moveTo(left,top);
    context.lineTo(left,bottom);
    context.lineTo(right,bottom);
    context.stroke();
    context.strokeStyle = "#86e1ad";
    context.lineWidth = 2;
    context.beginPath();
    populations.forEach(({count}, i) => {
      const x = left + (right-left)*i/Math.max(1,populations.length-1);
      const y = bottom-(bottom-top)*count/peak;
      if (i === 0) context.moveTo(x,y);
      else context.lineTo(x,y);
      if (populations.length === 1) context.lineTo(x+4,y);
    });
    context.stroke();
  }

  function renderWildlifeReport(report) {
    const islandFilter = wildlifeIsland.value;
    const optionIslands = [...new Set((report.habitats || []).map(row => row.island))].sort((a,b) => a-b);
    if (wildlifeIsland.dataset.options !== optionIslands.join(",")) {
      wildlifeIsland.replaceChildren(new Option("All islands and seas",""),new Option("Open sea","0"),
        ...optionIslands.map(id => new Option(`Island ${id}`,id)));
      wildlifeIsland.value = optionIslands.includes(Number(islandFilter)) || islandFilter === "0" ? islandFilter : "";
      wildlifeIsland.dataset.options = optionIslands.join(",");
    }

    const history = [...(report.history || []),report.current];
    const count = (record, field) => (record?.populations || []).reduce((total,row) => total+(row[field] || 0),0);
    const totals = history.map(record => ({year:record.year,count:count(record,"count")}));
    const causes = ["oldAge","starvation","predation","hunting","travel"];
    const eventsWasOpen = wildlifeHistory.querySelector("details")?.open ?? history.length <= 6;
    const rows = history.slice().reverse().map(record =>
      `<tr><th scope="row">${record.year}</th><td>${count(record,"count")}</td><td>${count(record,"births")}</td>` +
      `<td>${causes.map(cause => count(record,cause)).join(" / ")}</td>` +
      `<td>${count(record,"arrivals")} / ${count(record,"departures")}</td></tr>`).join("");
    const current = report.current;
    const habitats = (report.habitats || []).filter(row => !islandFilter || row.island === Number(islandFilter));
    const habitatRows = habitats.map(row =>
      `<tr><th scope="row">Island ${row.island}</th><td>${formatCompact(row.woodlandCover)}</td>` +
      `<td>${row.fallowFields || 0}</td><td>${row.pollinatorPatches}</td><td>${row.pestPatches}</td></tr>`).join("");
    const encountered = totals.findLastIndex(point => point.count > 0);
    const zeroYear = encountered >= 0 && encountered < totals.length-1 ? totals[encountered+1].year : null;
    const notice = wildlifeSpecies.value && zeroYear !== null ?
      `<p class="wildlife-summary">The population reached zero in Year ${zeroYear}.</p>` : "";
    wildlifeHistory.innerHTML =
      `<p class="wildlife-summary"><strong>${formatCompact(count(current,"count"))}</strong> living · ` +
      `${count(current,"fertileFemales")} females and ${count(current,"fertileMales")} males in breeding condition · ` +
      `${count(current,"hungry")} hungry</p>` + notice +
      (history.length > 1 ? `<canvas id="wildlife-sparkline" role="img" aria-label="Annual wildlife population from year ${totals[0].year} to year ${totals.at(-1).year}"></canvas>` : "") +
      `<details class="wildlife-annual"${eventsWasOpen ? " open" : ""}>` +
      `<summary>Population and events by year</summary><table class="wildlife-table">` +
      `<thead><tr><th scope="col">Year</th><th scope="col">Alive</th><th scope="col">Births</th>` +
      `<th scope="col">Deaths<small>Age / hunger / preyed on / hunted / travel</small></th><th scope="col">In / out</th></tr></thead>` +
      `<tbody>${rows}</tbody></table></details>` +
      (habitatRows ? `<table class="wildlife-table"><caption>Habitat and insect activity</caption>` +
      `<thead><tr><th scope="col">Island</th><th scope="col">Woodland<small>Full-cover tile equivalents</small></th>` +
      `<th scope="col">Fallow fields</th><th scope="col">Pollinator patches</th><th scope="col">Pest patches</th></tr></thead><tbody>${habitatRows}</tbody></table>` : "");
    if (history.length > 1) renderWildlifeChart(totals);
  }

  async function fetchWildlifeHistory(force = false) {
    if (!isOpen() || activeTab !== "wildlife") return;
    if (!force && (wildlifeRequest || performance.now()-wildlifeFetchAt < 5000)) return;
    wildlifeRequest?.abort();
    const request = new AbortController();
    wildlifeRequest = request;
    const params = new URLSearchParams({species:wildlifeSpecies.value,island:wildlifeIsland.value});
    try {
      const response = await fetch(`/api/wildlife-history?${params}`, { signal:request.signal });
      if (!response.ok) throw new Error("Wildlife history unavailable");
      const report = await response.json();
      if (wildlifeRequest === request && activeTab === "wildlife") renderWildlifeReport(report);
    } catch {
      if (wildlifeRequest === request) wildlifeHistory.textContent = "Wildlife history is unavailable.";
    } finally {
      if (wildlifeRequest === request) {
        wildlifeRequest = null;
        wildlifeFetchAt = performance.now();
      }
    }
  }

  wildlifeSpecies.addEventListener("change", () => fetchWildlifeHistory(true));
  wildlifeIsland.addEventListener("change", () => fetchWildlifeHistory(true));

  function renderChronicle(entries) {
    const listEl = document.getElementById("chronicle-list");
    const filtered = (entries || [])
      .slice()
      .reverse()
      .filter((e) => activeCat === "all" || e.cat === activeCat);

    if (!filtered.length) {
      listEl.innerHTML = `<li style="color:#64748b;font-size:11.5px">No events recorded in this category yet.</li>`;
      return;
    }

    listEl.innerHTML = filtered
      .map(
        (e) =>
          `<li class="chron-item cat-${esc(e.cat)}">` +
          `<div class="chron-meta">Year ${e.year} · Day ${e.day} · ${esc(e.cat)}</div>` +
          `<div>${esc(e.text)}</div>` +
          `</li>`
      )
      .join("");
  }

  function renderAll(data) {
    renderOverview(data);
    if (activeTab === "wildlife") {
      renderWildlife(data);
      const species = (data.wildlife || []).map(row => row.species);
      if (wildlifeSpecies.dataset.options !== species.join(",")) {
        const selected = wildlifeSpecies.value;
        wildlifeSpecies.replaceChildren(new Option("All species",""), ...species.map(name => new Option(name,name)));
        wildlifeSpecies.value = species.includes(selected) ? selected : "";
        wildlifeSpecies.dataset.options = species.join(",");
      }
      fetchWildlifeHistory();
    }
    if (techPanel && tabTech && activeTab === "tech") {
      techPanel.renderTechTab(tabTech, data);
    }
    if (religionPanel && tabFaith && activeTab === "faith") {
      religionPanel.renderReligionTab(tabFaith, data);
    }
    if (genomePanel && tabEvo && activeTab === "evolution") {
      genomePanel.renderGenomeTab(tabEvo, data);
    }
    if (polityPanel && tabNations && activeTab === "nations") {
      polityPanel.renderPolityTab(tabNations, data);
    }
    if (diplomacyPanel && tabDiplomacy && activeTab === "diplomacy") {
      diplomacyPanel.renderDiplomacyTab(tabDiplomacy, data);
    }
    if (transitPanel && tabTransit && activeTab === "transit") {
      transitPanel.renderTransitTab(tabTransit, data);
    }
    renderChronicle(data.chronicle);
  }

  async function fetchAnalytics() {
    if (!isOpen()) return;
    try {
      const res = await fetch("/api/analytics");
      if (!res.ok) return;
      const data = await res.json();
      lastData = data;
      renderAll(data);
    } catch (_) {}
  }

  setInterval(fetchAnalytics, 1200);
  window.addEventListener("sim:init", fetchAnalytics);
})();