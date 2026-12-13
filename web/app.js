import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import { createTextureLibrary } from "/js/textures.js";
import { createBuildingSystem, buildingDisplayLabel } from "/js/buildings_3d.js";
import { createTransitSystem, VEHICLE_LABELS } from "/js/transit_3d.js";
import { createWildlifeRenderer } from "/js/wildlife_3d.js";
import { createBuildingCard } from "/js/building_card.js";
import { createTerrainSystem, WATER_LEVEL, BRIDGE_DECK_Y } from "/js/terrain.js";

const BIOME_NAMES = [
  "Deep Ocean",
  "Shallow Water",
  "Beach",
  "Fertile Plains",
  "Forest",
  "Rocky Hills",
  "Mountain Peak",
  "Freshwater River",
];

const ROAD_LABELS = ["", "Dirt Path", "Cobblestone Street", "Asphalt Avenue", "Smart Maglev Boulevard"];
const PROF_HEX = [
  0xf9a8d4, 0x4ade80, 0xfacc15, 0xfb923c, 0x38bdf8, 0xc084fc,
  0x94a3b8, 0xef4444, 0x2563eb, 0xf59e0b, 0x14b8a6, 0xffffff,
  0xdc2626, 0xa3e635, 0xeab308, 0x6366f1,
];

const PEDESTRIAN_RENDER_BUDGET = 1200;
const MAX_LIGHTS = 3000;
const WATER_Y = WATER_LEVEL;

const canvas = document.getElementById("map");
const renderer = new THREE.WebGLRenderer({ canvas, antialias: true, powerPreference: "high-performance" });
renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
renderer.setSize(window.innerWidth, window.innerHeight);
renderer.shadowMap.enabled = true;
renderer.shadowMap.type = THREE.PCFSoftShadowMap;
renderer.toneMapping = THREE.ACESFilmicToneMapping;
renderer.toneMappingExposure = 1.08;

const scene = new THREE.Scene();
const skyNormal = new THREE.Color(0x8bc5e8);
const skyDrought = new THREE.Color(0xdcb47e);
const skyBoom = new THREE.Color(0x91d8e8);
const skyBlackout = new THREE.Color(0x4c5d70);

scene.background = skyNormal.clone();
scene.fog = new THREE.FogExp2(0x8bc5e8, 0.004);

const camera = new THREE.PerspectiveCamera(44, window.innerWidth / window.innerHeight, 0.35, 520);
camera.position.set(22, 20, 26);

const controls = new OrbitControls(camera, renderer.domElement);
controls.enableDamping = true;
controls.dampingFactor = 0.08;
controls.screenSpacePanning = false;
controls.maxPolarAngle = Math.PI * 0.46;
controls.minPolarAngle = 0.16;
controls.minDistance = 6;
controls.maxDistance = 175;
controls.mouseButtons = {
  LEFT: THREE.MOUSE.PAN,
  MIDDLE: THREE.MOUSE.DOLLY,
  RIGHT: THREE.MOUSE.ROTATE,
};

const hemiLight = new THREE.HemisphereLight(0xe4f5ff, 0x4b6b43, 0.88);
scene.add(hemiLight);

const sunLight = new THREE.DirectionalLight(0xfff5e0, 1.58);
sunLight.position.set(55, 82, 48);
sunLight.castShadow = true;
sunLight.shadow.mapSize.width = 2048;
sunLight.shadow.mapSize.height = 2048;
sunLight.shadow.camera.near = 10;
sunLight.shadow.camera.far = 260;
const shadowBounds = 62;
sunLight.shadow.camera.left = -shadowBounds;
sunLight.shadow.camera.right = shadowBounds;
sunLight.shadow.camera.top = shadowBounds;
sunLight.shadow.camera.bottom = -shadowBounds;
sunLight.shadow.bias = -0.00055;
scene.add(sunLight);
scene.add(sunLight.target);

// Initialize 2.0.10 Procedural Textures & Smooth Low-Poly Terrain System
const texLib = createTextureLibrary(THREE, renderer.capabilities.getMaxAnisotropy());
const terrain = createTerrainSystem(THREE, scene, texLib, { centered: true });

const matCache = new Map();
function mat(hex, roughness = 0.82, metalness = 0.05, emissive = 0x000000, emissiveIntensity = 0) {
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

const streetLampMat = new THREE.MeshStandardMaterial({
  color: 0xfef08a,
  emissive: 0xfde047,
  emissiveIntensity: 1.0,
  roughness: 0.25,
});
const buildingSystem = createBuildingSystem(THREE, scene, texLib);
const transit = createTransitSystem(THREE, scene, texLib);
const wildlife = createWildlifeRenderer(THREE, scene, terrain);
const buildingCard = createBuildingCard(document.getElementById("building-card"));

const streetLightPoles = new THREE.InstancedMesh(
  new THREE.CylinderGeometry(0.018, 0.024, 0.54, 5),
  mat(0x475569, 0.5, 0.5),
  MAX_LIGHTS
);
const streetLightBulbs = new THREE.InstancedMesh(
  new THREE.BoxGeometry(0.11, 0.04, 0.07),
  streetLampMat,
  MAX_LIGHTS
);
for (const m of [streetLightPoles, streetLightBulbs]) {
  m.castShadow = true;
  m.frustumCulled = false;
  m.count = 0;
  scene.add(m);
}

const citizenBodies = new THREE.InstancedMesh(
  new THREE.BoxGeometry(0.12, 0.15, 0.078),
  new THREE.MeshStandardMaterial({ color: 0xffffff, roughness: 0.72, flatShading: true }),
  PEDESTRIAN_RENDER_BUDGET
);
const citizenHeads = new THREE.InstancedMesh(
  new THREE.SphereGeometry(0.058, 7, 6),
  new THREE.MeshStandardMaterial({ color: 0xffffff, roughness: 0.65 }),
  PEDESTRIAN_RENDER_BUDGET
);
citizenBodies.castShadow = true;
citizenHeads.castShadow = true;
citizenBodies.frustumCulled = false;
citizenHeads.frustumCulled = false;
citizenBodies.count = 0;
citizenHeads.count = 0;
scene.add(citizenBodies);
scene.add(citizenHeads);

const citizenArms = new THREE.InstancedMesh(
  new THREE.CapsuleGeometry(0.022, 0.089, 2, 5),
  citizenBodies.material,
  PEDESTRIAN_RENDER_BUDGET * 2,
);
const citizenLegs = new THREE.InstancedMesh(
  new THREE.CapsuleGeometry(0.026, 0.095, 2, 5),
  new THREE.MeshStandardMaterial({ color: 0x39475a, roughness: 0.9 }),
  PEDESTRIAN_RENDER_BUDGET * 2,
);
for (const limbs of [citizenArms, citizenLegs]) {
  limbs.count = 0;
  limbs.castShadow = true;
  limbs.frustumCulled = false;
  scene.add(limbs);
}
const skinColors = [0xf6cfa8, 0xd39b73, 0x996341, 0x62432f];

const hoverBox = new THREE.LineSegments(
  new THREE.EdgesGeometry(new THREE.BoxGeometry(1.02, 0.08, 1.02)),
  new THREE.LineBasicMaterial({ color: 0xfacc15 })
);
hoverBox.visible = false;
scene.add(hoverBox);

const selectRing = new THREE.Mesh(
  new THREE.RingGeometry(0.16, 0.23, 20),
  new THREE.MeshBasicMaterial({ color: 0xfacc15, side: THREE.DoubleSide })
);
selectRing.rotation.x = -Math.PI / 2;
selectRing.visible = false;
scene.add(selectRing);

let world = null;
let state = null;
let ws = null;
let peekFog = false;
let hoveredTile = null;
let hoveredVehicle = null;

let buildingsList = [];
let buildingsByTile = new Map();
let lastBuildingSig = "";

let roadsList = [];
let roadsByTile = new Map();

let citizenPrev = new Map();
let citizenCurr = [];
const citizenSmooth = new Map(); // id -> { rx, ry }
let lastTickMs = performance.now();
let tickIntervalMs = 100;
let lastFrameMs = performance.now();

let selectedCitizenId = null;
let lastScreenTargets = [];
let viewPreset = 0;

function gx(x) {
  return terrain.tileToWorldX(x);
}
function gz(y) {
  return terrain.tileToWorldZ(y);
}

function surfaceYAt(fx, fy) {
  if (!world) return 0.45;
  const tx = Math.max(0, Math.min(world.width - 1, Math.round(fx)));
  const ty = Math.max(0, Math.min(world.height - 1, Math.round(fy)));
  const idx = ty * world.width + tx;
  const r = roadsByTile.get(idx);
  if (r) {
    return r.br ? BRIDGE_DECK_Y : Math.max(WATER_Y + 0.05, terrain.heightAt(fx, fy)) + 0.062;
  }
  return Math.max(WATER_Y + 0.02, terrain.heightAt(fx, fy));
}

// Compute sidewalk curb offset so pedestrians on roads walk along the sidewalk out of car lanes.
function sidewalkOffsetFor(c, ix, iy) {
  if (!world) return [0, 0];
  const tx = Math.max(0, Math.min(world.width - 1, Math.round(ix)));
  const ty = Math.max(0, Math.min(world.height - 1, Math.round(iy)));
  const w = world.width;
  const h = world.height;
  const road = roadsByTile.get(ty * w + tx);
  if (!road) return [0, 0];

  const hasN = ty > 0 && roadsByTile.has((ty - 1) * w + tx);
  const hasS = ty < h - 1 && roadsByTile.has((ty + 1) * w + tx);
  const hasE = tx < w - 1 && roadsByTile.has(ty * w + (tx + 1));
  const hasW = tx > 0 && roadsByTile.has(ty * w + (tx - 1));
  const ns = hasN || hasS;
  const ew = hasE || hasW;

  const side = c.id % 2 === 0 ? 1 : -1;
  const curb = road.br ? 0.37 : road.l >= 3 ? 0.43 : 0.36;

  if (ns && !ew) return [side * curb, 0];
  if (ew && !ns) return [0, side * curb];
  return [side * 0.34, (c.id % 3 === 0 ? -1 : 1) * 0.34];
}

function syncStreetLights() {
  if (!world) return;
  const w = world.width;
  const h = world.height;
  const lDummy = new THREE.Object3D();
  let lightIdx = 0;

  for (let i = 0; i < roadsList.length && lightIdx < MAX_LIGHTS; i++) {
    const r = roadsList[i];
    if (r.br || r.l < 3 || (r.x + r.y) % 2 !== 0) continue;
    const tile = world.tiles[r.y * w + r.x];
    if (!tile || !(tile.d || peekFog)) continue;

    const hasN = r.y > 0 && roadsByTile.has((r.y - 1) * w + r.x);
    const hasS = r.y < h - 1 && roadsByTile.has((r.y + 1) * w + r.x);
    const hasE = r.x < w - 1 && roadsByTile.has(r.y * w + (r.x + 1));
    const hasW = r.x > 0 && roadsByTile.has(r.y * w + (r.x - 1));
    const conn = (hasN ? 1 : 0) + (hasS ? 1 : 0) + (hasE ? 1 : 0) + (hasW ? 1 : 0);

    const cx = gx(r.x);
    const cz = gz(r.y);
    let px = 0;
    let pz = 0;
    let rotY = 0;
    let place = false;

    if (conn >= 3) {
      px = cx + 0.44;
      pz = cz + 0.44;
      rotY = Math.PI * 0.75;
      place = true;
    } else if ((hasN || hasS) && !hasE) {
      px = cx + 0.44;
      pz = cz;
      rotY = Math.PI;
      place = true;
    } else if ((hasE || hasW) && !hasS) {
      px = cx;
      pz = cz + 0.44;
      rotY = Math.PI / 2;
      place = true;
    }

    if (place) {
      const sy = Math.max(WATER_Y + 0.05, terrain.heightAt(r.x, r.y)) + 0.04;
      lDummy.position.set(px, sy + 0.27, pz);
      lDummy.rotation.set(0, 0, 0);
      lDummy.scale.set(1, 1, 1);
      lDummy.updateMatrix();
      streetLightPoles.setMatrixAt(lightIdx, lDummy.matrix);

      const armX = Math.cos(rotY) * 0.05;
      const armZ = -Math.sin(rotY) * 0.05;
      lDummy.position.set(px + armX, sy + 0.54, pz + armZ);
      lDummy.rotation.set(0, rotY, 0);
      lDummy.updateMatrix();
      streetLightBulbs.setMatrixAt(lightIdx, lDummy.matrix);
      lightIdx++;
    }
  }

  streetLightPoles.count = lightIdx;
  streetLightBulbs.count = lightIdx;
  streetLightPoles.instanceMatrix.needsUpdate = true;
  streetLightBulbs.instanceMatrix.needsUpdate = true;
}

function syncBuildings() {
  buildingSystem.sync(buildingsList, world, roadsByTile, terrain, peekFog, WATER_Y);
}

function focusMainCity() {
  if (!world) return;
  let tx = 0;
  let tz = 0;
  if (buildingsList.length > 0) {
    let sx = 0, sz = 0, n = 0;
    for (let i = 0; i < buildingsList.length; i++) {
      if (buildingsList[i].i === 1) {
        sx += gx(buildingsList[i].x);
        sz += gz(buildingsList[i].y);
        n++;
      }
    }
    if (n > 0) {
      tx = sx / n;
      tz = sz / n;
    }
  } else if (citizenCurr.length > 0) {
    tx = gx(citizenCurr[0].x);
    tz = gz(citizenCurr[0].y);
  }
  applyCameraPreset(tx, tz);
}

function applyCameraPreset(tx, tz) {
  controls.target.set(tx, 0.45, tz);
  if (viewPreset === 0) {
    camera.position.set(tx + 22, 19, tz + 24);
    document.getElementById("btn-view").textContent = "View: 3D";
  } else if (viewPreset === 1) {
    camera.position.set(tx + 9.5, 5.5, tz + 11.5);
    document.getElementById("btn-view").textContent = "View: Street";
  } else {
    camera.position.set(tx, 64, tz + 14);
    document.getElementById("btn-view").textContent = "View: Top";
  }
  controls.update();
}

const raycaster = new THREE.Raycaster();
const ndc = new THREE.Vector2();
const groundPlane = new THREE.Plane(new THREE.Vector3(0, 1, 0), -0.42);
const rayHit = new THREE.Vector3();

function pickTileFromScreen(clientX, clientY) {
  if (!world) return null;
  ndc.x = (clientX / window.innerWidth) * 2 - 1;
  ndc.y = -(clientY / window.innerHeight) * 2 + 1;
  raycaster.setFromCamera(ndc, camera);

  let hitX = null;
  let hitZ = null;
  const targets = terrain.getPickTargets();
  if (targets.length) {
    const hits = raycaster.intersectObjects(targets, false);
    if (hits.length) {
      hitX = hits[0].point.x;
      hitZ = hits[0].point.z;
    }
  }
  if (hitX === null) {
    if (!raycaster.ray.intersectPlane(groundPlane, rayHit)) return null;
    hitX = rayHit.x;
    hitZ = rayHit.z;
  }

  const { x: tx, y: ty } = terrain.worldToTile(hitX, hitZ);
  if (tx < 0 || ty < 0 || tx >= world.width || ty >= world.height) return null;
  return world.tiles[ty * world.width + tx];
}

function pickBuildingFromScreen(x, y) {
  ndc.set(x / window.innerWidth * 2 - 1, -(y / window.innerHeight) * 2 + 1);
  raycaster.setFromCamera(ndc, camera);
  if (!world) return null;
  const visible = buildingSystem.group.children.filter(group => group.visible);
  for (const hit of raycaster.intersectObjects(visible, true)) {
    let object = hit.object;
    while (object && !object.userData.buildingId) object = object.parent;
    if (object) return object.userData.buildingId;
  }
  return null;
}

function pickTargetFromScreen(mx, my, vehiclesOnly = false) {
  let best = null;
  let bestDist = vehiclesOnly ? 24 : 20;
  for (let i = 0; i < lastScreenTargets.length; i++) {
    const t = lastScreenTargets[i];
    if (vehiclesOnly && !t.isVehicle) continue;
    const d = Math.hypot(mx - t.sx, my - t.sy);
    if (d < bestDist) {
      bestDist = d;
      best = t;
    }
  }
  return best;
}

const dummy = new THREE.Object3D();
const tmpColor = new THREE.Color();
const projVec = new THREE.Vector3();

function updateAtmosphere() {
  let targetSky = skyNormal;
  let sunIntensity = 1.58;
  let blackout = false;

  if (state && state.stats && state.stats.blackout) {
    blackout = true;
    targetSky = skyBlackout;
    sunIntensity = 1.12;
  }
  if (state && state.anomalies) {
    for (let i = 0; i < state.anomalies.length; i++) {
      const a = state.anomalies[i];
      if (!a.active) continue;
      if (a.id === "drought") {
        targetSky = skyDrought;
        sunIntensity = 1.85;
      } else if (a.id === "boom") {
        targetSky = skyBoom;
        sunIntensity = 1.7;
      }
    }
  }

  scene.background.lerp(targetSky, 0.04);
  scene.fog.color.copy(scene.background);
  sunLight.intensity += (sunIntensity - sunLight.intensity) * 0.05;

  streetLampMat.emissiveIntensity = blackout ? 0.0 : 1.0;
  streetLampMat.color.setHex(blackout ? 0x475569 : 0xfef08a);

  sunLight.position.set(controls.target.x + 55, 82, controls.target.z + 48);
  sunLight.target.position.copy(controls.target);
}

function animate(now) {
  requestAnimationFrame(animate);
  const dt = Math.min(0.05, Math.max(0.001, (now - lastFrameMs) / 1000));
  lastFrameMs = now;

  controls.update();

  if (world) {
    updateAtmosphere();
    terrain.update(now * 0.001);

    const blackout = state && state.stats && state.stats.blackout;
    const paused = state && state.speed === 0;
    buildingSystem.update(now, { blackout, paused });

    if (hoveredTile) {
      hoverBox.visible = true;
      hoverBox.position.set(
        gx(hoveredTile.x),
        Math.max(WATER_Y, terrain.heightAt(hoveredTile.x, hoveredTile.y)) + 0.06,
        gz(hoveredTile.y)
      );
    } else {
      hoverBox.visible = false;
    }

    const interp = Math.min(1, (now - lastTickMs) / tickIntervalMs);
    const pedFollow = 1 - Math.exp(-14 * dt);

    let instIdx = 0;
    const activeBoats = new Set();
    const activePeds = new Set();
    lastScreenTargets = [];
    let selectedPos = null;
    const transitContext = {
      now, dt, interp, world, terrain, camera, peekFog, paused, waterY: WATER_Y, surfaceYAt,
      selectedCitizenId, screenTargets: lastScreenTargets,
    };
    wildlife.update(interp);
    const crowded = citizenCurr.length > PEDESTRIAN_RENDER_BUDGET;
    const viewX = controls.target.x;
    const viewZ = controls.target.z;
    const drawRadius = Math.max(13, camera.position.distanceTo(controls.target) * 0.95);
    // --- Pedestrians (sidewalk-aligned, smoothed 60 FPS) & Boats (smoothed 60 FPS) ---
    for (let i = 0; i < citizenCurr.length; i++) {
      const c = citizenCurr[i];
      if (c.v) continue;
      if (crowded && c.id !== selectedCitizenId &&
          Math.hypot(gx(c.x) - viewX, gz(c.y) - viewZ) > drawRadius) continue;

      const prev = citizenPrev.get(c.id);
      const ix = prev ? prev.x + (c.x - prev.x) * interp : c.x;
      const iy = prev ? prev.y + (c.y - prev.y) * interp : c.y;

      const tx = Math.max(0, Math.min(world.width - 1, Math.round(ix)));
      const ty = Math.max(0, Math.min(world.height - 1, Math.round(iy)));
      const tile = world.tiles[ty * world.width + tx];
      if (!tile || !(tile.d || peekFog)) continue;

      if (c.b === 1 || c.b === 2) {
        activeBoats.add(c.id);
        selectedPos = transit.updateCitizenBoat(c, ix, iy, prev, { ...transitContext, profHex: PROF_HEX[c.p] ?? 0xe2e8f0 }) || selectedPos;
        continue;
      }

      if (instIdx >= PEDESTRIAN_RENDER_BUDGET) continue;
      activePeds.add(c.id);

      const [offX, offY] = sidewalkOffsetFor(c, ix, iy);
      const targetX = ix + offX;
      const targetY = iy + offY;

      let sm = citizenSmooth.get(c.id);
      if (!sm) {
        sm = { rx: targetX, ry: targetY, facing: 0 };
        citizenSmooth.set(c.id, sm);
      } else if (!paused) {
        if (Math.hypot(targetX - sm.rx, targetY - sm.ry) > 3.5) {
          sm.rx = targetX;
          sm.ry = targetY;
        } else {
          sm.rx += (targetX - sm.rx) * pedFollow;
          sm.ry += (targetY - sm.ry) * pedFollow;
        }
      }

      const wx = gx(sm.rx);
      const wz = gz(sm.ry);
      const wy = surfaceYAt(ix, iy);

      projVec.set(wx, wy + 0.24, wz).project(camera);
      if (projVec.z >= -1 && projVec.z <= 1) {
        lastScreenTargets.push({
          id: c.id,
          sx: (projVec.x * 0.5 + 0.5) * window.innerWidth,
          sy: (-projVec.y * 0.5 + 0.5) * window.innerHeight,
          isVehicle: false,
          vehicle: null,
        });
      }
      if (c.id === selectedCitizenId) {
        selectedPos = { x: wx, y: wy, z: wz, scale: 1.0 };
      }

      const scale = c.c ? 0.72 : 1.0;
      const dx = prev ? c.x - prev.x : 0;
      const dz = prev ? c.y - prev.y : 0;
      const moving = !paused && Math.hypot(dx, dz) > 0.02;
      if (moving) sm.facing = Math.atan2(dx, dz);
      const swing = moving ? Math.sin(now * 0.019 + c.id) * 0.48 : 0;
      const cos = Math.cos(sm.facing);
      const sin = Math.sin(sm.facing);
      dummy.rotation.order = "YXZ";
      function pose(offset, height, pitch) {
        dummy.position.set(wx + offset * cos * scale, wy + height * scale, wz - offset * sin * scale);
        dummy.rotation.set(pitch, sm.facing, 0);
        dummy.scale.setScalar(scale);
        dummy.updateMatrix();
      }

      pose(0, 0.20, 0);
      citizenBodies.setMatrixAt(instIdx, dummy.matrix);
      tmpColor.setHex(c.j ? 0x475569 : PROF_HEX[c.p] || 0xe2e8f0);
      citizenBodies.setColorAt(instIdx, tmpColor);
      for (let side = 0; side < 2; side++) {
        const direction = side * 2 - 1;
        const limb = instIdx * 2 + side;
        pose(direction * 0.08, 0.183, swing * direction);
        citizenArms.setMatrixAt(limb, dummy.matrix);
        citizenArms.setColorAt(limb, tmpColor);
        pose(direction * 0.031, 0.073, -swing * direction);
        citizenLegs.setMatrixAt(limb, dummy.matrix);
      }

      pose(0, 0.324, 0);
      citizenHeads.setMatrixAt(instIdx, dummy.matrix);
      tmpColor.setHex(c.s ? 0x86efac : skinColors[c.id % skinColors.length]);
      citizenHeads.setColorAt(instIdx, tmpColor);

      instIdx++;
    }

    citizenBodies.count = instIdx;
    citizenHeads.count = instIdx;
    citizenLegs.count = citizenArms.count = instIdx * 2;
    citizenLegs.instanceMatrix.needsUpdate = citizenArms.instanceMatrix.needsUpdate = true;
    if (citizenArms.instanceColor) citizenArms.instanceColor.needsUpdate = true;
    dummy.rotation.order = "XYZ";
    citizenBodies.instanceMatrix.needsUpdate = true;
    citizenHeads.instanceMatrix.needsUpdate = true;
    if (citizenBodies.instanceColor) citizenBodies.instanceColor.needsUpdate = true;
    if (citizenHeads.instanceColor) citizenHeads.instanceColor.needsUpdate = true;

    for (const id of citizenSmooth.keys()) {
      if (!activePeds.has(id)) citizenSmooth.delete(id);
    }

    transit.pruneCitizenBoats(activeBoats);
    selectedPos = transit.update(transitContext) || selectedPos;

    if (selectedPos) {
      selectRing.visible = true;
      selectRing.scale.setScalar(selectedPos.scale);
      selectRing.position.set(selectedPos.x, selectedPos.y + 0.04, selectedPos.z);
    } else {
      selectRing.visible = false;
    }
  }

  renderer.render(scene, camera);
}
requestAnimationFrame(animate);

window.addEventListener("resize", () => {
  camera.aspect = window.innerWidth / window.innerHeight;
  camera.updateProjectionMatrix();
  renderer.setSize(window.innerWidth, window.innerHeight);
});

let downX = 0, downY = 0, downBtn = -1;
canvas.addEventListener("pointerdown", (e) => {
  downX = e.clientX;
  downY = e.clientY;
  downBtn = e.button;
});

canvas.addEventListener("pointerup", (e) => {
  if (downBtn === 0 && Math.hypot(e.clientX - downX, e.clientY - downY) < 6) {
    const hit = pickTargetFromScreen(e.clientX, e.clientY, false);
    if (hit !== null) {
      buildingCard.close();
      selectedCitizenId = hit.id;
      fetchCitizenDetail(hit.id);
    } else {
      selectedCitizenId = null;
      cardEl.classList.add("hidden");
      const buildingId = pickBuildingFromScreen(e.clientX, e.clientY);
      if (buildingId) buildingCard.open(buildingId);
      else buildingCard.close();
    }
  }
  downBtn = -1;
});

canvas.addEventListener("pointermove", (e) => {
  if (e.buttons !== 0) return;
  const hitVeh = pickTargetFromScreen(e.clientX, e.clientY, true);
  const nextVeh = hitVeh ? hitVeh.vehicle : null;
  const picked = pickTileFromScreen(e.clientX, e.clientY);
  if (picked !== hoveredTile || nextVeh !== hoveredVehicle) {
    hoveredTile = picked;
    hoveredVehicle = nextVeh;
    updateInspector();
  }
});

canvas.addEventListener("contextmenu", (e) => e.preventDefault());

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

function renderCitizenMind(mind) {
  const panel = document.getElementById("c-mind");
  const historyWasOpen = panel.querySelector(".citizen-decisions")?.open || false;
  panel.replaceChildren();
  if (!mind) return;
  const title = document.createElement("div");
  title.className = "section-label";
  title.textContent = "Decisions & relationships";
  panel.append(title);
  const rows = [
    mind.plan && ["Plan", mind.plan],
    mind.choice && ["Last choice", mind.choice],
    mind.alternative && ["Considered", mind.alternative],
    mind.reason && ["Influence", mind.reason],
    mind.mentor && ["Mentor", mind.mentor],
    mind.friends?.length && ["Friends", mind.friends.map(tie => tie.name).join(", ")],
    mind.rivals?.length && ["Rivals", mind.rivals.map(tie => tie.name).join(", ")],
    mind.skills?.some(Boolean) && ["Skills", `Craft ${mind.skills[0]} · Trade ${mind.skills[1]} · Study ${mind.skills[2]}`],
  ];
  for (const row of rows.filter(Boolean)) {
    const line = document.createElement("div");
    const key = document.createElement("strong");
    key.textContent = row[0] + " ";
    line.append(key, row[1]);
    panel.append(line);
  }
  if (mind.decisions?.length) {
    const history = document.createElement("details");
    history.className = "citizen-decisions";
    history.open = historyWasOpen;
    const summary = document.createElement("summary");
    summary.textContent = "Recent decisions";
    const events = document.createElement("ol");
    for (const event of mind.decisions.slice().reverse()) {
      const item = document.createElement("li");
      const label = document.createElement("strong");
      label.textContent = event.choice;
      const date = document.createElement("small");
      date.textContent = `Year ${event.year}, day ${event.day} · ${event.topic}`;
      const reason = document.createElement("div");
      reason.textContent = event.reason;
      item.append(label,date,reason);
      events.append(item);
    }
    history.append(summary,events);
    panel.append(history);
  }
}

async function fetchCitizenDetail(id) {
  try {
    const res = await fetch(`/api/citizen?id=${id}`);
    if (!res.ok) return;
    const d = await res.json();
    if (selectedCitizenId !== id) return;

    cardEl.classList.remove("hidden");
    document.getElementById("c-name").textContent = d.name;
    renderCitizenMind(d.mind);

    if (!d.alive) {
      document.getElementById("c-sub").textContent = "Deceased";
      document.getElementById("c-needs").innerHTML = "";
      document.getElementById("c-family").innerHTML = "";
      document.getElementById("c-traits").innerHTML = "";
      return;
    }

    const activeCar = transit.getVehicles().find((v) => v.did === d.id);
    const flags = [];
    if (d.sick) flags.push("Sick");
    if (d.onBoat) flags.push(d.shipTierName ? `Aboard ${d.shipTierName}` : "In Boat");
    if (d.inVehicle || activeCar) {
      const vName = activeCar ? VEHICLE_LABELS[activeCar.k] || "Vehicle" : "Vehicle";
      flags.push(`Driving ${vName}`);
    }
    if (d.jailed) flags.push("Jailed");
    const flagStr = flags.length ? ` · ${flags.join(", ")}` : "";
    const goalText = d.goal ? `<div style="color:#fde68a;margin-top:2px">Goal: ${d.goal}</div>` : "";

    document.getElementById("c-sub").innerHTML =
      `${d.sex} · Age ${d.age} · ${d.profession}${flagStr}${goalText}`;

    const fuelBar =
      d.inVehicle || d.carFuel > 0
        ? barHTML("Car Fuel", d.carFuel || 0, "#f59e0b")
        : "";

    document.getElementById("c-needs").innerHTML =
      barHTML("Health", d.health, "#4ade80") +
      barHTML("Happiness", d.happiness, "#f472b6") +
      barHTML("Education", d.education || 0, "#a3e635") +
      barHTML("Food", d.food, "#facc15") +
      barHTML("Energy", d.energy, "#38bdf8") +
      fuelBar +
      `<div style="margin-top:4px;color:#9fb7d3">` +
      `Wealth: ${d.wealth}c · Island #${d.islandId} · ${d.hasHome ? "Sheltered" : "Homeless"}<br>` +
      `Stock: ${d.foodStock} Food · ${d.meatStock || 0} Meat · ${d.woodStock} Wood · ${d.stoneStock} Stone · ${d.goodsStock || 0} Goods` +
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

function setRoads(list) {
  roadsList = list || [];
  roadsByTile = new Map();
  if (world) {
    for (let i = 0; i < roadsList.length; i++) {
      const r = roadsList[i];
      roadsByTile.set(r.y * world.width + r.x, r);
    }
  }
}

function applyTick(tickState, isInit) {
  const now = performance.now();
  if (!isInit) {
    const measured = now - lastTickMs;
    if (measured >= 50 && measured <= 260) {
      tickIntervalMs = tickIntervalMs * 0.75 + measured * 0.25;
    }
  }
  lastTickMs = now;
  state = tickState;

  if (world && state.season) {
    terrain.setSeason(state.season);
    if (!isInit) terrain.updateWoodland(state.clearedWoodland);
  }

  let revealChanged = false;
  if (world && state.revealed && state.revealed.length) {
    for (let i = 0; i < state.revealed.length; i++) {
      const idx = state.revealed[i];
      if (world.tiles[idx]) world.tiles[idx].d = true;
    }
    terrain.updateRevealed(state.revealed);
    revealChanged = true;
  }

  const prevMap = new Map();
  for (let i = 0; i < citizenCurr.length; i++) {
    prevMap.set(citizenCurr[i].id, { x: citizenCurr[i].x, y: citizenCurr[i].y });
  }
  citizenPrev = prevMap;
  citizenCurr = state.citizens || [];

  transit.onTick(state);
  wildlife.onTick(state.animals || [], state.buildings || []);

  buildingsList = state.buildings || [];
  buildingsByTile = new Map();
  let bldSig = String(buildingsList.length);
  if (world) {
    for (let i = 0; i < buildingsList.length; i++) {
      const b = buildingsList[i];
      buildingsByTile.set(b.y * world.width + b.x, b);
      bldSig += `_${b.id}`;
    }
  }

  const roadsUpdated = isInit || Array.isArray(state.roads);
  if (roadsUpdated) {
    setRoads(state.roads || []);
  }

  const bldsChanged = bldSig !== lastBuildingSig;
  if (bldsChanged) {
    lastBuildingSig = bldSig;
  }

  if (world && !isInit) {
    if (roadsUpdated) {
      terrain.updateRoadsAndOccupancy(buildingsList, roadsList);
      syncStreetLights();
    } else if (bldsChanged) {
      terrain.updateRoadsAndOccupancy(buildingsList, null);
    } else if (revealChanged) {
      terrain.updateRoadsAndOccupancy(buildingsList, roadsList);
      syncStreetLights();
    }
  } else if (world && isInit) {
    syncStreetLights();
  }

  syncBuildings();
  buildingCard.refresh();
  updateHUD();
  window.dispatchEvent(new CustomEvent("sim:tick", { detail: state }));
}

function updateHUD() {
  if (!state) return;
  calEl.textContent = `Year ${state.year} · Day ${state.day} · ${state.season}`;
  speedPillEl.textContent = state.speed === 0 ? "Paused" : `${state.speed}x`;

  const pills = [];
  if (state.stats) {
    if (state.stats.activeFires > 0) {
      pills.push(`<span class="anom-pill hazard">🔥 ${state.stats.activeFires} Fire${state.stats.activeFires > 1 ? "s" : ""}</span>`);
    }
    if (state.stats.blackout) {
      pills.push(`<span class="anom-pill hazard">⚡ Blackout (${state.stats.powerSupply}/${state.stats.powerDemand} MW)</span>`);
    }
    if (state.stats.era >= 2 && state.stats.fuelShortage) {
      pills.push(`<span class="anom-pill hazard">⛽ Fuel Shortage (${state.stats.fuelStock})</span>`);
    }
  }
  const activeAnoms = (state.anomalies || []).filter((a) => a.active);
  for (const a of activeAnoms) {
    const icon = a.cat === "hazard" ? "⚠" : "✦";
    const rem = a.totalDays > 0 ? ` (${a.daysLeft}d)` : "";
    pills.push(`<span class="anom-pill ${a.cat}">${icon} ${a.name}${rem}</span>`);
  }
  anomalyPillsEl.innerHTML = pills.join("");

  if (state.stats) {
    const s = state.stats;
    eraEl.textContent = s.techTotal ? `${s.eraName} Era · ${s.techCount}/${s.techTotal}` : `${s.eraName} Era`;
    popEl.title = s.populationLimit ? `Population limit: ${s.populationLimit}` : "Population is uncapped";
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
  if (hoveredVehicle) {
    const vType = VEHICLE_LABELS[hoveredVehicle.k] || "Vehicle";
    const trip = hoveredVehicle.rf
      ? "⛽ Detouring to Gas Station"
      : `Heading to: ${hoveredVehicle.dl || "Destination"}`;
    inspTitle.textContent = `${vType} · ${hoveredVehicle.dn || "Citizen"}`;
    inspBody.innerHTML =
      `<strong style="color:#fde68a">${trip}</strong><br>` +
      `Click vehicle to inspect driver`;
    return;
  }

  if (!hoveredTile) {
    inspTitle.textContent = "Hover a tile · Click a citizen or car";
    inspBody.textContent = "Left-drag: Pan · Right-drag: Rotate · Scroll: Zoom";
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
  const idx = hoveredTile.y * world.width + hoveredTile.x;
  const bld = world ? buildingsByTile.get(idx) : null;
  const road = world ? roadsByTile.get(idx) : null;

  let extraLine = "";
  if (bld) {
    const name = buildingDisplayLabel(bld);
    extraLine = `<strong style="color:#fde68a">${name}${bld.fire ? " · 🔥 ON FIRE" : ""}</strong><br>`;
  } else if (road) {
    let rName = ROAD_LABELS[road.l] || "Road";
    if (road.t === 2 && !road.br) rName = "Downtown Concrete Plaza";
    extraLine = `<strong style="color:#93c5fd">${rName}${road.br ? " Bridge" : ""}</strong><br>`;
  }

  const oilLine =
    hoveredTile.oil && hoveredTile.oil >= 5
      ? `<br><strong style="color:#f59e0b">🛢 Oil Deposit: ${Math.round(hoveredTile.oil)} bbl</strong>`
      : "";

  inspTitle.textContent = `${BIOME_NAMES[hoveredTile.b]} (${hoveredTile.x}, ${hoveredTile.y})`;
  inspBody.innerHTML =
    extraLine +
    `${islandLabel} · Elev ${hoveredTile.e}<br>` +
    `Food: ${Math.round(hoveredTile.f)} · Wood: ${Math.round(hoveredTile.w)} · ` +
    `Stone: ${Math.round(hoveredTile.s)} · Ore: ${Math.round(hoveredTile.o)}` +
    oilLine;
}

function send(cmd) {
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify(cmd));
  }
}

window.IslandSim = {
  send,
  getState: () => state,
  getTerrain: () => terrain,
  getTextures: () => texLib,
};

document.getElementById("btn-fog").addEventListener("click", (e) => {
  peekFog = !peekFog;
  terrain.setPeekFog(peekFog);
  syncStreetLights();
  syncBuildings();
  e.currentTarget.classList.toggle("active", peekFog);
  updateInspector();
});

document.getElementById("btn-view").addEventListener("click", () => {
  viewPreset = (viewPreset + 1) % 3;
  applyCameraPreset(controls.target.x, controls.target.z);
});

document.getElementById("btn-recenter").addEventListener("click", focusMainCity);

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
      world = msg.world;
      lastBuildingSig = "";
      citizenPrev = new Map();
      citizenCurr = [];
      citizenSmooth.clear();
      hoveredTile = null;
      hoveredVehicle = null;
      selectedCitizenId = null;
      cardEl.classList.add("hidden");

      buildingSystem.clear();
      transit.clear();
      wildlife.clear();
      buildingCard.close();

      terrain.build(
        world,
        msg.state.buildings || [],
        msg.state.roads || [],
        msg.state.season || "Spring",
        peekFog,
        msg.state.clearedWoodland
      );
      applyTick(msg.state, true);
      focusMainCity();
      updateInspector();
      window.dispatchEvent(new CustomEvent("sim:init", { detail: { world, state: msg.state } }));
    } else if (msg.type === "tick") {
      applyTick(msg, false);
    } else if (msg.type === "error") {
      window.dispatchEvent(new CustomEvent("sim:error", { detail: msg.message }));
    } else if (msg.type === "info") {
      window.dispatchEvent(new CustomEvent("sim:info", { detail: msg.message }));
    }
  };
}

connect();