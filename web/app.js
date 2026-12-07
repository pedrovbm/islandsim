import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";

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

const BUILDING_LABELS = {
  hut: "Residence",
  city_hall: "City Hall",
  school: "School",
  hospital: "Hospital",
  police: "Police Station",
  fire_station: "Fire Station",
  factory: "Factory",
  power: "Energy Tower",
  office: "Business Center",
  park: "City Park",
  market: "Market",
  shrine: "Shrine",
  dock: "Coastal Dock",
  oil_rig: "Oil Pumpjack",
  gas_station: "Gas Station",
};

const ROAD_LABELS = ["", "Dirt Path", "Paved Street", "Asphalt Avenue"];
const VEHICLE_LABELS = ["Horse Cart", "Sedan", "Police Cruiser", "Fire Truck", "Ambulance", "Utility Truck"];
const CAR_COLORS = [0x2563eb, 0xdc2626, 0xf8fafc, 0xeab308, 0x16a34a, 0x64748b];
const HOUSE_ROOFS = [0xd9532f, 0xe07a2f, 0x3b82f6, 0xb91c1c, 0x0f766e, 0x7c3aed];

const PROF_HEX = [
  0xf9a8d4, 0x4ade80, 0xfacc15, 0xfb923c, 0x38bdf8, 0xc084fc,
  0x94a3b8, 0xef4444, 0x2563eb, 0xf59e0b, 0x14b8a6, 0xffffff,
  0xdc2626, 0xa3e635, 0xeab308, 0x6366f1,
];

const MAX_CITIZENS = 1200;
const MAX_TREES = 10000;
const MAX_LIGHTS = 3000;
const WATER_Y = 0.08;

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

const unitBox = new THREE.BoxGeometry(1, 1, 1);
const unitCyl = new THREE.CylinderGeometry(0.5, 0.5, 1, 8);
const unitCone = new THREE.ConeGeometry(0.5, 1, 6);
const unitSphere = new THREE.SphereGeometry(0.5, 8, 6);

const litWindowMat = new THREE.MeshStandardMaterial({
  color: 0xbae6fd,
  emissive: 0x38bdf8,
  emissiveIntensity: 0.45,
  roughness: 0.22,
  metalness: 0.38,
});
const warmWindowMat = new THREE.MeshStandardMaterial({
  color: 0xfef08a,
  emissive: 0xf59e0b,
  emissiveIntensity: 0.42,
  roughness: 0.28,
});
const powerCoreMat = new THREE.MeshStandardMaterial({
  color: 0x38bdf8,
  emissive: 0x0ea5e9,
  emissiveIntensity: 1.4,
  roughness: 0.2,
});
const streetLampMat = new THREE.MeshStandardMaterial({
  color: 0xfef08a,
  emissive: 0xfde047,
  emissiveIntensity: 1.0,
  roughness: 0.25,
});
const sirenRedMat = new THREE.MeshBasicMaterial({ color: 0xef4444 });
const sirenBlueMat = new THREE.MeshBasicMaterial({ color: 0x38bdf8 });
const aviationBeaconMat = new THREE.MeshBasicMaterial({ color: 0xef4444 });

let terrainMesh = null;
let roadMesh = null;
const waterPlane = new THREE.Mesh(
  new THREE.PlaneGeometry(360, 360),
  new THREE.MeshStandardMaterial({
    color: 0x1a75a8,
    roughness: 0.2,
    metalness: 0.16,
    transparent: true,
    opacity: 0.84,
  })
);
waterPlane.rotation.x = -Math.PI / 2;
waterPlane.position.y = WATER_Y;
waterPlane.receiveShadow = true;
scene.add(waterPlane);

const buildingsGroup = new THREE.Group();
scene.add(buildingsGroup);

const vehiclesGroup = new THREE.Group();
scene.add(vehiclesGroup);

const boatsGroup = new THREE.Group();
scene.add(boatsGroup);

// Multi-tier instanced pine forests (trunks + lower wide canopy + upper crown)
const treeTrunks = new THREE.InstancedMesh(
  new THREE.CylinderGeometry(0.05, 0.08, 0.34, 5),
  mat(0x6b4423, 0.92),
  MAX_TREES
);
const treeCanopiesLow = new THREE.InstancedMesh(
  new THREE.ConeGeometry(0.28, 0.52, 6),
  new THREE.MeshStandardMaterial({ color: 0xffffff, roughness: 0.86, flatShading: true }),
  MAX_TREES
);
const treeCanopiesHigh = new THREE.InstancedMesh(
  new THREE.ConeGeometry(0.20, 0.44, 6),
  new THREE.MeshStandardMaterial({ color: 0xffffff, roughness: 0.82, flatShading: true }),
  MAX_TREES
);
for (const m of [treeTrunks, treeCanopiesLow, treeCanopiesHigh]) {
  m.castShadow = true;
  m.receiveShadow = true;
  m.frustumCulled = false;
  m.count = 0;
  scene.add(m);
}

// Instanced avenue streetlights (poles + glowing lamp heads)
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

// Realistic pedestrian scale (~0.28 tall so cars at ~0.34–0.44 tall & ~0.70 long clearly tower over NPCs)
const citizenBodies = new THREE.InstancedMesh(
  new THREE.CylinderGeometry(0.055, 0.072, 0.17, 7),
  new THREE.MeshStandardMaterial({ color: 0xffffff, roughness: 0.72, flatShading: true }),
  MAX_CITIZENS
);
const citizenHeads = new THREE.InstancedMesh(
  new THREE.SphereGeometry(0.058, 7, 6),
  new THREE.MeshStandardMaterial({ color: 0xffffff, roughness: 0.65 }),
  MAX_CITIZENS
);
citizenBodies.castShadow = true;
citizenHeads.castShadow = true;
citizenBodies.frustumCulled = false;
citizenHeads.frustumCulled = false;
citizenBodies.count = 0;
citizenHeads.count = 0;
scene.add(citizenBodies);
scene.add(citizenHeads);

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
const buildingMeshes = new Map();

let roadsList = [];
let roadsByTile = new Map();

let citizenPrev = new Map();
let citizenCurr = [];
const boatMeshes = new Map();

let vehiclePrev = new Map();
let vehicleCurr = [];
const vehicleMeshes = new Map();

let lastTickMs = performance.now();
let tickIntervalMs = 100;
let lastFrameMs = performance.now();
let terrainDirty = true;
let roadsDirty = true;

let selectedCitizenId = null;
let lastScreenTargets = [];
let viewPreset = 0;

function gx(x) {
  return x - world.width / 2 + 0.5;
}
function gz(y) {
  return y - world.height / 2 + 0.5;
}

function lerpAngle(a, b, t) {
  let diff = b - a;
  while (diff > Math.PI) diff -= Math.PI * 2;
  while (diff < -Math.PI) diff += Math.PI * 2;
  return a + diff * t;
}

function tileHash(x, y) {
  let h = (x * 374761393 + y * 668265263) ^ 0x5bf03635;
  h = Math.imul(h ^ (h >>> 13), 1274126177);
  return ((h ^ (h >>> 16)) >>> 0) / 4294967295;
}

function tileTopY(tile) {
  if (!tile) return 0.4;
  if (!(tile.d || peekFog)) return 0.28;
  switch (tile.b) {
    case 0:
      return -0.55;
    case 1:
      return -0.18;
    case 2:
      return 0.24;
    case 3:
      return 0.42 + (tile.e - 0.4) * 0.22;
    case 4:
      return 0.44 + (tile.e - 0.4) * 0.28;
    case 5:
      return 0.72 + (tile.e - 0.64) * 5.2;
    case 6:
      return 1.55 + (tile.e - 0.79) * 14.0;
    case 7:
      return -0.08;
    default:
      return 0.4;
  }
}

function surfaceYAt(fx, fy) {
  if (!world) return 0.45;
  const tx = Math.max(0, Math.min(world.width - 1, Math.round(fx)));
  const ty = Math.max(0, Math.min(world.height - 1, Math.round(fy)));
  const idx = ty * world.width + tx;
  const r = roadsByTile.get(idx);
  const t = world.tiles[idx];
  if (r) {
    return r.br ? 0.545 : tileTopY(t) + 0.065;
  }
  return Math.max(WATER_Y + 0.02, tileTopY(t));
}

function pushQuad(pos, norm, col, p0, p1, p2, p3, n, rgb) {
  pos.push(
    p0[0], p0[1], p0[2], p1[0], p1[1], p1[2], p2[0], p2[1], p2[2],
    p0[0], p0[1], p0[2], p2[0], p2[1], p2[2], p3[0], p3[1], p3[2]
  );
  for (let i = 0; i < 6; i++) {
    norm.push(n[0], n[1], n[2]);
    col.push(rgb[0], rgb[1], rgb[2]);
  }
}

function pushBox(pos, norm, col, cx, cy, cz, sx, sy, sz, rgb) {
  const x0 = cx - sx / 2, x1 = cx + sx / 2;
  const y0 = cy - sy / 2, y1 = cy + sy / 2;
  const z0 = cz - sz / 2, z1 = cz + sz / 2;
  const sideRgb = [rgb[0] * 0.84, rgb[1] * 0.84, rgb[2] * 0.84];
  pushQuad(pos, norm, col, [x0, y1, z1], [x1, y1, z1], [x1, y1, z0], [x0, y1, z0], [0, 1, 0], rgb);
  pushQuad(pos, norm, col, [x0, y0, z1], [x1, y0, z1], [x1, y1, z1], [x0, y1, z1], [0, 0, 1], sideRgb);
  pushQuad(pos, norm, col, [x1, y0, z0], [x0, y0, z0], [x0, y1, z0], [x1, y1, z0], [0, 0, -1], sideRgb);
  pushQuad(pos, norm, col, [x1, y0, z1], [x1, y0, z0], [x1, y1, z0], [x1, y1, z1], [1, 0, 0], sideRgb);
  pushQuad(pos, norm, col, [x0, y0, z0], [x0, y0, z1], [x0, y1, z1], [x0, y1, z0], [-1, 0, 0], sideRgb);
}

function hexToRGB(hex) {
  const c = new THREE.Color(hex);
  return [c.r, c.g, c.b];
}

function rebuildTerrain() {
  if (!world) return;
  if (terrainMesh) {
    scene.remove(terrainMesh);
    terrainMesh.geometry.dispose();
    terrainMesh = null;
  }

  const w = world.width;
  const h = world.height;
  const heights = new Float32Array(w * h);

  for (let i = 0; i < w * h; i++) {
    heights[i] = tileTopY(world.tiles[i]);
  }

  const pos = [];
  const norm = [];
  const col = [];

  const cDeep = hexToRGB(0x0d2b45);
  const cShallow = hexToRGB(0x1f6282);
  const cSand = hexToRGB(0xe2cc94);
  const cPlainsA = hexToRGB(0x63ad4f);
  const cPlainsB = hexToRGB(0x58a045);
  const cPlainsC = hexToRGB(0x6db658);
  const cForest = hexToRGB(0x428340);
  const cHills = hexToRGB(0x888477);
  const cMountain = hexToRGB(0x9ca3af);
  const cSnow = hexToRGB(0xf1f5f9);
  const cRiverBed = hexToRGB(0x206896);
  const cOilSoil = hexToRGB(0x262930);
  const cFogA = hexToRGB(0x1b2b3f);
  const cFogB = hexToRGB(0x172537);

  const dummy = new THREE.Object3D();
  const lowCol = new THREE.Color();
  const highCol = new THREE.Color();
  let treeIdx = 0;

  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) {
      const idx = y * w + x;
      const tile = world.tiles[idx];
      const vis = tile.d || peekFog;
      const topY = heights[idx];
      const hash = tileHash(x, y);

      let rgb = cPlainsA;
      if (!vis) {
        rgb = hash > 0.5 ? cFogA : cFogB;
      } else {
        switch (tile.b) {
          case 0:
            rgb = cDeep;
            break;
          case 1:
            rgb = cShallow;
            break;
          case 2:
            rgb = cSand;
            break;
          case 3:
            rgb = hash > 0.66 ? cPlainsC : hash < 0.33 ? cPlainsB : cPlainsA;
            break;
          case 4:
            rgb = cForest;
            break;
          case 5:
            rgb = cHills;
            break;
          case 6:
            rgb = topY > 2.65 ? cSnow : cMountain;
            break;
          case 7:
            rgb = cRiverBed;
            break;
        }
        if (tile.oil && tile.oil >= 5 && tile.b >= 2 && tile.b <= 4) {
          const t = Math.min(0.72, 0.28 + (tile.oil / 900) * 0.44);
          rgb = [
            rgb[0] * (1 - t) + cOilSoil[0] * t,
            rgb[1] * (1 - t) + cOilSoil[1] * t,
            rgb[2] * (1 - t) + cOilSoil[2] * t,
          ];
        }
      }

      const x0 = x - w / 2;
      const x1 = x0 + 1;
      const z0 = y - h / 2;
      const z1 = z0 + 1;

      pushQuad(pos, norm, col, [x0, topY, z1], [x1, topY, z1], [x1, topY, z0], [x0, topY, z0], [0, 1, 0], rgb);

      const cliffRGB = [rgb[0] * 0.72, rgb[1] * 0.72, rgb[2] * 0.72];
      const nyS = y < h - 1 ? heights[(y + 1) * w + x] : -0.8;
      if (topY > nyS + 0.01) {
        pushQuad(pos, norm, col, [x0, nyS, z1], [x1, nyS, z1], [x1, topY, z1], [x0, topY, z1], [0, 0, 1], cliffRGB);
      }
      const nyN = y > 0 ? heights[(y - 1) * w + x] : -0.8;
      if (topY > nyN + 0.01) {
        pushQuad(pos, norm, col, [x1, nyN, z0], [x0, nyN, z0], [x0, topY, z0], [x1, topY, z0], [0, 0, -1], cliffRGB);
      }
      const nyE = x < w - 1 ? heights[y * w + (x + 1)] : -0.8;
      if (topY > nyE + 0.01) {
        pushQuad(pos, norm, col, [x1, nyE, z1], [x1, nyE, z0], [x1, topY, z0], [x1, topY, z1], [1, 0, 0], cliffRGB);
      }
      const nyW = x > 0 ? heights[y * w + (x - 1)] : -0.8;
      if (topY > nyW + 0.01) {
        pushQuad(pos, norm, col, [x0, nyW, z0], [x0, nyW, z1], [x0, topY, z1], [x0, topY, z0], [-1, 0, 0], cliffRGB);
      }

      if (vis && tile.b === 4 && tile.w > 10 && !buildingsByTile.has(idx) && !roadsByTile.has(idx)) {
        const count = tile.w > 100 ? 2 : 1;
        for (let k = 0; k < count && treeIdx < MAX_TREES; k++) {
          const ox = (k === 0 ? -0.22 : 0.22) + (hash - 0.5) * 0.2;
          const oz = (k === 0 ? 0.18 : -0.2) + ((hash * 7) % 1 - 0.5) * 0.2;
          const s = 0.78 + ((hash * (k + 3)) % 0.55);
          const tx = x0 + 0.5 + ox;
          const tz = z0 + 0.5 + oz;
          const rotY = hash * 6.28 + k * 1.4;

          dummy.position.set(tx, topY + 0.17 * s, tz);
          dummy.rotation.set(0, rotY, 0);
          dummy.scale.set(s, s, s);
          dummy.updateMatrix();
          treeTrunks.setMatrixAt(treeIdx, dummy.matrix);

          dummy.position.set(tx, topY + 0.44 * s, tz);
          dummy.updateMatrix();
          treeCanopiesLow.setMatrixAt(treeIdx, dummy.matrix);

          dummy.position.set(tx, topY + 0.74 * s, tz);
          dummy.rotation.set(0, rotY + 0.52, 0);
          dummy.updateMatrix();
          treeCanopiesHigh.setMatrixAt(treeIdx, dummy.matrix);

          lowCol.setHex(k === 0 ? 0x205726 : 0x28692e);
          highCol.setHex(k === 0 ? 0x2f7d36 : 0x3b9142);
          treeCanopiesLow.setColorAt(treeIdx, lowCol);
          treeCanopiesHigh.setColorAt(treeIdx, highCol);
          treeIdx++;
        }
      }
    }
  }

  treeTrunks.count = treeIdx;
  treeCanopiesLow.count = treeIdx;
  treeCanopiesHigh.count = treeIdx;
  treeTrunks.instanceMatrix.needsUpdate = true;
  treeCanopiesLow.instanceMatrix.needsUpdate = true;
  treeCanopiesHigh.instanceMatrix.needsUpdate = true;
  if (treeCanopiesLow.instanceColor) treeCanopiesLow.instanceColor.needsUpdate = true;
  if (treeCanopiesHigh.instanceColor) treeCanopiesHigh.instanceColor.needsUpdate = true;

  const geo = new THREE.BufferGeometry();
  geo.setAttribute("position", new THREE.Float32BufferAttribute(pos, 3));
  geo.setAttribute("normal", new THREE.Float32BufferAttribute(norm, 3));
  geo.setAttribute("color", new THREE.Float32BufferAttribute(col, 3));

  terrainMesh = new THREE.Mesh(
    geo,
    new THREE.MeshStandardMaterial({ vertexColors: true, roughness: 0.92, metalness: 0.02 })
  );
  terrainMesh.receiveShadow = true;
  scene.add(terrainMesh);
  terrainDirty = false;
}

function rebuildRoads() {
  if (!world) return;
  if (roadMesh) {
    scene.remove(roadMesh);
    roadMesh.geometry.dispose();
    roadMesh = null;
  }

  const pos = [];
  const norm = [];
  const col = [];

  const cDirt = hexToRGB(0xb8925e);
  const cPaved = hexToRGB(0x7c8694);
  const cAsphalt = hexToRGB(0x2a323d);
  const cSidewalk = hexToRGB(0xb8c2cf);
  const cYellow = hexToRGB(0xfacc15);
  const cWhite = hexToRGB(0xf1f5f9);
  const cWoodBridge = hexToRGB(0x8b5a2b);
  const cStoneRail = hexToRGB(0xdbe3ed);
  const cPier = hexToRGB(0x64748b);

  const w = world.width;
  const h = world.height;
  const lDummy = new THREE.Object3D();
  let lightIdx = 0;

  for (let i = 0; i < roadsList.length; i++) {
    const r = roadsList[i];
    const tile = world.tiles[r.y * w + r.x];
    if (!tile || !(tile.d || peekFog)) continue;

    const cx = gx(r.x);
    const cz = gz(r.y);
    const baseY = r.br ? 0.45 : tileTopY(tile);

    const hasN = r.y > 0 && roadsByTile.has((r.y - 1) * w + r.x);
    const hasS = r.y < h - 1 && roadsByTile.has((r.y + 1) * w + r.x);
    const hasE = r.x < w - 1 && roadsByTile.has(r.y * w + (r.x + 1));
    const hasW = r.x > 0 && roadsByTile.has(r.y * w + (r.x - 1));
    const conn = (hasN ? 1 : 0) + (hasS ? 1 : 0) + (hasE ? 1 : 0) + (hasW ? 1 : 0);

    if (r.br) {
      pushBox(pos, norm, col, cx, baseY + 0.02, cz, 1.0, 0.1, 1.0, r.l === 1 ? cWoodBridge : cSidewalk);
      pushBox(pos, norm, col, cx - 0.36, 0.18, cz - 0.36, 0.12, 0.56, 0.12, cPier);
      pushBox(pos, norm, col, cx + 0.36, 0.18, cz + 0.36, 0.12, 0.56, 0.12, cPier);
      const railCol = r.l === 1 ? cWoodBridge : cStoneRail;
      if (!hasN) pushBox(pos, norm, col, cx, baseY + 0.15, cz - 0.46, 1.0, 0.16, 0.07, railCol);
      if (!hasS) pushBox(pos, norm, col, cx, baseY + 0.15, cz + 0.46, 1.0, 0.16, 0.07, railCol);
      if (!hasW) pushBox(pos, norm, col, cx - 0.46, baseY + 0.15, cz, 0.07, 0.16, 1.0, railCol);
      if (!hasE) pushBox(pos, norm, col, cx + 0.46, baseY + 0.15, cz, 0.07, 0.16, 1.0, railCol);
    } else if (r.l === 3) {
      pushBox(pos, norm, col, cx, baseY + 0.02, cz, 1.0, 0.04, 1.0, cSidewalk);
    }

    const roadRGB = r.l === 3 ? cAsphalt : r.l === 2 ? cPaved : cDirt;
    const roadW = r.l === 3 ? 0.80 : r.l === 2 ? 0.80 : 0.66;
    const deckY = baseY + (r.br ? 0.08 : 0.05);

    pushBox(pos, norm, col, cx, deckY, cz, roadW, 0.03, roadW, roadRGB);
    if (hasN) pushBox(pos, norm, col, cx, deckY, cz - 0.3, roadW, 0.03, 0.42, roadRGB);
    if (hasS) pushBox(pos, norm, col, cx, deckY, cz + 0.3, roadW, 0.03, 0.42, roadRGB);
    if (hasW) pushBox(pos, norm, col, cx - 0.3, deckY, cz, 0.42, 0.03, roadW, roadRGB);
    if (hasE) pushBox(pos, norm, col, cx + 0.3, deckY, cz, 0.42, 0.03, roadW, roadRGB);

    if (r.l === 3) {
      const markY = deckY + 0.02;
      if (conn >= 3) {
        const stripes = [-0.22, -0.07, 0.07, 0.22];
        for (const s of stripes) {
          if (hasN) pushBox(pos, norm, col, cx + s, markY, cz - 0.38, 0.06, 0.01, 0.16, cWhite);
          if (hasS) pushBox(pos, norm, col, cx + s, markY, cz + 0.38, 0.06, 0.01, 0.16, cWhite);
          if (hasW) pushBox(pos, norm, col, cx - 0.38, markY, cz + s, 0.16, 0.01, 0.06, cWhite);
          if (hasE) pushBox(pos, norm, col, cx + 0.38, markY, cz + s, 0.16, 0.01, 0.06, cWhite);
        }
      } else {
        if (hasN || hasS) {
          pushBox(pos, norm, col, cx, markY, cz, 0.045, 0.01, 0.42, cYellow);
        }
        if (hasE || hasW) {
          pushBox(pos, norm, col, cx, markY, cz, 0.42, 0.01, 0.045, cYellow);
        }
      }

      // Place streetlights neatly on sidewalk edges along straight stretches & intersections
      if (!r.br && lightIdx < MAX_LIGHTS && (r.x + r.y) % 2 === 0) {
        let px = 0, pz = 0, rotY = 0, place = false;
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
          const sy = baseY + 0.04;
          lDummy.position.set(px, sy + 0.27, pz);
          lDummy.rotation.set(0, 0, 0);
          lDummy.scale.set(1, 1, 1);
          lDummy.updateMatrix();
          streetLightPoles.setMatrixAt(lightIdx, lDummy.matrix);

          // Offset lamp arm slightly inward over the roadway
          const armX = Math.cos(rotY) * 0.05;
          const armZ = -Math.sin(rotY) * 0.05;
          lDummy.position.set(px + armX, sy + 0.54, pz + armZ);
          lDummy.rotation.set(0, rotY, 0);
          lDummy.updateMatrix();
          streetLightBulbs.setMatrixAt(lightIdx, lDummy.matrix);
          lightIdx++;
        }
      }
    }
  }

  streetLightPoles.count = lightIdx;
  streetLightBulbs.count = lightIdx;
  streetLightPoles.instanceMatrix.needsUpdate = true;
  streetLightBulbs.instanceMatrix.needsUpdate = true;

  if (pos.length > 0) {
    const geo = new THREE.BufferGeometry();
    geo.setAttribute("position", new THREE.Float32BufferAttribute(pos, 3));
    geo.setAttribute("normal", new THREE.Float32BufferAttribute(norm, 3));
    geo.setAttribute("color", new THREE.Float32BufferAttribute(col, 3));
    roadMesh = new THREE.Mesh(
      geo,
      new THREE.MeshStandardMaterial({ vertexColors: true, roughness: 0.88 })
    );
    roadMesh.receiveShadow = true;
    roadMesh.castShadow = true;
    scene.add(roadMesh);
  }
  roadsDirty = false;
}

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

function addRoofAC(parent, x, y, z) {
  addPart(parent, unitBox, mat(0xcbd5e1, 0.7), x, y + 0.05, z, 0.16, 0.10, 0.14);
  addPart(parent, unitCyl, mat(0x334155, 0.6), x, y + 0.105, z, 0.09, 0.015, 0.09);
}

function createBuildingMesh(b) {
  const g = new THREE.Group();
  const smokePuffs = [];
  let pumpBeam = null;
  const variant = b.id % HOUSE_ROOFS.length;

  switch (b.k) {
    case "oil_rig": {
      addPart(g, unitBox, mat(0x3f434a, 0.92), 0, 0.04, 0, 0.96, 0.08, 0.96);
      // Striped crude storage tank + connecting pipeline
      addPart(g, unitCyl, mat(0x475569, 0.55, 0.35), -0.26, 0.34, -0.20, 0.34, 0.52, 0.34);
      addPart(g, unitCyl, mat(0xf59e0b, 0.5), -0.26, 0.44, -0.20, 0.35, 0.08, 0.35);
      addPart(g, unitCyl, mat(0x334155, 0.5, 0.4), -0.26, 0.61, -0.20, 0.28, 0.04, 0.28);
      addPart(g, unitBox, mat(0x64748b, 0.4, 0.5), -0.05, 0.14, 0.04, 0.44, 0.05, 0.05);
      // Wellhead & Samson A-frame
      addPart(g, unitCyl, mat(0x1e293b, 0.5, 0.5), 0.16, 0.20, 0.24, 0.11, 0.32, 0.11);
      addPart(g, unitBox, mat(0x334155, 0.5, 0.5), 0.16, 0.48, -0.02, 0.09, 0.80, 0.14);
      addPart(g, unitBox, mat(0x1e293b, 0.5, 0.5), 0.16, 0.24, -0.26, 0.26, 0.34, 0.22);
      pumpBeam = new THREE.Group();
      pumpBeam.position.set(0.16, 0.86, -0.02);
      addPart(pumpBeam, unitBox, mat(0xf59e0b, 0.45, 0.35), 0, 0, 0, 0.10, 0.10, 0.70);
      addPart(pumpBeam, unitBox, mat(0x1e293b, 0.4, 0.5), 0, -0.05, 0.33, 0.15, 0.30, 0.12);
      addPart(pumpBeam, unitBox, mat(0x64748b, 0.4, 0.5), 0, -0.06, -0.31, 0.19, 0.16, 0.12);
      g.add(pumpBeam);
      break;
    }

    case "gas_station": {
      addPart(g, unitBox, mat(0x475569, 0.88), 0, 0.04, 0, 0.96, 0.08, 0.96);
      // Convenience shop with entrance awning & storefront glazing
      addPart(g, unitBox, mat(0xf8fafc, 0.72), 0, 0.28, -0.28, 0.82, 0.40, 0.34);
      addPart(g, unitBox, mat(0xdc2626, 0.6), 0, 0.50, -0.28, 0.86, 0.08, 0.38);
      addPart(g, unitBox, litWindowMat, 0, 0.26, -0.105, 0.52, 0.19, 0.02);
      addPart(g, unitBox, mat(0x1e293b), 0, 0.26, -0.10, 0.02, 0.20, 0.03);
      addRoofAC(g, -0.24, 0.54, -0.28);
      // Lit forecourt canopy + support columns + pumps
      for (const ox of [-0.30, 0.30]) {
        addPart(g, unitCyl, mat(0xe2e8f0, 0.4, 0.3), ox, 0.34, 0.18, 0.07, 0.56, 0.07);
      }
      addPart(g, unitBox, mat(0xf8fafc, 0.55), 0, 0.65, 0.18, 0.86, 0.10, 0.46);
      addPart(g, unitBox, mat(0xdc2626, 0.5), 0, 0.70, 0.18, 0.88, 0.05, 0.48);
      addPart(g, unitBox, streetLampMat, 0, 0.595, 0.18, 0.66, 0.02, 0.26);
      for (const ox of [-0.15, 0.15]) {
        addPart(g, unitBox, mat(0x94a3b8), ox, 0.09, 0.18, 0.18, 0.04, 0.24);
        addPart(g, unitBox, mat(0xdc2626, 0.5), ox, 0.22, 0.18, 0.11, 0.24, 0.11);
        addPart(g, unitBox, warmWindowMat, ox, 0.26, 0.238, 0.07, 0.07, 0.01);
      }
      // Illuminated roadside price totem
      addPart(g, unitCyl, mat(0x94a3b8, 0.4, 0.5), 0.40, 0.44, 0.40, 0.04, 0.80, 0.04);
      addPart(g, unitBox, mat(0xef4444, 0.4, 0, 0xef4444, 0.35), 0.40, 0.78, 0.40, 0.20, 0.26, 0.06);
      break;
    }

    case "dock": {
      addPart(g, unitBox, mat(0x8b5a2b, 0.9), 0, 0.06, 0.36, 0.68, 0.09, 1.38);
      for (const [ox, oz] of [[-0.28, 0.32], [0.28, 0.32], [-0.28, 0.94], [0.28, 0.94]]) {
        addPart(g, unitCyl, mat(0x5c3a1a), ox, -0.14, oz, 0.08, 0.50, 0.08);
        addPart(g, unitCyl, mat(0x334155), ox, 0.14, oz, 0.06, 0.08, 0.06);
      }
      addPart(g, unitBox, mat(0xc28e5c, 0.85), 0, 0.29, -0.18, 0.72, 0.46, 0.54);
      addPart(g, unitCone, mat(0x1d4ed8, 0.75), 0, 0.68, -0.18, 0.84, 0.34, 0.66, 0, Math.PI / 4, 0);
      addPart(g, unitBox, warmWindowMat, 0.16, 0.30, 0.095, 0.16, 0.16, 0.02);
      addPart(g, unitBox, mat(0x92400e), -0.22, 0.19, 0.28, 0.18, 0.16, 0.18);
      addPart(g, unitBox, mat(0xb45309), -0.18, 0.32, 0.28, 0.12, 0.12, 0.12);
      addPart(g, unitCyl, mat(0x475569), 0.26, 0.34, 0.90, 0.04, 0.48, 0.04);
      addPart(g, unitSphere, streetLampMat, 0.26, 0.60, 0.90, 0.12, 0.12, 0.12);
      break;
    }

    case "city_hall": {
      addPart(g, unitBox, mat(0xdbe2ea), 0, 0.05, 0, 0.98, 0.10, 0.98);
      addPart(g, unitBox, mat(0xe2e8f0), 0, 0.13, 0.02, 0.90, 0.08, 0.88);
      addPart(g, unitBox, mat(0xf1f5f9), 0, 0.50, -0.05, 0.84, 0.68, 0.70);
      for (const ox of [-0.30, -0.10, 0.10, 0.30]) {
        addPart(g, unitCyl, mat(0xffffff), ox, 0.48, 0.34, 0.075, 0.66, 0.075);
      }
      // Cornice + classical pediment + clock face
      addPart(g, unitBox, mat(0xcbd5e1), 0, 0.85, 0.02, 0.90, 0.08, 0.84);
      addPart(g, unitCone, mat(0xe2e8f0), 0, 0.98, 0.24, 0.78, 0.20, 0.22, 0, Math.PI / 4, 0);
      addPart(g, unitCyl, mat(0x1e293b), 0, 0.96, 0.38, 0.12, 0.02, 0.12, Math.PI / 2, 0, 0);
      // Copper-green dome + lantern cupola + flag
      addPart(g, unitSphere, mat(0x15803d, 0.52, 0.15), 0, 0.98, -0.04, 0.48, 0.42, 0.48);
      addPart(g, unitCyl, mat(0xf8fafc), 0, 1.24, -0.04, 0.16, 0.14, 0.16);
      addPart(g, unitCyl, mat(0xfacc15, 0.3, 0.6), 0, 1.46, -0.04, 0.028, 0.44, 0.028);
      addPart(g, unitBox, mat(0x22c55e), 0.14, 1.60, -0.04, 0.26, 0.14, 0.025);
      break;
    }

    case "hospital": {
      addPart(g, unitBox, mat(0xe2e8f0), 0, 0.04, 0, 0.96, 0.08, 0.96);
      addPart(g, unitBox, mat(0xf8fafc, 0.68), 0, 0.62, -0.04, 0.86, 1.12, 0.74);
      addPart(g, unitBox, mat(0xdc2626), 0, 1.20, -0.04, 0.90, 0.06, 0.78);
      // Ambulance arrival canopy
      addPart(g, unitBox, mat(0xe2e8f0), 0, 0.28, 0.39, 0.50, 0.06, 0.22);
      addPart(g, unitBox, mat(0xdc2626), 0, 0.32, 0.49, 0.52, 0.04, 0.03);
      for (const ox of [-0.21, 0.21]) {
        addPart(g, unitCyl, mat(0xcbd5e1), ox, 0.16, 0.46, 0.04, 0.24, 0.04);
      }
      // Rooftop Helipad circle + 3D Red Crosses
      addPart(g, unitCyl, mat(0x475569, 0.8), 0, 1.24, -0.04, 0.56, 0.04, 0.56);
      addPart(g, unitBox, mat(0xdc2626, 0.5), 0, 1.27, -0.04, 0.38, 0.04, 0.12);
      addPart(g, unitBox, mat(0xdc2626, 0.5), 0, 1.27, -0.04, 0.12, 0.04, 0.38);
      addPart(g, unitBox, mat(0xdc2626, 0.5), 0, 0.86, 0.34, 0.28, 0.09, 0.04);
      addPart(g, unitBox, mat(0xdc2626, 0.5), 0, 0.86, 0.34, 0.09, 0.28, 0.04);
      for (const wy of [0.54, 0.88]) {
        addPart(g, unitBox, litWindowMat, -0.28, wy, 0.335, 0.16, 0.16, 0.02);
        addPart(g, unitBox, litWindowMat, 0.28, wy, 0.335, 0.16, 0.16, 0.02);
      }
      break;
    }

    case "police": {
      addPart(g, unitBox, mat(0xcbd5e1), 0, 0.04, 0, 0.94, 0.08, 0.94);
      addPart(g, unitBox, mat(0x1e3a8a, 0.7), 0, 0.48, 0, 0.84, 0.88, 0.78);
      addPart(g, unitBox, mat(0x2563eb, 0.6), 0, 0.95, 0, 0.88, 0.08, 0.82);
      addPart(g, unitBox, mat(0xf8fafc), 0, 0.54, 0.395, 0.82, 0.14, 0.03);
      addPart(g, unitBox, mat(0x0f172a), 0, 0.22, 0.40, 0.22, 0.34, 0.03);
      addPart(g, unitBox, litWindowMat, -0.26, 0.74, 0.395, 0.18, 0.14, 0.02);
      addPart(g, unitBox, litWindowMat, 0.26, 0.74, 0.395, 0.18, 0.14, 0.02);
      addPart(g, unitCyl, mat(0xe2e8f0, 0.3, 0.6), 0.28, 1.18, -0.22, 0.025, 0.40, 0.025);
      addRoofAC(g, -0.24, 0.99, -0.18);
      const rLight = new THREE.Mesh(unitBox, sirenRedMat);
      rLight.position.set(-0.1, 1.04, 0.12);
      rLight.scale.set(0.14, 0.09, 0.11);
      g.add(rLight);
      const bLight = new THREE.Mesh(unitBox, sirenBlueMat);
      bLight.position.set(0.1, 1.04, 0.12);
      bLight.scale.set(0.14, 0.09, 0.11);
      g.add(bLight);
      break;
    }

    case "fire_station": {
      addPart(g, unitBox, mat(0xcbd5e1), 0, 0.04, 0, 0.96, 0.08, 0.96);
      addPart(g, unitBox, mat(0xb91c1c, 0.78), 0, 0.44, 0, 0.86, 0.80, 0.78);
      addPart(g, unitBox, mat(0xf8fafc), 0, 0.86, 0, 0.90, 0.06, 0.82);
      // Twin fire-engine bay doors
      for (const ox of [-0.26, 0.02]) {
        addPart(g, unitBox, mat(0xf1f5f9), ox, 0.24, 0.395, 0.22, 0.38, 0.03);
        addPart(g, unitBox, mat(0x94a3b8), ox, 0.30, 0.412, 0.20, 0.03, 0.01);
      }
      // Hose-drying tower
      addPart(g, unitBox, mat(0x991b1b), 0.29, 0.74, -0.16, 0.28, 1.44, 0.28);
      addPart(g, unitBox, mat(0xfacc15, 0.4), 0.29, 1.49, -0.16, 0.33, 0.08, 0.33);
      addPart(g, unitBox, warmWindowMat, 0.29, 1.24, -0.015, 0.14, 0.18, 0.02);
      break;
    }

    case "school": {
      addPart(g, unitBox, mat(0xd6d3d1), 0, 0.04, 0, 0.96, 0.08, 0.96);
      addPart(g, unitBox, mat(0xd97706, 0.8), 0, 0.42, 0, 0.88, 0.74, 0.72);
      addPart(g, unitCone, mat(0x92400e, 0.85), 0, 1.00, 0, 0.96, 0.44, 0.82, 0, Math.PI / 4, 0);
      // Entrance canopy & door
      addPart(g, unitBox, mat(0xfef3c7), 0, 0.32, 0.39, 0.26, 0.05, 0.14);
      addPart(g, unitBox, mat(0x78350f), 0, 0.19, 0.365, 0.14, 0.28, 0.02);
      // Bell / clock cupola
      addPart(g, unitBox, mat(0xfef3c7), 0, 1.22, 0, 0.24, 0.28, 0.24);
      addPart(g, unitCone, mat(0x78350f), 0, 1.46, 0, 0.30, 0.22, 0.30, 0, Math.PI / 4, 0);
      addPart(g, unitBox, warmWindowMat, -0.26, 0.46, 0.365, 0.18, 0.22, 0.02);
      addPart(g, unitBox, warmWindowMat, 0.26, 0.46, 0.365, 0.18, 0.22, 0.02);
      break;
    }

    case "factory": {
      addPart(g, unitBox, mat(0x475569, 0.9), 0, 0.04, 0, 0.96, 0.08, 0.96);
      addPart(g, unitBox, mat(0x64748b, 0.85), 0, 0.40, 0, 0.90, 0.70, 0.82);
      // Sawtooth roof ridges
      for (const ox of [-0.26, 0.0, 0.26]) {
        addPart(g, unitBox, mat(0x475569, 0.85), ox, 0.80, 0.04, 0.20, 0.14, 0.72, 0, 0, 0.28);
      }
      // Loading bay + crates
      addPart(g, unitBox, mat(0x1e293b), -0.18, 0.22, 0.415, 0.34, 0.32, 0.02);
      addPart(g, unitBox, mat(0xb45309), 0.26, 0.15, 0.42, 0.14, 0.14, 0.14);
      for (const ox of [0.24, -0.24]) {
        addPart(g, unitCyl, mat(0x94a3b8), ox, 1.15, -0.24, 0.14, 0.96, 0.14);
        addPart(g, unitCyl, mat(0xdc2626), ox, 1.52, -0.24, 0.15, 0.20, 0.15);
        const puff = new THREE.Mesh(
          unitSphere,
          new THREE.MeshStandardMaterial({ color: 0xe2e8f0, transparent: true, opacity: 0.5, roughness: 1 })
        );
        puff.position.set(ox, 1.74, -0.24);
        puff.scale.setScalar(0.18);
        puff.userData = { baseY: 1.72, phase: ox * 7 + b.id };
        g.add(puff);
        smokePuffs.push(puff);
      }
      break;
    }

    case "power": {
      addPart(g, unitBox, mat(0x475569, 0.78), 0, 0.24, 0, 0.88, 0.48, 0.88);
      // Substation transformer coils
      for (const ox of [-0.28, 0.28]) {
        addPart(g, unitCyl, mat(0x64748b, 0.5, 0.4), ox, 0.58, 0.26, 0.14, 0.24, 0.14);
      }
      addPart(g, unitCone, mat(0x94a3b8, 0.45, 0.6), 0, 1.24, 0, 0.46, 1.66, 0.46);
      addPart(g, unitBox, mat(0xcbd5e1, 0.4, 0.6), 0, 1.50, 0, 0.84, 0.06, 0.08);
      addPart(g, unitBox, mat(0xcbd5e1, 0.4, 0.6), 0, 1.16, 0, 0.66, 0.06, 0.08);
      const orb = new THREE.Mesh(unitSphere, powerCoreMat);
      orb.position.set(0, 2.12, 0);
      orb.scale.setScalar(0.24);
      g.add(orb);
      break;
    }

    case "office": {
      const h = 2.65 + (b.id % 3) * 0.6;
      // Sleek lobby podium + recessed glass curtain tower + vertical corner mullions
      addPart(g, unitBox, mat(0x334155, 0.5, 0.3), 0, 0.24, 0, 0.90, 0.48, 0.90);
      addPart(g, unitBox, mat(0x64748b, 0.4, 0.4), 0, 0.30, 0.48, 0.42, 0.05, 0.14);
      addPart(g, unitBox, mat(0x1e293b, 0.35, 0.4), 0, h / 2 + 0.18, 0, 0.80, h - 0.12, 0.80);
      for (const [cx, cz] of [[-0.39, -0.39], [0.39, -0.39], [-0.39, 0.39], [0.39, 0.39]]) {
        addPart(g, unitBox, mat(0x94a3b8, 0.4, 0.5), cx, h / 2 + 0.18, cz, 0.06, h - 0.08, 0.06);
      }
      const floors = Math.floor((h - 0.3) / 0.34);
      for (let f = 1; f < floors; f++) {
        const fy = 0.42 + f * 0.33;
        addPart(g, unitBox, litWindowMat, 0, fy, 0, 0.82, 0.15, 0.66);
        addPart(g, unitBox, litWindowMat, 0, fy, 0, 0.66, 0.15, 0.82);
      }
      // Mechanical penthouse, AC unit, spire + blinking red aviation light
      addPart(g, unitBox, mat(0x475569, 0.5), 0, h + 0.22, 0, 0.56, 0.22, 0.56);
      addRoofAC(g, -0.14, h + 0.33, 0.12);
      addPart(g, unitCyl, mat(0xe2e8f0, 0.3, 0.7), 0.10, h + 0.62, -0.06, 0.035, 0.68, 0.035);
      const beacon = new THREE.Mesh(unitSphere, aviationBeaconMat);
      beacon.position.set(0.10, h + 0.98, -0.06);
      beacon.scale.setScalar(0.08);
      g.add(beacon);
      break;
    }

    case "park": {
      addPart(g, unitBox, mat(0x4ade80, 0.9), 0, 0.04, 0, 0.96, 0.08, 0.96);
      addPart(g, unitBox, mat(0xe2e8f0, 0.9), 0, 0.07, 0, 0.20, 0.04, 0.94);
      addPart(g, unitBox, mat(0xe2e8f0, 0.9), 0, 0.07, 0, 0.94, 0.04, 0.20);
      // 2-tier stone fountain
      addPart(g, unitCyl, mat(0xcbd5e1), 0, 0.14, 0, 0.40, 0.12, 0.40);
      addPart(g, unitCyl, mat(0x38bdf8, 0.2), 0, 0.20, 0, 0.32, 0.05, 0.32);
      addPart(g, unitCyl, mat(0xe2e8f0), 0, 0.28, 0, 0.14, 0.16, 0.14);
      addPart(g, unitSphere, mat(0xbae6fd, 0.2), 0, 0.39, 0, 0.10, 0.12, 0.10);
      // Park benches
      addPart(g, unitBox, mat(0x92400e), -0.22, 0.13, 0.20, 0.14, 0.05, 0.06);
      addPart(g, unitBox, mat(0x92400e), 0.22, 0.13, -0.20, 0.14, 0.05, 0.06);
      // 4 corner park trees + flowerbeds
      for (const [ox, oz] of [[-0.33, -0.33], [0.33, -0.33], [-0.33, 0.33], [0.33, 0.33]]) {
        addPart(g, unitCyl, mat(0x78350f), ox, 0.18, oz, 0.05, 0.22, 0.05);
        addPart(g, unitSphere, mat(0x16a34a), ox, 0.36, oz, 0.22, 0.24, 0.22);
      }
      addPart(g, unitBox, mat(0xf472b6), -0.32, 0.10, 0, 0.12, 0.05, 0.18);
      addPart(g, unitBox, mat(0xfacc15), 0.32, 0.10, 0, 0.12, 0.05, 0.18);
      break;
    }

    case "market": {
      addPart(g, unitBox, mat(0xd6d3d1), 0, 0.04, 0, 0.96, 0.08, 0.96);
      const stallColors = [0xdc2626, 0x2563eb, 0x16a34a];
      for (let k = 0; k < 2; k++) {
        const ox = k === 0 ? -0.24 : 0.24;
        addPart(g, unitBox, mat(0x92400e), ox, 0.22, 0, 0.32, 0.26, 0.72);
        addPart(g, unitBox, mat(stallColors[(b.id + k) % 3]), ox, 0.45, 0, 0.38, 0.08, 0.78);
        addPart(g, unitBox, mat(0xfef3c7), ox, 0.47, 0, 0.18, 0.07, 0.79);
      }
      addPart(g, unitCyl, mat(0x475569), 0, 0.34, -0.34, 0.035, 0.56, 0.035);
      addPart(g, unitSphere, streetLampMat, 0, 0.64, -0.34, 0.10, 0.10, 0.10);
      break;
    }

    case "shrine": {
      addPart(g, unitBox, mat(0xdbe2ea), 0, 0.06, 0, 0.90, 0.12, 0.90);
      addPart(g, unitBox, mat(0xe2e8f0), 0, 0.15, 0, 0.78, 0.08, 0.78);
      addPart(g, unitBox, mat(0xf8fafc), 0, 0.46, 0, 0.62, 0.56, 0.62);
      for (const [cx, cz] of [[-0.32, -0.32], [0.32, -0.32], [-0.32, 0.32], [0.32, 0.32]]) {
        addPart(g, unitCyl, mat(0xffffff), cx, 0.46, cz, 0.07, 0.56, 0.07);
      }
      addPart(g, unitCone, mat(0xf59e0b, 0.35, 0.55), 0, 1.16, 0, 0.58, 0.86, 0.58);
      break;
    }

    default: {
      const lvl = b.lvl || 1;
      if (lvl === 1) {
        // Wooden Cabin with porch step, stone chimney & pitched roof
        addPart(g, unitBox, mat(0x785233, 0.92), 0, 0.04, 0.04, 0.74, 0.08, 0.74);
        addPart(g, unitBox, mat(0x9a6539, 0.88), 0, 0.28, 0, 0.66, 0.44, 0.62);
        addPart(g, unitCone, mat(0xb45309, 0.9), 0, 0.69, 0, 0.80, 0.40, 0.76, 0, Math.PI / 4, 0);
        addPart(g, unitBox, mat(0x78716c), 0.20, 0.66, -0.14, 0.12, 0.38, 0.12);
        addPart(g, unitBox, warmWindowMat, 0.14, 0.28, 0.315, 0.14, 0.14, 0.02);
        addPart(g, unitBox, mat(0x451a03), -0.14, 0.19, 0.315, 0.13, 0.26, 0.02);
      } else if (lvl === 2) {
        // Detailed Suburban Home with foundation, awning, chimney & front garden hedge
        const roofHex = HOUSE_ROOFS[variant];
        addPart(g, unitBox, mat(0x94a3b8, 0.9), 0, 0.05, 0, 0.82, 0.10, 0.76);
        addPart(g, unitBox, mat(0xf4f1ea, 0.8), 0, 0.38, 0, 0.78, 0.58, 0.72);
        addPart(g, unitCone, mat(roofHex, 0.75), 0, 0.88, 0, 0.94, 0.44, 0.88, 0, Math.PI / 4, 0);
        addPart(g, unitBox, mat(0x9a3412), 0.24, 0.88, -0.16, 0.12, 0.36, 0.12);
        // Door + front porch awning
        addPart(g, unitBox, mat(0x78350f), 0, 0.22, 0.365, 0.14, 0.28, 0.02);
        addPart(g, unitBox, mat(roofHex), 0, 0.38, 0.41, 0.24, 0.04, 0.12);
        // Framed windows & side hedge
        addPart(g, unitBox, warmWindowMat, -0.22, 0.40, 0.365, 0.15, 0.18, 0.02);
        addPart(g, unitBox, warmWindowMat, 0.22, 0.40, 0.365, 0.15, 0.18, 0.02);
        addPart(g, unitBox, mat(0x16a34a, 0.9), -0.26, 0.10, 0.42, 0.22, 0.12, 0.10);
      } else if (lvl === 3) {
        // Mid-Rise Apartment with lobby awning, balconies, mullions & rooftop AC
        const bodyHex = variant % 2 === 0 ? 0xcbd5e1 : 0xd6b59c;
        const trimHex = [0x6d28d9, 0x0f766e, 0xb45309, 0x1d4ed8, 0xbe123c, 0x334155][variant];
        const h = 1.52 + (b.id % 2) * 0.32;
        addPart(g, unitBox, mat(bodyHex, 0.75), 0, h / 2, 0, 0.82, h, 0.78);
        addPart(g, unitBox, mat(trimHex, 0.7), 0, h + 0.05, 0, 0.88, 0.10, 0.84);
        // Ground-floor awning & glass lobby
        addPart(g, unitBox, mat(trimHex), 0, 0.30, 0.43, 0.56, 0.06, 0.12);
        addPart(g, unitBox, litWindowMat, 0, 0.16, 0.395, 0.44, 0.24, 0.02);
        // Upper windows + projecting balconies
        const rows = Math.floor((h - 0.42) / 0.38);
        for (let row = 0; row < rows; row++) {
          const wy = 0.56 + row * 0.38;
          addPart(g, unitBox, warmWindowMat, -0.22, wy, 0.395, 0.18, 0.16, 0.02);
          addPart(g, unitBox, warmWindowMat, 0.22, wy, 0.395, 0.18, 0.16, 0.02);
          addPart(g, unitBox, mat(0x64748b), -0.22, wy - 0.09, 0.43, 0.22, 0.05, 0.09);
          addPart(g, unitBox, mat(0x64748b), 0.22, wy - 0.09, 0.43, 0.22, 0.05, 0.09);
          addPart(g, unitBox, warmWindowMat, 0.415, wy, 0, 0.02, 0.16, 0.46);
        }
        addPart(g, unitBox, mat(0x94a3b8), 0.18, h + 0.18, -0.14, 0.26, 0.18, 0.24);
        addRoofAC(g, -0.20, h + 0.10, 0.14);
      } else {
        // High-Rise Residential Tower with podium, glass bands, corner mullions & rooftop penthouse
        const h = 2.45 + (b.id % 3) * 0.52;
        addPart(g, unitBox, mat(0x64748b, 0.6), 0, 0.22, 0, 0.90, 0.44, 0.90);
        addPart(g, unitBox, mat(0x94a3b8, 0.55, 0.2), 0, h / 2 + 0.16, 0, 0.80, h - 0.10, 0.80);
        for (const [cx, cz] of [[-0.39, -0.39], [0.39, -0.39], [-0.39, 0.39], [0.39, 0.39]]) {
          addPart(g, unitBox, mat(0xe2e8f0, 0.5), cx, h / 2 + 0.16, cz, 0.06, h - 0.08, 0.06);
        }
        const floors = Math.floor((h - 0.25) / 0.33);
        for (let f = 1; f < floors; f++) {
          const fy = 0.40 + f * 0.32;
          addPart(g, unitBox, litWindowMat, 0, fy, 0, 0.82, 0.13, 0.66);
          addPart(g, unitBox, litWindowMat, 0, fy, 0, 0.66, 0.13, 0.82);
        }
        addPart(g, unitBox, mat(0x475569, 0.55), 0, h + 0.20, 0, 0.58, 0.18, 0.58);
        addRoofAC(g, 0.15, h + 0.29, 0.12);
        addRoofAC(g, -0.15, h + 0.29, -0.10);
      }
    }
  }

  const fireGroup = new THREE.Group();
  const f1 = new THREE.Mesh(unitCone, new THREE.MeshBasicMaterial({ color: 0xf97316 }));
  f1.scale.set(0.55, 0.95, 0.55);
  f1.position.y = 0.45;
  const f2 = new THREE.Mesh(unitCone, new THREE.MeshBasicMaterial({ color: 0xfef08a }));
  f2.scale.set(0.32, 0.62, 0.32);
  f2.position.y = 0.35;
  fireGroup.add(f1, f2);
  fireGroup.visible = false;
  fireGroup.position.y = b.k === "office" || b.lvl >= 4 ? 2.6 : b.lvl === 3 ? 1.6 : 0.98;
  g.add(fireGroup);

  return { group: g, smokePuffs, pumpBeam, fireGroup, id: b.id };
}

function orientBuildingToRoad(b, group) {
  if (!world) return;
  const w = world.width, h = world.height;

  if (b.k === "dock") {
    const isOcean = (x, y) => {
      if (x < 0 || y < 0 || x >= w || y >= h) return false;
      return world.tiles[y * w + x].b <= 1;
    };
    if (isOcean(b.x, b.y + 1)) group.rotation.y = 0;
    else if (isOcean(b.x + 1, b.y)) group.rotation.y = Math.PI / 2;
    else if (isOcean(b.x, b.y - 1)) group.rotation.y = Math.PI;
    else if (isOcean(b.x - 1, b.y)) group.rotation.y = -Math.PI / 2;
    return;
  }

  if (b.y < h - 1 && roadsByTile.has((b.y + 1) * w + b.x)) group.rotation.y = 0;
  else if (b.x < w - 1 && roadsByTile.has(b.y * w + (b.x + 1))) group.rotation.y = Math.PI / 2;
  else if (b.y > 0 && roadsByTile.has((b.y - 1) * w + b.x)) group.rotation.y = Math.PI;
  else if (b.x > 0 && roadsByTile.has(b.y * w + (b.x - 1))) group.rotation.y = -Math.PI / 2;
}

function syncBuildings() {
  if (!world) return;
  const seen = new Set();

  for (let i = 0; i < buildingsList.length; i++) {
    const b = buildingsList[i];
    const tile = world.tiles[b.y * world.width + b.x];
    const vis = tile && (tile.d || peekFog);
    seen.add(b.id);

    const key = `${b.k}_${b.lvl}`;
    let entry = buildingMeshes.get(b.id);

    if (!entry || entry.key !== key) {
      if (entry) buildingsGroup.remove(entry.group);
      const built = createBuildingMesh(b);
      built.key = key;
      buildingsGroup.add(built.group);
      buildingMeshes.set(b.id, built);
      entry = built;
    }

    entry.group.visible = Boolean(vis);
    if (vis) {
      entry.group.position.set(gx(b.x), tileTopY(tile), gz(b.y));
      orientBuildingToRoad(b, entry.group);
      entry.fireGroup.visible = Boolean(b.fire);
    }
  }

  for (const [id, entry] of buildingMeshes) {
    if (!seen.has(id)) {
      buildingsGroup.remove(entry.group);
      buildingMeshes.delete(id);
    }
  }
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

// Detailed, realistically scaled 3D vehicles (0.68–0.84 long vs ~0.28 tall pedestrians)
function createVehicleMesh(v) {
  const g = new THREE.Group();
  const initAngle = Math.atan2(v.dx || 0, v.dy || 1);
  const glassMat = mat(0x1e293b, 0.18, 0.45);
  const headMat = mat(0xfef08a, 0.2, 0, 0xfef08a, 0.9);
  const tailMat = mat(0xef4444, 0.25, 0, 0xdc2626, 0.75);
  const bumperMat = mat(0x334155, 0.6, 0.3);

  // Horse-drawn Agrarian cart
  if (v.k === 0) {
    addWheels(g, 0.15, 0.14, 0.075);
    addPart(g, unitBox, mat(0x92400e, 0.88), 0, 0.14, -0.08, 0.28, 0.12, 0.44);
    addPart(g, unitBox, mat(0xd97706, 0.88), 0, 0.23, -0.10, 0.24, 0.10, 0.32);
    // Pulling horse in front (+Z)
    addPart(g, unitBox, mat(0x78350f, 0.85), 0, 0.16, 0.27, 0.12, 0.13, 0.22);
    addPart(g, unitBox, mat(0x5c2d0c, 0.85), 0, 0.25, 0.36, 0.08, 0.12, 0.09);
    return { group: g, kind: v.k, rx: v.x, ry: v.y, angle: initAngle };
  }

  // Fire Truck
  if (v.k === 3) {
    const len = 0.84, wid = 0.38;
    addWheels(g, wid * 0.5, 0.26, 0.072);
    addPart(g, unitBox, mat(0xdc2626, 0.45, 0.2), 0, 0.17, 0, wid, 0.18, len);
    addPart(g, unitBox, mat(0xb91c1c, 0.45, 0.2), 0, 0.31, 0.20, wid * 0.96, 0.14, 0.34);
    addPart(g, unitBox, mat(0xf8fafc, 0.5), 0, 0.20, -0.14, wid * 1.01, 0.05, 0.48);
    // Windshield & rooftop extension ladder
    addPart(g, unitBox, glassMat, 0, 0.31, 0.375, wid * 0.82, 0.10, 0.02);
    addPart(g, unitBox, mat(0xe2e8f0, 0.4, 0.5), 0, 0.34, -0.14, 0.14, 0.06, 0.54);
    // Headlights, taillights & siren bar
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

  // Ambulance
  if (v.k === 4) {
    const len = 0.76, wid = 0.36;
    addWheels(g, wid * 0.5, 0.23, 0.068);
    addPart(g, unitBox, mat(0xf8fafc, 0.45, 0.15), 0, 0.16, 0, wid, 0.16, len);
    addPart(g, unitBox, mat(0xf8fafc, 0.45, 0.15), 0, 0.30, -0.08, wid * 0.96, 0.16, 0.52);
    addPart(g, unitBox, mat(0xef4444, 0.5), 0, 0.18, 0, wid * 1.01, 0.045, len * 0.96);
    // Red cross on roof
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

  // Utility / Delivery Truck
  if (v.k === 5) {
    const len = 0.80, wid = 0.36;
    const cargoCols = [0xe2e8f0, 0x38bdf8, 0xf59e0b, 0x94a3b8, 0x4ade80, 0xfb923c];
    addWheels(g, wid * 0.5, 0.24, 0.07);
    addPart(g, unitBox, mat(0x334155, 0.7), 0, 0.11, 0, wid * 0.9, 0.07, len);
    // Front cab
    addPart(g, unitBox, mat(0x475569, 0.48, 0.2), 0, 0.22, 0.24, wid * 0.94, 0.22, 0.28);
    addPart(g, unitBox, glassMat, 0, 0.25, 0.382, wid * 0.80, 0.10, 0.02);
    // Rear cargo box
    addPart(g, unitBox, mat(cargoCols[v.c % cargoCols.length], 0.58), 0, 0.26, -0.15, wid, 0.28, 0.48);
    for (const sx of [-0.11, 0.11]) {
      addPart(g, unitBox, headMat, sx, 0.14, len * 0.505, 0.065, 0.045, 0.02);
      addPart(g, unitBox, tailMat, sx, 0.14, -len * 0.505, 0.065, 0.045, 0.02);
    }
    return { group: g, kind: v.k, rx: v.x, ry: v.y, angle: initAngle };
  }

  // Sedan (k === 1) & Police Cruiser (k === 2)
  const isPolice = v.k === 2;
  const len = 0.68, wid = 0.34;
  const bodyCol = isPolice ? 0x1e3a8a : CAR_COLORS[v.c % CAR_COLORS.length];
  const roofCol = isPolice ? 0xf8fafc : bodyCol;

  addWheels(g, wid * 0.5, 0.20, 0.062);
  // Lower chassis + front/rear bumpers
  addPart(g, unitBox, mat(bodyCol, 0.4, 0.25), 0, 0.14, 0, wid, 0.14, len);
  addPart(g, unitBox, bumperMat, 0, 0.09, len * 0.505, wid * 0.96, 0.05, 0.04);
  addPart(g, unitBox, bumperMat, 0, 0.09, -len * 0.505, wid * 0.96, 0.05, 0.04);
  // Passenger cabin + wrap-around dark glass band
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

function createBoatMesh(kind, profHex) {
  const g = new THREE.Group();
  let oars = null;
  if (kind === 1) {
    addPart(g, unitBox, mat(0x78350f), 0, 0.08, 0, 0.38, 0.14, 0.76);
    addPart(g, unitBox, mat(0x92400e), 0, 0.16, -0.18, 0.30, 0.08, 0.24);
    addPart(g, unitCyl, mat(0x451a03), 0, 0.48, 0.04, 0.04, 0.84, 0.04);
    addPart(g, unitCone, mat(0xf8fafc, 0.7), 0, 0.54, 0.10, 0.46, 0.68, 0.10);
  } else {
    // River rowboat with proportional ~0.26 seated passenger
    addPart(g, unitBox, mat(0x92400e), 0, 0.05, 0, 0.26, 0.08, 0.50);
    addPart(g, unitCyl, mat(profHex), 0, 0.14, 0, 0.10, 0.13, 0.10);
    addPart(g, unitSphere, mat(0xfde2c4), 0, 0.24, 0, 0.10, 0.10, 0.10);
    oars = new THREE.Group();
    addPart(oars, unitBox, mat(0xfde68a), -0.22, 0.08, 0, 0.28, 0.025, 0.035);
    addPart(oars, unitBox, mat(0xfde68a), 0.22, 0.08, 0, 0.28, 0.025, 0.035);
    g.add(oars);
  }
  return { group: g, kind, oars };
}

function focusMainCity() {
  if (!world) return;
  let tx = 0, tz = 0;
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

  if (!raycaster.ray.intersectPlane(groundPlane, rayHit)) return null;
  const tx = Math.floor(rayHit.x + world.width / 2);
  const ty = Math.floor(rayHit.z + world.height / 2);
  if (tx < 0 || ty < 0 || tx >= world.width || ty >= world.height) return null;
  return world.tiles[ty * world.width + tx];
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

function updateAtmosphere(now) {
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

  litWindowMat.emissiveIntensity = blackout ? 0.02 : 0.45;
  litWindowMat.color.setHex(blackout ? 0x334155 : 0xbae6fd);
  powerCoreMat.color.setHex(blackout ? 0xef4444 : 0x38bdf8);
  powerCoreMat.emissive.setHex(blackout ? 0xdc2626 : 0x0ea5e9);
  streetLampMat.emissiveIntensity = blackout ? 0.0 : 1.0;
  streetLampMat.color.setHex(blackout ? 0x475569 : 0xfef08a);

  const flash = Math.sin(now * 0.016) > 0;
  sirenRedMat.color.setHex(flash ? 0xff3b3b : 0x450a0a);
  sirenBlueMat.color.setHex(flash ? 0x0c2d5e : 0x38bdf8);

  const blink = !blackout && Math.sin(now * 0.004) > 0.2;
  aviationBeaconMat.color.setHex(blink ? 0xff2a2a : 0x450a0a);

  sunLight.position.set(controls.target.x + 55, 82, controls.target.z + 48);
  sunLight.target.position.copy(controls.target);
}

function animate(now) {
  requestAnimationFrame(animate);
  const dt = Math.min(0.05, Math.max(0.001, (now - lastFrameMs) / 1000));
  lastFrameMs = now;

  controls.update();

  if (world) {
    if (terrainDirty) rebuildTerrain();
    if (roadsDirty) rebuildRoads();

    updateAtmosphere(now);
    waterPlane.position.y = WATER_Y + Math.sin(now * 0.0016) * 0.018;

    const blackout = state && state.stats && state.stats.blackout;
    const paused = state && state.speed === 0;
    for (const entry of buildingMeshes.values()) {
      if (!entry.group.visible) continue;
      if (entry.smokePuffs.length) {
        for (let k = 0; k < entry.smokePuffs.length; k++) {
          const p = entry.smokePuffs[k];
          p.visible = !blackout;
          if (!blackout) {
            const cycle = (now * 0.00055 + p.userData.phase) % 1;
            p.position.y = p.userData.baseY + cycle * 0.9;
            p.scale.setScalar(0.14 + cycle * 0.24);
            p.material.opacity = (1 - cycle) * 0.45;
          }
        }
      }
      if (entry.pumpBeam && !blackout && !paused && !entry.fireGroup.visible) {
        entry.pumpBeam.rotation.x = Math.sin(now * 0.0032 + entry.id) * 0.34;
      }
      if (entry.fireGroup.visible) {
        const s = 0.85 + Math.sin(now * 0.02 + entry.group.position.x) * 0.22;
        entry.fireGroup.scale.set(1, s, 1);
        entry.fireGroup.rotation.y = now * 0.004;
      }
    }

    if (hoveredTile) {
      const vis = hoveredTile.d || peekFog;
      hoverBox.visible = true;
      hoverBox.position.set(gx(hoveredTile.x), Math.max(WATER_Y, vis ? tileTopY(hoveredTile) : 0.28) + 0.06, gz(hoveredTile.y));
    } else {
      hoverBox.visible = false;
    }

    const interp = Math.min(1, (now - lastTickMs) / tickIntervalMs);
    const posFollow = 1 - Math.exp(-16 * dt);
    const rotFollow = 1 - Math.exp(-11 * dt);

    let instIdx = 0;
    const activeBoats = new Set();
    lastScreenTargets = [];
    let selectedPos = null;

    // --- Pedestrians (~0.28 tall) & Boats ---
    for (let i = 0; i < citizenCurr.length; i++) {
      const c = citizenCurr[i];
      if (c.v) continue;

      const prev = citizenPrev.get(c.id);
      const ix = prev ? prev.x + (c.x - prev.x) * interp : c.x;
      const iy = prev ? prev.y + (c.y - prev.y) * interp : c.y;

      const tx = Math.max(0, Math.min(world.width - 1, Math.round(ix)));
      const ty = Math.max(0, Math.min(world.height - 1, Math.round(iy)));
      const tile = world.tiles[ty * world.width + tx];
      if (!tile || !(tile.d || peekFog)) continue;

      const wx = gx(ix);
      const wz = gz(iy);
      const wy = c.b ? WATER_Y + 0.02 : surfaceYAt(ix, iy);

      projVec.set(wx, wy + 0.18, wz).project(camera);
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

      if (c.b === 1 || c.b === 2) {
        activeBoats.add(c.id);
        let bEntry = boatMeshes.get(c.id);
        if (!bEntry || bEntry.kind !== c.b) {
          if (bEntry) boatsGroup.remove(bEntry.group);
          bEntry = createBoatMesh(c.b, PROF_HEX[c.p] || 0xe2e8f0);
          boatsGroup.add(bEntry.group);
          boatMeshes.set(c.id, bEntry);
        }
        const bob = Math.sin(now * 0.006 + c.id) * 0.03;
        bEntry.group.position.set(wx, wy + bob, wz);
        if (prev) {
          const dx = c.x - prev.x;
          const dy = c.y - prev.y;
          if (Math.abs(dx) + Math.abs(dy) > 0.01) {
            bEntry.group.rotation.y = Math.atan2(dx, dy);
          }
        }
        if (bEntry.oars) {
          bEntry.oars.rotation.y = Math.sin(now * 0.014 + c.id) * 0.38;
        }
        continue;
      }

      if (instIdx >= MAX_CITIZENS) continue;
      const scale = c.c ? 0.72 : 1.0;

      dummy.position.set(wx, wy + 0.085 * scale, wz);
      dummy.rotation.set(0, 0, 0);
      dummy.scale.set(scale, scale, scale);
      dummy.updateMatrix();
      citizenBodies.setMatrixAt(instIdx, dummy.matrix);
      tmpColor.setHex(c.j ? 0x475569 : PROF_HEX[c.p] || 0xe2e8f0);
      citizenBodies.setColorAt(instIdx, tmpColor);

      dummy.position.set(wx, wy + 0.215 * scale, wz);
      dummy.updateMatrix();
      citizenHeads.setMatrixAt(instIdx, dummy.matrix);
      tmpColor.setHex(c.s ? 0x86efac : 0xfde2c4);
      citizenHeads.setColorAt(instIdx, tmpColor);

      instIdx++;
    }

    citizenBodies.count = instIdx;
    citizenHeads.count = instIdx;
    citizenBodies.instanceMatrix.needsUpdate = true;
    citizenHeads.instanceMatrix.needsUpdate = true;
    if (citizenBodies.instanceColor) citizenBodies.instanceColor.needsUpdate = true;
    if (citizenHeads.instanceColor) citizenHeads.instanceColor.needsUpdate = true;

    for (const [id, entry] of boatMeshes) {
      if (!activeBoats.has(id)) {
        boatsGroup.remove(entry.group);
        boatMeshes.delete(id);
      }
    }

    // --- Smooth 60 FPS Citizen-Driven Road Vehicles ---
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
        const jumpDist = Math.hypot(targetX - entry.rx, targetY - entry.ry);
        if (jumpDist > 4.0) {
          entry.rx = targetX;
          entry.ry = targetY;
        } else {
          entry.rx += (targetX - entry.rx) * posFollow;
          entry.ry += (targetY - entry.ry) * posFollow;
        }

        const targetAngle = Math.atan2(v.dx || 0, v.dy || 1);
        entry.angle = lerpAngle(entry.angle, targetAngle, rotFollow);
      }

      const lane = 0.19;
      const fwdX = Math.sin(entry.angle);
      const fwdY = Math.cos(entry.angle);
      const ox = entry.rx - fwdY * lane;
      const oy = entry.ry + fwdX * lane;

      const wx = gx(ox);
      const wz = gz(oy);
      const wy = surfaceYAt(entry.rx, entry.ry);

      entry.group.position.set(wx, wy, wz);
      entry.group.rotation.y = entry.angle;

      if (v.did) {
        projVec.set(wx, wy + 0.22, wz).project(camera);
        if (projVec.z >= -1 && projVec.z <= 1) {
          lastScreenTargets.push({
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
      selectedCitizenId = hit.id;
      fetchCitizenDetail(hit.id);
    } else {
      selectedCitizenId = null;
      cardEl.classList.add("hidden");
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

    const activeCar = vehicleCurr.find((v) => v.did === d.id);
    const flags = [];
    if (d.sick) flags.push("Sick");
    if (d.onBoat) flags.push("In Boat");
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
  roadsDirty = true;
  terrainDirty = true;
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

  if (world && state.revealed && state.revealed.length) {
    for (let i = 0; i < state.revealed.length; i++) {
      const idx = state.revealed[i];
      if (world.tiles[idx]) world.tiles[idx].d = true;
    }
    terrainDirty = true;
    roadsDirty = true;
  }

  if (isInit || Array.isArray(state.roads)) {
    setRoads(state.roads || []);
  }

  const prevMap = new Map();
  for (let i = 0; i < citizenCurr.length; i++) {
    prevMap.set(citizenCurr[i].id, { x: citizenCurr[i].x, y: citizenCurr[i].y });
  }
  citizenPrev = prevMap;
  citizenCurr = state.citizens || [];

  const prevVeh = new Map();
  for (let i = 0; i < vehicleCurr.length; i++) {
    prevVeh.set(vehicleCurr[i].id, { x: vehicleCurr[i].x, y: vehicleCurr[i].y });
  }
  vehiclePrev = prevVeh;
  vehicleCurr = state.vehicles || [];

  const prevBldCount = buildingsList.length;
  buildingsList = state.buildings || [];
  buildingsByTile = new Map();
  if (world) {
    for (let i = 0; i < buildingsList.length; i++) {
      const b = buildingsList[i];
      buildingsByTile.set(b.y * world.width + b.x, b);
    }
  }
  if (buildingsList.length !== prevBldCount) {
    terrainDirty = true;
  }

  syncBuildings();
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
    let name = BUILDING_LABELS[bld.k] || bld.k;
    if (bld.k === "hut") {
      name = ["", "Wooden Hut", "Stone House", "Brick Apartment", "High-Rise Tower"][bld.lvl] || "Residence";
    }
    extraLine = `<strong style="color:#fde68a">${name}${bld.fire ? " · 🔥 ON FIRE" : ""}</strong><br>`;
  } else if (road) {
    const rName = ROAD_LABELS[road.l] || "Road";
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
};

document.getElementById("btn-fog").addEventListener("click", (e) => {
  peekFog = !peekFog;
  terrainDirty = true;
  roadsDirty = true;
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
      terrainDirty = true;
      roadsDirty = true;
      citizenPrev = new Map();
      citizenCurr = [];
      vehiclePrev = new Map();
      vehicleCurr = [];
      hoveredTile = null;
      hoveredVehicle = null;
      selectedCitizenId = null;
      cardEl.classList.add("hidden");

      for (const entry of buildingMeshes.values()) buildingsGroup.remove(entry.group);
      buildingMeshes.clear();
      for (const entry of vehicleMeshes.values()) vehiclesGroup.remove(entry.group);
      vehicleMeshes.clear();
      for (const entry of boatMeshes.values()) boatsGroup.remove(entry.group);
      boatMeshes.clear();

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