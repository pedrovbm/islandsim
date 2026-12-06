package world

import (
	"math"
	"math/rand"
	"sort"
)

type Biome uint8

const (
	BiomeDeepWater Biome = iota
	BiomeShallowWater
	BiomeSand
	BiomePlains
	BiomeForest
	BiomeHills
	BiomeMountain
)

type Tile struct {
	X          int     `json:"x"`
	Y          int     `json:"y"`
	Biome      Biome   `json:"b"`
	Elevation  float64 `json:"e"`
	IslandID   int     `json:"i"`
	Discovered bool    `json:"d"`

	Food  float64 `json:"f"`
	Wood  float64 `json:"w"`
	Stone float64 `json:"s"`
	Ore   float64 `json:"o"`

	MaxFood  float64 `json:"-"`
	MaxWood  float64 `json:"-"`
	MaxStone float64 `json:"-"`
	MaxOre   float64 `json:"-"`
}

type Totals struct {
	LandTiles   int     `json:"landTiles"`
	IslandCount int     `json:"islandCount"`
	Food        float64 `json:"food"`
	Wood        float64 `json:"wood"`
	Stone       float64 `json:"stone"`
	Ore         float64 `json:"ore"`
}

type World struct {
	Seed   int64  `json:"seed"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Tiles  []Tile `json:"tiles"`
}

type islandSpec struct {
	cx, cy float64
	radius float64
}

func Generate(seed int64, width, height int) *World {
	elevNoise := NewNoise(seed)
	moistNoise := NewNoise(seed ^ 0x5f3759df)
	warpNoise := NewNoise(seed + 9973)
	rng := rand.New(rand.NewSource(seed + 42))

	cx := float64(width) / 2.0
	cy := float64(height) / 2.0
	minDim := math.Min(float64(width), float64(height))

	// Main central island + 3 distant outer islands in distinct sectors.
	islands := []islandSpec{
		{cx: cx, cy: cy, radius: minDim * 0.27},
	}
	baseAngle := rng.Float64() * 2 * math.Pi
	for k := 0; k < 3; k++ {
		angle := baseAngle + float64(k)*(2*math.Pi/3.0) + (rng.Float64()-0.5)*0.45
		dist := minDim * (0.37 + rng.Float64()*0.05)
		ix := clamp(cx+math.Cos(angle)*dist, 9, float64(width-10))
		iy := clamp(cy+math.Sin(angle)*dist, 9, float64(height-10))
		islands = append(islands, islandSpec{
			cx:     ix,
			cy:     iy,
			radius: minDim * (0.105 + rng.Float64()*0.025),
		})
	}

	w := &World{
		Seed:   seed,
		Width:  width,
		Height: height,
		Tiles:  make([]Tile, width*height),
	}

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			fx, fy := float64(x), float64(y)

			// Domain warp breaks circular coastlines into organic coves & peninsulas.
			wx := (warpNoise.FBM(fx*0.07, fy*0.07, 3) - 0.5) * 6.5
			wy := (warpNoise.FBM(fx*0.07+31.4, fy*0.07+17.2, 3) - 0.5) * 6.5

			mask := 0.0
			for _, isl := range islands {
				d := math.Hypot((fx+wx)-isl.cx, (fy+wy)-isl.cy) / isl.radius
				falloff := 1.0 - math.Pow(d, 1.85)
				if falloff > mask {
					mask = falloff
				}
			}

			// Keep a clean ocean border around the map edges.
			edgeDist := math.Min(
				math.Min(fx, float64(width-1)-fx),
				math.Min(fy, float64(height-1)-fy),
			)
			if edgeDist < 3.0 {
				mask *= edgeDist / 3.0
			}

			detail := elevNoise.FBM(fx*0.09, fy*0.09, 4)
			elev := clamp(mask*0.78+detail*0.38-0.14, 0, 1)
			moist := moistNoise.FBM(fx*0.08+10.5, fy*0.08+22.1, 3)

			biome := classifyBiome(elev, moist)
			tile := Tile{
				X:         x,
				Y:         y,
				Biome:     biome,
				Elevation: math.Round(elev*100) / 100,
			}
			populateResources(&tile, moist, rng)
			w.Tiles[y*width+x] = tile
		}
	}

	w.labelIslands()
	w.revealMainIsland()
	return w
}

func classifyBiome(elev, moist float64) Biome {
	switch {
	case elev < 0.24:
		return BiomeDeepWater
	case elev < 0.34:
		return BiomeShallowWater
	case elev < 0.40:
		return BiomeSand
	case elev < 0.64:
		if moist > 0.51 {
			return BiomeForest
		}
		return BiomePlains
	case elev < 0.78:
		return BiomeHills
	default:
		return BiomeMountain
	}
}

func populateResources(t *Tile, moist float64, rng *rand.Rand) {
	jitter := func(base float64) float64 {
		return math.Round(base * (0.8 + rng.Float64()*0.4))
	}
	switch t.Biome {
	case BiomeShallowWater:
		t.MaxFood = jitter(35)
	case BiomeSand:
		t.MaxFood = jitter(10)
	case BiomePlains:
		t.MaxFood = jitter(80 + moist*40)
		t.MaxWood = jitter(15)
	case BiomeForest:
		t.MaxFood = jitter(45)
		t.MaxWood = jitter(120 + moist*50)
	case BiomeHills:
		t.MaxWood = jitter(25)
		t.MaxStone = jitter(110)
		t.MaxOre = jitter(35)
	case BiomeMountain:
		t.MaxStone = jitter(150)
		t.MaxOre = jitter(100)
	}
	t.Food = t.MaxFood
	t.Wood = t.MaxWood
	t.Stone = t.MaxStone
	t.Ore = t.MaxOre
}

func (w *World) At(x, y int) *Tile {
	if x < 0 || y < 0 || x >= w.Width || y >= w.Height {
		return nil
	}
	return &w.Tiles[y*w.Width+x]
}

// labelIslands flood-fills connected land tiles and assigns IslandID = 1 to the largest landmass.
func (w *World) labelIslands() {
	visited := make([]bool, len(w.Tiles))
	var components [][]int

	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for i := range w.Tiles {
		if visited[i] || w.Tiles[i].Biome < BiomeSand {
			continue
		}
		queue := []int{i}
		visited[i] = true
		var comp []int

		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			comp = append(comp, curr)

			cx, cy := curr%w.Width, curr/w.Width
			for _, d := range dirs {
				nx, ny := cx+d[0], cy+d[1]
				if nx < 0 || ny < 0 || nx >= w.Width || ny >= w.Height {
					continue
				}
				ni := ny*w.Width + nx
				if !visited[ni] && w.Tiles[ni].Biome >= BiomeSand {
					visited[ni] = true
					queue = append(queue, ni)
				}
			}
		}
		components = append(components, comp)
	}

	sort.Slice(components, func(i, j int) bool {
		return len(components[i]) > len(components[j])
	})

	for idx, comp := range components {
		id := idx + 1
		for _, tileIdx := range comp {
			w.Tiles[tileIdx].IslandID = id
		}
	}
}

// revealMainIsland clears fog of war across Island 1 and a 4-tile coastal ring.
func (w *World) revealMainIsland() {
	const radius = 4
	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			if w.Tiles[y*w.Width+x].IslandID != 1 {
				continue
			}
			for dy := -radius; dy <= radius; dy++ {
				for dx := -radius; dx <= radius; dx++ {
					if dx*dx+dy*dy > radius*radius {
						continue
					}
					if t := w.At(x+dx, y+dy); t != nil {
						t.Discovered = true
					}
				}
			}
		}
	}
}

// IsWalkable returns true for land tiles citizens can traverse.
func (w *World) IsWalkable(x, y int) bool {
	t := w.At(x, y)
	return t != nil && t.Biome >= BiomeSand && t.Biome <= BiomeHills
}

// FindSpawnPoint locates a fertile Plains or Forest tile near the center of Island 1.
func (w *World) FindSpawnPoint() (int, int) {
	cx, cy := w.Width/2, w.Height/2
	bestX, bestY := cx, cy
	bestScore := -1e9

	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			t := &w.Tiles[y*w.Width+x]
			if t.IslandID != 1 || (t.Biome != BiomePlains && t.Biome != BiomeForest) {
				continue
			}
			dist := math.Hypot(float64(x-cx), float64(y-cy))
			score := t.Food*1.2 + t.Wood*0.6 - dist*4.0
			if score > bestScore {
				bestScore = score
				bestX, bestY = x, y
			}
		}
	}
	return bestX, bestY
}

// RegenerateResources replenishes renewable food and wood based on the current season.
func (w *World) RegenerateResources(season string) {
	foodRate := 1.8
	woodRate := 0.7
	switch season {
	case "Summer":
		foodRate = 2.4
	case "Autumn":
		foodRate = 1.2
	case "Winter":
		foodRate = 0.25
		woodRate = 0.35
	}

	for i := range w.Tiles {
		t := &w.Tiles[i]
		if t.Food < t.MaxFood {
			t.Food = math.Min(t.MaxFood, t.Food+foodRate)
		}
		if t.Wood < t.MaxWood {
			t.Wood = math.Min(t.MaxWood, t.Wood+woodRate)
		}
	}
}

func (w *World) Totals() Totals {
	var tot Totals
	maxIsland := 0
	for i := range w.Tiles {
		t := &w.Tiles[i]
		if t.Biome >= BiomeSand {
			tot.LandTiles++
		}
		if t.IslandID > maxIsland {
			maxIsland = t.IslandID
		}
		tot.Food += t.Food
		tot.Wood += t.Wood
		tot.Stone += t.Stone
		tot.Ore += t.Ore
	}
	tot.IslandCount = maxIsland
	tot.Food = math.Round(tot.Food)
	tot.Wood = math.Round(tot.Wood)
	tot.Stone = math.Round(tot.Stone)
	tot.Ore = math.Round(tot.Ore)
	return tot
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// IsWater returns true for ocean and shallow coastal water tiles.
func (w *World) IsWater(x, y int) bool {
	t := w.At(x, y)
	return t != nil && t.Biome <= BiomeShallowWater
}

// RevealAround clears fog of war within radius and returns newly revealed tile indices.
func (w *World) RevealAround(cx, cy, radius int) []int {
	var newly []int
	r2 := radius * radius
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			if dx*dx+dy*dy > r2 {
				continue
			}
			x, y := cx+dx, cy+dy
			t := w.At(x, y)
			if t != nil && !t.Discovered {
				t.Discovered = true
				newly = append(newly, y*w.Width+x)
			}
		}
	}
	return newly
}

// FindCoastNear finds the closest walkable tile adjacent to water on the given island.
func (w *World) FindCoastNear(cx, cy, islandID int) (int, int, bool) {
	bestX, bestY := 0, 0
	bestDist := 1e9
	found := false
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			t := &w.Tiles[y*w.Width+x]
			if t.IslandID != islandID || !w.IsWalkable(x, y) {
				continue
			}
			nearWater := false
			for _, d := range dirs {
				if w.IsWater(x+d[0], y+d[1]) {
					nearWater = true
					break
				}
			}
			if !nearWater {
				continue
			}
			dist := math.Hypot(float64(x-cx), float64(y-cy))
			if dist < bestDist {
				bestDist = dist
				bestX, bestY = x, y
				found = true
			}
		}
	}
	return bestX, bestY, found
}

// FindExploreTarget picks an uncharted tile to sail toward, or a discovered outer island beach.
func (w *World) FindExploreTarget(rng *rand.Rand, homeIsland int) (int, int, bool) {
	var uncharted []int
	var outerLand []int

	for i := range w.Tiles {
		t := &w.Tiles[i]
		// Stay inside ocean margin so boats target meaningful exploration zones.
		if t.X < 4 || t.Y < 4 || t.X >= w.Width-4 || t.Y >= w.Height-4 {
			continue
		}
		if !t.Discovered {
			uncharted = append(uncharted, i)
		} else if t.IslandID > 0 && t.IslandID != homeIsland && w.IsWalkable(t.X, t.Y) {
			outerLand = append(outerLand, i)
		}
	}

	if len(uncharted) > 0 {
		idx := uncharted[rng.Intn(len(uncharted))]
		return w.Tiles[idx].X, w.Tiles[idx].Y, true
	}
	if len(outerLand) > 0 {
		idx := outerLand[rng.Intn(len(outerLand))]
		return w.Tiles[idx].X, w.Tiles[idx].Y, true
	}
	return 0, 0, false
}

// RestoreMaxResources deterministically repopulates resource caps from Seed
// after unmarshaling a snapshot while preserving current stocks and fog state.
func (w *World) RestoreMaxResources() {
	ref := Generate(w.Seed, w.Width, w.Height)
	if len(ref.Tiles) != len(w.Tiles) {
		return
	}
	for i := range w.Tiles {
		w.Tiles[i].MaxFood = ref.Tiles[i].MaxFood
		w.Tiles[i].MaxWood = ref.Tiles[i].MaxWood
		w.Tiles[i].MaxStone = ref.Tiles[i].MaxStone
		w.Tiles[i].MaxOre = ref.Tiles[i].MaxOre
	}
}
