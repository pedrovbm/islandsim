(() => {
  const canvas = document.getElementById("map");
  const ctx = canvas.getContext("2d");

  const TILE_W = 36;
  const TILE_H = 18;
  const HALF_W = TILE_W / 2;
  const HALF_H = TILE_H / 2;

  const BIOME_NAMES = [
    "Deep Ocean",
    "Shallow Water",
    "Beach",
    "Fertile Plains",
    "Forest",
    "Rocky Hills",
    "Mountain Peak",
  ];

  const BIOME_PALETTE = [
    { top: "#0f2d4a", left: "#091d32", right: "#0c253d", h: 0 },
    { top: "#1c567a", left: "#133d57", right: "#174a69", h: 2 },
    { top: "#d8c28a", left: "#a89362", right: "#bfa974", h: 6 },
    { top: "#5ca04c", left: "#3e7033", right: "#4c873f", h: 10 },
    { top: "#377238", left: "#244f25", right: "#2d602f", h: 12 },
    { top: "#7d7a6f", left: "#57554d", right: "#69665c", h: 20 },
    { top: "#9fa4ab", left: "#6f747a", right: "#848990", h: 32 },
  ];

  // 0:Child, 1:Forager, 2:Farmer, 3:Builder, 4:Trader, 5:Scholar,
  // 6:Idle, 7:Criminal, 8:Guard, 9:Priest, 10:Explorer
  const PROF_COLORS = [
    "#f9a8d4",
    "#4ade80",
    "#facc15",
    "#fb923c",
    "#38bdf8",
    "#c084fc",
    "#94a3b8",
    "#ef4444",
    "#2563eb",
    "#f59e0b",
    "#14b8a6",
  ];

  let world = null;
  let state = null;
  let ws = null;
  let peekFog = false;
  let hoveredTile = null;

  let buildingsByTile = new Map();
  let citizenPrev = new Map();
  let citizenCurr = [];
  let lastTickMs = performance.now();

  let selectedCitizenId = null;
  let lastScreenCitizens = [];

  const camera = {
    x: 0,
    y: 0,
    zoom: 1.1,
    dragging: false,
    dragDist: 0,
    lastX: 0,
    lastY: 0,
  };

  function resize() {
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    canvas.width = Math.floor(window.innerWidth * dpr);
    canvas.height = Math.floor(window.innerHeight * dpr);
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  }
  window.addEventListener("resize", resize);
  resize();

  function centerCamera() {
    if (!world) return;
    const cx = world.width / 2;
    const cy = world.height / 2;
    const isoX = (cx - cy) * HALF_W;
    const isoY = (cx + cy) * HALF_H;
    camera.zoom = 1.1;
    camera.x = window.innerWidth / 2 - isoX * camera.zoom;
    camera.y = window.innerHeight / 2 - isoY * camera.zoom + 30;
  }

  function tileElevationPx(tile) {
    const base = BIOME_PALETTE[tile.b].h;
    if (tile.b <= 1) return base;
    return base + Math.round((tile.e - 0.34) * 28);
  }

  function tileHash(x, y) {
    let h = (x * 374761393 + y * 668265263) ^ 0x5bf03635;
    h = Math.imul(h ^ (h >>> 13), 1274126177);
    return ((h ^ (h >>> 16)) >>> 0) / 4294967295;
  }

  function pickTile(mx, my) {
    if (!world) return null;
    const wx = (mx - camera.x) / camera.zoom;
    const wy = (my - camera.y) / camera.zoom;
    const approxX = Math.floor((wx / HALF_W + wy / HALF_H) / 2);
    const approxY = Math.floor((wy / HALF_H - wx / HALF_W) / 2);

    let best = null;
    let bestDepth = -1;

    for (let dy = -3; dy <= 5; dy++) {
      for (let dx = -3; dx <= 5; dx++) {
        const tx = approxX + dx;
        const ty = approxY + dy;
        if (tx < 0 || ty < 0 || tx >= world.width || ty >= world.height) continue;

        const tile = world.tiles[ty * world.width + tx];
        const visible = tile.d || peekFog;
        const elev = visible ? tileElevationPx(tile) : 4;
        const cx = (tx - ty) * HALF_W;
        const cy = (tx + ty) * HALF_H - elev;

        const normX = Math.abs(wx - cx) / HALF_W;
        const normY = Math.abs(wy - (cy + HALF_H)) / HALF_H;
        if (normX + normY <= 1.0) {
          const depth = tx + ty;
          if (depth > bestDepth) {
            bestDepth = depth;
            best = tile;
          }
        }
      }
    }
    return best;
  }

  function pickCitizen(mx, my) {
    let bestId = null;
    let bestDist = 14;
    for (let i = lastScreenCitizens.length - 1; i >= 0; i--) {
      const c = lastScreenCitizens[i];
      const d = Math.hypot(mx - c.sx, my - c.sy);
      if (d < bestDist) {
        bestDist = d;
        bestId = c.id;
      }
    }
    return bestId;
  }

  // Helper to draw an isometric box prism for buildings.
  function drawPrism(sx, baseY, hw, hh, height, leftCol, rightCol, topCol) {
    ctx.beginPath();
    ctx.moveTo(sx - hw, baseY);
    ctx.lineTo(sx, baseY + hh);
    ctx.lineTo(sx, baseY + hh - height);
    ctx.lineTo(sx - hw, baseY - height);
    ctx.closePath();
    ctx.fillStyle = leftCol;
    ctx.fill();

    ctx.beginPath();
    ctx.moveTo(sx + hw, baseY);
    ctx.lineTo(sx, baseY + hh);
    ctx.lineTo(sx, baseY + hh - height);
    ctx.lineTo(sx + hw, baseY - height);
    ctx.closePath();
    ctx.fillStyle = rightCol;
    ctx.fill();

    ctx.beginPath();
    ctx.moveTo(sx, baseY - height - hh);
    ctx.lineTo(sx + hw, baseY - height);
    ctx.lineTo(sx, baseY + hh - height);
    ctx.lineTo(sx - hw, baseY - height);
    ctx.closePath();
    ctx.fillStyle = topCol;
    ctx.fill();
  }

  function drawBuilding(b, sx, sy, z) {
    const baseY = sy + HALF_H * z;

    if (b.k === "shrine") {
      // White sanctuary base + golden spire
      drawPrism(sx, baseY, 10 * z, 5 * z, 9 * z, "#cbd5e1", "#e2e8f0", "#f8fafc");
      ctx.beginPath();
      ctx.moveTo(sx - 5 * z, baseY - 9 * z);
      ctx.lineTo(sx, baseY - 22 * z);
      ctx.lineTo(sx + 5 * z, baseY - 9 * z);
      ctx.closePath();
      ctx.fillStyle = "#f59e0b";
      ctx.fill();
      return;
    }

    if (b.k === "market") {
      // Market stall with red & cream canopy
      drawPrism(sx, baseY, 11 * z, 5.5 * z, 7 * z, "#78350f", "#92400e", "#dc2626");
      ctx.beginPath();
      ctx.moveTo(sx - 6 * z, baseY - 7 * z);
      ctx.lineTo(sx, baseY - 10 * z);
      ctx.lineTo(sx + 6 * z, baseY - 7 * z);
      ctx.lineTo(sx, baseY - 4 * z);
      ctx.closePath();
      ctx.fillStyle = "#fef3c7";
      ctx.fill();
      return;
    }

    // Residential tiers: 1=Hut, 2=Stone House, 3=Brick Block, 4=Glass Tower
    const lvl = b.lvl || 1;
    if (lvl === 1) {
      const hw = 9 * z, hh = 4.5 * z, wallH = 9 * z, roofH = 7 * z;
      drawPrism(sx, baseY, hw, hh, wallH, "#8c5a32", "#a86f40", "#9a6338");
      ctx.fillStyle = "#fde68a";
      ctx.fillRect(sx + 3 * z, baseY - 3.5 * z, 2.5 * z, 2.5 * z);

      ctx.beginPath();
      ctx.moveTo(sx - hw * 1.15, baseY - wallH + 1 * z);
      ctx.lineTo(sx, baseY + hh * 1.15 - wallH);
      ctx.lineTo(sx, baseY - wallH - roofH);
      ctx.closePath();
      ctx.fillStyle = "#b45309";
      ctx.fill();

      ctx.beginPath();
      ctx.moveTo(sx + hw * 1.15, baseY - wallH + 1 * z);
      ctx.lineTo(sx, baseY + hh * 1.15 - wallH);
      ctx.lineTo(sx, baseY - wallH - roofH);
      ctx.closePath();
      ctx.fillStyle = "#d97706";
      ctx.fill();
    } else if (lvl === 2) {
      const hw = 10.5 * z, hh = 5.2 * z, wallH = 12 * z, roofH = 7 * z;
      drawPrism(sx, baseY, hw, hh, wallH, "#94a3b8", "#cbd5e1", "#e2e8f0");
      ctx.fillStyle = "#fef08a";
      ctx.fillRect(sx + 2.5 * z, baseY - 7 * z, 2.5 * z, 3 * z);
      ctx.fillRect(sx + 6.5 * z, baseY - 5 * z, 2.2 * z, 2.8 * z);

      ctx.beginPath();
      ctx.moveTo(sx - hw * 1.1, baseY - wallH);
      ctx.lineTo(sx, baseY + hh * 1.1 - wallH);
      ctx.lineTo(sx, baseY - wallH - roofH);
      ctx.closePath();
      ctx.fillStyle = "#475569";
      ctx.fill();

      ctx.beginPath();
      ctx.moveTo(sx + hw * 1.1, baseY - wallH);
      ctx.lineTo(sx, baseY + hh * 1.1 - wallH);
      ctx.lineTo(sx, baseY - wallH - roofH);
      ctx.closePath();
      ctx.fillStyle = "#64748b";
      ctx.fill();
    } else if (lvl === 3) {
      const hw = 11 * z, hh = 5.5 * z, wallH = 20 * z;
      drawPrism(sx, baseY, hw, hh, wallH, "#7c2d12", "#9a3412", "#64748b");
      ctx.fillStyle = "#fde68a";
      for (let row = 0; row < 3; row++) {
        ctx.fillRect(sx + 2.5 * z, baseY - (5 + row * 5) * z, 2.2 * z, 2.6 * z);
        ctx.fillRect(sx + 6.5 * z, baseY - (3.5 + row * 5) * z, 2.2 * z, 2.6 * z);
      }
    } else {
      // Level 4: High-Rise Modern Glass Tower
      const hw = 11.5 * z, hh = 5.8 * z, wallH = 34 * z;
      drawPrism(sx, baseY, hw, hh, wallH, "#1e3a5f", "#2b588c", "#94a3b8");
      ctx.fillStyle = "#7dd3fc";
      for (let row = 0; row < 5; row++) {
        ctx.fillRect(sx + 2 * z, baseY - (5 + row * 5.5) * z, 2.4 * z, 2.5 * z);
        ctx.fillRect(sx + 6.2 * z, baseY - (3.2 + row * 5.5) * z, 2.4 * z, 2.5 * z);
        ctx.fillRect(sx - 5.2 * z, baseY - (4.2 + row * 5.5) * z, 2.2 * z, 2.5 * z);
      }
      // Rooftop spire beacon
      ctx.fillStyle = "#38bdf8";
      ctx.fillRect(sx - 0.8 * z, baseY - wallH - 7 * z, 1.6 * z, 7 * z);
    }
  }

  function drawCitizen(c, ix, iy, elevPx) {
    const isoX = (ix - iy) * HALF_W;
    const isoY = (ix + iy) * HALF_H - elevPx;
    const sx = isoX * camera.zoom + camera.x;
    const sy = isoY * camera.zoom + camera.y + HALF_H * camera.zoom;

    if (
      sx < -24 ||
      sx > window.innerWidth + 24 ||
      sy < -24 ||
      sy > window.innerHeight + 24
    ) {
      return;
    }

    const z = camera.zoom;
    lastScreenCitizens.push({ id: c.id, sx, sy: sy - 5 * z });

    if (c.b) {
      // Miniature isometric sailboat
      ctx.beginPath();
      ctx.moveTo(sx - 7 * z, sy - 1 * z);
      ctx.lineTo(sx, sy + 3 * z);
      ctx.lineTo(sx + 7 * z, sy - 1 * z);
      ctx.lineTo(sx, sy - 4 * z);
      ctx.closePath();
      ctx.fillStyle = "#78350f";
      ctx.fill();

      ctx.beginPath();
      ctx.moveTo(sx, sy - 2 * z);
      ctx.lineTo(sx, sy - 13 * z);
      ctx.lineTo(sx + 7 * z, sy - 4 * z);
      ctx.closePath();
      ctx.fillStyle = "#f8fafc";
      ctx.fill();

      if (c.id === selectedCitizenId) {
        ctx.beginPath();
        ctx.ellipse(sx, sy, 9 * z, 4.5 * z, 0, 0, Math.PI * 2);
        ctx.strokeStyle = "#facc15";
        ctx.lineWidth = 1.8;
        ctx.stroke();
      }
      return;
    }

    const scale = c.c ? 0.72 : 1.0;
    const bodyR = 3.2 * z * scale;
    const headR = 2.2 * z * scale;

    ctx.beginPath();
    ctx.ellipse(sx, sy + 1 * z, 3.2 * z * scale, 1.5 * z * scale, 0, 0, Math.PI * 2);
    ctx.fillStyle = "rgba(0,0,0,0.35)";
    ctx.fill();

    if (c.id === selectedCitizenId) {
      ctx.beginPath();
      ctx.ellipse(sx, sy + 1 * z, 6.5 * z, 3.2 * z, 0, 0, Math.PI * 2);
      ctx.strokeStyle = "#facc15";
      ctx.lineWidth = 1.8;
      ctx.stroke();
    }

    ctx.beginPath();
    ctx.arc(sx, sy - 3 * z * scale, bodyR, 0, Math.PI * 2);
    ctx.fillStyle = c.j ? "#475569" : PROF_COLORS[c.p] || "#e2e8f0";
    ctx.fill();

    ctx.beginPath();
    ctx.arc(sx, sy - 7.4 * z * scale, headR, 0, Math.PI * 2);
    ctx.fillStyle = c.s ? "#86efac" : "#fde2c4";
    ctx.fill();
  }

  function drawIsoTile(tile, now, hasBuilding) {
    const visible = tile.d || peekFog;
    const pal = BIOME_PALETTE[tile.b];
    const elev = visible ? tileElevationPx(tile) : 4;

    const isoX = (tile.x - tile.y) * HALF_W;
    const isoY = (tile.x + tile.y) * HALF_H - elev;
    const sx = isoX * camera.zoom + camera.x;
    const sy = isoY * camera.zoom + camera.y;
    const hw = HALF_W * camera.zoom;
    const hh = HALF_H * camera.zoom;

    if (
      sx + hw < -40 ||
      sx - hw > window.innerWidth + 40 ||
      sy + hh * 4 < -60 ||
      sy - hh * 2 > window.innerHeight + 60
    ) {
      return null;
    }

    const thickness = Math.max(4, elev + 6) * camera.zoom;
    let topColor = pal.top;
    let leftColor = pal.left;
    let rightColor = pal.right;

    if (!visible) {
      topColor = tileHash(tile.x, tile.y) > 0.5 ? "#1b2a3e" : "#172537";
      leftColor = "#111c2b";
      rightColor = "#142031";
    } else if (tile.b === 0 || tile.b === 1) {
      if (Math.sin(now * 0.002 + tile.x * 0.6 + tile.y * 0.4) > 0.72) {
        topColor = tile.b === 0 ? "#14395c" : "#256a94";
      }
    }

    ctx.beginPath();
    ctx.moveTo(sx - hw, sy + hh);
    ctx.lineTo(sx, sy + hh * 2);
    ctx.lineTo(sx, sy + hh * 2 + thickness);
    ctx.lineTo(sx - hw, sy + hh + thickness);
    ctx.closePath();
    ctx.fillStyle = leftColor;
    ctx.fill();

    ctx.beginPath();
    ctx.moveTo(sx + hw, sy + hh);
    ctx.lineTo(sx, sy + hh * 2);
    ctx.lineTo(sx, sy + hh * 2 + thickness);
    ctx.lineTo(sx + hw, sy + hh + thickness);
    ctx.closePath();
    ctx.fillStyle = rightColor;
    ctx.fill();

    ctx.beginPath();
    ctx.moveTo(sx, sy);
    ctx.lineTo(sx + hw, sy + hh);
    ctx.lineTo(sx, sy + hh * 2);
    ctx.lineTo(sx - hw, sy + hh);
    ctx.closePath();
    ctx.fillStyle = topColor;
    ctx.fill();

    if (camera.zoom > 0.75) {
      ctx.strokeStyle = visible ? "rgba(0,0,0,0.09)" : "rgba(255,255,255,0.03)";
      ctx.lineWidth = 0.7;
      ctx.stroke();
    }

    if (visible && camera.zoom > 0.45 && !hasBuilding) {
      const h = tileHash(tile.x, tile.y);
      if (tile.b === 4 && tile.w > 10) {
        const count = tile.w > 90 ? 3 : 2;
        for (let i = 0; i < count; i++) {
          const ox = ((i - 1) * 5 + (h - 0.5) * 4) * camera.zoom;
          const oy = (hh + (i % 2) * 3 - 2) * camera.zoom;
          const tw = 4.2 * camera.zoom;
          const th = 9.5 * camera.zoom;

          ctx.beginPath();
          ctx.moveTo(sx + ox, sy + oy - th);
          ctx.lineTo(sx + ox + tw, sy + oy);
          ctx.lineTo(sx + ox - tw, sy + oy);
          ctx.closePath();
          ctx.fillStyle = i % 2 === 0 ? "#1f4f24" : "#28612d";
          ctx.fill();
        }
      } else if (tile.b === 6) {
        ctx.beginPath();
        ctx.moveTo(sx, sy + 1 * camera.zoom);
        ctx.lineTo(sx + hw * 0.42, sy + hh * 0.55);
        ctx.lineTo(sx, sy + hh * 0.85);
        ctx.lineTo(sx - hw * 0.42, sy + hh * 0.55);
        ctx.closePath();
        ctx.fillStyle = "#e2e8f0";
        ctx.fill();
      }
    }

    if (hoveredTile && hoveredTile.x === tile.x && hoveredTile.y === tile.y) {
      ctx.beginPath();
      ctx.moveTo(sx, sy);
      ctx.lineTo(sx + hw, sy + hh);
      ctx.lineTo(sx, sy + hh * 2);
      ctx.lineTo(sx - hw, sy + hh);
      ctx.closePath();
      ctx.strokeStyle = "#facc15";
      ctx.lineWidth = 2;
      ctx.stroke();
    }

    return { sx, sy, elev, visible };
  }

  function render(now) {
    ctx.fillStyle = "#081421";
    ctx.fillRect(0, 0, window.innerWidth, window.innerHeight);

    lastScreenCitizens = [];

    if (world) {
      const interp = Math.min(1, (now - lastTickMs) / 110);
      const buckets = new Map();

      for (let i = 0; i < citizenCurr.length; i++) {
        const c = citizenCurr[i];
        const prev = citizenPrev.get(c.id);
        const ix = prev ? prev.x + (c.x - prev.x) * interp : c.x;
        const iy = prev ? prev.y + (c.y - prev.y) * interp : c.y;
        const tx = Math.max(0, Math.min(world.width - 1, Math.round(ix)));
        const ty = Math.max(0, Math.min(world.height - 1, Math.round(iy)));
        const key = ty * world.width + tx;
        let arr = buckets.get(key);
        if (!arr) {
          arr = [];
          buckets.set(key, arr);
        }
        arr.push({ c, ix, iy });
      }

      for (let y = 0; y < world.height; y++) {
        for (let x = 0; x < world.width; x++) {
          const idx = y * world.width + x;
          const tile = world.tiles[idx];
          const bld = buildingsByTile.get(idx);
          const info = drawIsoTile(tile, now, Boolean(bld));
          if (!info || !info.visible) continue;

          if (bld) {
            drawBuilding(bld, info.sx, info.sy, camera.zoom);
          }

          const list = buckets.get(idx);
          if (list) {
            for (let k = 0; k < list.length; k++) {
              drawCitizen(list[k].c, list[k].ix, list[k].iy, info.elev);
            }
          }
        }
      }
    }

    if (state && state.anomalies) {
      for (let i = 0; i < state.anomalies.length; i++) {
        const a = state.anomalies[i];
        if (!a.active) continue;
        if (a.id === "drought") {
          ctx.fillStyle = "rgba(217, 119, 6, 0.09)";
          ctx.fillRect(0, 0, window.innerWidth, window.innerHeight);
        } else if (a.id === "boom") {
          ctx.fillStyle = "rgba(34, 197, 94, 0.05)";
          ctx.fillRect(0, 0, window.innerWidth, window.innerHeight);
        }
      }
    }
    requestAnimationFrame(render);
  }
  requestAnimationFrame(render);

  // --- Camera & Picking ---
  canvas.addEventListener("mousedown", (e) => {
    camera.dragging = true;
    camera.dragDist = 0;
    camera.lastX = e.clientX;
    camera.lastY = e.clientY;
  });

  window.addEventListener("mouseup", (e) => {
    if (camera.dragging && camera.dragDist < 5) {
      const hitId = pickCitizen(e.clientX, e.clientY);
      if (hitId !== null) {
        selectedCitizenId = hitId;
        fetchCitizenDetail(hitId);
      } else {
        selectedCitizenId = null;
        document.getElementById("citizen-card").classList.add("hidden");
      }
    }
    camera.dragging = false;
  });

  window.addEventListener("mousemove", (e) => {
    if (camera.dragging) {
      const dx = e.clientX - camera.lastX;
      const dy = e.clientY - camera.lastY;
      camera.dragDist += Math.hypot(dx, dy);
      camera.x += dx;
      camera.y += dy;
      camera.lastX = e.clientX;
      camera.lastY = e.clientY;
      return;
    }
    const picked = pickTile(e.clientX, e.clientY);
    if (picked !== hoveredTile) {
      hoveredTile = picked;
      updateInspector();
    }
  });

  canvas.addEventListener(
    "wheel",
    (e) => {
      e.preventDefault();
      const factor = e.deltaY < 0 ? 1.12 : 0.89;
      const nextZoom = Math.min(2.8, Math.max(0.35, camera.zoom * factor));
      const ratio = nextZoom / camera.zoom;
      camera.x = e.clientX - (e.clientX - camera.x) * ratio;
      camera.y = e.clientY - (e.clientY - camera.y) * ratio;
      camera.zoom = nextZoom;
    },
    { passive: false }
  );

  // --- Citizen Inspector ---
  const cardEl = document.getElementById("citizen-card");
  document.getElementById("c-close").addEventListener("click", () => {
    selectedCitizenId = null;
    cardEl.classList.add("hidden");
  });

  function barHTML(label, pct, color) {
    return (
      `<div class="bar-row">` +
      `<span>${label}</span>` +
      `<div class="bar-track"><div class="bar-fill" style="width:${pct}%;background:${color}"></div></div>` +
      `<span>${pct}</span>` +
      `</div>`
    );
  }

  async function fetchCitizenDetail(id) {
    try {
      const res = await fetch(`/api/citizen?id=${id}`);
      if (!res.ok) return;
      const d = await res.json();
      if (selectedCitizenId !== id) return;

      cardEl.classList.remove("hidden");
      document.getElementById("c-name").textContent = d.name;

      if (!d.alive) {
        document.getElementById("c-sub").textContent = "Deceased";
        document.getElementById("c-needs").innerHTML = "";
        document.getElementById("c-family").innerHTML = "";
        document.getElementById("c-traits").innerHTML = "";
        return;
      }

      const flags = [];
      if (d.sick) flags.push("Sick");
      if (d.onBoat) flags.push("At Sea");
      if (d.jailed) flags.push("Jailed");
      const flagStr = flags.length ? ` · ${flags.join(", ")}` : "";

      document.getElementById("c-sub").textContent =
        `${d.sex} · Age ${d.age} · ${d.profession} · ${d.action}${flagStr}`;

      document.getElementById("c-needs").innerHTML =
        barHTML("Health", d.health, "#4ade80") +
        barHTML("Happiness", d.happiness, "#f472b6") +
        barHTML("Food", d.food, "#facc15") +
        barHTML("Energy", d.energy, "#38bdf8") +
        `<div style="margin-top:4px;color:#9fb7d3">` +
        `Wealth: ${d.wealth}c · Island #${d.islandId} · ${d.hasHome ? "Sheltered" : "Homeless"}<br>` +
        `Stock: ${d.foodStock} Food · ${d.woodStock} Wood · ${d.stoneStock} Stone` +
        `</div>`;

      const fam = [];
      if (d.spouseName) fam.push(`Spouse: ${d.spouseName}`);
      if (d.parents && d.parents.length) fam.push(`Parents: ${d.parents.join(" & ")}`);
      if (d.children && d.children.length) fam.push(`Children: ${d.children.join(", ")}`);
      document.getElementById("c-family").innerHTML =
        fam.length ? fam.join("<br>") : `<span style="color:#64748b">No family ties yet</span>`;

      const t = d.traits;
      document.getElementById("c-traits").innerHTML =
        barHTML("Ambition", Math.round(t.ambition * 100), "#fb923c") +
        barHTML("Work Ethic", Math.round(t.workEthic * 100), "#facc15") +
        barHTML("Morality", Math.round(t.morality * 100), "#4ade80") +
        barHTML("Faith", Math.round(t.faith * 100), "#c084fc") +
        barHTML("Curiosity", Math.round(t.curiosity * 100), "#38bdf8") +
        barHTML("Social", Math.round(t.social * 100), "#f472b6") +
        barHTML("Risk", Math.round(t.riskTolerance * 100), "#f87171");

      document.getElementById("c-log").innerHTML = (d.history || [])
        .slice()
        .reverse()
        .map((line) => `<li>${line}</li>`)
        .join("");
    } catch (_) {}
  }

  setInterval(() => {
    if (selectedCitizenId !== null) fetchCitizenDetail(selectedCitizenId);
  }, 1000);

  // --- HUD & WebSocket ---
  const connEl = document.getElementById("conn-status");
  const eraEl = document.getElementById("era-badge");
  const speedPillEl = document.getElementById("speed-pill");
  const anomalyPillsEl = document.getElementById("anomaly-pills");
  const calEl = document.getElementById("calendar");
  const popEl = document.getElementById("pop");
  const gdpEl = document.getElementById("gdp");
  const giniEl = document.getElementById("gini");
  const cultureEl = document.getElementById("culture");
  const colEl = document.getElementById("colonies");
  const eventListEl = document.getElementById("event-list");
  const inspTitle = document.querySelector(".inspector-title");
  const inspBody = document.getElementById("inspector-body");

  function formatCompact(n) {
    if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
    if (n >= 10_000) return `${(n / 1_000).toFixed(1)}k`;
    return n.toLocaleString();
  }

  function applyTick(tickState) {
    state = tickState;

    if (world && state.revealed && state.revealed.length) {
      for (let i = 0; i < state.revealed.length; i++) {
        const idx = state.revealed[i];
        if (world.tiles[idx]) world.tiles[idx].d = true;
      }
    }

    const prevMap = new Map();
    for (let i = 0; i < citizenCurr.length; i++) {
      prevMap.set(citizenCurr[i].id, { x: citizenCurr[i].x, y: citizenCurr[i].y });
    }
    citizenPrev = prevMap;
    citizenCurr = state.citizens || [];
    lastTickMs = performance.now();

    buildingsByTile = new Map();
    if (state.buildings && world) {
      for (let i = 0; i < state.buildings.length; i++) {
        const b = state.buildings[i];
        buildingsByTile.set(b.y * world.width + b.x, b);
      }
    }
    updateHUD();
    window.dispatchEvent(new CustomEvent("sim:tick", { detail: state }));
  }

  function updateHUD() {
    if (!state) return;
    calEl.textContent = `Year ${state.year} · Day ${state.day} · ${state.season}`;
    speedPillEl.textContent = state.speed === 0 ? "Paused" : `${state.speed}x`;

    const activeAnoms = (state.anomalies || []).filter((a) => a.active);
    anomalyPillsEl.innerHTML = activeAnoms
      .map((a) => {
        const icon = a.cat === "hazard" ? "⚠" : "✦";
        const rem = a.totalDays > 0 ? ` (${a.daysLeft}d)` : "";
        return `<span class="anom-pill ${a.cat}">${icon} ${a.name}${rem}</span>`;
      })
      .join("");

    if (state.stats) {
      const s = state.stats;
      eraEl.textContent = `${s.eraName} Era`;
      popEl.textContent = s.pop === 0 ? "0 (Extinct)" : `${s.pop} (${s.buildings} bldgs)`;
      gdpEl.textContent = formatCompact(s.gdp);
      giniEl.textContent = s.gini.toFixed(2);
      cultureEl.textContent = `${s.crimeRate.toFixed(1)} · ${s.faithPct}%`;
      colEl.textContent = `${s.colonies} / ${state.totals.islandCount}${s.boats ? ` (${s.boats} at sea)` : ""}`;
    }

    if (state.events && state.events.length) {
      eventListEl.innerHTML = state.events
        .slice()
        .reverse()
        .slice(0, 4)
        .map((e) => `<li>${e}</li>`)
        .join("");
    }
  }

  function updateInspector() {
    if (!hoveredTile) {
      inspTitle.textContent = "Hover a tile · Click a citizen";
      inspBody.textContent = "Drag to pan · Scroll to zoom";
      return;
    }
    const visible = hoveredTile.d || peekFog;
    if (!visible) {
      inspTitle.textContent = `Uncharted (${hoveredTile.x}, ${hoveredTile.y})`;
      inspBody.textContent = "Hidden under Fog of War";
      return;
    }
    const islandLabel =
      hoveredTile.i === 0 ? "Open Sea" : hoveredTile.i === 1 ? "Main Island" : `Outer Island #${hoveredTile.i}`;
    inspTitle.textContent = `${BIOME_NAMES[hoveredTile.b]} (${hoveredTile.x}, ${hoveredTile.y})`;
    inspBody.innerHTML =
      `${islandLabel} · Elev ${hoveredTile.e}<br>` +
      `Food: ${Math.round(hoveredTile.f)} · Wood: ${Math.round(hoveredTile.w)} · ` +
      `Stone: ${Math.round(hoveredTile.s)} · Ore: ${Math.round(hoveredTile.o)}`;
  }

  function send(cmd) {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify(cmd));
    }
  }

  window.IslandSim = {
    send,
    getState: () => state,
  };

  document.getElementById("btn-fog").addEventListener("click", (e) => {
    peekFog = !peekFog;
    e.currentTarget.classList.toggle("active", peekFog);
    updateInspector();
  });

  document.getElementById("btn-recenter").addEventListener("click", centerCamera);

  function connect() {
    const proto = location.protocol === "https:" ? "wss" : "ws";
    ws = new WebSocket(`${proto}://${location.host}/ws`);

    ws.onopen = () => {
      connEl.textContent = "Live";
      connEl.classList.add("live");
    };

    ws.onclose = () => {
      connEl.textContent = "Reconnecting...";
      connEl.classList.remove("live");
      setTimeout(connect, 1500);
    };

    ws.onmessage = (ev) => {
      const msg = JSON.parse(ev.data);
      if (msg.type === "init") {
        const firstLoad = world === null;
        world = msg.world;
        citizenPrev = new Map();
        citizenCurr = [];
        hoveredTile = null;
        selectedCitizenId = null;
        cardEl.classList.add("hidden");
        applyTick(msg.state);
        if (firstLoad) centerCamera();
        updateInspector();
        window.dispatchEvent(new CustomEvent("sim:init", { detail: { world, state: msg.state } }));
      } else if (msg.type === "tick") {
        applyTick(msg);
      } else if (msg.type === "error") {
        window.dispatchEvent(new CustomEvent("sim:error", { detail: msg.message }));
      } else if (msg.type === "info") {
        window.dispatchEvent(new CustomEvent("sim:info", { detail: msg.message }));
      }
    };
  }

  connect();
})();