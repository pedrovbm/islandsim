(() => {
  const PROF_COLORS = [
    "#f9a8d4", // Child
    "#4ade80", // Forager
    "#facc15", // Farmer
    "#fb923c", // Builder
    "#38bdf8", // Trader
    "#c084fc", // Scholar
    "#94a3b8", // Idle
    "#ef4444", // Criminal
    "#2563eb", // Guard
    "#f59e0b", // Priest
    "#14b8a6", // Explorer
  ];

  const drawer = document.getElementById("analytics-drawer");
  const btnAnalytics = document.getElementById("btn-analytics");
  const btnChronicle = document.getElementById("btn-chronicle");
  const btnClose = document.getElementById("drawer-close");
  const eventFeed = document.getElementById("event-feed");
  const tabOverview = document.getElementById("tab-overview");
  const tabChronicle = document.getElementById("tab-chronicle");

  let activeTab = "overview";
  let activeCat = "all";
  let lastData = null;

  function esc(str) {
    return String(str)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;");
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
    btnAnalytics.classList.toggle("active", open && activeTab === "overview");
    btnChronicle.classList.toggle("active", open && activeTab === "chronicle");
    document.querySelectorAll(".tab-btn").forEach((b) => {
      b.classList.toggle("active", b.dataset.tab === activeTab);
    });
    tabOverview.classList.toggle("hidden", activeTab !== "overview");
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

  document.querySelectorAll(".tab-btn").forEach((btn) => {
    btn.addEventListener("click", () => {
      activeTab = btn.dataset.tab;
      syncButtons();
      if (lastData) renderAll(lastData);
    });
  });

  document.querySelectorAll("#chron-filters .filter-pill").forEach((pill) => {
    pill.addEventListener("click", () => {
      activeCat = pill.dataset.cat;
      document.querySelectorAll("#chron-filters .filter-pill").forEach((p) => {
        p.classList.toggle("active", p.dataset.cat === activeCat);
      });
      if (lastData) renderChronicle(lastData.chronicle);
    });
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

  function renderOverview(data) {
    const s = data.stats;
    document.getElementById("kpi-strip").innerHTML =
      `<div class="kpi-box"><div class="kpi-label">Avg Lifespan</div><div class="kpi-val">${s.avgLifespan ? s.avgLifespan.toFixed(1) + "y" : "-"}</div></div>` +
      `<div class="kpi-box"><div class="kpi-label">Births / yr</div><div class="kpi-val" style="color:#4ade80">+${s.birthsYear}</div></div>` +
      `<div class="kpi-box"><div class="kpi-label">Deaths / yr</div><div class="kpi-val" style="color:#f87171">-${s.deathsYear}</div></div>` +
      `<div class="kpi-box"><div class="kpi-label">Happiness</div><div class="kpi-val">${s.happiness}%</div></div>` +
      `<div class="kpi-box"><div class="kpi-label">Knowledge</div><div class="kpi-val">${formatCompact(s.knowledge)}</div></div>` +
      `<div class="kpi-box"><div class="kpi-label">Buildings</div><div class="kpi-val">${s.buildings}</div></div>`;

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
    if (!profs.length) {
      profEl.innerHTML = `<div style="color:#64748b;font-size:11.5px">No living citizens</div>`;
      return;
    }

    profEl.innerHTML = profs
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