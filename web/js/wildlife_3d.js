import { WATER_LEVEL } from "/js/terrain.js";

const animals = {
  deer: { color: 0x9d6741, size: 1, horn: 0xb7a387, hornHeight: 0.13, maturity: 440 },
  aurochs: { color: 0x54443a, accent: 0x302621, size: 1.39, horn: 0xe0c397, hornHeight: 0.13, maturity: 600 },
  cattle: { color: 0xb6845e, accent: 0x644630, size: 1.24, horn: 0xe9d1a4, hornHeight: 0.08, maturity: 500 },
  goat: { color: 0xdfd6c6, size: 0.77, horn: 0x50473e, hornHeight: 0.07, maturity: 330 },
  boar: { color: 0x614c44, size: 0.88, maturity: 400 },
  rabbit: { color: 0xab8060, size: 0.45, maturity: 125 },
  wolf: { color: 0x78818b, size: 0.96, canine: true, maturity: 560 },
  dog: { color: 0xb7824e, size: 0.82, canine: true, maturity: 440 },
  fox: { color: 0xd46e40, size: 0.66, canine: true, maturity: 310 },
  pheasant: { color: 0xc08349, accent: 0x415d48, size: 0.68, bird: true, maturity: 190 },
  hawk: { color: 0xb9a586, accent: 0x6d5150, size: 0.91, bird: true, maturity: 520 },
  lizard: { color: 0x718b4f, size: 0.55, reptile: true, maturity: 230 },
  tortoise: { color: 0x9b8850, size: 0.79, reptile: true, maturity: 1350 },
  herring: { color: 0x8ed7e2, accent: 0x528caa, size: 0.52, fish: true, maturity: 240 },
  cod: { color: 0xaeae88, accent: 0x676e56, size: 0.86, fish: true, maturity: 470 },
  bear: { color: 0x6c4837, accent: 0xa98159, size: 1.36, bear: true, maturity: 970 },
  wildcat: { color: 0xa5815a, accent: 0x644935, size: .56, feline: true, maturity: 295 },
  cat: { color: 0xc98b54, accent: 0xf0d4a1, size: .46, feline: true, maturity: 255 },
  junglefowl: { color: 0xa36037, accent: 0x385842, size: .56, fowl: true, maturity: 180 },
  chicken: { color: 0xd5b58b, accent: 0x8b5d45, size: .60, fowl: true, maturity: 145 },
  pollinators: { color: 0xe6b84e, accent: 0xf5dfa3, size: .76, insect: true },
  "pest insects": { color: 0x87aa66, accent: 0xc4ce82, size: .69, insect: true },
};

export function createWildlifeRenderer(THREE, scene, terrain) {
  const group = new THREE.Group();
  group.name = "islandsim-wildlife";
  scene.add(group);
  const box = new THREE.BoxGeometry(1, 1, 1);
  const body = new THREE.IcosahedronGeometry(0.5, 1);
  const batches = new Map();
  const templates = new Map();
  const root = new THREE.Object3D();
  const part = new THREE.Object3D();
  const matrix = new THREE.Matrix4();
  const headings = new Map();
  let previous = new Map();
  let current = [];

  function template(key) {
    const species = animals[key];
    const { color, accent } = species;
    const parts = [];
    function add(geometry, tint, x, y, z, sx, sy, sz, ry = 0) {
      const castShadow = !(species.fish || species.insect);
      const key = `${geometry.id}:${tint}:${castShadow}`;
      if (!batches.has(key)) {
        const material = new THREE.MeshStandardMaterial({ color: tint, roughness: 0.9, flatShading: true });
        batches.set(key, { geometry, material, castShadow, count: 0 });
      }
      part.position.set(x, y, z);
      part.scale.set(sx, sy, sz);
      part.rotation.set(0, ry, 0);
      part.updateMatrix();
      parts.push({ batch: batches.get(key), matrix: part.matrix.clone() });
    }

    if (species.insect) {
      for (const [x, y, z] of [[-.13,.28,.04],[.07,.37,.12],[.12,.23,-.14]]) {
        add(body, color, x, y, z, .045, .044, .065);
        add(body, accent, x, y+.02, z, .09, .012, .06);
      }
    } else if (species.fowl) {
      add(body, color, 0,.19,0,.19,.22,.31);
      add(body, accent, 0,.20,-.16,.12,.24,.17);
      add(body, color, 0,.31,.12,.10,.13,.12);
      add(body, 0xbc614f, 0,.38,.12,.035,.08,.07);
      add(body, 0xd6a858, 0,.29,.20,.05,.045,.09);
      for (const side of [-1,1]) {
        add(box, 0xa88957, side*.045,.063,.01,.023,.122,.023);
      }
    } else if (species.bear || species.feline) {
      const heavy = species.bear;
      const height = heavy ? .28 : .20;
      add(body, color, 0,height,0,heavy ? .29 : .17,heavy ? .29 : .16,heavy ? .51 : .39);
      add(body, color, 0,height+.063,.24,heavy ? .21 : .13,.16,.18);
      add(body, accent, 0,height+.02,.32,.102,.075,.12);
      add(body, color, 0,height,-.23,.05,.06,heavy ? .12 : .34);
      for (const side of [-1,1]) {
        add(body, color, side*.069,height+.15,.24,.058,heavy ? .075 : .11,.065);
        for (const end of [-1,1]) {
          add(box, color, side*.063,height*.48,end*.122,heavy ? .09 : .046,height,.063);
        }
      }
    } else if (species.fish) {
      add(body, color, 0, 0, 0, 0.20, 0.19, 0.55);
      add(body, accent, 0, 0, -0.27, 0.085, 0.24, 0.13);
      add(body, accent, 0, 0.11, -0.05, 0.055, 0.19, 0.13);
    } else if (species.bird) {
      add(body, color, 0, 0.18, 0, 0.16, 0.20, 0.37);
      add(body, accent, 0, 0.28, 0.16, 0.13, 0.13, 0.15);
      add(body, 0xe8bb64, 0, 0.26, 0.24, 0.055, 0.05, 0.12);
      add(body, accent, 0, 0.17, -0.21, 0.085, 0.06, 0.24);
      for (const side of [-1, 1]) {
        add(body, color, side * 0.18, 0.20, -0.03, 0.27, 0.055, 0.20, side * 0.24);
      }
    } else if (species.reptile) {
      const tortoise = key === "tortoise";
      add(body, color, 0, 0.12, 0, tortoise ? 0.28 : 0.17, tortoise ? 0.19 : 0.11, 0.33);
      add(body, 0x74845a, 0, 0.092, 0.20, 0.10, 0.10, 0.14);
      add(body, color, 0, 0.055, -0.20, 0.07, 0.07, tortoise ? 0.09 : 0.32);
      for (const side of [-1, 1]) {
        for (const end of [-1, 1]) {
          add(body, 0x687553, side * 0.12, 0.05, end * 0.09, 0.13, 0.08, 0.08);
        }
      }
    } else {
      const height = key === "boar" ? 0.19 : species.canine ? 0.22 : 0.26;
      add(body, color, 0, height, 0, 0.21, 0.20, 0.43);
      add(body, color, 0, height + (key === "boar" ? 0 : 0.11), 0.22, 0.15, 0.16, 0.18);
      for (const side of [-1, 1]) {
        for (const end of [-1, 1]) {
          add(box, color, side * 0.067, height / 2, end * 0.13, 0.045, height, 0.045);
        }
        if (species.horn) {
          add(box, species.horn, side * 0.05, height + 0.22, 0.21, 0.023, species.hornHeight, 0.025);
        }
        if (species.canine || key === "rabbit") {
          add(body, color, side * 0.048, height + 0.19, 0.21, 0.057, key === "rabbit" ? 0.22 : 0.11, 0.055);
        }
      }
      if (species.canine) {
        add(body, 0x5a5148, 0, 0.26, 0.32, 0.095, 0.075, 0.16);
        add(body, color, 0, 0.24, -0.26, 0.06, 0.08, 0.25);
      }
    }
    return parts;
  }

  function updateCapacity(batch, count) {
    if (batch.mesh && batch.mesh.instanceMatrix.count >= count) return;
    if (batch.mesh) {
      group.remove(batch.mesh);
      batch.mesh.dispose();
    }
    const capacity = Math.max(32, 2 ** Math.ceil(Math.log2(count)));
    const mesh = new THREE.InstancedMesh(batch.geometry, batch.material, capacity);
    mesh.instanceMatrix.setUsage(THREE.DynamicDrawUsage);
    mesh.frustumCulled = false;
    mesh.castShadow = batch.castShadow;
    batch.mesh = mesh;
    group.add(mesh);
  }

  function crossesFence(from, to, fence) {
    let enter = 0, exit = 1;
    for (const [start, end, low, high] of [
      [from.x, to.x, fence.minX, fence.maxX],
      [from.y, to.y, fence.minY, fence.maxY],
    ]) {
      if (start === end) {
        if (start < low || start > high) return false;
        continue;
      }
      const near = (low - start) / (end - start);
      const far = (high - start) / (end - start);
      enter = Math.max(enter, Math.min(near, far));
      exit = Math.min(exit, Math.max(near, far));
      if (enter > exit) return false;
    }
    return true;
  }

  return {
    onTick(next, buildings = []) {
      const fences = [];
      for (const building of buildings) {
        if (!(building.fortification?.condition > 0) || building.fire) continue;
        const edges = building.fortification.segments || [];
        const xs = edges.filter(edge => edge.across).map(edge => edge.x);
        const ys = edges.filter(edge => !edge.across).map(edge => edge.y);
        if (xs.length && ys.length) fences.push({
          minX: Math.min(...xs) - 0.5, maxX: Math.max(...xs) + 0.5,
          minY: Math.min(...ys) - 0.5, maxY: Math.max(...ys) + 0.5,
        });
      }
      previous = new Map(current.map(a => [a.id, a]));
      current = next.filter(a => Object.hasOwn(animals, a.species));
      const active = new Set(current.map(a => a.id));
      for (const id of headings.keys()) {
        if (!active.has(id)) headings.delete(id);
      }
      for (const batch of batches.values()) batch.count = 0;
      for (const a of current) {
        const from = previous.get(a.id);
        const species = animals[a.species];
        if (from && !a.ownerId && !species.fish && !species.insect &&
            (a.behavior === "Driven outside the fence" || fences.some(fence => crossesFence(from, a, fence)))) {
          previous.delete(a.id);
        }
        if (!templates.has(a.species)) templates.set(a.species, template(a.species));
        for (const { batch } of templates.get(a.species)) batch.count++;
      }
      for (const batch of batches.values()) {
        if (batch.count > 0) updateCapacity(batch, batch.count);
        if (batch.mesh) batch.mesh.count = batch.count;
      }
    },
    update(interp) {
      for (const batch of batches.values()) batch.cursor = 0;
      for (const animal of current) {
        const species = animals[animal.species];
        const growth = species.insect || animal.ageDays === undefined ? 1 : Math.min(1, 0.52 + 0.48 * animal.ageDays / species.maturity);
        const prev = previous.get(animal.id) || animal;
        const dx = animal.x - prev.x;
        const dy = animal.y - prev.y;
        const x = prev.x + dx * interp;
        const y = prev.y + dy * interp;
        if (dx || dy) headings.set(animal.id, Math.atan2(dx, dy));
        const hover = species.bird && (dx || dy) ? 0.2 + 0.55 * Math.sin(Math.PI * interp) : 0;
        const land = terrain.heightAt(x, y);
        let height = species.fish ? WATER_LEVEL + 0.024 : land + hover;
        if (species.insect) height += .05 * Math.sin(performance.now()/470+animal.id);
        if ((species.bird || species.fowl) && animal.behavior === "Flying to another habitat") {
          height = Math.max(land, WATER_LEVEL) + 0.9;
        }
        root.scale.setScalar(species.size * growth);
        root.position.set(terrain.tileToWorldX(x), height, terrain.tileToWorldZ(y));
        root.rotation.y = headings.get(animal.id) || 0;
        root.updateMatrix();
        for (const { batch, matrix: local } of templates.get(animal.species)) {
          matrix.multiplyMatrices(root.matrix, local);
          batch.mesh.setMatrixAt(batch.cursor++, matrix);
        }
      }
      for (const { mesh, count } of batches.values()) {
        if (count) mesh.instanceMatrix.needsUpdate = true;
      }
    },
    clear() {
      for (const { mesh } of batches.values()) {
        if (mesh) mesh.count = 0;
      }
      headings.clear();
      previous.clear();
      current = [];
    },
  };
}
