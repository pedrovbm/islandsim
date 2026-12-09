// Modular 3D Transit Renderer: Road & Hover Vehicles, 6-Tier Historical Maritime Fleet,
// Citizen Boats, and 3D Airplanes / Jetliners / VTOLs / Orbital Shuttles with ground shadows.
import { createContactShadowMesh } from "/js/textures.js";

export const VEHICLE_LABELS = [
  "Horse Cart",
  "Sedan",
  "Police Cruiser",
  "Fire Truck",
  "Ambulance",
  "Utility Truck",
  "Hover Car",
];

export const SHIP_TIER_LABELS = [
  "",
  "Dugout Canoe",
  "Timber Sailboat",
  "Oceanic Caravel",
  "Steamship",
  "Motor Cargo Ship",
  "Autonomous Hydrofoil",
];

export const AIRCRAFT_KIND_LABELS = [
  "",
  "Prop Plane",
  "Jetliner",
  "VTOL Hovercraft",
  "Orbital Shuttle",
];

const CAR_COLORS = [0x2563eb, 0xdc2626, 0xf8fafc, 0xeab308, 0x16a34a, 0x64748b];
const CONTAINER_COLORS = [0xdc2626, 0x2563eb, 0xf59e0b, 0x16a34a, 0xe2e8f0];

function parseHexColor(val, fallback) {
  if (typeof val === "number" && Number.isFinite(val)) return val;
  if (typeof val === "string" && val.length > 0) {
    const cleaned = val.startsWith("#") ? val.slice(1) : val;
    const parsed = parseInt(cleaned, 16);
    if (!Number.isNaN(parsed)) return parsed;
  }
  return fallback;
}

function lerpAngle(a, b, t) {
  let diff = b - a;
  while (diff > Math.PI) diff -= Math.PI * 2;
  while (diff < -Math.PI) diff += Math.PI * 2;
  return a + diff * t;
}

export function createTransitSystem(THREE, scene, texLib) {
  const vehiclesGroup = new THREE.Group();
  vehiclesGroup.name = "islandsim-vehicles";
  scene.add(vehiclesGroup);

  const shipsGroup = new THREE.Group();
  shipsGroup.name = "islandsim-ships";
  scene.add(shipsGroup);

  const citizenBoatsGroup = new THREE.Group();
  citizenBoatsGroup.name = "islandsim-citizen-boats";
  scene.add(citizenBoatsGroup);

  const aircraftGroup = new THREE.Group();
  aircraftGroup.name = "islandsim-aircraft";
  scene.add(aircraftGroup);

  const unitBox = new THREE.BoxGeometry(1, 1, 1);
  const unitCyl = new THREE.CylinderGeometry(0.5, 0.5, 1, 8);
  const unitCone = new THREE.ConeGeometry(0.5, 1, 6);
  const unitSphere = new THREE.SphereGeometry(0.5, 8, 6);

  const matCache = new Map();
  function mat(hex, roughness = 0.72, metalness = 0.1, emissive = 0x000000, emissiveIntensity = 0) {
    const key = `${hex}_${roughness}_${metalness}_${emissive}_${emissiveIntensity}`;
    let m = matCache.get(key);
    if (!m) {
      m = new THREE.MeshStandardMaterial({
        color: hex,
        roughness,
        metalness,
        emissive,
        emissiveIntensity,
        flatShading: true,
      });
      matCache.set(key, m);
    }
    return m;
  }

  const wakeMat = new THREE.MeshBasicMaterial({
    color: 0xe0f2fe,
    transparent: true,
    opacity: 0.48,
    depthWrite: false,
  });
  const sirenRedMat = new THREE.MeshBasicMaterial({ color: 0xef4444 });
  const sirenBlueMat = new THREE.MeshBasicMaterial({ color: 0x38bdf8 });
  const hoverGlowMat = new THREE.MeshBasicMaterial({ color: 0x2dd4bf });
  const plumeOuterMat = new THREE.MeshBasicMaterial({ color: 0xf97316, transparent: true, opacity: 0.85 });
  const plumeInnerMat = new THREE.MeshBasicMaterial({ color: 0xfef08a });
  const navRedMat = new THREE.MeshBasicMaterial({ color: 0xef4444 });
  const navGreenMat = new THREE.MeshBasicMaterial({ color: 0x22c55e });

  function addPart(parent, geo, material, x, y, z, sx = 1, sy = 1, sz = 1, rx = 0, ry = 0, rz = 0) {
    const m = new THREE.Mesh(geo, material);
    m.position.set(x, y, z);
    m.scale.set(sx, sy, sz);
    if (rx || ry || rz) m.rotation.set(rx, ry, rz);
    m.castShadow = true;
    m.receiveShadow = true;
    parent.add(m);
    return m;
  }

  function addWheels(g, halfW, wheelZ, radius = 0.065) {
    const tireMat = mat(0x18181b, 0.92);
    const rimMat = mat(0xcbd5e1, 0.35, 0.5);
    for (const sx of [-halfW, halfW]) {
      for (const sz of [-wheelZ, wheelZ]) {
        addPart(g, unitCyl, tireMat, sx, radius, sz, radius * 2, 0.05, radius * 2, 0, 0, Math.PI / 2);
        addPart(g, unitCyl, rimMat, sx + (sx > 0 ? 0.015 : -0.015), radius, sz, radius * 1.05, 0.03, radius * 1.05, 0, 0, Math.PI / 2);
      }
    }
  }

  // --- Road & Hover Vehicles ---

  function createVehicleMesh(v) {
    const g = new THREE.Group();
    const initAngle = Math.atan2(v.dx || 0, v.dy || 1);
    const glassMat = mat(0x1e293b, 0.18, 0.45);
    const headMat = mat(0xfef08a, 0.2, 0, 0xfef08a, 0.9);
    const tailMat = mat(0xef4444, 0.25, 0, 0xdc2626, 0.75);
    const bumperMat = mat(0x334155, 0.6, 0.3);

    if (v.k === 0) {
      addWheels(g, 0.15, 0.14, 0.075);
      addPart(g, unitBox, mat(0x92400e, 0.88), 0, 0.14, -0.08, 0.28, 0.12, 0.44);
      addPart(g, unitBox, mat(0xd97706, 0.88), 0, 0.23, -0.10, 0.24, 0.10, 0.32);
      addPart(g, unitBox, mat(0x78350f, 0.85), 0, 0.16, 0.27, 0.12, 0.13, 0.22);
      addPart(g, unitBox, mat(0x5c2d0c, 0.85), 0, 0.25, 0.36, 0.08, 0.12, 0.09);
      return { group: g, kind: v.k, rx: v.x, ry: v.y, angle: initAngle };
    }

    if (v.k === 3) {
      const len = 0.84, wid = 0.38;
      addWheels(g, wid * 0.5, 0.26, 0.072);
      addPart(g, unitBox, mat(0xdc2626, 0.45, 0.2), 0, 0.17, 0, wid, 0.18, len);
      addPart(g, unitBox, mat(0xb91c1c, 0.45, 0.2), 0, 0.31, 0.20, wid * 0.96, 0.14, 0.34);
      addPart(g, unitBox, mat(0xf8fafc, 0.5), 0, 0.20, -0.14, wid * 1.01, 0.05, 0.48);
      addPart(g, unitBox, glassMat, 0, 0.31, 0.375, wid * 0.82, 0.10, 0.02);
      addPart(g, unitBox, mat(0xe2e8f0, 0.4, 0.5), 0, 0.34, -0.14, 0.14, 0.06, 0.54);
      for (const sx of [-0.12, 0.12]) {
        addPart(g, unitBox, headMat, sx, 0.15, len * 0.505, 0.07, 0.05, 0.02);
        addPart(g, unitBox, tailMat, sx, 0.15, -len * 0.505, 0.07, 0.05, 0.02);
      }
      const l1 = new THREE.Mesh(unitBox, sirenRedMat);
      l1.position.set(-0.08, 0.41, 0.26);
      l1.scale.set(0.10, 0.06, 0.07);
      const l2 = new THREE.Mesh(unitBox, sirenBlueMat);
      l2.position.set(0.08, 0.41, 0.26);
      l2.scale.set(0.10, 0.06, 0.07);
      g.add(l1, l2);
      return { group: g, kind: v.k, rx: v.x, ry: v.y, angle: initAngle };
    }

    if (v.k === 4) {
      const len = 0.76, wid = 0.36;
      addWheels(g, wid * 0.5, 0.23, 0.068);
      addPart(g, unitBox, mat(0xf8fafc, 0.45, 0.15), 0, 0.16, 0, wid, 0.16, len);
      addPart(g, unitBox, mat(0xf8fafc, 0.45, 0.15), 0, 0.30, -0.08, wid * 0.96, 0.16, 0.52);
      addPart(g, unitBox, mat(0xef4444, 0.5), 0, 0.18, 0, wid * 1.01, 0.045, len * 0.96);
      addPart(g, unitBox, mat(0xdc2626), 0, 0.385, -0.10, 0.18, 0.02, 0.06);
      addPart(g, unitBox, mat(0xdc2626), 0, 0.385, -0.10, 0.06, 0.02, 0.18);
      addPart(g, unitBox, glassMat, 0, 0.28, 0.22, wid * 0.80, 0.11, 0.08, -0.25, 0, 0);
      for (const sx of [-0.11, 0.11]) {
        addPart(g, unitBox, headMat, sx, 0.14, len * 0.505, 0.065, 0.045, 0.02);
        addPart(g, unitBox, tailMat, sx, 0.14, -len * 0.505, 0.065, 0.045, 0.02);
      }
      const l1 = new THREE.Mesh(unitBox, sirenRedMat);
      l1.position.set(-0.07, 0.41, 0.16);
      l1.scale.set(0.09, 0.055, 0.06);
      const l2 = new THREE.Mesh(unitBox, sirenBlueMat);
      l2.position.set(0.07, 0.41, 0.16);
      l2.scale.set(0.09, 0.055, 0.06);
      g.add(l1, l2);
      return { group: g, kind: v.k, rx: v.x, ry: v.y, angle: initAngle };
    }

    if (v.k === 5) {
      const len = 0.80, wid = 0.36;
      const cargoCols = [0xe2e8f0, 0x38bdf8, 0xf59e0b, 0x94a3b8, 0x4ade80, 0xfb923c];
      addWheels(g, wid * 0.5, 0.24, 0.07);
      addPart(g, unitBox, mat(0x334155, 0.7), 0, 0.11, 0, wid * 0.9, 0.07, len);
      addPart(g, unitBox, mat(0x475569, 0.48, 0.2), 0, 0.22, 0.24, wid * 0.94, 0.22, 0.28);
      addPart(g, unitBox, glassMat, 0, 0.25, 0.382, wid * 0.80, 0.10, 0.02);
      addPart(g, unitBox, mat(cargoCols[v.c % cargoCols.length], 0.58), 0, 0.26, -0.15, wid, 0.28, 0.48);
      for (const sx of [-0.11, 0.11]) {
        addPart(g, unitBox, headMat, sx, 0.14, len * 0.505, 0.065, 0.045, 0.02);
        addPart(g, unitBox, tailMat, sx, 0.14, -len * 0.505, 0.065, 0.045, 0.02);
      }
      return { group: g, kind: v.k, rx: v.x, ry: v.y, angle: initAngle };
    }

    if (v.k === 6) {
      // Future Hover / Maglev Car
      const len = 0.72, wid = 0.34;
      const sh = createContactShadowMesh(THREE, texLib, 0.65, 0.9, 0.42);
      sh.position.y = 0.02;
      g.add(sh);
      addPart(g, unitBox, mat(0xf8fafc, 0.22, 0.48), 0, 0.20, 0, wid, 0.11, len);
      addPart(g, unitCone, mat(0xf1f5f9, 0.22, 0.45), 0, 0.20, len * 0.58, wid, 0.18, 0.11, Math.PI / 2, 0, 0);
      addPart(g, unitBox, hoverGlowMat, 0, 0.135, 0, wid * 0.78, 0.025, len * 0.82);
      addPart(g, unitBox, glassMat, 0, 0.285, -0.02, wid * 0.78, 0.095, 0.36);
      addPart(g, unitBox, hoverGlowMat, 0, 0.20, len * 0.51, wid * 0.68, 0.03, 0.02);
      addPart(g, unitBox, tailMat, 0, 0.20, -len * 0.505, wid * 0.68, 0.03, 0.02);
      return { group: g, kind: v.k, rx: v.x, ry: v.y, angle: initAngle };
    }

    const isPolice = v.k === 2;
    const len = 0.68, wid = 0.34;
    const bodyCol = isPolice ? 0x1e3a8a : CAR_COLORS[v.c % CAR_COLORS.length];
    const roofCol = isPolice ? 0xf8fafc : bodyCol;

    addWheels(g, wid * 0.5, 0.20, 0.062);
    addPart(g, unitBox, mat(bodyCol, 0.4, 0.25), 0, 0.14, 0, wid, 0.14, len);
    addPart(g, unitBox, bumperMat, 0, 0.09, len * 0.505, wid * 0.96, 0.05, 0.04);
    addPart(g, unitBox, bumperMat, 0, 0.09, -len * 0.505, wid * 0.96, 0.05, 0.04);
    addPart(g, unitBox, mat(roofCol, 0.4, 0.2), 0, 0.26, -0.04, wid * 0.84, 0.12, 0.36);
    addPart(g, unitBox, glassMat, 0, 0.255, -0.04, wid * 0.86, 0.085, 0.30);
    addPart(g, unitBox, glassMat, 0, 0.255, -0.04, wid * 0.74, 0.085, 0.375);

    if (isPolice) {
      addPart(g, unitBox, mat(0xf8fafc), 0, 0.15, -0.02, wid * 1.01, 0.08, 0.24);
      const l1 = new THREE.Mesh(unitBox, sirenRedMat);
      l1.position.set(-0.07, 0.35, -0.02);
      l1.scale.set(0.09, 0.05, 0.06);
      const l2 = new THREE.Mesh(unitBox, sirenBlueMat);
      l2.position.set(0.07, 0.35, -0.02);
      l2.scale.set(0.09, 0.05, 0.06);
      g.add(l1, l2);
    }

    for (const sx of [-0.10, 0.10]) {
      addPart(g, unitBox, headMat, sx, 0.14, len * 0.508, 0.065, 0.045, 0.02);
      addPart(g, unitBox, tailMat, sx, 0.14, -len * 0.508, 0.065, 0.045, 0.02);
    }

    return { group: g, kind: v.k, rx: v.x, ry: v.y, angle: initAngle };
  }

  // --- 6-Tier Historical Maritime Vessels ---

  function createShipMesh(tier, role, accentHex, passengerHex = null) {
    const g = new THREE.Group();
    const bannerCol = parseHexColor(accentHex, role === "warship" ? 0xef4444 : 0x38bdf8);
    const isWar = role === "warship";
    let oars = null;
    let wake = null;
    let smoke = null;
    let wakeBaseLen = 0.50;
    let wakeBaseW = 0.24;

    if (tier <= 1) {
      // Tier 1: Dugout Canoe / River Rowboat
      addPart(g, unitBox, mat(0x7c4a21, 0.9), 0, 0.05, 0, 0.24, 0.08, 0.54);
      addPart(g, unitCone, mat(0x7c4a21, 0.9), 0, 0.05, 0.32, 0.24, 0.18, 0.08, Math.PI / 2, 0, 0);
      if (passengerHex !== null) {
        addPart(g, unitCyl, mat(passengerHex), 0, 0.14, 0, 0.10, 0.13, 0.10);
        addPart(g, unitSphere, mat(0xfde2c4), 0, 0.24, 0, 0.10, 0.10, 0.10);
      }
      oars = new THREE.Group();
      addPart(oars, unitBox, mat(0xfde68a), -0.22, 0.08, 0, 0.28, 0.025, 0.035);
      addPart(oars, unitBox, mat(0xfde68a), 0.22, 0.08, 0, 0.28, 0.025, 0.035);
      g.add(oars);
      wakeBaseW = 0.16;
      wakeBaseLen = 0.30;
    } else if (tier === 2) {
      // Tier 2: Agrarian Timber Sailboat
      addPart(g, unitBox, mat(0x8b4513, 0.84), 0, 0.07, -0.04, 0.36, 0.14, 0.68);
      addPart(g, unitCone, mat(0x8b4513, 0.84), 0, 0.07, 0.42, 0.36, 0.32, 0.16, Math.PI / 2, 0, 0);
      addPart(g, unitCyl, mat(0x451a03, 0.85), 0, 0.48, 0.04, 0.04, 0.84, 0.04);
      addPart(g, unitCone, mat(0xf8fafc, 0.72), 0, 0.50, 0.12, 0.44, 0.64, 0.08);
      addPart(g, unitBox, mat(bannerCol, 0.5), 0, 0.86, -0.05, 0.03, 0.07, 0.16);
      wakeBaseW = 0.24;
      wakeBaseLen = 0.52;
    } else if (tier === 3) {
      // Tier 3: 1500s Oceanic Caravel / Galleon (High stern castle, twin masts, square sails)
      addPart(g, unitBox, mat(0x6b3410, 0.82), 0, 0.10, -0.04, 0.46, 0.20, 0.94);
      addPart(g, unitCone, mat(0x6b3410, 0.82), 0, 0.10, 0.58, 0.46, 0.38, 0.20, Math.PI / 2, 0, 0);
      addPart(g, unitBox, mat(0x7c3f14, 0.8), 0, 0.26, -0.34, 0.42, 0.18, 0.32); // stern castle
      // Main mast + foremast with billowing square sails
      for (const [mz, mh, sw] of [[0.04, 1.08, 0.56], [0.34, 0.82, 0.40]]) {
        addPart(g, unitCyl, mat(0x451a03), 0, mh * 0.5 + 0.14, mz, 0.045, mh, 0.045);
        addPart(g, unitBox, mat(0xfef9ec, 0.74), 0, mh * 0.58 + 0.12, mz + 0.05, sw, mh * 0.52, 0.05);
        addPart(g, unitBox, mat(bannerCol, 0.5), 0, mh * 0.58 + 0.12, mz + 0.08, sw * 0.5, 0.08, 0.02);
      }
      addPart(g, unitBox, mat(isWar ? 0xef4444 : bannerCol, 0.45), 0, 1.24, -0.04, 0.03, 0.08, 0.22);
      wakeBaseW = 0.34;
      wakeBaseLen = 0.72;
    } else if (tier === 4) {
      // Tier 4: Industrial Steamship / Ironclad
      const hullCol = isWar ? 0x334155 : 0x1e293b;
      addPart(g, unitBox, mat(hullCol, 0.55, 0.42), 0, 0.11, -0.04, 0.48, 0.22, 1.08);
      addPart(g, unitCone, mat(hullCol, 0.55, 0.42), 0, 0.11, 0.66, 0.48, 0.38, 0.22, Math.PI / 2, 0, 0);
      addPart(g, unitBox, mat(0xdc2626, 0.65), 0, 0.04, 0, 0.50, 0.06, 1.06); // red waterline stripe
      addPart(g, unitBox, mat(0xe2e8f0, 0.6), 0, 0.29, -0.06, 0.36, 0.18, 0.56);
      // Twin smokestacks
      for (const sz of [-0.14, 0.12]) {
        addPart(g, unitCyl, mat(0x18181b, 0.5, 0.4), 0, 0.52, sz, 0.11, 0.36, 0.11);
        addPart(g, unitCyl, mat(bannerCol, 0.5), 0, 0.58, sz, 0.115, 0.09, 0.115);
      }
      if (isWar) {
        addPart(g, unitCyl, mat(0x475569, 0.4, 0.6), 0, 0.28, 0.38, 0.22, 0.12, 0.22);
        addPart(g, unitCyl, mat(0x0f172a, 0.4, 0.7), 0, 0.31, 0.54, 0.04, 0.26, 0.04, Math.PI / 2, 0, 0);
      }
      smoke = new THREE.Mesh(
        unitSphere,
        new THREE.MeshStandardMaterial({ color: 0xcbd5e1, transparent: true, opacity: 0.45, roughness: 1 })
      );
      smoke.position.set(0, 0.76, -0.14);
      smoke.scale.setScalar(0.14);
      g.add(smoke);
      wakeBaseW = 0.36;
      wakeBaseLen = 0.85;
    } else if (tier === 5) {
      // Tier 5: Modern Motor Cargo Ship / Destroyer
      const hullCol = isWar ? 0x475569 : 0x0f172a;
      addPart(g, unitBox, mat(hullCol, 0.48, 0.38), 0, 0.12, -0.04, 0.52, 0.24, 1.24);
      addPart(g, unitCone, mat(hullCol, 0.48, 0.38), 0, 0.12, 0.74, 0.52, 0.36, 0.24, Math.PI / 2, 0, 0);
      addPart(g, unitBox, mat(0xb91c1c, 0.6), 0, 0.04, 0, 0.54, 0.06, 1.22);
      // Aft bridge superstructure
      addPart(g, unitBox, mat(0xf8fafc, 0.5), 0, 0.38, -0.44, 0.42, 0.32, 0.26);
      addPart(g, unitBox, mat(0x0ea5e9, 0.2, 0.4), 0, 0.46, -0.305, 0.36, 0.09, 0.02);
      if (isWar) {
        addPart(g, unitBox, mat(0x334155, 0.4, 0.5), 0, 0.32, 0.14, 0.28, 0.16, 0.36);
        addPart(g, unitCyl, mat(0x1e293b, 0.4, 0.6), 0, 0.34, 0.48, 0.05, 0.30, 0.05, Math.PI / 2, 0, 0);
      } else {
        // Colorful shipping container stacks
        for (let r = 0; r < 3; r++) {
          const cz = -0.10 + r * 0.26;
          addPart(g, unitBox, mat(CONTAINER_COLORS[r % CONTAINER_COLORS.length], 0.65), -0.11, 0.30, cz, 0.18, 0.16, 0.22);
          addPart(g, unitBox, mat(CONTAINER_COLORS[(r + 2) % CONTAINER_COLORS.length], 0.65), 0.11, 0.30, cz, 0.18, 0.16, 0.22);
        }
      }
      wakeBaseW = 0.40;
      wakeBaseLen = 0.96;
    } else {
      // Tier 6: Future Autonomous Hydrofoil
      addPart(g, unitBox, mat(0xf8fafc, 0.22, 0.48), 0, 0.20, 0, 0.42, 0.14, 1.12);
      addPart(g, unitCone, mat(0xf8fafc, 0.22, 0.48), 0, 0.20, 0.72, 0.42, 0.36, 0.14, Math.PI / 2, 0, 0);
      addPart(g, unitBox, mat(0x0f172a, 0.18, 0.55), 0, 0.31, 0.04, 0.30, 0.12, 0.54);
      // Glowing hydrofoil wings
      addPart(g, unitBox, hoverGlowMat, 0, 0.08, 0.18, 0.72, 0.03, 0.12);
      addPart(g, unitBox, hoverGlowMat, 0, 0.08, -0.32, 0.58, 0.03, 0.10);
      addPart(g, unitBox, mat(bannerCol, 0.3, 0.3, bannerCol, 0.6), 0, 0.27, -0.44, 0.32, 0.06, 0.18);
      wakeBaseW = 0.32;
      wakeBaseLen = 1.12;
    }

    wake = new THREE.Mesh(unitBox, wakeMat);
    wake.position.set(0, 0.015, -wakeBaseLen * 0.9);
    wake.scale.set(wakeBaseW, 0.012, wakeBaseLen);
    g.add(wake);

    return { group: g, tier, role, oars, wake, smoke, wakeBaseW, wakeBaseLen };
  }

  // --- 3D Aviation & Orbital Craft ---

  function createAircraftMesh(ac) {
    const g = new THREE.Group();
    const stripeCol = parseHexColor(ac.c, ac.r === "sortie" ? 0xef4444 : 0x38bdf8);
    const rotors = [];
    let plume = null;

    if (ac.k === 1) {
      // Modern Prop Plane
      addPart(g, unitCyl, mat(0xf8fafc, 0.4, 0.25), 0, 0, 0, 0.16, 0.88, 0.16, Math.PI / 2, 0, 0);
      addPart(g, unitBox, mat(0xe2e8f0, 0.4, 0.25), 0, 0.02, 0.06, 1.18, 0.04, 0.22);
      addPart(g, unitBox, mat(stripeCol, 0.45), 0, 0.045, 0.06, 1.16, 0.015, 0.06);
      addPart(g, unitBox, mat(0xe2e8f0, 0.4), 0, 0.03, -0.40, 0.42, 0.03, 0.12);
      addPart(g, unitBox, mat(stripeCol, 0.4), 0, 0.12, -0.40, 0.03, 0.20, 0.14);
      const prop = new THREE.Group();
      prop.position.set(0, 0, 0.46);
      addPart(prop, unitBox, mat(0x1e293b, 0.4), 0, 0, 0, 0.34, 0.03, 0.02);
      g.add(prop);
      rotors.push({ mesh: prop, axis: "z" });
    } else if (ac.k === 2) {
      // Modern Jetliner / Fighter Sortie
      const bodyCol = ac.r === "sortie" ? 0x475569 : 0xf8fafc;
      addPart(g, unitCyl, mat(bodyCol, 0.3, 0.38), 0, 0, 0, 0.20, 1.32, 0.20, Math.PI / 2, 0, 0);
      addPart(g, unitCone, mat(bodyCol, 0.3, 0.38), 0, 0, 0.78, 0.20, 0.26, 0.20, Math.PI / 2, 0, 0);
      // Swept wings + twin underwing jet pods
      addPart(g, unitBox, mat(0xe2e8f0, 0.32, 0.38), -0.46, -0.02, -0.04, 0.86, 0.04, 0.26, 0, 0.34, 0);
      addPart(g, unitBox, mat(0xe2e8f0, 0.32, 0.38), 0.46, -0.02, -0.04, 0.86, 0.04, 0.26, 0, -0.34, 0);
      addPart(g, unitCyl, mat(0x334155, 0.4, 0.6), -0.34, -0.08, 0.02, 0.10, 0.26, 0.10, Math.PI / 2, 0, 0);
      addPart(g, unitCyl, mat(0x334155, 0.4, 0.6), 0.34, -0.08, 0.02, 0.10, 0.26, 0.10, Math.PI / 2, 0, 0);
      // Tailplane & painted tailfin
      addPart(g, unitBox, mat(0xe2e8f0, 0.35), 0, 0.02, -0.58, 0.54, 0.035, 0.16);
      addPart(g, unitBox, mat(stripeCol, 0.38), 0, 0.18, -0.58, 0.04, 0.32, 0.22);
      // Wingtip nav lights
      addPart(g, unitSphere, navRedMat, -0.84, -0.01, -0.18, 0.05, 0.05, 0.05);
      addPart(g, unitSphere, navGreenMat, 0.84, -0.01, -0.18, 0.05, 0.05, 0.05);
    } else if (ac.k === 3) {
      // Future VTOL Hovercraft (sleek quad-rotor tilt-wing)
      addPart(g, unitBox, mat(0xf8fafc, 0.24, 0.45), 0, 0, 0, 0.44, 0.20, 0.92);
      addPart(g, unitBox, mat(0x0f172a, 0.15, 0.55), 0, 0.06, 0.28, 0.34, 0.12, 0.32);
      addPart(g, unitBox, hoverGlowMat, 0, 0.02, 0, 0.46, 0.035, 0.88);
      for (const [rx, rz] of [[-0.44, 0.28], [0.44, 0.28], [-0.44, -0.28], [0.44, -0.28]]) {
        addPart(g, unitBox, mat(0x64748b, 0.4, 0.5), rx * 0.55, 0, rz, 0.34, 0.05, 0.08);
        const r = new THREE.Group();
        r.position.set(rx, 0.06, rz);
        addPart(r, unitBox, hoverGlowMat, 0, 0, 0, 0.32, 0.02, 0.04);
        addPart(r, unitBox, hoverGlowMat, 0, 0, 0, 0.04, 0.02, 0.32);
        g.add(r);
        rotors.push({ mesh: r, axis: "y" });
      }
    } else {
      // Orbital Shuttle (vertical launch stack with glowing exhaust plume)
      addPart(g, unitCyl, mat(0xf97316, 0.55), 0, 0.2, 0, 0.24, 1.35, 0.24); // external tank
      addPart(g, unitCone, mat(0xf97316, 0.55), 0, 1.02, 0, 0.24, 0.30, 0.24);
      addPart(g, unitCyl, mat(0xf8fafc, 0.3, 0.35), 0, 0.15, 0.20, 0.22, 1.05, 0.22); // orbiter
      addPart(g, unitBox, mat(0xf8fafc, 0.35), 0, -0.05, 0.22, 0.84, 0.42, 0.06); // delta wings
      for (const ox of [-0.22, 0.22]) {
        addPart(g, unitCyl, mat(0xe2e8f0, 0.4), ox, 0.08, 0, 0.11, 1.08, 0.11); // twin SRBs
      }
      plume = new THREE.Group();
      plume.position.set(0, -0.62, 0.04);
      const p1 = new THREE.Mesh(unitCone, plumeOuterMat);
      p1.rotation.x = Math.PI;
      p1.scale.set(0.38, 1.25, 0.38);
      p1.position.y = -0.45;
      const p2 = new THREE.Mesh(unitCone, plumeInnerMat);
      p2.rotation.x = Math.PI;
      p2.scale.set(0.20, 0.78, 0.20);
      p2.position.y = -0.28;
      plume.add(p1, p2);
      g.add(plume);
    }

    // Ground contact shadow projected below the flying craft
    const shadow = createContactShadowMesh(THREE, texLib, 1.35, 1.35, 0.42);
    aircraftGroup.add(shadow);

    const initAngle = Math.atan2(ac.dx || 0, ac.dy || 1);
    return {
      group: g,
      shadow,
      kind: ac.k,
      rotors,
      plume,
      rx: ac.x,
      ry: ac.y,
      rz: ac.z || 1.2,
      angle: initAngle,
    };
  }

  let vehiclePrev = new Map();
  let vehicleCurr = [];
  const vehicleMeshes = new Map();

  let shipPrev = new Map();
  let shipCurr = [];
  const shipMeshes = new Map();

  let airPrev = new Map();
  let airCurr = [];
  const airMeshes = new Map();

  const citizenBoatMeshes = new Map();
  const projVec = new THREE.Vector3();

  return {
    getVehicles: () => vehicleCurr,
    getShips: () => shipCurr,
    getAircraft: () => airCurr,

    onTick({ vehicles, ships, aircraft }) {
      const nextVehPrev = new Map();
      for (let i = 0; i < vehicleCurr.length; i++) {
        nextVehPrev.set(vehicleCurr[i].id, { x: vehicleCurr[i].x, y: vehicleCurr[i].y });
      }
      vehiclePrev = nextVehPrev;
      vehicleCurr = vehicles || [];

      const nextShipPrev = new Map();
      for (let i = 0; i < shipCurr.length; i++) {
        nextShipPrev.set(shipCurr[i].id, { x: shipCurr[i].x, y: shipCurr[i].y });
      }
      shipPrev = nextShipPrev;
      shipCurr = ships || [];

      const nextAirPrev = new Map();
      for (let i = 0; i < airCurr.length; i++) {
        nextAirPrev.set(airCurr[i].id, { x: airCurr[i].x, y: airCurr[i].y, z: airCurr[i].z || 1.2 });
      }
      airPrev = nextAirPrev;
      airCurr = aircraft || [];
    },

    updateCitizenBoat(c, ix, iy, prev, ctx) {
      const { now, dt, terrain, camera, paused, waterY, selectedCitizenId, screenTargets, profHex } = ctx;
      const boatPosFollow = 1 - Math.exp(-12 * dt);
      const boatRotFollow = 1 - Math.exp(-8 * dt);
      const tier = c.b === 2 ? 1 : Math.max(2, c.st || 2);
      const key = `${tier}_${c.b}`;

      let bEntry = citizenBoatMeshes.get(c.id);
      if (!bEntry || bEntry.key !== key) {
        if (bEntry) citizenBoatsGroup.remove(bEntry.group);
        const built = createShipMesh(tier, "explorer", 0xef4444, c.b === 2 ? profHex : null);
        built.key = key;
        built.rx = ix;
        built.ry = iy;
        built.angle = 0;
        if (prev) {
          const initDx = c.x - prev.x;
          const initDy = c.y - prev.y;
          if (Math.hypot(initDx, initDy) > 0.01) {
            built.angle = Math.atan2(initDx, initDy);
          }
        }
        citizenBoatsGroup.add(built.group);
        citizenBoatMeshes.set(c.id, built);
        bEntry = built;
      }

      let speedHint = 0;
      if (!paused) {
        const jumpDist = Math.hypot(ix - bEntry.rx, iy - bEntry.ry);
        if (jumpDist > 5.0) {
          bEntry.rx = ix;
          bEntry.ry = iy;
        } else {
          bEntry.rx += (ix - bEntry.rx) * boatPosFollow;
          bEntry.ry += (iy - bEntry.ry) * boatPosFollow;
        }

        let hdx = prev ? c.x - prev.x : 0;
        let hdy = prev ? c.y - prev.y : 0;
        speedHint = Math.hypot(hdx, hdy);
        if (speedHint < 0.02) {
          hdx = ix - bEntry.rx;
          hdy = iy - bEntry.ry;
          speedHint = Math.hypot(hdx, hdy);
        }
        if (speedHint > 0.015) {
          bEntry.angle = lerpAngle(bEntry.angle, Math.atan2(hdx, hdy), boatRotFollow);
        }
      }

      const wx = terrain.tileToWorldX(bEntry.rx);
      const wz = terrain.tileToWorldZ(bEntry.ry);
      const wy = waterY + 0.02;
      const bob = Math.sin(now * 0.0045 + c.id) * 0.025;
      const roll = Math.sin(now * 0.0034 + c.id * 1.7) * (c.b === 1 ? 0.05 : 0.032);

      bEntry.group.position.set(wx, wy + bob, wz);
      bEntry.group.rotation.set(0, bEntry.angle, roll);
      if (bEntry.oars && !paused) {
        bEntry.oars.rotation.y = Math.sin(now * 0.012 + c.id) * 0.38;
      }
      if (bEntry.wake) {
        const wakeScale = paused ? 0.35 : Math.min(1.25, 0.4 + speedHint * 0.75);
        bEntry.wake.scale.set(bEntry.wakeBaseW * wakeScale, 0.012, bEntry.wakeBaseLen * wakeScale);
      }

      projVec.set(wx, wy + 0.32, wz).project(camera);
      if (projVec.z >= -1 && projVec.z <= 1) {
        screenTargets.push({
          id: c.id,
          sx: (projVec.x * 0.5 + 0.5) * window.innerWidth,
          sy: (-projVec.y * 0.5 + 0.5) * window.innerHeight,
          isVehicle: false,
          vehicle: null,
        });
      }

      if (c.id === selectedCitizenId) {
        return { x: wx, y: wy + 0.04, z: wz, scale: 1.85 };
      }
      return null;
    },

    pruneCitizenBoats(activeBoatIds) {
      for (const [id, entry] of citizenBoatMeshes) {
        if (!activeBoatIds.has(id)) {
          citizenBoatsGroup.remove(entry.group);
          citizenBoatMeshes.delete(id);
        }
      }
    },

    update({ now, dt, interp, world, terrain, camera, peekFog, paused, waterY, surfaceYAt, selectedCitizenId, screenTargets }) {
      const flash = Math.sin(now * 0.016) > 0;
      sirenRedMat.color.setHex(flash ? 0xff3b3b : 0x450a0a);
      sirenBlueMat.color.setHex(flash ? 0x0c2d5e : 0x38bdf8);

      const posFollow = 1 - Math.exp(-16 * dt);
      const rotFollow = 1 - Math.exp(-11 * dt);
      const shipFollow = 1 - Math.exp(-10 * dt);
      const airFollow = 1 - Math.exp(-12 * dt);

      let selectedPos = null;

      // 1. Road & Hover Vehicles
      const activeVeh = new Set();
      for (let i = 0; i < vehicleCurr.length; i++) {
        const v = vehicleCurr[i];
        const prev = vehiclePrev.get(v.id);
        const targetX = prev ? prev.x + (v.x - prev.x) * interp : v.x;
        const targetY = prev ? prev.y + (v.y - prev.y) * interp : v.y;

        const tx = Math.max(0, Math.min(world.width - 1, Math.round(targetX)));
        const ty = Math.max(0, Math.min(world.height - 1, Math.round(targetY)));
        const tile = world.tiles[ty * world.width + tx];
        if (!tile || !(tile.d || peekFog)) continue;

        activeVeh.add(v.id);
        let entry = vehicleMeshes.get(v.id);
        if (!entry || entry.kind !== v.k) {
          if (entry) vehiclesGroup.remove(entry.group);
          entry = createVehicleMesh(v);
          vehiclesGroup.add(entry.group);
          vehicleMeshes.set(v.id, entry);
        }

        if (!paused) {
          if (Math.hypot(targetX - entry.rx, targetY - entry.ry) > 4.0) {
            entry.rx = targetX;
            entry.ry = targetY;
          } else {
            entry.rx += (targetX - entry.rx) * posFollow;
            entry.ry += (targetY - entry.ry) * posFollow;
          }
          entry.angle = lerpAngle(entry.angle, Math.atan2(v.dx || 0, v.dy || 1), rotFollow);
        }

        const lane = 0.19;
        const fwdX = Math.sin(entry.angle);
        const fwdY = Math.cos(entry.angle);
        const ox = entry.rx - fwdY * lane;
        const oy = entry.ry + fwdX * lane;

        const wx = terrain.tileToWorldX(ox);
        const wz = terrain.tileToWorldZ(oy);
        const hoverBob = v.k === 6 ? 0.04 + Math.sin(now * 0.008 + v.id) * 0.02 : 0;
        const wy = surfaceYAt(entry.rx, entry.ry) + hoverBob;

        entry.group.position.set(wx, wy, wz);
        entry.group.rotation.y = entry.angle;

        if (v.did) {
          projVec.set(wx, wy + 0.22, wz).project(camera);
          if (projVec.z >= -1 && projVec.z <= 1) {
            screenTargets.push({
              id: v.did,
              sx: (projVec.x * 0.5 + 0.5) * window.innerWidth,
              sy: (-projVec.y * 0.5 + 0.5) * window.innerHeight,
              isVehicle: true,
              vehicle: v,
            });
          }
          if (v.did === selectedCitizenId) {
            selectedPos = { x: wx, y: wy, z: wz, scale: 2.3 };
          }
        }
      }
      for (const [id, entry] of vehicleMeshes) {
        if (!activeVeh.has(id)) {
          vehiclesGroup.remove(entry.group);
          vehicleMeshes.delete(id);
        }
      }

      // 2. Autonomous 6-Tier Maritime Ships (Trade, Ferry, Naval Warships)
      const activeShips = new Set();
      for (let i = 0; i < shipCurr.length; i++) {
        const sh = shipCurr[i];
        const prev = shipPrev.get(sh.id);
        const targetX = prev ? prev.x + (sh.x - prev.x) * interp : sh.x;
        const targetY = prev ? prev.y + (sh.y - prev.y) * interp : sh.y;

        const tx = Math.max(0, Math.min(world.width - 1, Math.round(targetX)));
        const ty = Math.max(0, Math.min(world.height - 1, Math.round(targetY)));
        const tile = world.tiles[ty * world.width + tx];
        if (!tile || !(tile.d || peekFog)) continue;

        activeShips.add(sh.id);
        const key = `${sh.t}_${sh.r}_${sh.c || ""}`;
        let entry = shipMeshes.get(sh.id);
        if (!entry || entry.key !== key) {
          if (entry) shipsGroup.remove(entry.group);
          entry = createShipMesh(sh.t || 2, sh.r || "trade", sh.c || "#38bdf8");
          entry.key = key;
          entry.rx = targetX;
          entry.ry = targetY;
          entry.angle = Math.atan2(sh.dx || 0, sh.dy || 1);
          shipsGroup.add(entry.group);
          shipMeshes.set(sh.id, entry);
        }

        if (!paused) {
          if (Math.hypot(targetX - entry.rx, targetY - entry.ry) > 6.0) {
            entry.rx = targetX;
            entry.ry = targetY;
          } else {
            entry.rx += (targetX - entry.rx) * shipFollow;
            entry.ry += (targetY - entry.ry) * shipFollow;
          }
          entry.angle = lerpAngle(entry.angle, Math.atan2(sh.dx || 0, sh.dy || 1), rotFollow);
        }

        const wx = terrain.tileToWorldX(entry.rx);
        const wz = terrain.tileToWorldZ(entry.ry);
        const bob = Math.sin(now * 0.004 + sh.id * 1.3) * 0.028;
        const roll = Math.sin(now * 0.003 + sh.id) * 0.042;
        entry.group.position.set(wx, waterY + 0.02 + bob, wz);
        entry.group.rotation.set(0, entry.angle, roll);

        if (entry.smoke && !paused) {
          const cyc = (now * 0.0008 + sh.id) % 1;
          entry.smoke.position.y = 0.74 + cyc * 0.65;
          entry.smoke.position.z = -0.14 - cyc * 0.42;
          entry.smoke.scale.setScalar(0.12 + cyc * 0.22);
          entry.smoke.material.opacity = (1 - cyc) * 0.45;
        }
      }
      for (const [id, entry] of shipMeshes) {
        if (!activeShips.has(id)) {
          shipsGroup.remove(entry.group);
          shipMeshes.delete(id);
        }
      }

      // 3. 3D Aviation & Orbital Craft (Prop Planes, Jetliners, VTOLs, Shuttles)
      const activeAir = new Set();
      for (let i = 0; i < airCurr.length; i++) {
        const ac = airCurr[i];
        const prev = airPrev.get(ac.id);
        const targetX = prev ? prev.x + (ac.x - prev.x) * interp : ac.x;
        const targetY = prev ? prev.y + (ac.y - prev.y) * interp : ac.y;
        const targetZ = prev ? prev.z + ((ac.z || 1.2) - prev.z) * interp : ac.z || 1.2;

        activeAir.add(ac.id);
        let entry = airMeshes.get(ac.id);
        if (!entry || entry.kind !== ac.k) {
          if (entry) {
            aircraftGroup.remove(entry.group);
            aircraftGroup.remove(entry.shadow);
          }
          entry = createAircraftMesh(ac);
          aircraftGroup.add(entry.group);
          airMeshes.set(ac.id, entry);
        }

        const prevZ = entry.rz;
        if (!paused) {
          if (Math.hypot(targetX - entry.rx, targetY - entry.ry) > 10.0) {
            entry.rx = targetX;
            entry.ry = targetY;
            entry.rz = targetZ;
          } else {
            entry.rx += (targetX - entry.rx) * airFollow;
            entry.ry += (targetY - entry.ry) * airFollow;
            entry.rz += (targetZ - entry.rz) * airFollow;
          }
          entry.angle = lerpAngle(entry.angle, Math.atan2(ac.dx || 0, ac.dy || 1), rotFollow);
        }

        const wx = terrain.tileToWorldX(entry.rx);
        const wz = terrain.tileToWorldZ(entry.ry);
        const groundY = Math.max(waterY + 0.04, terrain.heightAt(entry.rx, entry.ry));
        const pitch = ac.k === 4 ? 0 : Math.max(-0.35, Math.min(0.35, -(entry.rz - prevZ) * 1.4));

        entry.group.position.set(wx, groundY + entry.rz * 0.55, wz);
        entry.group.rotation.set(pitch, entry.angle, 0);

        // Ground shadow shrinks and softens with altitude
        const altFade = Math.max(0.18, 1.0 - entry.rz / 30);
        entry.shadow.position.set(wx, groundY + 0.05, wz);
        entry.shadow.scale.setScalar(0.85 + entry.rz * 0.04);
        entry.shadow.material.opacity = 0.42 * altFade;

        if (!paused) {
          for (let r = 0; r < entry.rotors.length; r++) {
            const rot = entry.rotors[r];
            if (rot.axis === "z") rot.mesh.rotation.z = now * 0.04;
            else rot.mesh.rotation.y = now * 0.04;
          }
          if (entry.plume) {
            const flicker = 0.85 + Math.sin(now * 0.04 + ac.id) * 0.25;
            entry.plume.scale.set(1, flicker, 1);
          }
        }
      }
      for (const [id, entry] of airMeshes) {
        if (!activeAir.has(id)) {
          aircraftGroup.remove(entry.group);
          aircraftGroup.remove(entry.shadow);
          airMeshes.delete(id);
        }
      }

      return selectedPos;
    },

    clear() {
      vehiclePrev = new Map();
      vehicleCurr = [];
      for (const e of vehicleMeshes.values()) vehiclesGroup.remove(e.group);
      vehicleMeshes.clear();

      shipPrev = new Map();
      shipCurr = [];
      for (const e of shipMeshes.values()) shipsGroup.remove(e.group);
      shipMeshes.clear();

      airPrev = new Map();
      airCurr = [];
      for (const e of airMeshes.values()) {
        aircraftGroup.remove(e.group);
        aircraftGroup.remove(e.shadow);
      }
      airMeshes.clear();

      for (const e of citizenBoatMeshes.values()) citizenBoatsGroup.remove(e.group);
      citizenBoatMeshes.clear();
    },

    dispose() {
      this.clear();
      unitBox.dispose();
      unitCyl.dispose();
      unitCone.dispose();
      unitSphere.dispose();
      for (const m of matCache.values()) m.dispose();
      wakeMat.dispose();
      sirenRedMat.dispose();
      sirenBlueMat.dispose();
      hoverGlowMat.dispose();
      plumeOuterMat.dispose();
      plumeInnerMat.dispose();
      navRedMat.dispose();
      navGreenMat.dispose();
      scene.remove(vehiclesGroup, shipsGroup, citizenBoatsGroup, aircraftGroup);
    },
  };
}