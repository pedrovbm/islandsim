// Procedural Canvas2D texture & contact-shadow library for IslandSim 2.0.
// Pass the active THREE namespace into createTextureLibrary(THREE) to avoid
// hardcoding CDN URLs or import-map specifiers across child modules.

function mulberry32(seed) {
  let a = seed >>> 0;
  return function () {
    a |= 0;
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

function makeCanvas(size, drawFn) {
  const canvas = document.createElement("canvas");
  canvas.width = size;
  canvas.height = size;
  const ctx = canvas.getContext("2d");
  drawFn(ctx, size);
  return canvas;
}

function toTexture(THREE, canvas, opts = {}) {
  const tex = new THREE.CanvasTexture(canvas);
  const repeat = opts.repeat !== false;
  tex.wrapS = repeat ? THREE.RepeatWrapping : THREE.ClampToEdgeWrapping;
  tex.wrapT = repeat ? THREE.RepeatWrapping : THREE.ClampToEdgeWrapping;
  if (opts.repeatX || opts.repeatY) {
    tex.repeat.set(opts.repeatX || 1, opts.repeatY || 1);
  }
  if (opts.srgb !== false && "SRGBColorSpace" in THREE) {
    tex.colorSpace = THREE.SRGBColorSpace;
  }
  tex.anisotropy = opts.anisotropy || 4;
  tex.needsUpdate = true;
  return tex;
}

// --- Terrain & Ground Detail Textures ---

function drawGrassDetail(ctx, s) {
  const rand = mulberry32(101);
  ctx.fillStyle = "#e6e8e2";
  ctx.fillRect(0, 0, s, s);
  for (let i = 0; i < 900; i++) {
    const x = rand() * s;
    const y = rand() * s;
    const r = 1 + rand() * 3.5;
    const v = Math.floor(210 + rand() * 38);
    ctx.fillStyle = `rgb(${v - 6}, ${v + 4}, ${v - 10})`;
    ctx.beginPath();
    ctx.arc(x, y, r, 0, Math.PI * 2);
    ctx.fill();
  }
  for (let i = 0; i < 320; i++) {
    const x = rand() * s;
    const y = rand() * s;
    ctx.strokeStyle = rand() > 0.5 ? "rgba(180,198,170,0.4)" : "rgba(255,255,245,0.28)";
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(x, y);
    ctx.lineTo(x + (rand() - 0.5) * 4, y - 3 - rand() * 4);
    ctx.stroke();
  }
}

function drawWaterShimmer(ctx, s) {
  const rand = mulberry32(202);
  ctx.fillStyle = "#1d7fa3";
  ctx.fillRect(0, 0, s, s);
  for (let i = 0; i < 160; i++) {
    const x = rand() * s;
    const y = rand() * s;
    const w = 10 + rand() * 26;
    const h = 2 + rand() * 3;
    ctx.fillStyle = rand() > 0.45 ? "rgba(125,211,252,0.16)" : "rgba(12,74,110,0.18)";
    ctx.beginPath();
    ctx.ellipse(x, y, w * 0.5, h * 0.5, 0, 0, Math.PI * 2);
    ctx.fill();
  }
}

function drawConcretePlaza(ctx, s) {
  const rand = mulberry32(303);
  ctx.fillStyle = "#b8c0c8";
  ctx.fillRect(0, 0, s, s);
  const step = s / 4;
  for (let gy = 0; gy < 4; gy++) {
    for (let gx = 0; gx < 4; gx++) {
      const shade = Math.floor(176 + (rand() - 0.5) * 16);
      ctx.fillStyle = `rgb(${shade}, ${shade + 4}, ${shade + 9})`;
      ctx.fillRect(gx * step + 1, gy * step + 1, step - 2, step - 2);
    }
  }
  ctx.strokeStyle = "rgba(71,85,105,0.45)";
  ctx.lineWidth = 2;
  for (let i = 0; i <= 4; i++) {
    const p = i * step;
    ctx.beginPath();
    ctx.moveTo(p, 0);
    ctx.lineTo(p, s);
    ctx.moveTo(0, p);
    ctx.lineTo(s, p);
    ctx.stroke();
  }
  for (let i = 0; i < 300; i++) {
    ctx.fillStyle = rand() > 0.5 ? "rgba(255,255,255,0.08)" : "rgba(30,41,59,0.08)";
    ctx.fillRect(rand() * s, rand() * s, 2, 2);
  }
}

// --- 4-Tier Road Textures ---

function drawRoadDirt(ctx, s) {
  const rand = mulberry32(401);
  ctx.fillStyle = "#a3825c";
  ctx.fillRect(0, 0, s, s);
  for (let i = 0; i < 650; i++) {
    const x = rand() * s;
    const y = rand() * s;
    ctx.fillStyle = rand() > 0.5 ? "rgba(120,88,54,0.35)" : "rgba(214,185,146,0.28)";
    ctx.fillRect(x, y, 2 + rand() * 4, 2 + rand() * 3);
  }
}

function drawRoadCobble(ctx, s) {
  const rand = mulberry32(402);
  ctx.fillStyle = "#7c8085";
  ctx.fillRect(0, 0, s, s);
  const rows = 8;
  const cols = 6;
  const rh = s / rows;
  const cw = s / cols;
  for (let r = 0; r < rows; r++) {
    const offset = (r % 2) * (cw * 0.5);
    for (let c = -1; c <= cols; c++) {
      const shade = Math.floor(138 + (rand() - 0.5) * 34);
      ctx.fillStyle = `rgb(${shade}, ${shade - 2}, ${shade - 6})`;
      ctx.fillRect(c * cw + offset + 1.5, r * rh + 1.5, cw - 3, rh - 3);
    }
  }
}

function drawRoadAsphalt(ctx, s, isAvenue) {
  const rand = mulberry32(isAvenue ? 403 : 404);
  ctx.fillStyle = isAvenue ? "#2d3540" : "#3b434f";
  ctx.fillRect(0, 0, s, s);
  for (let i = 0; i < 600; i++) {
    const v = Math.floor(42 + rand() * 28);
    ctx.fillStyle = `rgb(${v}, ${v + 4}, ${v + 8})`;
    ctx.fillRect(rand() * s, rand() * s, 2, 2);
  }
  // Light sidewalk curbs on outer edges
  const curb = isAvenue ? s * 0.08 : s * 0.12;
  ctx.fillStyle = "#94a3b8";
  ctx.fillRect(0, 0, curb, s);
  ctx.fillRect(s - curb, 0, curb, s);

  if (isAvenue) {
    // Dashed center lane divider
    ctx.fillStyle = "#facc15";
    const dashW = Math.max(3, s * 0.035);
    for (let y = 8; y < s; y += 28) {
      ctx.fillRect(s * 0.5 - dashW * 0.5, y, dashW, 14);
    }
  }
}

function drawRoadSmart(ctx, s) {
  drawRoadAsphalt(ctx, s, true);
  // Subtle illuminated cyan maglev guide rails
  ctx.fillStyle = "rgba(45, 212, 191, 0.85)";
  ctx.fillRect(s * 0.14, 0, 3, s);
  ctx.fillRect(s * 0.86 - 3, 0, 3, s);
  ctx.fillStyle = "rgba(56, 189, 248, 0.7)";
  for (let y = 6; y < s; y += 24) {
    ctx.fillRect(s * 0.5 - 2, y, 4, 12);
  }
}

// --- 6-Era Building Facade & Roof Textures ---

function drawTimberPlank(ctx, s) {
  const rand = mulberry32(501);
  ctx.fillStyle = "#8c5b36";
  ctx.fillRect(0, 0, s, s);
  const planks = 8;
  const ph = s / planks;
  for (let i = 0; i < planks; i++) {
    const shift = Math.floor((rand() - 0.5) * 24);
    ctx.fillStyle = `rgb(${136 + shift}, ${88 + shift}, ${52 + Math.floor(shift * 0.6)})`;
    ctx.fillRect(0, i * ph + 1, s, ph - 2);
    ctx.fillStyle = "rgba(45,25,12,0.45)";
    ctx.fillRect(0, i * ph, s, 2);
  }
}

function drawThatchRoof(ctx, s) {
  const rand = mulberry32(502);
  ctx.fillStyle = "#c8a35a";
  ctx.fillRect(0, 0, s, s);
  for (let i = 0; i < 480; i++) {
    const x = rand() * s;
    const y = rand() * s;
    ctx.strokeStyle = rand() > 0.5 ? "rgba(155,115,48,0.55)" : "rgba(235,205,132,0.5)";
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(x, y);
    ctx.lineTo(x + (rand() - 0.5) * 4, y + 10 + rand() * 14);
    ctx.stroke();
  }
}

function drawStoneMasonry(ctx, s) {
  const rand = mulberry32(503);
  ctx.fillStyle = "#9aa0a6";
  ctx.fillRect(0, 0, s, s);
  const rows = 8;
  const cols = 4;
  const rh = s / rows;
  const cw = s / cols;
  for (let r = 0; r < rows; r++) {
    const off = (r % 2) * (cw * 0.5);
    for (let c = -1; c <= cols; c++) {
      const v = Math.floor(158 + (rand() - 0.5) * 32);
      ctx.fillStyle = `rgb(${v}, ${v - 2}, ${v - 8})`;
      ctx.fillRect(c * cw + off + 1.5, r * rh + 1.5, cw - 3, rh - 3);
    }
  }
}

function drawMedievalTimber(ctx, s) {
  const rand = mulberry32(504);
  ctx.fillStyle = "#eadfc8";
  ctx.fillRect(0, 0, s, s);
  for (let i = 0; i < 240; i++) {
    ctx.fillStyle = "rgba(140,120,90,0.08)";
    ctx.fillRect(rand() * s, rand() * s, 4, 4);
  }
  // Timber frame beams
  ctx.fillStyle = "#5c3b22";
  const b = 10;
  ctx.fillRect(0, 0, s, b);
  ctx.fillRect(0, s * 0.5 - b * 0.5, s, b);
  ctx.fillRect(0, s - b, s, b);
  ctx.fillRect(0, 0, b, s);
  ctx.fillRect(s * 0.5 - b * 0.5, 0, b, s);
  ctx.fillRect(s - b, 0, b, s);

  // Diagonal timber braces
  ctx.strokeStyle = "#5c3b22";
  ctx.lineWidth = 7;
  ctx.beginPath();
  ctx.moveTo(b, b);
  ctx.lineTo(s * 0.5, s * 0.5);
  ctx.moveTo(s - b, b);
  ctx.lineTo(s * 0.5, s * 0.5);
  ctx.stroke();

  // Warm Medieval mullioned windows
  const winCoords = [
    [s * 0.25, s * 0.25],
    [s * 0.75, s * 0.25],
    [s * 0.25, s * 0.75],
    [s * 0.75, s * 0.75],
  ];
  for (const [wx, wy] of winCoords) {
    ctx.fillStyle = "#3f2a1d";
    ctx.fillRect(wx - 15, wy - 17, 30, 34);
    ctx.fillStyle = "#fcd34d";
    ctx.fillRect(wx - 12, wy - 14, 24, 28);
    ctx.fillStyle = "#3f2a1d";
    ctx.fillRect(wx - 1, wy - 14, 2, 28);
    ctx.fillRect(wx - 12, wy - 1, 24, 2);
  }
}

function drawSuburbWall(ctx, s) {
  ctx.fillStyle = "#f4efe6";
  ctx.fillRect(0, 0, s, s);
  // Horizontal siding lines
  ctx.fillStyle = "rgba(148,136,120,0.16)";
  for (let y = 0; y < s; y += 10) {
    ctx.fillRect(0, y, s, 2);
  }
  // Clean suburban windows with shutters
  const xs = [s * 0.28, s * 0.72];
  const ys = [s * 0.30, s * 0.72];
  for (const wy of ys) {
    for (const wx of xs) {
      ctx.fillStyle = "#475569";
      ctx.fillRect(wx - 22, wy - 15, 7, 30);
      ctx.fillRect(wx + 15, wy - 15, 7, 30);
      ctx.fillStyle = "#ffffff";
      ctx.fillRect(wx - 15, wy - 15, 30, 30);
      ctx.fillStyle = "#7dd3fc";
      ctx.fillRect(wx - 12, wy - 12, 24, 24);
      ctx.fillStyle = "#ffffff";
      ctx.fillRect(wx - 1, wy - 12, 2, 24);
      ctx.fillRect(wx - 12, wy - 1, 24, 2);
    }
  }
}

function drawBrickApartment(ctx, s) {
  const rand = mulberry32(506);
  ctx.fillStyle = "#9f4a39";
  ctx.fillRect(0, 0, s, s);
  const rows = 16;
  const cols = 8;
  const rh = s / rows;
  const cw = s / cols;
  for (let r = 0; r < rows; r++) {
    const off = (r % 2) * (cw * 0.5);
    for (let c = -1; c <= cols; c++) {
      const v = Math.floor((rand() - 0.5) * 26);
      ctx.fillStyle = `rgb(${162 + v}, ${76 + Math.floor(v * 0.6)}, ${58 + Math.floor(v * 0.5)})`;
      ctx.fillRect(c * cw + off + 1, r * rh + 1, cw - 2, rh - 2);
    }
  }
  // Industrial apartment window grid
  for (let wy = 0; wy < 3; wy++) {
    for (let wx = 0; wx < 4; wx++) {
      const x = 14 + wx * 30;
      const y = 14 + wy * 40;
      ctx.fillStyle = "#cbd5e1";
      ctx.fillRect(x - 2, y - 2, 18, 24);
      ctx.fillStyle = rand() > 0.35 ? "#fef08a" : "#334155";
      ctx.fillRect(x, y, 14, 20);
    }
  }
}

function drawGlassSkyscraper(ctx, s) {
  const rand = mulberry32(507);
  const grad = ctx.createLinearGradient(0, 0, s, s);
  grad.addColorStop(0, "#1e3a5f");
  grad.addColorStop(0.5, "#2b5b84");
  grad.addColorStop(1, "#162d4a");
  ctx.fillStyle = grad;
  ctx.fillRect(0, 0, s, s);

  const floors = 8;
  const bays = 6;
  const fh = s / floors;
  const bw = s / bays;
  for (let f = 0; f < floors; f++) {
    // Floor spandrel band
    ctx.fillStyle = "#0f172a";
    ctx.fillRect(0, f * fh, s, 4);
    for (let b = 0; b < bays; b++) {
      const lit = rand();
      if (lit > 0.72) {
        ctx.fillStyle = "rgba(254, 249, 195, 0.78)";
      } else if (lit > 0.32) {
        ctx.fillStyle = "rgba(125, 211, 252, 0.42)";
      } else {
        ctx.fillStyle = "rgba(30, 58, 138, 0.55)";
      }
      ctx.fillRect(b * bw + 2, f * fh + 5, bw - 4, fh - 7);
    }
  }
  // Diagonal sky reflection sheen
  ctx.fillStyle = "rgba(255,255,255,0.12)";
  ctx.beginPath();
  ctx.moveTo(0, s * 0.2);
  ctx.lineTo(s * 0.6, 0);
  ctx.lineTo(s * 0.85, 0);
  ctx.lineTo(0, s * 0.45);
  ctx.closePath();
  ctx.fill();
}

function drawFutureFacade(ctx, s) {
  const grad = ctx.createLinearGradient(0, 0, 0, s);
  grad.addColorStop(0, "#f1f5f9");
  grad.addColorStop(0.5, "#dce7f2");
  grad.addColorStop(1, "#cbd5e1");
  ctx.fillStyle = grad;
  ctx.fillRect(0, 0, s, s);

  const floors = 6;
  const fh = s / floors;
  for (let f = 0; f < floors; f++) {
    // Sleek dark panoramic glass ribbon
    ctx.fillStyle = "#0f2942";
    ctx.fillRect(4, f * fh + 6, s - 8, fh * 0.44);
    // Glowing cyan/teal energy trim
    ctx.fillStyle = "#2dd4bf";
    ctx.fillRect(6, f * fh + 6 + fh * 0.46, s - 12, 2.5);
  }
  // Vertical architectural fins
  ctx.fillStyle = "rgba(248, 250, 252, 0.9)";
  ctx.fillRect(0, 0, 6, s);
  ctx.fillRect(s * 0.5 - 3, 0, 6, s);
  ctx.fillRect(s - 6, 0, 6, s);
}

function drawRoofShingle(ctx, s) {
  const rand = mulberry32(509);
  ctx.fillStyle = "#b5523b";
  ctx.fillRect(0, 0, s, s);
  const rows = 10;
  const cols = 8;
  const rh = s / rows;
  const cw = s / cols;
  for (let r = 0; r < rows; r++) {
    const off = (r % 2) * (cw * 0.5);
    for (let c = -1; c <= cols; c++) {
      const v = Math.floor((rand() - 0.5) * 20);
      ctx.fillStyle = `rgb(${178 + v}, ${82 + Math.floor(v * 0.5)}, ${60 + Math.floor(v * 0.4)})`;
      ctx.fillRect(c * cw + off + 1, r * rh + 1, cw - 2, rh - 2);
    }
  }
}

// --- Level 1-5 Upgrading Farm Plot Textures ---

function drawFarmGarden(ctx, s) {
  const rand = mulberry32(601);
  ctx.fillStyle = "#5c4028";
  ctx.fillRect(0, 0, s, s);
  const rows = 6;
  const rh = s / rows;
  for (let r = 0; r < rows; r++) {
    ctx.fillStyle = "#48301c";
    ctx.fillRect(0, r * rh, s, rh * 0.35);
    for (let x = 10; x < s; x += 18) {
      ctx.fillStyle = rand() > 0.4 ? "#4d9e3f" : "#65b741";
      ctx.beginPath();
      ctx.arc(x + (rand() - 0.5) * 4, r * rh + rh * 0.65, 5 + rand() * 3, 0, Math.PI * 2);
      ctx.fill();
    }
  }
}

function drawFarmWheat(ctx, s) {
  const rand = mulberry32(602);
  ctx.fillStyle = "#d9a938";
  ctx.fillRect(0, 0, s, s);
  const strips = 8;
  const sh = s / strips;
  for (let i = 0; i < strips; i++) {
    ctx.fillStyle = i % 2 === 0 ? "#e6be4c" : "#c79228";
    ctx.fillRect(0, i * sh, s, sh);
    ctx.fillStyle = "rgba(120, 74, 18, 0.28)";
    ctx.fillRect(0, i * sh, s, 2);
  }
  for (let i = 0; i < 420; i++) {
    ctx.fillStyle = rand() > 0.5 ? "rgba(255,244,180,0.45)" : "rgba(155,102,22,0.35)";
    ctx.fillRect(rand() * s, rand() * s, 2, 5);
  }
}

function drawFarmHydro(ctx, s) {
  ctx.fillStyle = "#d8f3ff";
  ctx.fillRect(0, 0, s, s);
  // Lush hydroponic crop lanes visible under glass panels
  for (let y = 10; y < s; y += 22) {
    ctx.fillStyle = "rgba(34, 197, 94, 0.52)";
    ctx.fillRect(6, y, s - 12, 12);
  }
  // White aluminum greenhouse truss ribs
  ctx.strokeStyle = "#f8fafc";
  ctx.lineWidth = 4;
  for (let i = 0; i <= 4; i++) {
    const p = (i * s) / 4;
    ctx.beginPath();
    ctx.moveTo(p, 0);
    ctx.lineTo(p, s);
    ctx.moveTo(0, p);
    ctx.lineTo(s, p);
    ctx.stroke();
  }
}

function drawFarmBioTower(ctx, s) {
  ctx.fillStyle = "#e2e8f0";
  ctx.fillRect(0, 0, s, s);
  const tiers = 5;
  const th = s / tiers;
  for (let i = 0; i < tiers; i++) {
    ctx.fillStyle = "#064e3b";
    ctx.fillRect(4, i * th + 4, s - 8, th * 0.52);
    ctx.fillStyle = "#4ade80";
    ctx.fillRect(8, i * th + 8, s - 16, th * 0.28);
    ctx.fillStyle = "#38bdf8";
    ctx.fillRect(4, i * th + 4 + th * 0.54, s - 8, 2.5);
  }
}

// --- Contact Shadows & Soft FX Sprites ---

function drawContactShadow(ctx, s) {
  ctx.clearRect(0, 0, s, s);
  const g = ctx.createRadialGradient(s * 0.5, s * 0.5, s * 0.08, s * 0.5, s * 0.5, s * 0.5);
  g.addColorStop(0.0, "rgba(8, 15, 28, 0.42)");
  g.addColorStop(0.55, "rgba(8, 15, 28, 0.22)");
  g.addColorStop(1.0, "rgba(8, 15, 28, 0.0)");
  ctx.fillStyle = g;
  ctx.fillRect(0, 0, s, s);
}

function drawGlowSprite(ctx, s) {
  ctx.clearRect(0, 0, s, s);
  const g = ctx.createRadialGradient(s * 0.5, s * 0.5, 0, s * 0.5, s * 0.5, s * 0.5);
  g.addColorStop(0.0, "rgba(255, 255, 255, 0.95)");
  g.addColorStop(0.35, "rgba(255, 255, 255, 0.45)");
  g.addColorStop(1.0, "rgba(255, 255, 255, 0.0)");
  ctx.fillStyle = g;
  ctx.fillRect(0, 0, s, s);
}

/**
 * Generates and caches all procedural CanvasTextures used across terrain, roads,
 * 6-era buildings, farms, contact shadows, and particle FX.
 */
export function createTextureLibrary(THREE, maxAnisotropy = 4) {
  const mk = (size, fn, opts = {}) =>
    toTexture(THREE, makeCanvas(size, fn), { anisotropy: maxAnisotropy, ...opts });

  return {
    // Terrain & plazas
    grassDetail: mk(128, drawGrassDetail, { repeatX: 18, repeatY: 18 }),
    waterShimmer: mk(128, drawWaterShimmer, { repeatX: 16, repeatY: 16 }),
    concretePlaza: mk(128, drawConcretePlaza),

    // Road tiers
    roadDirt: mk(128, drawRoadDirt),
    roadCobble: mk(128, drawRoadCobble),
    roadAsphaltAvenue: mk(128, (ctx, s) => drawRoadAsphalt(ctx, s, true)),
    roadAsphaltSide: mk(128, (ctx, s) => drawRoadAsphalt(ctx, s, false)),
    roadSmart: mk(128, drawRoadSmart),

    // 6-Era Architecture
    timberPlank: mk(128, drawTimberPlank),
    thatchRoof: mk(128, drawThatchRoof),
    stoneMasonry: mk(128, drawStoneMasonry),
    medievalTimber: mk(128, drawMedievalTimber),
    suburbWall: mk(128, drawSuburbWall),
    brickApartment: mk(128, drawBrickApartment),
    glassSkyscraper: mk(128, drawGlassSkyscraper),
    futureFacade: mk(128, drawFutureFacade),
    roofShingle: mk(128, drawRoofShingle),

    // Lvl 1-5 Farm Plots
    farmGarden: mk(128, drawFarmGarden),
    farmWheat: mk(128, drawFarmWheat),
    farmHydro: mk(128, drawFarmHydro),
    farmBioTower: mk(128, drawFarmBioTower),

    // Shadows & FX
    contactShadow: mk(128, drawContactShadow, { repeat: false }),
    glowSprite: mk(64, drawGlowSprite, { repeat: false }),
  };
}

/**
 * Creates a grounded contact-shadow plane mesh ready to sit beneath a building or tree.
 */
export function createContactShadowMesh(THREE, texLib, width = 1.2, depth = 1.2, opacity = 0.85) {
  const geom = new THREE.PlaneGeometry(width, depth);
  geom.rotateX(-Math.PI / 2);
  const mat = new THREE.MeshBasicMaterial({
    map: texLib.contactShadow,
    transparent: true,
    opacity,
    depthWrite: false,
    polygonOffset: true,
    polygonOffsetFactor: -1,
  });
  const mesh = new THREE.Mesh(geom, mat);
  mesh.renderOrder = 1;
  return mesh;
}

export function disposeTextureLibrary(lib) {
  if (!lib) return;
  for (const key of Object.keys(lib)) {
    if (lib[key] && typeof lib[key].dispose === "function") {
      lib[key].dispose();
    }
  }
}