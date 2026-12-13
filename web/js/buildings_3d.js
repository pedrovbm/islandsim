// Modular 6-Era 3D Building, Farm Plot (Lvl 1-5), and Evolving Sacred Site renderer.
import { createContactShadowMesh } from "/js/textures.js";

export const BUILDING_LABELS = {
  hut: "Residence",
  farm: "Farm Plot",
  campfire: "Campfire Circle",
  city_hall: "City Hall",
  school: "School",
  university: "University",
  lab: "Research Lab",
  hospital: "Hospital",
  police: "Police Station",
  fire_station: "Fire Station",
  tavern: "Tavern Plaza",
  guild_hall: "Guild Hall",
  theater: "Grand Theater",
  mall: "Shopping Mall",
  stadium: "Sports Stadium",
  airport: "Airport",
  factory: "Factory",
  power: "Energy Tower",
  fusion: "Fusion Reactor",
  office: "Business Center",
  arcology: "Arcology Mega-Tower",
  spaceport: "Orbital Spaceport",
  park: "City Park",
  market: "Market Square",
  shrine: "Sacred Site",
  dock: "Coastal Dock",
  oil_rig: "Oil Pumpjack",
  gas_station: "Gas Station",
  waste_yard: "Waste Yard",
  graveyard: "Graveyard",
  workshop: "Workshop",
  fortification: "Fortification",
  livestock_pen: "Livestock Pen",
  windmill: "Windmill",
};

const EARLY_CIVIC_NAMES = {
  police: "Town Watchhouse", city_hall: "Council Hall", fire_station: "Fire Watch", school: "Schoolhouse",
};

const EARLY_CIVIC_MODELS = {
  police: { width: .70, height: .60, roof: 0x705348, detail: "watch" },
  school: { width: .76, height: .48, roof: 0x99613f, detail: "bell" },
  city_hall: { width: .93, height: .64, roof: 0x635c48, detail: "banner" },
  university: { width: .93, height: .66, roof: 0x635047, detail: "bell" },
  fire_station: { width: .82, height: .42, roof: 0x986344, detail: "fire" },
  hospital: { width: .84, height: .47, roof: 0x766655, detail: "bench" },
  guild_hall: { width: .85, height: .62, roof: 0x53665d, detail: "banner" },
  tavern: { width: .74, height: .48, roof: 0x95503e, detail: "bench" },
  theater: { width: .85, height: .46, roof: 0x745749, detail: "stage" },
};

const HOUSE_ROOFS = [0xd9532f, 0xe07a2f, 0x3b82f6, 0xb91c1c, 0x0f766e, 0x7c3aed];
const SUBURB_WALLS = [0xf8f4ec, 0xf3e8d2, 0xe8f1f5, 0xf5ebe0, 0xedf6f0, 0xf4ecf7];

function parseHexColor(val, fallback) {
  if (typeof val === "number" && Number.isFinite(val)) return val;
  if (typeof val === "string" && val.length > 0) {
    const cleaned = val.startsWith("#") ? val.slice(1) : val;
    const parsed = parseInt(cleaned, 16);
    if (!Number.isNaN(parsed)) return parsed;
  }
  return fallback;
}

export function buildingDisplayLabel(b) {
  if (!b) return "Building";
  if (b.k === "fortification") {
    return ["Fortification", "Timber Fence", "Stone Wall", "City Wall"][b.lvl] || "Fortification";
  }
  if (b.k === "hut") {
    if (b.lvl === 1 && b.arch === "framed") return "Timber-frame Cottage";
    return ["", "Wooden Hut", "Stone House", "Brick Apartment", "High-Rise Tower"][b.lvl] || "Residence";
  }
  if (b.arch !== "modern" && EARLY_CIVIC_NAMES[b.k]) return EARLY_CIVIC_NAMES[b.k];
  if (b.k === "farm") {
    if (b.lvl === 3 && b.arch !== "steam") return "Estate Farm";
    return (
      ["", "Tribal Garden Plot", "Plowed Wheat Farm", "Mechanized Estate Farm", "Hydroponic Greenhouse", "Vertical Bio-Farm"][
        b.lvl
      ] || "Farm Plot"
    );
  }
  if (b.k === "shrine") {
    return (
      ["", "Sacred Grove", "Ancient Temple", "Church / Sanctuary", "Grand Cathedral", "Cosmic Sanctuary"][b.lvl] ||
      "Sacred Site"
    );
  }
  return BUILDING_LABELS[b.k] || b.k;
}

export function createBuildingSystem(THREE, scene, texLib) {
  const group = new THREE.Group();
  group.name = "islandsim-buildings";
  scene.add(group);

  // Shared unit geometries
  const unitBox = new THREE.BoxGeometry(1, 1, 1);
  const unitCyl = new THREE.CylinderGeometry(0.5, 0.5, 1, 10);
  const unitCone = new THREE.ConeGeometry(0.5, 1, 6);
  const unitSphere = new THREE.SphereGeometry(0.5, 10, 8);
  const unitTorus = new THREE.TorusGeometry(0.32, 0.06, 8, 18);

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

  const texMatCache = new Map();
  function texMat(texKey, tint = 0xffffff, roughness = 0.84, metalness = 0.06, extra = {}) {
    const tex = texLib ? texLib[texKey] : null;
    if (!tex) return mat(tint, roughness, metalness);
    const key = `${texKey}_${tint}_${roughness}_${metalness}_${extra.transparent ? 1 : 0}_${extra.opacity ?? 1}`;
    let m = texMatCache.get(key);
    if (!m) {
      m = new THREE.MeshStandardMaterial({
        color: tint,
        map: tex,
        roughness,
        metalness,
        transparent: Boolean(extra.transparent),
        opacity: extra.opacity ?? 1,
      });
      texMatCache.set(key, m);
    }
    return m;
  }

  // Dynamic shared materials updated per frame (blackout, sirens, beacons, plasma)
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
  const futureGlowMat = new THREE.MeshStandardMaterial({
    color: 0x5eead4,
    emissive: 0x2dd4bf,
    emissiveIntensity: 1.1,
    roughness: 0.2,
  });
  const lampGlowMat = new THREE.MeshStandardMaterial({
    color: 0xfef08a,
    emissive: 0xfde047,
    emissiveIntensity: 1.0,
    roughness: 0.25,
  });
  const sirenRedMat = new THREE.MeshBasicMaterial({ color: 0xef4444 });
  const sirenBlueMat = new THREE.MeshBasicMaterial({ color: 0x38bdf8 });
  const beaconMat = new THREE.MeshBasicMaterial({ color: 0xef4444 });
  const runwayStrobeMat = new THREE.MeshBasicMaterial({ color: 0x38bdf8 });
  const fireOuterMat = new THREE.MeshBasicMaterial({ color: 0xf97316 });
  const fireInnerMat = new THREE.MeshBasicMaterial({ color: 0xfef08a });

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

  function addSmokeStack(parent, smokePuffs, ox, oz, height, idSeed) {
    addPart(parent, unitCyl, mat(0x94a3b8, 0.7), ox, height * 0.5 + 0.4, oz, 0.13, height, 0.13);
    addPart(parent, unitCyl, mat(0xdc2626, 0.7), ox, height + 0.25, oz, 0.145, 0.18, 0.145);
    const puff = new THREE.Mesh(
      unitSphere,
      new THREE.MeshStandardMaterial({ color: 0xe2e8f0, transparent: true, opacity: 0.5, roughness: 1 })
    );
    puff.position.set(ox, height + 0.48, oz);
    puff.scale.setScalar(0.18);
    puff.userData = { baseY: height + 0.46, phase: ox * 7 + idSeed };
    parent.add(puff);
    smokePuffs.push(puff);
  }

  const gabledRoof = new THREE.CylinderGeometry(0.58, 0.58, 1, 3);
  function buildPeriodHall(g, b, profile) {
    const {width, height, roof, detail} = profile;
    const half = width / 2;
    const depth = detail === "stage" ? .55 : .68;
    const stone = b.arch === "stone";
    const framed = b.arch === "framed";
    const timber = texMat("timberPlank", 0x846148);
    const wall = stone ? texMat("stoneMasonry", 0xc6b7a5) :
      framed ? texMat("medievalTimber", 0xffedcf) : texMat("timberPlank", 0xbc9672);
    addPart(g, unitBox, mat(stone ? 0x8b8071 : 0x7f694f), 0, .045, 0, width+.10, .09, depth+.10);
    addPart(g, unitBox, wall, 0, height/2+.07, 0, width, height, depth);
    addPart(g, gabledRoof, texMat(framed || stone ? "roofShingle" : "thatchRoof", roof), 0, height+.19, 0,
      width+0.09, depth+.13, .31, -Math.PI/2);
    const front = depth/2+.012;
    for (const x of [-half+.08, half-.08]) {
      addPart(g, unitBox, timber, x, height/2+.07, front, .042, height, .035);
      addPart(g, unitBox, mat(0x46382d), x*.75, height*.60+.08, front+.024, .10, .14, .023);
      addPart(g, unitBox, timber, x*.75, height*.60+.08, front+.04, .012, .15, .02);
    }
    addPart(g, unitBox, timber, 0, .19, front, .16, .25, .035);
    addPart(g, unitBox, mat(0xaf9469), 0, .057, front+.045, .27, .035, .12);
    if (detail === "watch" || detail === "fire") {
      addPart(g, unitBox, timber, half-.12, height+.10, -.19, .23, .30, .25);
      addPart(g, unitCone, mat(roof), half-.12, height+.32, -.19, .29, .19, .29);
      for (const x of [-.28, .28])
        addPart(g, unitCyl, mat(0x79593d), x, .12, front+.12, .13, .19, .13);
    } else if (detail === "bell") {
      addPart(g, unitBox, timber, 0, height+.23, 0, .17, .25, .18);
      addPart(g, unitCyl, mat(0xb49459), 0, height+.25, .095, .07, .08, .07);
      addPart(g, unitCone, mat(roof), 0, height+.44, 0, .23, .19, .23);
    } else if (detail === "banner") {
      addPart(g, unitBox, mat(b.col ? parseHexColor(b.col, 0x7f413b) : 0x7f413b), 0, height*.73, front+.045, .16, .19, .022);
    } else if (detail === "bench" || detail === "stage") {
      addPart(g, unitBox, timber, 0, .14, front+.12, .69, .045, .15);
      for (const x of [-.26, .26]) addPart(g, unitBox, timber, x, .08, front+.12, .038, .14, .12);
    }
    return height + .42;
  }

  function buildFarm(g, lvl, fallow, architecture) {
    if (fallow && lvl < 4) {
      addPart(g, unitBox, mat(0x68794e, 0.95), 0, 0.035, 0, 0.94, 0.07, 0.94);
      for (const [x,z,color] of [[-.31,-.25,0x627a45],[.24,-.31,0x71894d],[.04,.06,0x7a8f49],[-.25,.31,0x567848],[.29,.24,0x82964e]]) {
        addPart(g, unitCone, mat(color, 0.9), x, .118, z, .13, .16, .15);
        addPart(g, unitCone, mat(color, 0.9), x+.09, .103, z+.08, .11, .13, .13);
      }
      return 0.42;
    }
    if (lvl <= 1) {
      // Lvl 1: Tribal Garden Plot
      addPart(g, unitBox, texMat("farmGarden", 0xffffff, 0.94), 0, 0.04, 0, 0.94, 0.08, 0.94);
      for (const [fx, fz] of [[-0.44, -0.44], [0.44, -0.44], [-0.44, 0.44], [0.44, 0.44]]) {
        addPart(g, unitCyl, mat(0x784824, 0.9), fx, 0.12, fz, 0.05, 0.18, 0.05);
      }
      addPart(g, unitBox, mat(0x8c5b36, 0.9), 0, 0.15, -0.44, 0.90, 0.035, 0.035);
      addPart(g, unitBox, mat(0x8c5b36, 0.9), -0.44, 0.15, 0, 0.035, 0.035, 0.90);
      for (const ox of [-0.24, 0.0, 0.24]) {
        for (const oz of [-0.22, 0.16]) {
          addPart(g, unitSphere, mat(0x4d9e3f, 0.88), ox, 0.12, oz, 0.16, 0.11, 0.16);
        }
      }
      return 0.55;
    }

    if (lvl === 2) {
      // Lvl 2: Plowed Wheat Farm + Timber Barn Shed
      addPart(g, unitBox, texMat("farmWheat", 0xffffff, 0.9), 0, 0.04, 0, 0.96, 0.08, 0.96);
      addPart(g, unitBox, texMat("timberPlank", 0xd6b084, 0.88), -0.26, 0.20, -0.24, 0.36, 0.28, 0.34);
      addPart(g, unitCone, texMat("thatchRoof", 0xffffff, 0.9), -0.26, 0.44, -0.24, 0.46, 0.22, 0.44, 0, Math.PI / 4, 0);
      for (const oz of [-0.14, 0.10, 0.32]) {
        addPart(g, unitBox, mat(0xeab308, 0.88), 0.16, 0.13, oz, 0.50, 0.12, 0.14);
      }
      return 0.7;
    }

    if (lvl === 3) {
      const steam = architecture === "steam";
      addPart(g, unitBox, texMat("farmWheat", 0xffffff, 0.88), 0, 0.04, 0, 0.98, 0.08, 0.98);
      addPart(g, unitBox, mat(0xb91c1c, 0.82), -0.22, 0.26, -0.22, 0.44, 0.38, 0.38);
      addPart(g, unitCone, mat(0x334155, 0.78), -0.22, 0.56, -0.22, 0.54, 0.24, 0.46, 0, Math.PI / 4, 0);
      if (steam) {
        addPart(g, unitCyl, mat(0xcbd5e1, 0.42, 0.45), 0.24, 0.42, -0.24, 0.26, 0.72, 0.26);
        addPart(g, unitSphere, mat(0x94a3b8, 0.4, 0.5), 0.24, 0.78, -0.24, 0.26, 0.18, 0.26);
      } else {
        addPart(g, unitBox, texMat("timberPlank", 0xc19764), 0.26, 0.19, -0.22, .29, .25, .37);
        addPart(g, unitCone, texMat("thatchRoof", 0xc0a073), .26, .40, -.22, .40, .22, .43, 0, Math.PI/4);
      }
      for (const oz of [0.14, 0.34]) {
        addPart(g, unitBox, mat(0xd97706, 0.86), 0.02, 0.12, oz, 0.78, 0.11, 0.13);
      }
      return 0.9;
    }

    if (lvl === 4) {
      // Lvl 4: Hydroponic Greenhouse
      addPart(g, unitBox, mat(0xcbd5e1, 0.75), 0, 0.04, 0, 0.96, 0.08, 0.96);
      addPart(g, unitBox, texMat("farmHydro", 0xffffff, 0.25, 0.15, { transparent: true, opacity: 0.88 }), 0, 0.28, 0, 0.86, 0.40, 0.82);
      addPart(g, unitCyl, texMat("farmHydro", 0xe0f2fe, 0.2, 0.15, { transparent: true, opacity: 0.82 }), 0, 0.48, 0, 0.82, 0.86, 0.34, 0, 0, Math.PI / 2);
      addPart(g, unitBox, mat(0x22c55e, 0.8), 0, 0.18, -0.18, 0.70, 0.14, 0.16);
      addPart(g, unitBox, mat(0x4ade80, 0.8), 0, 0.18, 0.18, 0.70, 0.14, 0.16);
      addPart(g, unitBox, futureGlowMat, 0, 0.44, 0, 0.76, 0.03, 0.06);
      return 0.85;
    }

    // Lvl 5: Vertical Bio-Farm Tower
    addPart(g, unitBox, mat(0xe2e8f0, 0.55), 0, 0.06, 0, 0.96, 0.12, 0.96);
    addPart(g, unitBox, texMat("farmBioTower", 0xffffff, 0.35, 0.25), 0, 0.96, 0, 0.76, 1.72, 0.76);
    for (const fy of [0.42, 0.88, 1.34]) {
      addPart(g, unitBox, mat(0x22c55e, 0.75), 0, fy, 0, 0.84, 0.12, 0.84);
      addPart(g, unitBox, futureGlowMat, 0, fy + 0.09, 0, 0.80, 0.025, 0.80);
    }
    addPart(g, unitSphere, texMat("farmHydro", 0xdcfce7, 0.2, 0.2, { transparent: true, opacity: 0.78 }), 0, 1.88, 0, 0.62, 0.34, 0.62);
    return 2.1;
  }

  function buildShrine(g, b) {
    const lvl = b.lvl || 1;
    const accent = parseHexColor(b.col, 0xf59e0b);

    if (lvl <= 1) {
      // Lvl 1: Sacred Grove (standing stones + ancient glowing tree)
      addPart(g, unitCyl, mat(0x4d7c43, 0.92), 0, 0.04, 0, 0.92, 0.08, 0.92);
      for (let i = 0; i < 5; i++) {
        const a = (i / 5) * Math.PI * 2;
        addPart(g, unitBox, texMat("stoneMasonry", 0xcbd5e1, 0.88), Math.cos(a) * 0.34, 0.22, Math.sin(a) * 0.34, 0.11, 0.36, 0.08, 0, -a, 0);
      }
      addPart(g, unitCyl, mat(0x6b4423, 0.9), 0, 0.26, 0, 0.11, 0.44, 0.11);
      addPart(g, unitSphere, mat(accent, 0.65, 0.1, accent, 0.22), 0, 0.56, 0, 0.42, 0.36, 0.42);
      return 0.9;
    }

    if (lvl === 2) {
      // Lvl 2: Ancient Stone Temple
      addPart(g, unitBox, texMat("stoneMasonry", 0xe2e8f0, 0.86), 0, 0.06, 0, 0.92, 0.12, 0.92);
      addPart(g, unitBox, texMat("stoneMasonry", 0xf1f5f9, 0.84), 0, 0.16, 0, 0.80, 0.08, 0.80);
      addPart(g, unitBox, texMat("stoneMasonry", 0xf8fafc, 0.82), 0, 0.46, 0, 0.58, 0.56, 0.58);
      for (const [cx, cz] of [[-0.32, -0.32], [0.32, -0.32], [-0.32, 0.32], [0.32, 0.32]]) {
        addPart(g, unitCyl, mat(0xffffff, 0.72), cx, 0.46, cz, 0.08, 0.56, 0.08);
      }
      addPart(g, unitCone, mat(accent, 0.4, 0.45), 0, 1.06, 0, 0.64, 0.66, 0.64, 0, Math.PI / 4, 0);
      return 1.35;
    }

    if (lvl === 3) {
      // Lvl 3: Medieval Church / Sanctuary with Bell Tower
      addPart(g, unitBox, mat(0xcbd5e1, 0.85), 0, 0.05, 0, 0.94, 0.10, 0.94);
      addPart(g, unitBox, texMat("stoneMasonry", 0xf1f5f9, 0.82), 0, 0.44, -0.06, 0.66, 0.72, 0.78);
      addPart(g, unitCone, mat(accent, 0.65), 0, 0.98, -0.06, 0.76, 0.40, 0.86, 0, Math.PI / 4, 0);
      addPart(g, unitBox, texMat("stoneMasonry", 0xe2e8f0, 0.8), 0, 0.72, 0.28, 0.30, 1.24, 0.30);
      addPart(g, unitCone, mat(accent, 0.45, 0.35), 0, 1.56, 0.28, 0.34, 0.50, 0.34);
      addPart(g, unitBox, warmWindowMat, 0, 0.52, 0.435, 0.12, 0.22, 0.02);
      return 1.7;
    }

    if (lvl === 4) {
      // Lvl 4: Grand Cathedral with Twin Spires & Rose Window
      addPart(g, unitBox, mat(0xdbe2ea, 0.8), 0, 0.06, 0, 0.98, 0.12, 0.98);
      addPart(g, unitBox, texMat("stoneMasonry", 0xf8fafc, 0.76), 0, 0.64, -0.04, 0.78, 1.08, 0.86);
      addPart(g, unitBox, mat(0xf1f5f9, 0.75), 0, 0.60, -0.04, 0.92, 0.88, 0.38);
      for (const ox of [-0.28, 0.28]) {
        addPart(g, unitBox, texMat("stoneMasonry", 0xe2e8f0, 0.75), ox, 0.96, 0.28, 0.24, 1.70, 0.24);
        addPart(g, unitCone, mat(accent, 0.38, 0.45), ox, 2.08, 0.28, 0.26, 0.58, 0.26);
      }
      addPart(g, unitCyl, mat(accent, 0.3, 0.2, accent, 0.55), 0, 0.84, 0.40, 0.24, 0.03, 0.24, Math.PI / 2, 0, 0);
      return 2.3;
    }

    // Lvl 5: Cosmic Sanctuary (Floating Harmonic Halo + Crystal Spire)
    addPart(g, unitCyl, texMat("futureFacade", 0xffffff, 0.3, 0.3), 0, 0.08, 0, 0.94, 0.16, 0.94);
    addPart(g, unitCone, mat(0xf8fafc, 0.25, 0.4), 0, 0.86, 0, 0.58, 1.48, 0.58);
    const halo = addPart(g, unitTorus, mat(accent, 0.2, 0.4, accent, 0.95), 0, 1.24, 0, 1.1, 1.1, 1.1, Math.PI / 2.4, 0, 0);
    halo.userData.spinAxis = "y";
    addPart(g, unitSphere, mat(accent, 0.15, 0.3, accent, 1.2), 0, 1.76, 0, 0.24, 0.24, 0.24);
    return 2.1;
  }

  function createBuildingMesh(b, terrain, waterY) {
    const g = new THREE.Group();
    g.userData.buildingId = b.id;
    const smokePuffs = [];
    const spinners = [];
    let pumpBeam = null;
    let campfireFlame = null;
    const variant = b.id % HOUSE_ROOFS.length;
    let fireY = 1.0;

    // Grounded soft contact shadow
    const shadowSize = b.k === "stadium" || b.k === "airport" || b.k === "spaceport" ? 1.38 : 1.18;
    const shadowDisc = createContactShadowMesh(THREE, texLib, shadowSize, shadowSize, 0.65);
    shadowDisc.position.y = 0.015;
    g.add(shadowDisc);

    const periodModel = EARLY_CIVIC_MODELS[b.k];
    if (periodModel && b.arch !== "modern") {
      fireY = buildPeriodHall(g, b, periodModel);
    } else switch (b.k) {
      case "livestock_pen":
      case "fortification": {
        const level = b.lvl || 1;
        const wood = mat(0x795137, 0.94);
        const stone = texMat("stoneMasonry", 0xa49a8b, 0.9);
        const wall = level === 1 ? wood : stone;
        const cap = mat(level === 3 ? 0xbfb7a7 : 0x82786c, 0.94);
        const height = [0, 0.25, 0.43, 0.65][level];
        const foundation = Math.max(waterY + 0.02, terrain.heightAt(b.x, b.y));
        for (const segment of b.visiblePerimeter) {
          const { x, y, across, gate, bridge } = segment;
          const centerX = x + (across ? 0 : 0.5);
          const centerY = y + (across ? 0.5 : 0);
          const floor = waterY + (bridge ? 0.065 : 0.02);
          const start = Math.max(floor, terrain.heightAt(centerX - (across ? 0.5 : 0), centerY - (across ? 0 : 0.5)));
          const end = Math.max(floor, terrain.heightAt(centerX + (across ? 0.5 : 0), centerY + (across ? 0 : 0.5)));
          const rise = end - start;
          const length = Math.hypot(1, rise) + 0.03;
          const slope = Math.atan(rise);
          const section = new THREE.Group();
          section.name = gate ? "wildlife-gate" : "perimeter-section";
          section.position.set(centerX - b.x, (start + end) / 2 - foundation, centerY - b.y);
          section.rotation.y = across ? 0 : -Math.PI / 2;
          g.add(section);

          for (const position of [-0.5, 0.5]) {
            const base = rise * position;
            const postWidth = level === 1 ? 0.09 : 0.21;
            addPart(section, unitBox, wall, position, base + height / 2 - 0.04, 0, postWidth, height + 0.20, postWidth);
          }

          if (gate) {
            addPart(section, unitBox, wood, 0, height / 2 - 0.01, 0, length, height + 0.01, 0.08, 0, 0, slope);
            addPart(section, unitBox, cap, 0, height * 0.55, 0.06, 0.045, height, 0.035);
            addPart(section, unitBox, cap, 0, height * 0.52, 0.08, 0.16, 0.035, 0.04);
          } else if (level === 1) {
            for (const rail of [0.10, 0.22]) {
              addPart(section, unitBox, wood, 0, rail, 0, length, 0.055, 0.055, 0, 0, slope);
            }
          } else {
            addPart(section, unitBox, wall, 0, height / 2 - 0.04, 0, length, height + 0.18, 0.18, 0, 0, slope);
            addPart(section, unitBox, cap, 0, height + 0.03, 0, length, 0.08, 0.23, 0, 0, slope);
            if (level === 3) {
              for (const position of [-0.35, 0, 0.35]) {
                addPart(section, unitBox, cap, position, height + 0.12 + rise * position, 0, 0.15, 0.16, 0.23);
              }
            }
          }
        }
        if (b.k === "livestock_pen") {
          addPart(g, unitBox, wood, .48, .16, .44, .52, .12, .19);
          addPart(g, unitBox, mat(0xb49964), .48, .226, .44, .45, .022, .13);
          addPart(g, unitBox, mat(0xc3a160), -.37, .12, .21, .25, .20, .17);
          break;
        }
        for (const x of [-0.24, 0.24]) {
          addPart(g, unitBox, wall, x, height * 0.58, 0, 0.23, height * 1.46, 0.31);
          addPart(g, unitBox, cap, x, height * 1.40, 0, 0.28, 0.10, 0.36);
        }
        addPart(g, unitBox, wall, 0, height * 1.16, 0, 0.52, height * 0.24, 0.27);
        break;
      }
      case "workshop": {
        addPart(g, unitBox, mat(0x987657, 0.91), 0, 0.19, -0.08, 0.77, 0.38, 0.63);
        addPart(g, unitBox, mat(0x514137, 0.88), 0, 0.43, 0, 0.88, 0.10, 0.76, 0.13);
        addPart(g, unitBox, mat(0x302a26, 0.94), 0, 0.17, 0.26, 0.34, 0.32, 0.045);
        addPart(g, unitBox, mat(0x7c5540, 0.89), 0.26, 0.48, -0.21, 0.12, 0.40, 0.12);
        for (const x of [-0.26, 0.28]) {
          addPart(g, unitBox, mat(0xb9905c, 0.84), x, 0.09, 0.39, 0.15, 0.17, 0.19);
        }
        break;
      }
      case "waste_yard": {
        addPart(g, unitBox, mat(0x81735d, 0.95), 0, 0.025, 0, 0.92, 0.05, 0.88);
        for (const x of [-0.27, 0, 0.27]) {
          addPart(g, unitBox, mat(x === 0 ? 0x427d5a : 0x516b76, 0.82), x, 0.14, 0.1, 0.2, 0.23, 0.27);
          addPart(g, unitBox, mat(0x2d3d39, 0.87), x, 0.27, 0.1, 0.23, 0.04, 0.31);
        }
        addPart(g, unitBox, mat(0x826242, 0.88), 0, 0.13, -0.39, 0.88, 0.24, 0.06);
        break;
      }
      case "graveyard": {
        addPart(g, unitBox, mat(0x687448, 0.98), 0, 0.02, 0, 0.94, 0.04, 0.94);
        addPart(g, unitBox, mat(0xb2a68a, 0.92), 0, 0.048, 0, 0.12, 0.02, 0.88);
        for (const x of [-0.24, 0.24]) {
          for (const z of [-0.26, 0, 0.26]) {
            addPart(g, unitBox, mat(0x78746d, 0.9), x, 0.11, z, 0.14, 0.17, 0.045);
          }
          addPart(g, unitBox, mat(0x716b60, 0.9), x * 1.85, 0.10, 0, 0.045, 0.17, 0.92);
        }
        break;
      }
      case "windmill": {
        addPart(g, unitCyl, texMat("stoneMasonry", 0xd0b69b), 0, .41, 0, .61, .82, .61);
        addPart(g, unitCone, texMat("roofShingle", 0x7b5041), 0, .93, 0, .73, .35, .73);
        addPart(g, unitBox, mat(0x62412c), 0, .15, .30, .15, .25, .045);
        const sails = new THREE.Group();
        sails.position.set(0, .72, .38);
        sails.userData.spinAxis = "z";
        sails.userData.windPowered = true;
        g.add(sails);
        for (let i = 0; i < 4; i++) {
          const blade = new THREE.Group();
          blade.rotation.z = i * Math.PI / 2 + Math.PI / 4;
          sails.add(blade);
          addPart(blade, unitBox, mat(0x7f563a), 0, .31, 0, .032, .70, .037);
          addPart(blade, unitBox, mat(0xe7d1a6), .057, .44, 0, .12, .41, .028);
          for (const rib of [.29, .45, .60])
            addPart(blade, unitBox, mat(0xa07146), .057, rib, .019, .13, .022, .02);
        }
        spinners.push(sails);
        fireY = 1.1;
        break;
      }
      case "farm": {
        fireY = buildFarm(g, b.lvl || 1, b.fallow, b.arch);
        if (b.cropFence > 0 && b.lvl < 4) {
          const wood = mat(0x91704a, 0.94);
          for (const edge of [-0.48, 0.48]) {
            addPart(g, unitBox, wood, 0, 0.17, edge, 0.96, 0.055, 0.045);
            addPart(g, unitBox, wood, edge, 0.17, 0, 0.045, 0.055, 0.96);
            for (const x of [-0.48, 0, 0.48]) {
              addPart(g, unitBox, wood, x, 0.12, edge, 0.055, 0.29, 0.055);
            }
          }
        }
        break;
      }

      case "shrine": {
        fireY = buildShrine(g, b);
        g.traverse((ch) => {
          if (ch.userData && ch.userData.spinAxis) spinners.push(ch);
        });
        break;
      }

      case "campfire": {
        addPart(g, unitCyl, mat(0x9a7b56, 0.94), 0, 0.03, 0, 0.92, 0.06, 0.92);
        for (let i = 0; i < 8; i++) {
          const a = (i / 8) * Math.PI * 2;
          addPart(g, unitSphere, mat(0x78716c, 0.9), Math.cos(a) * 0.22, 0.09, Math.sin(a) * 0.22, 0.11, 0.09, 0.11);
        }
        // Seating logs around firepit
        for (let i = 0; i < 3; i++) {
          const a = (i / 3) * Math.PI * 2 + 0.4;
          addPart(g, unitCyl, mat(0x78350f, 0.9), Math.cos(a) * 0.36, 0.09, Math.sin(a) * 0.36, 0.09, 0.34, 0.09, Math.PI / 2, 0, a);
        }
        campfireFlame = new THREE.Group();
        const cf1 = new THREE.Mesh(unitCone, fireOuterMat);
        cf1.scale.set(0.22, 0.34, 0.22);
        cf1.position.y = 0.20;
        const cf2 = new THREE.Mesh(unitCone, fireInnerMat);
        cf2.scale.set(0.12, 0.22, 0.12);
        cf2.position.y = 0.16;
        campfireFlame.add(cf1, cf2);
        g.add(campfireFlame);
        fireY = 0.55;
        break;
      }

      case "tavern": {
        addPart(g, unitBox, texMat("roadCobble", 0xffffff, 0.9), 0, 0.04, 0, 0.96, 0.08, 0.96);
        addPart(g, unitBox, texMat("medievalTimber", 0xffffff, 0.84), 0, 0.38, -0.04, 0.82, 0.64, 0.72);
        addPart(g, unitCone, texMat("roofShingle", 0xb45309, 0.82), 0, 0.90, -0.04, 0.96, 0.42, 0.86, 0, Math.PI / 4, 0);
        addPart(g, unitBox, mat(0x78716c, 0.88), 0.24, 0.96, -0.22, 0.14, 0.46, 0.14);
        // Hanging tavern sign & outdoor tables
        addPart(g, unitBox, mat(0x451a03), 0.32, 0.46, 0.38, 0.04, 0.04, 0.20);
        addPart(g, unitBox, mat(0xf59e0b, 0.5, 0.1, 0xf59e0b, 0.3), 0.32, 0.38, 0.44, 0.04, 0.14, 0.16);
        addPart(g, unitCyl, mat(0x92400e), -0.24, 0.13, 0.40, 0.16, 0.10, 0.16);
        fireY = 1.1;
        break;
      }

      case "guild_hall": {
        addPart(g, unitBox, texMat("stoneMasonry", 0xdbe2ea, 0.85), 0, 0.05, 0, 0.96, 0.10, 0.96);
        addPart(g, unitBox, texMat("stoneMasonry", 0xf1f5f9, 0.82), 0, 0.34, 0, 0.86, 0.50, 0.78);
        addPart(g, unitBox, texMat("medievalTimber", 0xffffff, 0.8), 0, 0.76, 0, 0.90, 0.36, 0.82);
        addPart(g, unitCone, texMat("roofShingle", 0x1d4ed8, 0.78), 0, 1.18, 0, 1.00, 0.48, 0.92, 0, Math.PI / 4, 0);
        addPart(g, unitCyl, mat(0xfacc15, 0.35, 0.6), 0, 1.54, 0, 0.03, 0.36, 0.03);
        addPart(g, unitBox, mat(0x2563eb), 0.12, 1.66, 0, 0.22, 0.12, 0.025);
        fireY = 1.45;
        break;
      }

      case "university": {
        addPart(g, unitBox, mat(0xdbe2ea, 0.85), 0, 0.05, 0, 0.98, 0.10, 0.98);
        addPart(g, unitBox, texMat("brickApartment", 0xe8c5b0, 0.8), 0, 0.50, -0.06, 0.90, 0.82, 0.74);
        addPart(g, unitBox, texMat("stoneMasonry", 0xf8fafc, 0.76), 0, 0.95, -0.06, 0.94, 0.10, 0.78);
        for (const ox of [-0.28, 0, 0.28]) {
          addPart(g, unitCyl, mat(0xf8fafc), ox, 0.48, 0.36, 0.075, 0.76, 0.075);
        }
        // Central clock & observatory dome
        addPart(g, unitBox, mat(0xf8fafc, 0.75), 0, 1.24, -0.06, 0.36, 0.50, 0.36);
        addPart(g, unitSphere, mat(0x0f766e, 0.45, 0.25), 0, 1.54, -0.06, 0.38, 0.32, 0.38);
        addPart(g, unitCyl, warmWindowMat, 0, 1.24, 0.125, 0.14, 0.02, 0.14, Math.PI / 2, 0, 0);
        fireY = 1.65;
        break;
      }

      case "lab": {
        addPart(g, unitBox, texMat("concretePlaza", 0xe2e8f0, 0.78), 0, 0.05, 0, 0.96, 0.10, 0.96);
        addPart(g, unitBox, texMat("futureFacade", 0xffffff, 0.38, 0.25), 0, 0.58, -0.04, 0.84, 0.96, 0.76);
        addPart(g, unitSphere, mat(0xe2e8f0, 0.3, 0.35), -0.18, 1.18, -0.08, 0.44, 0.36, 0.44);
        addPart(g, unitBox, litWindowMat, -0.18, 1.24, 0.08, 0.18, 0.18, 0.16);
        // Satellite dish
        addPart(g, unitCyl, mat(0x94a3b8, 0.4, 0.5), 0.24, 1.18, 0.12, 0.05, 0.26, 0.05);
        const dish = addPart(g, unitCone, mat(0xf8fafc, 0.3, 0.4), 0.24, 1.34, 0.12, 0.28, 0.12, 0.28, 0.5, 0, 0);
        dish.userData.spinAxis = "y";
        spinners.push(dish);
        addPart(g, unitBox, futureGlowMat, 0, 1.08, -0.04, 0.86, 0.035, 0.78);
        fireY = 1.45;
        break;
      }

      case "theater": {
        addPart(g, unitBox, mat(0x475569, 0.85), 0, 0.04, 0, 0.96, 0.08, 0.96);
        addPart(g, unitBox, mat(0x7f1d1d, 0.75), 0, 0.48, -0.04, 0.88, 0.82, 0.76);
        addPart(g, unitBox, mat(0xf59e0b, 0.4, 0.35), 0, 0.92, -0.04, 0.92, 0.08, 0.80);
        // Illuminated marquee canopy
        addPart(g, unitBox, mat(0x1e293b, 0.5), 0, 0.38, 0.40, 0.64, 0.14, 0.18);
        addPart(g, unitBox, lampGlowMat, 0, 0.38, 0.495, 0.56, 0.08, 0.02);
        addPart(g, unitBox, mat(0xdc2626, 0.7), 0, 0.09, 0.42, 0.28, 0.02, 0.22); // red carpet
        addPart(g, unitSphere, mat(0x991b1b, 0.65), 0, 1.04, -0.06, 0.54, 0.32, 0.50);
        fireY = 1.2;
        break;
      }

      case "mall": {
        addPart(g, unitBox, texMat("concretePlaza", 0xe2e8f0, 0.8), 0, 0.04, 0, 0.98, 0.08, 0.98);
        addPart(g, unitBox, texMat("suburbWall", 0xf8fafc, 0.55), 0, 0.44, 0, 0.92, 0.74, 0.86);
        // Glass skylight atrium roof
        addPart(g, unitCyl, litWindowMat, 0, 0.86, 0, 0.44, 0.78, 0.34, 0, 0, Math.PI / 2);
        addPart(g, unitBox, mat(0xec4899, 0.45, 0.1, 0xec4899, 0.35), 0, 0.78, 0.44, 0.64, 0.12, 0.04);
        addPart(g, unitBox, litWindowMat, 0, 0.26, 0.435, 0.58, 0.34, 0.02);
        addRoofAC(g, -0.30, 0.82, -0.26);
        addRoofAC(g, 0.30, 0.82, -0.26);
        fireY = 1.15;
        break;
      }

      case "stadium": {
        addPart(g, unitBox, texMat("concretePlaza", 0xcbd5e1, 0.85), 0, 0.04, 0, 1.12, 0.08, 1.12);
        // Outer bowl & inner emerald pitch
        addPart(g, unitCyl, mat(0xe2e8f0, 0.6, 0.15), 0, 0.26, 0, 1.06, 0.38, 0.92);
        addPart(g, unitCyl, mat(0x16a34a, 0.88), 0, 0.22, 0, 0.76, 0.34, 0.62);
        addPart(g, unitBox, mat(0xffffff, 0.8), 0, 0.40, 0, 0.02, 0.01, 0.54);
        // Glowing upper rim + 4 floodlight pylons
        addPart(g, unitTorus, mat(0x38bdf8, 0.3, 0.3, 0x38bdf8, 0.5), 0, 0.48, 0, 1.48, 1.28, 0.8, Math.PI / 2, 0, 0);
        for (const [fx, fz] of [[-0.44, -0.38], [0.44, -0.38], [-0.44, 0.38], [0.44, 0.38]]) {
          addPart(g, unitCyl, mat(0x475569, 0.5, 0.5), fx, 0.58, fz, 0.04, 0.64, 0.04);
          addPart(g, unitBox, lampGlowMat, fx, 0.92, fz, 0.14, 0.07, 0.08);
        }
        fireY = 1.0;
        break;
      }

      case "airport": {
        addPart(g, unitBox, mat(0x334155, 0.88), 0, 0.04, 0, 1.14, 0.08, 1.14);
        // Runway strip with dashed centerline & strobes
        addPart(g, unitBox, mat(0x1e293b, 0.85), 0, 0.085, 0.26, 1.10, 0.02, 0.42);
        for (const rx of [-0.36, -0.12, 0.12, 0.36]) {
          addPart(g, unitBox, mat(0xf8fafc, 0.8), rx, 0.10, 0.26, 0.12, 0.01, 0.04);
        }
        addPart(g, unitSphere, runwayStrobeMat, -0.50, 0.12, 0.26, 0.06, 0.06, 0.06);
        addPart(g, unitSphere, runwayStrobeMat, 0.50, 0.12, 0.26, 0.06, 0.06, 0.06);
        // Terminal building + curved roof
        addPart(g, unitBox, mat(0xf1f5f9, 0.5), -0.14, 0.28, -0.28, 0.66, 0.38, 0.34);
        addPart(g, unitBox, litWindowMat, -0.14, 0.28, -0.105, 0.56, 0.22, 0.02);
        // Air Traffic Control Tower
        addPart(g, unitCyl, mat(0xe2e8f0, 0.55), 0.34, 0.58, -0.26, 0.16, 1.00, 0.16);
        addPart(g, unitCyl, litWindowMat, 0.34, 1.12, -0.26, 0.28, 0.18, 0.28);
        addPart(g, unitCyl, mat(0x475569, 0.5), 0.34, 1.24, -0.26, 0.30, 0.06, 0.30);
        const aBeacon = new THREE.Mesh(unitSphere, beaconMat);
        aBeacon.position.set(0.34, 1.34, -0.26);
        aBeacon.scale.setScalar(0.07);
        g.add(aBeacon);
        fireY = 1.3;
        break;
      }

      case "fusion": {
        addPart(g, unitBox, texMat("concretePlaza", 0xcbd5e1, 0.72), 0, 0.06, 0, 0.98, 0.12, 0.98);
        addPart(g, unitCyl, texMat("futureFacade", 0xffffff, 0.32, 0.38), 0, 0.42, 0, 0.86, 0.64, 0.86);
        // Glowing Tokamak Plasma Ring + Containment Fins
        const plasma = addPart(g, unitTorus, futureGlowMat, 0, 0.94, 0, 1.05, 1.05, 1.05, Math.PI / 2, 0, 0);
        plasma.userData.spinAxis = "z";
        spinners.push(plasma);
        for (let i = 0; i < 4; i++) {
          const a = (i / 4) * Math.PI * 2;
          addPart(g, unitBox, mat(0xe2e8f0, 0.35, 0.45), Math.cos(a) * 0.36, 0.94, Math.sin(a) * 0.36, 0.10, 0.44, 0.16, 0, -a, 0);
        }
        addPart(g, unitSphere, powerCoreMat, 0, 0.96, 0, 0.30, 0.30, 0.30);
        fireY = 1.4;
        break;
      }

      case "arcology": {
        // Future Arcology Mega-Tower (tapered white & teal sky-gardens)
        const h = 4.2 + (b.id % 2) * 0.6;
        addPart(g, unitBox, texMat("concretePlaza", 0xe2e8f0, 0.65), 0, 0.08, 0, 1.06, 0.16, 1.06);
        addPart(g, unitBox, texMat("futureFacade", 0xffffff, 0.28, 0.32), 0, h * 0.26, 0, 0.92, h * 0.46, 0.92);
        addPart(g, unitBox, mat(0x22c55e, 0.8), 0, h * 0.50, 0, 0.96, 0.10, 0.96); // mid sky-garden terrace
        addPart(g, unitBox, texMat("futureFacade", 0xf8fafc, 0.26, 0.35), 0, h * 0.72, 0, 0.72, h * 0.42, 0.72);
        addPart(g, unitBox, futureGlowMat, 0, h * 0.94, 0, 0.76, 0.06, 0.76);
        addPart(g, unitCone, mat(0xe2e8f0, 0.25, 0.55), 0, h + 0.42, 0, 0.38, 0.86, 0.38);
        const spireLight = new THREE.Mesh(unitSphere, futureGlowMat);
        spireLight.position.set(0, h + 0.88, 0);
        spireLight.scale.setScalar(0.11);
        g.add(spireLight);
        fireY = h + 0.3;
        break;
      }

      case "spaceport": {
        // Future Orbital Spaceport (launch pad, gantry tower, docked booster)
        addPart(g, unitBox, mat(0x334155, 0.8), 0, 0.06, 0, 1.16, 0.12, 1.16);
        addPart(g, unitCyl, mat(0x475569, 0.7), 0, 0.14, 0, 0.92, 0.08, 0.92);
        addPart(g, unitTorus, futureGlowMat, 0, 0.20, 0, 1.35, 1.35, 0.6, Math.PI / 2, 0, 0);
        // Red/white umbilical gantry tower
        addPart(g, unitBox, mat(0xdc2626, 0.55, 0.35), -0.34, 1.12, -0.18, 0.18, 2.04, 0.18);
        addPart(g, unitBox, mat(0xe2e8f0, 0.4, 0.5), -0.14, 1.48, -0.10, 0.34, 0.07, 0.08);
        // Ready orbital rocket on pad
        addPart(g, unitCyl, mat(0xf8fafc, 0.28, 0.35), 0.08, 1.02, 0.06, 0.22, 1.62, 0.22);
        addPart(g, unitCone, mat(0x0f172a, 0.3, 0.4), 0.08, 1.98, 0.06, 0.22, 0.36, 0.22);
        for (const ox of [-0.14, 0.14]) {
          addPart(g, unitCyl, mat(0xf97316, 0.45), 0.08 + ox, 0.72, 0.06, 0.10, 0.96, 0.10);
        }
        const spBeacon = new THREE.Mesh(unitSphere, beaconMat);
        spBeacon.position.set(-0.34, 2.20, -0.18);
        spBeacon.scale.setScalar(0.08);
        g.add(spBeacon);
        fireY = 2.0;
        break;
      }

      case "oil_rig": {
        addPart(g, unitBox, mat(0x3f434a, 0.92), 0, 0.04, 0, 0.96, 0.08, 0.96);
        addPart(g, unitCyl, mat(0x475569, 0.55, 0.35), -0.26, 0.34, -0.20, 0.34, 0.52, 0.34);
        addPart(g, unitCyl, mat(0xf59e0b, 0.5), -0.26, 0.44, -0.20, 0.35, 0.08, 0.35);
        addPart(g, unitCyl, mat(0x334155, 0.5, 0.4), -0.26, 0.61, -0.20, 0.28, 0.04, 0.28);
        addPart(g, unitBox, mat(0x64748b, 0.4, 0.5), -0.05, 0.14, 0.04, 0.44, 0.05, 0.05);
        addPart(g, unitCyl, mat(0x1e293b, 0.5, 0.5), 0.16, 0.20, 0.24, 0.11, 0.32, 0.11);
        addPart(g, unitBox, mat(0x334155, 0.5, 0.5), 0.16, 0.48, -0.02, 0.09, 0.80, 0.14);
        addPart(g, unitBox, mat(0x1e293b, 0.5, 0.5), 0.16, 0.24, -0.26, 0.26, 0.34, 0.22);
        pumpBeam = new THREE.Group();
        pumpBeam.position.set(0.16, 0.86, -0.02);
        addPart(pumpBeam, unitBox, mat(0xf59e0b, 0.45, 0.35), 0, 0, 0, 0.10, 0.10, 0.70);
        addPart(pumpBeam, unitBox, mat(0x1e293b, 0.4, 0.5), 0, -0.05, 0.33, 0.15, 0.30, 0.12);
        addPart(pumpBeam, unitBox, mat(0x64748b, 0.4, 0.5), 0, -0.06, -0.31, 0.19, 0.16, 0.12);
        g.add(pumpBeam);
        fireY = 1.05;
        break;
      }

      case "gas_station": {
        addPart(g, unitBox, mat(0x475569, 0.88), 0, 0.04, 0, 0.96, 0.08, 0.96);
        addPart(g, unitBox, mat(0xf8fafc, 0.72), 0, 0.28, -0.28, 0.82, 0.40, 0.34);
        addPart(g, unitBox, mat(0xdc2626, 0.6), 0, 0.50, -0.28, 0.86, 0.08, 0.38);
        addPart(g, unitBox, litWindowMat, 0, 0.26, -0.105, 0.52, 0.19, 0.02);
        addRoofAC(g, -0.24, 0.54, -0.28);
        for (const ox of [-0.30, 0.30]) {
          addPart(g, unitCyl, mat(0xe2e8f0, 0.4, 0.3), ox, 0.34, 0.18, 0.07, 0.56, 0.07);
        }
        addPart(g, unitBox, mat(0xf8fafc, 0.55), 0, 0.65, 0.18, 0.86, 0.10, 0.46);
        addPart(g, unitBox, mat(0xdc2626, 0.5), 0, 0.70, 0.18, 0.88, 0.05, 0.48);
        addPart(g, unitBox, lampGlowMat, 0, 0.595, 0.18, 0.66, 0.02, 0.26);
        for (const ox of [-0.15, 0.15]) {
          addPart(g, unitBox, mat(0xdc2626, 0.5), ox, 0.22, 0.18, 0.11, 0.24, 0.11);
          addPart(g, unitBox, warmWindowMat, ox, 0.26, 0.238, 0.07, 0.07, 0.01);
        }
        addPart(g, unitCyl, mat(0x94a3b8, 0.4, 0.5), 0.40, 0.44, 0.40, 0.04, 0.80, 0.04);
        addPart(g, unitBox, mat(0xef4444, 0.4, 0, 0xef4444, 0.35), 0.40, 0.78, 0.40, 0.20, 0.26, 0.06);
        fireY = 0.95;
        break;
      }

      case "dock": {
        addPart(g, unitBox, texMat("timberPlank", 0xc99c6b, 0.88), 0, 0.06, 0.36, 0.68, 0.09, 1.38);
        for (const [ox, oz] of [[-0.28, 0.32], [0.28, 0.32], [-0.28, 0.94], [0.28, 0.94]]) {
          addPart(g, unitCyl, mat(0x5c3a1a), ox, -0.14, oz, 0.08, 0.50, 0.08);
          addPart(g, unitCyl, mat(0x334155), ox, 0.14, oz, 0.06, 0.08, 0.06);
        }
        addPart(g, unitBox, texMat("timberPlank", 0xdcb486, 0.85), 0, 0.29, -0.18, 0.72, 0.46, 0.54);
        addPart(g, unitCone, mat(0x1d4ed8, 0.75), 0, 0.68, -0.18, 0.84, 0.34, 0.66, 0, Math.PI / 4, 0);
        addPart(g, unitBox, warmWindowMat, 0.16, 0.30, 0.095, 0.16, 0.16, 0.02);
        addPart(g, unitBox, mat(0x92400e), -0.22, 0.19, 0.28, 0.18, 0.16, 0.18);
        addPart(g, unitCyl, mat(0x475569), 0.26, 0.34, 0.90, 0.04, 0.48, 0.04);
        addPart(g, unitSphere, lampGlowMat, 0.26, 0.60, 0.90, 0.12, 0.12, 0.12);
        fireY = 0.9;
        break;
      }

      case "city_hall": {
        addPart(g, unitBox, mat(0xdbe2ea), 0, 0.05, 0, 0.98, 0.10, 0.98);
        addPart(g, unitBox, mat(0xe2e8f0), 0, 0.13, 0.02, 0.90, 0.08, 0.88);
        addPart(g, unitBox, texMat("stoneMasonry", 0xf8fafc, 0.78), 0, 0.50, -0.05, 0.84, 0.68, 0.70);
        for (const ox of [-0.30, -0.10, 0.10, 0.30]) {
          addPart(g, unitCyl, mat(0xffffff), ox, 0.48, 0.34, 0.075, 0.66, 0.075);
        }
        addPart(g, unitBox, mat(0xcbd5e1), 0, 0.85, 0.02, 0.90, 0.08, 0.84);
        addPart(g, unitCone, mat(0xe2e8f0), 0, 0.98, 0.24, 0.78, 0.20, 0.22, 0, Math.PI / 4, 0);
        addPart(g, unitSphere, mat(0x15803d, 0.52, 0.15), 0, 0.98, -0.04, 0.48, 0.42, 0.48);
        addPart(g, unitCyl, mat(0xfacc15, 0.3, 0.6), 0, 1.44, -0.04, 0.028, 0.44, 0.028);
        addPart(g, unitBox, mat(0x22c55e), 0.14, 1.58, -0.04, 0.26, 0.14, 0.025);
        fireY = 1.45;
        break;
      }

      case "hospital": {
        addPart(g, unitBox, mat(0xe2e8f0), 0, 0.04, 0, 0.96, 0.08, 0.96);
        addPart(g, unitBox, mat(0xf8fafc, 0.68), 0, 0.62, -0.04, 0.86, 1.12, 0.74);
        addPart(g, unitBox, mat(0xdc2626), 0, 1.20, -0.04, 0.90, 0.06, 0.78);
        addPart(g, unitBox, mat(0xe2e8f0), 0, 0.28, 0.39, 0.50, 0.06, 0.22);
        addPart(g, unitCyl, mat(0x475569, 0.8), 0, 1.24, -0.04, 0.56, 0.04, 0.56);
        addPart(g, unitBox, mat(0xdc2626, 0.5), 0, 1.27, -0.04, 0.38, 0.04, 0.12);
        addPart(g, unitBox, mat(0xdc2626, 0.5), 0, 1.27, -0.04, 0.12, 0.04, 0.38);
        addPart(g, unitBox, mat(0xdc2626, 0.5), 0, 0.86, 0.34, 0.28, 0.09, 0.04);
        addPart(g, unitBox, mat(0xdc2626, 0.5), 0, 0.86, 0.34, 0.09, 0.28, 0.04);
        for (const wy of [0.54, 0.88]) {
          addPart(g, unitBox, litWindowMat, -0.28, wy, 0.335, 0.16, 0.16, 0.02);
          addPart(g, unitBox, litWindowMat, 0.28, wy, 0.335, 0.16, 0.16, 0.02);
        }
        fireY = 1.4;
        break;
      }

      case "police": {
        addPart(g, unitBox, mat(0xcbd5e1), 0, 0.04, 0, 0.94, 0.08, 0.94);
        addPart(g, unitBox, mat(0x1e3a8a, 0.7), 0, 0.48, 0, 0.84, 0.88, 0.78);
        addPart(g, unitBox, mat(0x2563eb, 0.6), 0, 0.95, 0, 0.88, 0.08, 0.82);
        addPart(g, unitBox, mat(0xf8fafc), 0, 0.54, 0.395, 0.82, 0.14, 0.03);
        addPart(g, unitBox, litWindowMat, -0.26, 0.74, 0.395, 0.18, 0.14, 0.02);
        addPart(g, unitBox, litWindowMat, 0.26, 0.74, 0.395, 0.18, 0.14, 0.02);
        addRoofAC(g, -0.24, 0.99, -0.18);
        const rLight = new THREE.Mesh(unitBox, sirenRedMat);
        rLight.position.set(-0.1, 1.04, 0.12);
        rLight.scale.set(0.14, 0.09, 0.11);
        const bLight = new THREE.Mesh(unitBox, sirenBlueMat);
        bLight.position.set(0.1, 1.04, 0.12);
        bLight.scale.set(0.14, 0.09, 0.11);
        g.add(rLight, bLight);
        fireY = 1.2;
        break;
      }

      case "fire_station": {
        addPart(g, unitBox, mat(0xcbd5e1), 0, 0.04, 0, 0.96, 0.08, 0.96);
        addPart(g, unitBox, texMat("brickApartment", 0xdc4a3c, 0.78), 0, 0.44, 0, 0.86, 0.80, 0.78);
        addPart(g, unitBox, mat(0xf8fafc), 0, 0.86, 0, 0.90, 0.06, 0.82);
        for (const ox of [-0.26, 0.02]) {
          addPart(g, unitBox, mat(0xf1f5f9), ox, 0.24, 0.395, 0.22, 0.38, 0.03);
        }
        addPart(g, unitBox, mat(0x991b1b), 0.29, 0.74, -0.16, 0.28, 1.44, 0.28);
        addPart(g, unitBox, mat(0xfacc15, 0.4), 0.29, 1.49, -0.16, 0.33, 0.08, 0.33);
        fireY = 1.5;
        break;
      }

      case "school": {
        addPart(g, unitBox, mat(0xd6d3d1), 0, 0.04, 0, 0.96, 0.08, 0.96);
        addPart(g, unitBox, texMat("brickApartment", 0xf2b574, 0.8), 0, 0.42, 0, 0.88, 0.74, 0.72);
        addPart(g, unitCone, texMat("roofShingle", 0xa14924, 0.84), 0, 1.00, 0, 0.96, 0.44, 0.82, 0, Math.PI / 4, 0);
        addPart(g, unitBox, mat(0xfef3c7), 0, 1.22, 0, 0.24, 0.28, 0.24);
        addPart(g, unitCone, mat(0x78350f), 0, 1.46, 0, 0.30, 0.22, 0.30, 0, Math.PI / 4, 0);
        fireY = 1.4;
        break;
      }

      case "factory": {
        addPart(g, unitBox, mat(0x475569, 0.9), 0, 0.04, 0, 0.96, 0.08, 0.96);
        addPart(g, unitBox, texMat("brickApartment", 0x94a3b8, 0.86), 0, 0.40, 0, 0.90, 0.70, 0.82);
        for (const ox of [-0.26, 0.0, 0.26]) {
          addPart(g, unitBox, mat(0x475569, 0.85), ox, 0.80, 0.04, 0.20, 0.14, 0.72, 0, 0, 0.28);
        }
        addPart(g, unitBox, mat(0x1e293b), -0.18, 0.22, 0.415, 0.34, 0.32, 0.02);
        addSmokeStack(g, smokePuffs, 0.24, -0.24, 1.15, b.id);
        addSmokeStack(g, smokePuffs, -0.24, -0.24, 1.15, b.id + 5);
        fireY = 1.25;
        break;
      }

      case "power": {
        addPart(g, unitBox, mat(0x475569, 0.78), 0, 0.24, 0, 0.88, 0.48, 0.88);
        addPart(g, unitCone, mat(0x94a3b8, 0.45, 0.6), 0, 1.24, 0, 0.46, 1.66, 0.46);
        addPart(g, unitBox, mat(0xcbd5e1, 0.4, 0.6), 0, 1.50, 0, 0.84, 0.06, 0.08);
        addPart(g, unitBox, mat(0xcbd5e1, 0.4, 0.6), 0, 1.16, 0, 0.66, 0.06, 0.08);
        const orb = new THREE.Mesh(unitSphere, powerCoreMat);
        orb.position.set(0, 2.12, 0);
        orb.scale.setScalar(0.24);
        g.add(orb);
        fireY = 1.9;
        break;
      }

      case "office": {
        const h = 2.75 + (b.id % 3) * 0.65;
        addPart(g, unitBox, mat(0x334155, 0.5, 0.3), 0, 0.24, 0, 0.90, 0.48, 0.90);
        addPart(g, unitBox, texMat("glassSkyscraper", 0xffffff, 0.22, 0.48), 0, h / 2 + 0.18, 0, 0.80, h - 0.12, 0.80);
        for (const [cx, cz] of [[-0.39, -0.39], [0.39, -0.39], [-0.39, 0.39], [0.39, 0.39]]) {
          addPart(g, unitBox, mat(0x94a3b8, 0.4, 0.5), cx, h / 2 + 0.18, cz, 0.055, h - 0.08, 0.055);
        }
        addPart(g, unitBox, mat(0x475569, 0.5), 0, h + 0.22, 0, 0.56, 0.22, 0.56);
        addRoofAC(g, -0.14, h + 0.33, 0.12);
        addPart(g, unitCyl, mat(0xe2e8f0, 0.3, 0.7), 0.10, h + 0.62, -0.06, 0.035, 0.68, 0.035);
        const beacon = new THREE.Mesh(unitSphere, beaconMat);
        beacon.position.set(0.10, h + 0.98, -0.06);
        beacon.scale.setScalar(0.08);
        g.add(beacon);
        fireY = h + 0.2;
        break;
      }

      case "park": {
        addPart(g, unitBox, mat(0x4ade80, 0.9), 0, 0.04, 0, 0.96, 0.08, 0.96);
        addPart(g, unitBox, mat(0xe2e8f0, 0.9), 0, 0.07, 0, 0.20, 0.04, 0.94);
        addPart(g, unitBox, mat(0xe2e8f0, 0.9), 0, 0.07, 0, 0.94, 0.04, 0.20);
        addPart(g, unitCyl, mat(0xcbd5e1), 0, 0.14, 0, 0.40, 0.12, 0.40);
        addPart(g, unitCyl, mat(0x38bdf8, 0.2), 0, 0.20, 0, 0.32, 0.05, 0.32);
        addPart(g, unitSphere, mat(0xbae6fd, 0.2), 0, 0.34, 0, 0.12, 0.16, 0.12);
        for (const [ox, oz] of [[-0.33, -0.33], [0.33, -0.33], [-0.33, 0.33], [0.33, 0.33]]) {
          addPart(g, unitCyl, mat(0x78350f), ox, 0.18, oz, 0.05, 0.22, 0.05);
          addPart(g, unitSphere, mat(0x16a34a), ox, 0.36, oz, 0.22, 0.24, 0.22);
        }
        fireY = 0.65;
        break;
      }

      case "market": {
        addPart(g, unitBox, texMat("roadCobble", 0xffffff, 0.88), 0, 0.04, 0, 0.96, 0.08, 0.96);
        const stallColors = [0xdc2626, 0x2563eb, 0x16a34a];
        for (let k = 0; k < 2; k++) {
          const ox = k === 0 ? -0.24 : 0.24;
          addPart(g, unitBox, texMat("timberPlank", 0xd6b084, 0.86), ox, 0.22, 0, 0.32, 0.26, 0.72);
          addPart(g, unitBox, mat(stallColors[(b.id + k) % 3]), ox, 0.45, 0, 0.38, 0.08, 0.78);
          addPart(g, unitBox, mat(0xfef3c7), ox, 0.47, 0, 0.18, 0.07, 0.79);
        }
        addPart(g, unitCyl, mat(0x475569), 0, 0.34, -0.34, 0.035, 0.56, 0.035);
        addPart(g, unitSphere, b.arch === "modern" ? lampGlowMat : mat(0xc58747), 0, 0.64, -0.34, 0.10, 0.10, 0.10);
        fireY = 0.85;
        break;
      }

      default: {
        // Residential Homes (Lvl 1 Hut -> Lvl 2 Suburban House -> Lvl 3 Brick Apt -> Lvl 4 Glass High-Rise)
        const lvl = b.lvl || 1;
        if (lvl === 1 && b.arch === "framed") {
          fireY = buildPeriodHall(g, b, { width: .74, height: .46, roof: 0xa8906e, detail: "bench" });
        } else if (lvl === 1) {
          addPart(g, unitBox, mat(0x785233, 0.92), 0, 0.04, 0.04, 0.74, 0.08, 0.74);
          addPart(g, unitBox, texMat("timberPlank", 0xffffff, 0.88), 0, 0.28, 0, 0.66, 0.44, 0.62);
          addPart(g, unitCone, texMat("thatchRoof", 0xffffff, 0.9), 0, 0.69, 0, 0.82, 0.40, 0.78, 0, Math.PI / 4, 0);
          addPart(g, unitBox, warmWindowMat, 0.14, 0.28, 0.315, 0.14, 0.14, 0.02);
          addPart(g, unitBox, mat(0x451a03), -0.14, 0.19, 0.315, 0.13, 0.26, 0.02);
          fireY = 0.95;
        } else if (lvl === 2) {
          const roofHex = HOUSE_ROOFS[variant];
          const wallHex = SUBURB_WALLS[variant];
          addPart(g, unitBox, mat(0x94a3b8, 0.9), 0, 0.05, 0, 0.84, 0.10, 0.78);
          addPart(g, unitBox, texMat("stoneMasonry", wallHex, 0.84), 0, 0.38, 0, 0.78, 0.58, 0.72);
          addPart(g, unitCone, texMat("roofShingle", roofHex, 0.76), 0, 0.88, 0, 0.94, 0.44, 0.88, 0, Math.PI / 4, 0);
          addPart(g, unitBox, mat(0x9a3412), 0.24, 0.88, -0.16, 0.12, 0.36, 0.12);
          addPart(g, unitBox, mat(0x78350f), 0, 0.22, 0.365, 0.14, 0.28, 0.02);
          addPart(g, unitBox, mat(0x16a34a, 0.9), -0.26, 0.10, 0.42, 0.22, 0.12, 0.10);
          fireY = 1.1;
        } else if (lvl === 3) {
          const trimHex = [0x6d28d9, 0x0f766e, 0xb45309, 0x1d4ed8, 0xbe123c, 0x334155][variant];
          const h = 1.56 + (b.id % 2) * 0.32;
          addPart(g, unitBox, texMat("brickApartment", 0xffffff, 0.78), 0, h / 2, 0, 0.82, h, 0.78);
          addPart(g, unitBox, mat(trimHex, 0.7), 0, h + 0.05, 0, 0.88, 0.10, 0.84);
          addPart(g, unitBox, mat(trimHex), 0, 0.30, 0.43, 0.56, 0.06, 0.12);
          addPart(g, unitBox, litWindowMat, 0, 0.16, 0.395, 0.44, 0.24, 0.02);
          addRoofAC(g, -0.20, h + 0.10, 0.14);
          fireY = h + 0.15;
        } else {
          const h = 2.55 + (b.id % 3) * 0.55;
          addPart(g, unitBox, mat(0x64748b, 0.6), 0, 0.22, 0, 0.90, 0.44, 0.90);
          addPart(g, unitBox, texMat("glassSkyscraper", 0xdbeafe, 0.26, 0.42), 0, h / 2 + 0.16, 0, 0.80, h - 0.10, 0.80);
          for (const [cx, cz] of [[-0.39, -0.39], [0.39, -0.39], [-0.39, 0.39], [0.39, 0.39]]) {
            addPart(g, unitBox, mat(0xe2e8f0, 0.5), cx, h / 2 + 0.16, cz, 0.055, h - 0.08, 0.055);
          }
          addPart(g, unitBox, mat(0x475569, 0.55), 0, h + 0.20, 0, 0.58, 0.18, 0.58);
          addRoofAC(g, 0.15, h + 0.29, 0.12);
          addRoofAC(g, -0.15, h + 0.29, -0.10);
          fireY = h + 0.25;
        }
      }
    }

    // Active building fire flame overlay
    const fireGroup = new THREE.Group();
    const f1 = new THREE.Mesh(unitCone, fireOuterMat);
    f1.scale.set(0.55, 0.95, 0.55);
    f1.position.y = 0.45;
    const f2 = new THREE.Mesh(unitCone, fireInnerMat);
    f2.scale.set(0.32, 0.62, 0.32);
    f2.position.y = 0.35;
    fireGroup.add(f1, f2);
    fireGroup.visible = false;
    fireGroup.position.y = fireY;
    g.add(fireGroup);

    return { group: g, smokePuffs, spinners, pumpBeam, campfireFlame, fireGroup, id: b.id };
  }

  function orientBuildingToRoad(b, bGroup, world, roadsByTile) {
    const w = world.width;
    const h = world.height;

    if (b.k === "dock") {
      const isOcean = (x, y) => {
        if (x < 0 || y < 0 || x >= w || y >= h) return false;
        return world.tiles[y * w + x].b <= 1;
      };
      if (isOcean(b.x, b.y + 1)) bGroup.rotation.y = 0;
      else if (isOcean(b.x + 1, b.y)) bGroup.rotation.y = Math.PI / 2;
      else if (isOcean(b.x, b.y - 1)) bGroup.rotation.y = Math.PI;
      else if (isOcean(b.x - 1, b.y)) bGroup.rotation.y = -Math.PI / 2;
      return;
    }

    if (b.y < h - 1 && roadsByTile.has((b.y + 1) * w + b.x)) bGroup.rotation.y = 0;
    else if (b.x < w - 1 && roadsByTile.has(b.y * w + (b.x + 1))) bGroup.rotation.y = Math.PI / 2;
    else if (b.y > 0 && roadsByTile.has((b.y - 1) * w + b.x)) bGroup.rotation.y = Math.PI;
    else if (b.x > 0 && roadsByTile.has(b.y * w + (b.x - 1))) bGroup.rotation.y = -Math.PI / 2;
  }

  const meshes = new Map();

  return {
    group,

    sync(buildingsList, world, roadsByTile, terrain, peekFog, waterY = 0.08) {
      if (!world) return;
      const seen = new Set();

      for (let i = 0; i < buildingsList.length; i++) {
        const b = buildingsList[i];
        const tile = world.tiles[b.y * world.width + b.x];
        const vis = Boolean(tile && (tile.d || peekFog));
        seen.add(b.id);

        const visiblePerimeter = [];
        if (b.fortification?.condition > 0 && !b.fire) {
          const usable = (tile, road) => tile?.i === b.i && ((tile.b >= 2 && tile.b <= 5) || road?.br);
          for (const segment of b.fortification.segments || []) {
            const from = segment.y * world.width + segment.x;
            const to = from + (segment.across ? world.width : 1);
            const firstRoad = roadsByTile.get(from);
            const secondRoad = roadsByTile.get(to);
            if (usable(world.tiles[from], firstRoad) && usable(world.tiles[to], secondRoad)) {
              visiblePerimeter.push({ ...segment, gate: Boolean(firstRoad && secondRoad), bridge: Boolean(firstRoad?.br || secondRoad?.br) });
            }
          }
        }
        const perimeter = visiblePerimeter.map(s => [s.x, s.y, s.across, s.gate, s.bridge].join(",")).join(";");
        const key = `${b.k}_${b.lvl}_${b.arch || ""}_${b.col || ""}_${Boolean(b.cropFence)}_${Boolean(b.fallow)}_${perimeter || ""}`;
        let entry = meshes.get(b.id);

        if (!entry || entry.key !== key) {
          if (entry) group.remove(entry.group);
          const built = createBuildingMesh({ ...b, visiblePerimeter }, terrain, waterY);
          built.key = key;
          group.add(built.group);
          meshes.set(b.id, built);
          entry = built;
        }

        entry.group.visible = vis;
        if (vis) {
          const gy = Math.max(waterY + 0.02, terrain.heightAt(b.x, b.y));
          entry.group.position.set(terrain.tileToWorldX(b.x), gy, terrain.tileToWorldZ(b.y));
          if (b.k !== "fortification" && b.k !== "livestock_pen") orientBuildingToRoad(b, entry.group, world, roadsByTile);
          entry.fireGroup.visible = Boolean(b.fire);
        }
      }

      for (const [id, entry] of meshes) {
        if (!seen.has(id)) {
          group.remove(entry.group);
          meshes.delete(id);
        }
      }
    },

    update(now, { blackout = false, paused = false } = {}) {
      litWindowMat.emissiveIntensity = blackout ? 0.02 : 0.45;
      litWindowMat.color.setHex(blackout ? 0x334155 : 0xbae6fd);
      powerCoreMat.color.setHex(blackout ? 0xef4444 : 0x38bdf8);
      powerCoreMat.emissive.setHex(blackout ? 0xdc2626 : 0x0ea5e9);
      futureGlowMat.emissiveIntensity = blackout ? 0.08 : 1.0 + Math.sin(now * 0.004) * 0.25;
      lampGlowMat.emissiveIntensity = blackout ? 0.0 : 1.0;
      lampGlowMat.color.setHex(blackout ? 0x475569 : 0xfef08a);

      const flash = Math.sin(now * 0.016) > 0;
      sirenRedMat.color.setHex(flash ? 0xff3b3b : 0x450a0a);
      sirenBlueMat.color.setHex(flash ? 0x0c2d5e : 0x38bdf8);

      const blink = !blackout && Math.sin(now * 0.004) > 0.2;
      beaconMat.color.setHex(blink ? 0xff2a2a : 0x450a0a);

      const strobe = !blackout && Math.sin(now * 0.01) > 0.35;
      runwayStrobeMat.color.setHex(strobe ? 0x7dd3fc : 0x0c4a6e);

      for (const entry of meshes.values()) {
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

        if (entry.campfireFlame) {
          const s = 0.85 + Math.sin(now * 0.018 + entry.id) * 0.22;
          entry.campfireFlame.scale.set(1, s, 1);
          entry.campfireFlame.rotation.y = now * 0.003;
        }

        if (entry.spinners.length && !paused) {
          for (let k = 0; k < entry.spinners.length; k++) {
            const sp = entry.spinners[k];
            if (blackout && !sp.userData.windPowered) continue;
            if (sp.userData.spinAxis === "z") sp.rotation.z = now * 0.0022;
            else sp.rotation.y = now * 0.0014;
          }
        }

        if (entry.fireGroup.visible) {
          const s = 0.85 + Math.sin(now * 0.02 + entry.group.position.x) * 0.22;
          entry.fireGroup.scale.set(1, s, 1);
          entry.fireGroup.rotation.y = now * 0.004;
        }
      }
    },

    clear() {
      for (const entry of meshes.values()) {
        group.remove(entry.group);
      }
      meshes.clear();
    },

    dispose() {
      this.clear();
      unitBox.dispose();
      unitCyl.dispose();
      unitCone.dispose();
      unitSphere.dispose();
      unitTorus.dispose();
      for (const m of matCache.values()) m.dispose();
      for (const m of texMatCache.values()) m.dispose();
      litWindowMat.dispose();
      warmWindowMat.dispose();
      powerCoreMat.dispose();
      futureGlowMat.dispose();
      lampGlowMat.dispose();
      sirenRedMat.dispose();
      sirenBlueMat.dispose();
      beaconMat.dispose();
      runwayStrobeMat.dispose();
      fireOuterMat.dispose();
      fireInnerMat.dispose();
      scene.remove(group);
    },
  };
}