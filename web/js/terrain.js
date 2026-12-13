// Smooth low-poly heightfield terrain, animated water, multi-color rounded trees,
// and 4-tier road / downtown plaza renderer for IslandSim 2.0.

const DEFAULT_BIOMES = {
  DEEP_WATER: 0,
  WATER: 1,
  SAND: 2,
  PLAINS: 3,
  FOREST: 4,
  HILLS: 5,
  MOUNTAIN: 6,
  RIVER: 7,
};

const BIOME_PALETTE = {
  0: [0.06, 0.24, 0.42], // Deep water bed
  1: [0.13, 0.44, 0.56], // Shallow seabed
  2: [0.87, 0.79, 0.56], // Warm coastal sand
  3: [0.44, 0.69, 0.34], // Lush plains grass
  4: [0.27, 0.52, 0.25], // Deep forest floor
  5: [0.47, 0.55, 0.34], // Rolling hills
  6: [0.54, 0.56, 0.60], // Mountain rock
  7: [0.15, 0.47, 0.62], // Riverbed
};

const TREE_PALETTES = {
  Spring: [0x3b8c47, 0x4ea346, 0x2f753d, 0x67b346, 0x3b7a57],
  Summer: [0x2d7a3e, 0x3f8f42, 0x236333, 0x529e3f, 0x2b6e4c],
  Autumn: [0x2f6e3b, 0xc97b2b, 0xd99b26, 0xb8532a, 0x738c34],
  Winter: [0x2d5446, 0x3a6154, 0x7b969c, 0xa8bfc7, 0x45695c],
};

const FOG_COLOR = [0.07, 0.12, 0.20];
export const WATER_LEVEL = 0.02;
const BRIDGE_DECK_THICKNESS = 0.14;
export const BRIDGE_DECK_Y = WATER_LEVEL + 0.36 + BRIDGE_DECK_THICKNESS / 2;

function hash2D(x, y) {
  let n = Math.imul(x, 374761393) + Math.imul(y, 668265263);
  n = (n ^ (n >>> 13)) >>> 0;
  n = Math.imul(n, 1274126177) >>> 0;
  return ((n ^ (n >>> 16)) >>> 0) / 4294967296;
}

// Defensive tile reader supporting both compact and verbose JSON tags from Go.
function readTile(raw, biomes) {
  if (!raw) {
    return { biome: biomes.DEEP_WATER, elev: 0, revealed: false, islandId: 0, oil: 0, bridge: false };
  }
  let biome = raw.b ?? raw.biome ?? biomes.DEEP_WATER;
  if (typeof biome === "string") {
    const key = biome.toUpperCase();
    biome = biomes[key] ?? biomes.PLAINS;
  }
  const elev = Number(raw.e ?? raw.elev ?? raw.elevation ?? 0);
  const revealed = Boolean(raw.d ?? raw.rev ?? raw.revealed ?? true);
  const islandId = Number(raw.i ?? raw.islandId ?? 0);
  const oil = Number(raw.oil ?? 0);
  const bridge = Boolean(raw.br ?? raw.hasBridge ?? false);
  return { biome, elev, revealed, islandId, oil, bridge };
}

function tileTargetHeight(tile, biomes) {
  const e = Math.max(0, Math.min(1, tile.elev || 0));
  switch (tile.biome) {
    case biomes.DEEP_WATER:
      return -1.05;
    case biomes.WATER:
      return -0.36;
    case biomes.RIVER:
      return -0.18;
    case biomes.SAND:
      return 0.14 + e * 0.14;
    case biomes.PLAINS:
      return 0.36 + e * 0.28;
    case biomes.FOREST:
      return 0.44 + e * 0.34;
    case biomes.HILLS:
      return 0.92 + e * 0.85;
    case biomes.MOUNTAIN:
      return 1.95 + e * 1.9;
    default:
      return 0.36;
  }
}

function tileBiomeRGB(tile, tx, ty, season, biomes) {
  const base = BIOME_PALETTE[tile.biome] || BIOME_PALETTE[biomes.PLAINS];
  const jitter = (hash2D(tx, ty) - 0.5) * 0.06;
  let r = base[0] + jitter;
  let g = base[1] + jitter;
  let b = base[2] + jitter * 0.6;

  // Snow-capped mountain peaks
  if (tile.biome === biomes.MOUNTAIN && tile.elev > 0.62) {
    const snow = Math.min(1, (tile.elev - 0.62) * 2.8);
    r += (0.93 - r) * snow;
    g += (0.95 - g) * snow;
    b += (0.98 - b) * snow;
  }

  // Subtle dark sheen on oil-bearing ground
  if (tile.oil > 12 && (tile.biome === biomes.PLAINS || tile.biome === biomes.HILLS || tile.biome === biomes.SAND)) {
    r *= 0.88;
    g *= 0.86;
    b *= 0.84;
  }

  // Seasonal color modulation
  if (season === "Autumn") {
    if (tile.biome === biomes.PLAINS || tile.biome === biomes.HILLS) {
      r += 0.08;
      g -= 0.03;
      b -= 0.05;
    } else if (tile.biome === biomes.FOREST) {
      r += 0.10;
      g -= 0.02;
      b -= 0.04;
    }
  } else if (season === "Winter") {
    if (tile.biome === biomes.MOUNTAIN || tile.biome === biomes.HILLS) {
      r += (0.90 - r) * 0.55;
      g += (0.93 - g) * 0.55;
      b += (0.97 - b) * 0.55;
    } else if (tile.biome === biomes.PLAINS || tile.biome === biomes.FOREST) {
      r += (0.82 - r) * 0.22;
      g += (0.86 - g) * 0.22;
      b += (0.91 - b) * 0.22;
    }
  }

  return [
    Math.max(0, Math.min(1, r)),
    Math.max(0, Math.min(1, g)),
    Math.max(0, Math.min(1, b)),
  ];
}

/**
 * Optional helper that upgrades scene lighting & shadows for a clean stylized diorama look.
 */
export function applyStylizedLighting(THREE, scene, renderer) {
  if (renderer) {
    renderer.shadowMap.enabled = true;
    renderer.shadowMap.type = THREE.PCFSoftShadowMap;
    if ("ACESFilmicToneMapping" in THREE) {
      renderer.toneMapping = THREE.ACESFilmicToneMapping;
      renderer.toneMappingExposure = 1.06;
    }
  }

  if (!scene.fog) {
    scene.fog = new THREE.FogExp2(0x162b44, 0.0042);
  }

  // Remove any previously injected lights from this helper before re-adding
  const prev = scene.getObjectByName("islandsim-stylized-lights");
  if (prev) scene.remove(prev);

  const rig = new THREE.Group();
  rig.name = "islandsim-stylized-lights";

  const hemi = new THREE.HemisphereLight(0xdbeafe, 0x3b4d32, 0.85);
  rig.add(hemi);

  const sun = new THREE.DirectionalLight(0xfff5e0, 1.35);
  sun.position.set(58, 92, 44);
  sun.castShadow = true;
  sun.shadow.mapSize.set(2048, 2048);
  sun.shadow.camera.near = 10;
  sun.shadow.camera.far = 260;
  const bound = 88;
  sun.shadow.camera.left = -bound;
  sun.shadow.camera.right = bound;
  sun.shadow.camera.top = bound;
  sun.shadow.camera.bottom = -bound;
  sun.shadow.bias = -0.0005;
  rig.add(sun);

  const rim = new THREE.DirectionalLight(0x7dd3fc, 0.35);
  rim.position.set(-55, 36, -48);
  rig.add(rim);

  scene.add(rig);
  return rig;
}

/**
 * Creates the modular 3D terrain, water, rounded foliage, and road-hierarchy system.
 *
 * Options:
 *   centered: true  -> tile (x,y) maps to world (x - W/2, h, y - H/2)
 *   centered: false -> tile (x,y) maps to world (x, h, y)
 *   biomes: override biome numeric IDs if your world.go uses non-default values
 */
export function createTerrainSystem(THREE, scene, texLib, opts = {}) {
  const centered = opts.centered !== false;
  const biomes = { ...DEFAULT_BIOMES, ...(opts.biomes || {}) };

  const root = new THREE.Group();
  root.name = "islandsim-terrain-root";
  scene.add(root);

  let width = 0;
  let height = 0;
  let offsetX = 0;
  let offsetZ = 0;
  let tiles = [];
  let vertexElev = null;
  let currentSeason = "Spring";
  let peekFog = false;

  let terrainMesh = null;
  let waterMesh = null;
  let foliageGroup = null;
  let roadsGroup = null;

  let occupiedSet = new Set();
  let clearedWoodland = new Set();
  let lastRoads = [];

  const dummy = new THREE.Object3D();
  const tmpColor = new THREE.Color();

  function tileToWorldX(tx) {
    return tx - offsetX;
  }

  function tileToWorldZ(ty) {
    return ty - offsetZ;
  }

  function worldToTile(wx, wz) {
    return {
      x: Math.round(wx + offsetX),
      y: Math.round(wz + offsetZ),
    };
  }

  function tileAt(tx, ty) {
    if (tx < 0 || ty < 0 || tx >= width || ty >= height) return null;
    return tiles[ty * width + tx];
  }

  // Smooth bilinear elevation lookup matching the rendered heightfield mesh exactly.
  function heightAt(fx, fy) {
    if (!vertexElev || width === 0 || height === 0) return 0;
    const cols = width + 1;
    const u = Math.max(0, Math.min(width - 0.0001, fx + 0.5));
    const v = Math.max(0, Math.min(height - 0.0001, fy + 0.5));
    const x0 = Math.floor(u);
    const y0 = Math.floor(v);
    const fu = u - x0;
    const fv = v - y0;

    const h00 = vertexElev[y0 * cols + x0];
    const h10 = vertexElev[y0 * cols + x0 + 1];
    const h01 = vertexElev[(y0 + 1) * cols + x0];
    const h11 = vertexElev[(y0 + 1) * cols + x0 + 1];

    const h0 = h00 + (h10 - h00) * fu;
    const h1 = h01 + (h11 - h01) * fu;
    return h0 + (h1 - h0) * fv;
  }

  function computeVertexColor(vx, vy, outArr, idx3) {
    let r = 0;
    let g = 0;
    let b = 0;
    let count = 0;
    let anyRevealed = false;

    for (let dy = -1; dy <= 0; dy++) {
      for (let dx = -1; dx <= 0; dx++) {
        const tx = vx + dx;
        const ty = vy + dy;
        const t = tileAt(tx, ty);
        if (!t) continue;
        if (t.revealed || peekFog) anyRevealed = true;
        const rgb = tileBiomeRGB(t, tx, ty, currentSeason, biomes);
        r += rgb[0];
        g += rgb[1];
        b += rgb[2];
        count++;
      }
    }

    if (count > 0) {
      r /= count;
      g /= count;
      b /= count;
    }

    if (!anyRevealed) {
      r = r * 0.14 + FOG_COLOR[0] * 0.86;
      g = g * 0.14 + FOG_COLOR[1] * 0.86;
      b = b * 0.14 + FOG_COLOR[2] * 0.86;
    }

    outArr[idx3] = r;
    outArr[idx3 + 1] = g;
    outArr[idx3 + 2] = b;
  }

  function disposeGroup(group) {
    if (!group) return;
    group.traverse((obj) => {
      if (obj.geometry) obj.geometry.dispose();
      if (obj.material) {
        if (Array.isArray(obj.material)) obj.material.forEach((m) => m.dispose());
        else obj.material.dispose();
      }
    });
    root.remove(group);
  }

  function buildHeightfieldMesh() {
    if (terrainMesh) {
      terrainMesh.geometry.dispose();
      terrainMesh.material.dispose();
      root.remove(terrainMesh);
      terrainMesh = null;
    }

    const cols = width + 1;
    const rows = height + 1;
    const vCount = cols * rows;

    // 1. Precompute per-tile base elevation
    const tileHeights = new Float32Array(width * height);
    for (let ty = 0; ty < height; ty++) {
      for (let tx = 0; tx < width; tx++) {
        tileHeights[ty * width + tx] = tileTargetHeight(tiles[ty * width + tx], biomes);
      }
    }

    // 2. Smooth corner vertices across up to 4 neighboring tiles
    vertexElev = new Float32Array(vCount);
    const positions = new Float32Array(vCount * 3);
    const colors = new Float32Array(vCount * 3);
    const uvs = new Float32Array(vCount * 2);

    for (let vy = 0; vy < rows; vy++) {
      for (let vx = 0; vx < cols; vx++) {
        let sumH = 0;
        let cnt = 0;
        for (let dy = -1; dy <= 0; dy++) {
          for (let dx = -1; dx <= 0; dx++) {
            const tx = vx + dx;
            const ty = vy + dy;
            if (tx >= 0 && ty >= 0 && tx < width && ty < height) {
              sumH += tileHeights[ty * width + tx];
              cnt++;
            }
          }
        }
        const h = cnt > 0 ? sumH / cnt : -1.0;
        const vi = vy * cols + vx;
        vertexElev[vi] = h;

        const p3 = vi * 3;
        positions[p3] = vx - 0.5 - offsetX;
        positions[p3 + 1] = h;
        positions[p3 + 2] = vy - 0.5 - offsetZ;

        computeVertexColor(vx, vy, colors, p3);

        const u2 = vi * 2;
        uvs[u2] = vx / width;
        uvs[u2 + 1] = vy / height;
      }
    }

    // 3. Build alternating diagonal triangles to avoid directional striping
    const indices = new Uint32Array(width * height * 6);
    let ptr = 0;
    for (let ty = 0; ty < height; ty++) {
      for (let tx = 0; tx < width; tx++) {
        const a = ty * cols + tx;
        const b = a + 1;
        const c = (ty + 1) * cols + tx;
        const d = c + 1;
        if ((tx + ty) % 2 === 0) {
          indices[ptr++] = a;
          indices[ptr++] = c;
          indices[ptr++] = b;
          indices[ptr++] = b;
          indices[ptr++] = c;
          indices[ptr++] = d;
        } else {
          indices[ptr++] = a;
          indices[ptr++] = c;
          indices[ptr++] = d;
          indices[ptr++] = a;
          indices[ptr++] = d;
          indices[ptr++] = b;
        }
      }
    }

    const geom = new THREE.BufferGeometry();
    geom.setAttribute("position", new THREE.BufferAttribute(positions, 3));
    geom.setAttribute("color", new THREE.BufferAttribute(colors, 3));
    geom.setAttribute("uv", new THREE.BufferAttribute(uvs, 2));
    geom.setIndex(new THREE.BufferAttribute(indices, 1));
    geom.computeVertexNormals();

    const mat = new THREE.MeshStandardMaterial({
      vertexColors: true,
      map: texLib ? texLib.grassDetail : null,
      roughness: 0.88,
      metalness: 0.02,
      flatShading: true,
    });

    terrainMesh = new THREE.Mesh(geom, mat);
    terrainMesh.name = "islandsim-heightfield";
    terrainMesh.receiveShadow = true;
    root.add(terrainMesh);
  }

  function buildWaterPlane() {
    if (waterMesh) {
      waterMesh.geometry.dispose();
      waterMesh.material.dispose();
      root.remove(waterMesh);
      waterMesh = null;
    }

    const geom = new THREE.PlaneGeometry(width + 48, height + 48);
    geom.rotateX(-Math.PI / 2);

    const mat = new THREE.MeshStandardMaterial({
      color: 0x2293b8,
      map: texLib ? texLib.waterShimmer : null,
      transparent: true,
      opacity: 0.84,
      roughness: 0.24,
      metalness: 0.14,
    });

    waterMesh = new THREE.Mesh(geom, mat);
    waterMesh.name = "islandsim-ocean";
    waterMesh.position.set(
      centered ? 0 : width * 0.5,
      WATER_LEVEL,
      centered ? 0 : height * 0.5
    );
    waterMesh.receiveShadow = true;
    root.add(waterMesh);
  }

  function rebuildFoliage() {
    disposeGroup(foliageGroup);
    foliageGroup = new THREE.Group();
    foliageGroup.name = "islandsim-foliage";

    const palette = TREE_PALETTES[currentSeason] || TREE_PALETTES.Spring;
    const trees = [];

    for (let ty = 0; ty < height; ty++) {
      for (let tx = 0; tx < width; tx++) {
        const idx = ty * width + tx;
        const t = tiles[idx];
        if ((!t.revealed && !peekFog) || occupiedSet.has(idx) || clearedWoodland.has(idx)) continue;

        let count = 0;
        if (t.biome === biomes.FOREST) {
          count = 2 + (hash2D(tx + 7, ty + 13) > 0.45 ? 1 : 0);
        } else if (t.biome === biomes.HILLS && hash2D(tx + 31, ty + 19) > 0.78) {
          count = 1;
        } else if (t.biome === biomes.PLAINS && hash2D(tx + 53, ty + 41) > 0.93) {
          count = 1;
        }

        for (let k = 0; k < count; k++) {
          const jx = (hash2D(tx * 17 + k, ty * 23) - 0.5) * 0.66;
          const jz = (hash2D(tx * 29, ty * 19 + k) - 0.5) * 0.66;
          const fx = tx + jx;
          const fy = ty + jz;
          const h = heightAt(fx, fy);
          if (h < WATER_LEVEL + 0.12) continue;

          const scale = 0.72 + hash2D(tx + k * 5, ty * 3) * 0.52;
          const colHex = palette[Math.floor(hash2D(tx * 11 + k, ty * 7) * palette.length)];
          const rotY = hash2D(tx + k, ty + 99) * Math.PI * 2;
          trees.push({ fx, fy, h, scale, colHex, rotY });
        }
      }
    }

    if (trees.length === 0) {
      root.add(foliageGroup);
      return;
    }

    const trunkGeom = new THREE.CylinderGeometry(0.055, 0.09, 0.48, 6);
    const trunkMat = new THREE.MeshStandardMaterial({ color: 0x6b472b, roughness: 0.92 });
    const trunkInst = new THREE.InstancedMesh(trunkGeom, trunkMat, trees.length);
    trunkInst.castShadow = true;
    trunkInst.receiveShadow = true;

    const canopyAGeom = new THREE.IcosahedronGeometry(0.30, 1);
    const canopyAMat = new THREE.MeshStandardMaterial({ roughness: 0.82, flatShading: true });
    const canopyAInst = new THREE.InstancedMesh(canopyAGeom, canopyAMat, trees.length);
    canopyAInst.castShadow = true;
    canopyAInst.receiveShadow = true;

    const canopyBGeom = new THREE.IcosahedronGeometry(0.21, 1);
    const canopyBMat = new THREE.MeshStandardMaterial({ roughness: 0.80, flatShading: true });
    const canopyBInst = new THREE.InstancedMesh(canopyBGeom, canopyBMat, trees.length);
    canopyBInst.castShadow = true;

    let shadowInst = null;
    if (texLib && texLib.contactShadow) {
      const sGeom = new THREE.PlaneGeometry(0.88, 0.88);
      sGeom.rotateX(-Math.PI / 2);
      const sMat = new THREE.MeshBasicMaterial({
        map: texLib.contactShadow,
        transparent: true,
        opacity: 0.65,
        depthWrite: false,
      });
      shadowInst = new THREE.InstancedMesh(sGeom, sMat, trees.length);
      shadowInst.renderOrder = 1;
    }

    for (let i = 0; i < trees.length; i++) {
      const tr = trees[i];
      const wx = tileToWorldX(tr.fx);
      const wz = tileToWorldZ(tr.fy);

      // Trunk
      dummy.position.set(wx, tr.h + 0.22 * tr.scale, wz);
      dummy.rotation.set(0, tr.rotY, 0);
      dummy.scale.set(tr.scale, tr.scale, tr.scale);
      dummy.updateMatrix();
      trunkInst.setMatrixAt(i, dummy.matrix);

      // Primary rounded canopy puff
      dummy.position.set(wx, tr.h + 0.56 * tr.scale, wz);
      dummy.rotation.set(0.15, tr.rotY, 0.1);
      dummy.scale.set(tr.scale * 1.05, tr.scale * 0.92, tr.scale * 1.05);
      dummy.updateMatrix();
      canopyAInst.setMatrixAt(i, dummy.matrix);
      tmpColor.setHex(tr.colHex);
      canopyAInst.setColorAt(i, tmpColor);

      // Secondary asymmetric puff for organic silhouette
      const offX = Math.cos(tr.rotY) * 0.13 * tr.scale;
      const offZ = Math.sin(tr.rotY) * 0.13 * tr.scale;
      dummy.position.set(wx + offX, tr.h + 0.72 * tr.scale, wz + offZ);
      dummy.rotation.set(-0.1, tr.rotY + 1.2, 0.2);
      dummy.scale.set(tr.scale, tr.scale * 0.9, tr.scale);
      dummy.updateMatrix();
      canopyBInst.setMatrixAt(i, dummy.matrix);
      tmpColor.offsetHSL(0.01, 0.02, 0.05);
      canopyBInst.setColorAt(i, tmpColor);

      // Grounded contact shadow disc
      if (shadowInst) {
        dummy.position.set(wx, tr.h + 0.03, wz);
        dummy.rotation.set(0, 0, 0);
        dummy.scale.set(tr.scale, 1, tr.scale);
        dummy.updateMatrix();
        shadowInst.setMatrixAt(i, dummy.matrix);
      }
    }

    trunkInst.instanceMatrix.needsUpdate = true;
    canopyAInst.instanceMatrix.needsUpdate = true;
    canopyBInst.instanceMatrix.needsUpdate = true;
    if (canopyAInst.instanceColor) canopyAInst.instanceColor.needsUpdate = true;
    if (canopyBInst.instanceColor) canopyBInst.instanceColor.needsUpdate = true;

    foliageGroup.add(trunkInst, canopyAInst, canopyBInst);
    if (shadowInst) {
      shadowInst.instanceMatrix.needsUpdate = true;
      foliageGroup.add(shadowInst);
    }
    root.add(foliageGroup);
  }

  function rebuildRoads() {
    disposeGroup(roadsGroup);
    roadsGroup = new THREE.Group();
    roadsGroup.name = "islandsim-roads";

    if (!lastRoads || lastRoads.length === 0) {
      root.add(roadsGroup);
      return;
    }

    const roadLookup = new Set();
    for (const r of lastRoads) {
      roadLookup.add(r.y * width + r.x);
    }

    const buckets = {
      dirt: [],
      cobble: [],
      side: [],
      avenue: [],
      smart: [],
      plaza: [],
      bridges: [],
      stoneBridges: [],
    };

    for (const r of lastRoads) {
      const hasE = roadLookup.has(r.y * width + (r.x + 1));
      const hasW = roadLookup.has(r.y * width + (r.x - 1));
      const hasN = roadLookup.has((r.y - 1) * width + r.x);
      const hasS = roadLookup.has((r.y + 1) * width + r.x);
      const horizontal = (hasE || hasW) && !(hasN || hasS);
      const rotY = horizontal ? Math.PI * 0.5 : 0;

      if (r.br) {
        buckets[r.sb ? "stoneBridges" : "bridges"].push({ r, rotY });
        continue;
      }
      if (r.t === 2) {
        buckets.plaza.push({ r, rotY: 0 });
      } else if (r.l >= 4) {
        buckets.smart.push({ r, rotY });
      } else if (r.l === 3) {
        if (r.t === 1) buckets.avenue.push({ r, rotY });
        else buckets.side.push({ r, rotY });
      } else if (r.l === 2) {
        buckets.cobble.push({ r, rotY });
      } else {
        buckets.dirt.push({ r, rotY });
      }
    }

    const addRoadLayer = (items, mapTex, colorHex, sx, sz, liftY, offset = 0) => {
      if (!items.length) return;
      const geom = new THREE.BoxGeometry(sx, 0.06, sz);
      const mat = new THREE.MeshStandardMaterial({
        color: mapTex ? 0xffffff : colorHex,
        map: mapTex || null,
        roughness: 0.86,
        metalness: 0.05,
      });
      const inst = new THREE.InstancedMesh(geom, mat, items.length);
      inst.receiveShadow = true;

      for (let i = 0; i < items.length; i++) {
        const { r, rotY } = items[i];
        const h = Math.max(WATER_LEVEL + 0.05, heightAt(r.x, r.y));
        dummy.position.set(tileToWorldX(r.x) + offset * Math.cos(rotY), h + liftY, tileToWorldZ(r.y) - offset * Math.sin(rotY));
        dummy.rotation.set(0, rotY, 0);
        dummy.scale.set(1, 1, 1);
        dummy.updateMatrix();
        inst.setMatrixAt(i, dummy.matrix);
      }
      inst.instanceMatrix.needsUpdate = true;
      roadsGroup.add(inst);
    };

    addRoadLayer(buckets.dirt, texLib?.roadDirt, 0xa3825c, 0.82, 0.82, 0.02);
    addRoadLayer(buckets.cobble, texLib?.roadCobble, 0x8a8f96, 0.90, 0.90, 0.025);
    addRoadLayer(buckets.side, texLib?.roadAsphaltSide, 0x3f4752, 0.92, 0.92, 0.03);
    addRoadLayer(buckets.avenue, texLib?.roadAsphaltAvenue, 0x2d3540, 1.0, 1.0, 0.032);
    addRoadLayer(buckets.smart, texLib?.roadSmart, 0x243447, 1.0, 1.0, 0.036);
    addRoadLayer(buckets.plaza, texLib?.concretePlaza, 0xb8c0c8, 1.06, 1.06, 0.028);

    for (const side of [-1, 1]) {
      addRoadLayer(buckets.avenue, texLib?.concretePlaza, 0xb8c0c8, 0.095, 1.0, 0.06, side * 0.45);
      addRoadLayer(buckets.side, null, 0xadb5b9, 0.064, 0.94, 0.055, side * 0.43);
    }

    // River bridges with deck + twin side railings
    for (const [bridges, stone] of [[buckets.bridges, false], [buckets.stoneBridges, true]]) {
      if (bridges.length === 0) continue;
      const deckGeom = new THREE.BoxGeometry(0.96, BRIDGE_DECK_THICKNESS, 1.02);
      const deckMat = new THREE.MeshStandardMaterial({
        color: 0xffffff,
        map: (stone ? texLib?.stoneMasonry : texLib?.timberPlank) || null,
        roughness: 0.82,
      });
      const deckInst = new THREE.InstancedMesh(deckGeom, deckMat, bridges.length);
      deckInst.castShadow = true;
      deckInst.receiveShadow = true;

      const railGeom = new THREE.BoxGeometry(stone ? .14 : .08, .18, 1.02);
      const railMat = new THREE.MeshStandardMaterial({ color: stone ? 0x988978 : 0x64748b, roughness: 0.8 });
      const railInst = new THREE.InstancedMesh(railGeom, railMat, bridges.length * 2);
      railInst.castShadow = true;
      const arches = stone ? new THREE.InstancedMesh(new THREE.TorusGeometry(.38, .075, 5, 14, Math.PI), railMat, bridges.length * 2) : null;

      for (let i = 0; i < bridges.length; i++) {
        const { r, rotY } = bridges[i];
        const wx = tileToWorldX(r.x);
        const wz = tileToWorldZ(r.y);
        const by = BRIDGE_DECK_Y - BRIDGE_DECK_THICKNESS / 2;

        dummy.position.set(wx, by, wz);
        dummy.rotation.set(0, rotY, 0);
        dummy.scale.set(1, 1, 1);
        dummy.updateMatrix();
        deckInst.setMatrixAt(i, dummy.matrix);

        const cosR = Math.cos(rotY);
        const sinR = Math.sin(rotY);
        for (let side = 0; side < 2; side++) {
          const sign = side === 0 ? -0.44 : 0.44;
          dummy.position.set(wx + cosR * sign, by + 0.14, wz - sinR * sign);
          dummy.rotation.set(0, rotY, 0);
          dummy.updateMatrix();
          railInst.setMatrixAt(i * 2 + side, dummy.matrix);
          if (arches) {
            dummy.position.set(wx + cosR * sign, by - .42, wz - sinR * sign);
            dummy.rotation.set(0, rotY + Math.PI/2, 0);
            dummy.updateMatrix();
            arches.setMatrixAt(i * 2 + side, dummy.matrix);
          }
        }
      }
      deckInst.instanceMatrix.needsUpdate = true;
      railInst.instanceMatrix.needsUpdate = true;
      roadsGroup.add(deckInst, railInst);
      if (arches) {
        arches.instanceMatrix.needsUpdate = true;
        roadsGroup.add(arches);
      }
    }

    root.add(roadsGroup);
  }

  function refreshAllVertexColors() {
    if (!terrainMesh) return;
    const colAttr = terrainMesh.geometry.getAttribute("color");
    const arr = colAttr.array;
    const cols = width + 1;
    const rows = height + 1;
    for (let vy = 0; vy < rows; vy++) {
      for (let vx = 0; vx < cols; vx++) {
        computeVertexColor(vx, vy, arr, (vy * cols + vx) * 3);
      }
    }
    colAttr.needsUpdate = true;
  }

  return {
    root,
    tileToWorldX,
    tileToWorldZ,
    worldToTile,
    heightAt,

    build(worldData, buildings = [], roads = [], season = "Spring", showUndiscovered = false, cleared = []) {
      peekFog = showUndiscovered;
      width = worldData.width ?? worldData.w ?? 0;
      height = worldData.height ?? worldData.h ?? 0;
      offsetX = centered ? (width - 1) * 0.5 : 0;
      offsetZ = centered ? (height - 1) * 0.5 : 0;
      currentSeason = season || "Spring";

      const rawTiles = worldData.tiles || [];
      tiles = new Array(width * height);
      for (let i = 0; i < width * height; i++) {
        tiles[i] = readTile(rawTiles[i], biomes);
      }

      clearedWoodland = new Set(cleared || []);
      occupiedSet = new Set();
      for (const b of buildings || []) occupiedSet.add(b.y * width + b.x);
      for (const r of roads || []) occupiedSet.add(r.y * width + r.x);
      lastRoads = roads || [];

      buildHeightfieldMesh();
      buildWaterPlane();
      rebuildFoliage();
      rebuildRoads();
    },

    updateRevealed(indices) {
      if (!terrainMesh || !indices || !indices.length) return;
      const colAttr = terrainMesh.geometry.getAttribute("color");
      const arr = colAttr.array;
      const cols = width + 1;
      let foliageDirty = false;

      for (let i = 0; i < indices.length; i++) {
        const idx = indices[i];
        const t = tiles[idx];
        if (!t || t.revealed) continue;
        t.revealed = true;
        if (t.biome === biomes.FOREST || t.biome === biomes.HILLS || t.biome === biomes.PLAINS) {
          foliageDirty = true;
        }
        const tx = idx % width;
        const ty = Math.floor(idx / width);
        for (let dy = 0; dy <= 1; dy++) {
          for (let dx = 0; dx <= 1; dx++) {
            const vx = tx + dx;
            const vy = ty + dy;
            computeVertexColor(vx, vy, arr, (vy * cols + vx) * 3);
          }
        }
      }
      colAttr.needsUpdate = true;
      if (foliageDirty) rebuildFoliage();
    },

    updateRoadsAndOccupancy(buildings, roads) {
      let roadsChanged = false;
      if (roads !== undefined && roads !== null) {
        lastRoads = roads;
        roadsChanged = true;
      }

      const nextOcc = new Set();
      for (const b of buildings || []) nextOcc.add(b.y * width + b.x);
      for (const r of lastRoads || []) nextOcc.add(r.y * width + r.x);

      let occChanged = nextOcc.size !== occupiedSet.size;
      if (!occChanged) {
        for (const k of nextOcc) {
          if (!occupiedSet.has(k)) {
            occChanged = true;
            break;
          }
        }
      }
      occupiedSet = nextOcc;

      if (roadsChanged) rebuildRoads();
      if (occChanged) rebuildFoliage();
    },

    updateWoodland(cleared) {
      if (!Array.isArray(cleared)) return;
      if (cleared.length === clearedWoodland.size && cleared.every(index => clearedWoodland.has(index))) return;
      clearedWoodland = new Set(cleared);
      rebuildFoliage();
    },

    setPeekFog(enabled) {
      if (peekFog === enabled) return;
      peekFog = enabled;
      refreshAllVertexColors();
      rebuildFoliage();
    },

    setSeason(season) {
      if (!season || season === currentSeason) return;
      currentSeason = season;
      refreshAllVertexColors();
      rebuildFoliage();
    },

    update(elapsedSeconds) {
      if (!waterMesh) return;
      waterMesh.position.y = WATER_LEVEL + Math.sin(elapsedSeconds * 1.45) * 0.022;
      if (texLib && texLib.waterShimmer) {
        texLib.waterShimmer.offset.x = (elapsedSeconds * 0.015) % 1;
        texLib.waterShimmer.offset.y = (elapsedSeconds * 0.009) % 1;
      }
    },

    getPickTargets() {
      return terrainMesh ? [terrainMesh] : [];
    },

    dispose() {
      if (terrainMesh) {
        terrainMesh.geometry.dispose();
        terrainMesh.material.dispose();
        root.remove(terrainMesh);
        terrainMesh = null;
      }
      if (waterMesh) {
        waterMesh.geometry.dispose();
        waterMesh.material.dispose();
        root.remove(waterMesh);
        waterMesh = null;
      }
      disposeGroup(foliageGroup);
      disposeGroup(roadsGroup);
      foliageGroup = null;
      roadsGroup = null;
      scene.remove(root);
    },
  };
}