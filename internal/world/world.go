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
	BiomeRiver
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
	Oil   float64 `json:"oil,omitempty"`

	MaxFood   float64 `json:"-"`
	MaxWood   float64 `json:"-"`
	MaxStone  float64 `json:"-"`
	MaxOre    float64 `json:"-"`
	MaxOil    float64 `json:"-"`
	HasBridge bool    `json:"-"`
}

type Totals struct {
	LandTiles   int     `json:"landTiles"`
	IslandCount int     `json:"islandCount"`
	Food        float64 `json:"food"`
	Wood        float64 `json:"wood"`
	Stone       float64 `json:"stone"`
	Ore         float64 `json:"ore"`
	Oil         float64 `json:"oil"`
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
	isMain bool
}

func Generate(seed int64, width, height int) *World {
	elevNoise := NewNoise(seed)
	moistNoise := NewNoise(seed ^ 0x5f3759df)
	warpNoise := NewNoise(seed + 9973)
	rng := rand.New(rand.NewSource(seed + 42))

	cx := float64(width) / 2.0
	cy := float64(height) / 2.0
	minDim := math.Min(float64(width), float64(height))

	mainRadius := minDim * 0.265
	islands := []islandSpec{
		{cx: cx, cy: cy, radius: mainRadius, isMain: true},
	}

	corners := [][2]float64{
		{minDim * 0.145, minDim * 0.145},
		{float64(width) - minDim*0.145, minDim * 0.145},
		{float64(width) - minDim*0.145, float64(height) - minDim*0.145},
		{minDim * 0.145, float64(height) - minDim*0.145},
	}
	rng.Shuffle(len(corners), func(i, j int) { corners[i], corners[j] = corners[j], corners[i] })
	for k := 0; k < 3; k++ {
		jx := (rng.Float64() - 0.5) * minDim * 0.05
		jy := (rng.Float64() - 0.5) * minDim * 0.05
		ix := clamp(corners[k][0]+jx, 16, float64(width-17))
		iy := clamp(corners[k][1]+jy, 16, float64(height-17))
		islands = append(islands, islandSpec{
			cx:     ix,
			cy:     iy,
			radius: minDim * (0.085 + rng.Float64()*0.015),
		})
	}

	ridgeAngle := -3.0*math.Pi/4.0 + (rng.Float64()-0.5)*0.45

	w := &World{
		Seed:   seed,
		Width:  width,
		Height: height,
		Tiles:  make([]Tile, width*height),
	}

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			fx, fy := float64(x), float64(y)

			wx := (warpNoise.FBM(fx*0.032, fy*0.032, 3) - 0.5) * 11.0
			wy := (warpNoise.FBM(fx*0.032+31.4, fy*0.032+17.2, 3) - 0.5) * 11.0

			detail := elevNoise.FBM(fx*0.055, fy*0.055, 4)
			moist := moistNoise.FBM(fx*0.045+10.5, fy*0.045+22.1, 3)

			bestElev := 0.08 + detail*0.12

			for _, isl := range islands {
				dx := (fx + wx) - isl.cx
				dy := (fy + wy) - isl.cy
				d := math.Hypot(dx, dy) / isl.radius

				plateau := smoothstep(1.06, 0.76, d)
				if plateau <= 0 {
					shelf := smoothstep(1.24, 1.0, d)
					seaElev := 0.14 + shelf*0.19 + detail*0.05
					if seaElev > bestElev {
						bestElev = seaElev
					}
					continue
				}

				landElev := 0.34 + plateau*0.16 + (detail-0.5)*0.11

				if isl.isMain {
					ang := math.Atan2(fy-isl.cy, fx-isl.cx)
					angFactor := smoothstep(1.18, 0.25, math.Abs(angleDiff(ang, ridgeAngle)))
					radFactor := smoothstep(0.46, 0.68, d) * smoothstep(0.96, 0.78, d)
					ridged := 1.0 - math.Abs(elevNoise.Noise2D(fx*0.065, fy*0.065))
					landElev += angFactor * radFactor * (0.28 + ridged*0.26)
				} else {
					ang := math.Atan2(fy-isl.cy, fx-isl.cx)
					angFactor := smoothstep(0.95, 0.2, math.Abs(angleDiff(ang, ridgeAngle)))
					radFactor := smoothstep(0.35, 0.65, d) * smoothstep(0.92, 0.72, d)
					landElev += angFactor * radFactor * 0.24
				}

				if landElev > bestElev {
					bestElev = landElev
				}
			}

			edgeDist := math.Min(
				math.Min(fx, float64(width-1)-fx),
				math.Min(fy, float64(height-1)-fy),
			)
			if edgeDist < 4.5 {
				bestElev *= edgeDist / 4.5
			}

			elev := clamp(bestElev, 0, 1)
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
	w.carveMainRiver(cx, cy, mainRadius, ridgeAngle, warpNoise)
	w.seedOilDeposits(rand.New(rand.NewSource(seed ^ 0x4f11c0de)))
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
		if moist > 0.56 {
			return BiomeForest
		}
		return BiomePlains
	case elev < 0.79:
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
		t.MaxFood = jitter(90 + moist*40)
		t.MaxWood = jitter(15)
	case BiomeForest:
		t.MaxFood = jitter(45)
		t.MaxWood = jitter(140 + moist*50)
	case BiomeHills:
		t.MaxWood = jitter(25)
		t.MaxStone = jitter(140)
		t.MaxOre = jitter(45)
	case BiomeMountain:
		t.MaxStone = jitter(180)
		t.MaxOre = jitter(130)
	case BiomeRiver:
		t.MaxFood = jitter(60)
	}
	t.Food = t.MaxFood
	t.Wood = t.MaxWood
	t.Stone = t.MaxStone
	t.Ore = t.MaxOre
}

func (w *World) seedOilDeposits(rng *rand.Rand) {
	byIsland := make(map[int][]int)
	for i := range w.Tiles {
		t := &w.Tiles[i]
		if t.IslandID > 0 && w.IsBuildable(t.X, t.Y) {
			byIsland[t.IslandID] = append(byIsland[t.IslandID], i)
		}
	}

	cx, cy := float64(w.Width)/2.0, float64(w.Height)/2.0

	paintField := func(centerIdx, islandID int, radius float64) {
		ct := w.Tiles[centerIdx]
		rInt := int(math.Ceil(radius))
		for dy := -rInt; dy <= rInt; dy++ {
			for dx := -rInt; dx <= rInt; dx++ {
				d := math.Hypot(float64(dx), float64(dy))
				if d > radius {
					continue
				}
				t := w.At(ct.X+dx, ct.Y+dy)
				if t == nil || t.IslandID != islandID || !w.IsBuildable(t.X, t.Y) {
					continue
				}
				richness := (1.0 - d/(radius+0.8)) * (700.0 + rng.Float64()*450.0)
				amount := math.Round(richness)
				if amount > t.MaxOil {
					t.MaxOil = amount
					t.Oil = amount
				}
			}
		}
	}

	for islandID, tiles := range byIsland {
		if len(tiles) < 25 {
			continue
		}
		targetFields := 1
		if islandID == 1 {
			targetFields = 3
		}

		var chosen []int
		for tries := 0; tries < 250 && len(chosen) < targetFields; tries++ {
			idx := tiles[rng.Intn(len(tiles))]
			t := w.Tiles[idx]

			if islandID == 1 {
				distCenter := math.Hypot(float64(t.X)-cx, float64(t.Y)-cy)
				if distCenter < 14 || distCenter > 34 {
					continue
				}
			}

			tooClose := false
			for _, prevIdx := range chosen {
				pt := w.Tiles[prevIdx]
				if math.Hypot(float64(t.X-pt.X), float64(t.Y-pt.Y)) < 18 {
					tooClose = true
					break
				}
			}
			if tooClose {
				continue
			}

			chosen = append(chosen, idx)
			radius := 2.4 + rng.Float64()*1.1
			paintField(idx, islandID, radius)
		}
	}
}

func (w *World) carveMainRiver(cx, cy, mainRadius, ridgeAngle float64, warp *Noise) {
	startX := cx + math.Cos(ridgeAngle)*mainRadius*0.58
	startY := cy + math.Sin(ridgeAngle)*mainRadius*0.58
	flowAngle := ridgeAngle + math.Pi
	endX := cx + math.Cos(flowAngle)*mainRadius*1.18
	endY := cy + math.Sin(flowAngle)*mainRadius*1.18

	perpX := -math.Sin(flowAngle)
	perpY := math.Cos(flowAngle)

	var riverCoords [][2]int
	const steps = 180

	for s := 0; s <= steps; s++ {
		t := float64(s) / float64(steps)
		bx := lerp(startX, endX, t)
		by := lerp(startY, endY, t)

		meander := (math.Sin(t*math.Pi*2.4)*7.5 + warp.Noise2D(bx*0.045, by*0.045)*5.5) * math.Sin(t*math.Pi)
		rx := int(math.Round(bx + perpX*meander))
		ry := int(math.Round(by + perpY*meander))

		center := w.At(rx, ry)
		if center == nil {
			break
		}
		if t > 0.25 && center.Biome <= BiomeShallowWater {
			break
		}

		for _, off := range [][2]int{{0, 0}, {1, 0}} {
			tx, ty := rx+off[0], ry+off[1]
			tile := w.At(tx, ty)
			if tile == nil || tile.Biome <= BiomeShallowWater {
				continue
			}
			tile.Biome = BiomeRiver
			tile.Elevation = 0.36
			tile.IslandID = 1
			tile.MaxFood, tile.Food = 60, 60
			tile.MaxWood, tile.Wood = 0, 0
			tile.MaxStone, tile.Stone = 0, 0
			tile.MaxOre, tile.Ore = 0, 0
			riverCoords = append(riverCoords, [2]int{tx, ty})
		}
	}

	for _, rc := range riverCoords {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				d2 := dx*dx + dy*dy
				if d2 == 0 || d2 > 16 {
					continue
				}
				tile := w.At(rc[0]+dx, rc[1]+dy)
				if tile == nil || tile.IslandID != 1 {
					continue
				}
				if d2 <= 4 && tile.Biome == BiomeForest {
					tile.Biome = BiomePlains
					tile.MaxWood, tile.Wood = 18, 18
				}
				if tile.Biome == BiomePlains && tile.MaxFood < 145 {
					tile.MaxFood += 35
					tile.Food = tile.MaxFood
				}
			}
		}
	}
}

func (w *World) At(x, y int) *Tile {
	if x < 0 || y < 0 || x >= w.Width || y >= w.Height {
		return nil
	}
	return &w.Tiles[y*w.Width+x]
}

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

func (w *World) revealMainIsland() {
	w.RevealIsland(1)
}

// RevealIsland clears fog of war across every tile of islandID plus a 5-tile coastal water ring.
func (w *World) RevealIsland(islandID int) []int {
	if islandID <= 0 {
		return nil
	}
	const radius = 5
	r2 := radius * radius
	var newly []int
	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			if w.Tiles[y*w.Width+x].IslandID != islandID {
				continue
			}
			for dy := -radius; dy <= radius; dy++ {
				for dx := -radius; dx <= radius; dx++ {
					if dx*dx+dy*dy > r2 {
						continue
					}
					nx, ny := x+dx, y+dy
					if t := w.At(nx, ny); t != nil && !t.Discovered {
						t.Discovered = true
						newly = append(newly, ny*w.Width+nx)
					}
				}
			}
		}
	}
	return newly
}

func (w *World) IsWalkable(x, y int) bool {
	t := w.At(x, y)
	return t != nil && t.Biome >= BiomeSand && t.Biome <= BiomeHills
}

func (w *World) IsBuildable(x, y int) bool {
	t := w.At(x, y)
	return t != nil && (t.Biome == BiomePlains || t.Biome == BiomeSand || t.Biome == BiomeForest)
}

func (w *World) IsWater(x, y int) bool {
	t := w.At(x, y)
	return t != nil && t.Biome <= BiomeShallowWater
}

func (w *World) HasOil(x, y int) bool {
	t := w.At(x, y)
	return t != nil && t.Oil >= 5
}

func (w *World) CountOilTiles(islandID int) int {
	n := 0
	for i := range w.Tiles {
		t := &w.Tiles[i]
		if t.IslandID == islandID && t.Oil >= 5 && w.IsBuildable(t.X, t.Y) {
			n++
		}
	}
	return n
}

func (w *World) SetBridge(x, y int, ok bool) {
	if t := w.At(x, y); t != nil {
		t.HasBridge = ok
	}
}

func (w *World) IsBridge(x, y int) bool {
	t := w.At(x, y)
	return t != nil && t.HasBridge
}

func (w *World) FindNearestBridge(cx, cy, radius int) (int, int, bool) {
	bestX, bestY := 0, 0
	bestDist := 1e9
	found := false

	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			x, y := cx+dx, cy+dy
			t := w.At(x, y)
			if t == nil || !t.HasBridge {
				continue
			}
			d := math.Hypot(float64(dx), float64(dy))
			if d < bestDist {
				bestDist = d
				bestX, bestY = x, y
				found = true
			}
		}
	}
	return bestX, bestY, found
}

func (w *World) FindAdjacentWater(cx, cy int) (int, int, bool) {
	dirs := [8][2]int{
		{1, 0}, {-1, 0}, {0, 1}, {0, -1},
		{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
	}
	for _, d := range dirs {
		nx, ny := cx+d[0], cy+d[1]
		if w.IsWater(nx, ny) {
			return nx, ny, true
		}
	}
	return 0, 0, false
}

// FindNearestLand locates the closest buildable dry land tile to (cx, cy),
// preferring preferredIsland when > 0.
func (w *World) FindNearestLand(cx, cy, preferredIsland int) (int, int, bool) {
	bestX, bestY := 0, 0
	bestDist := 1e9
	found := false

	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			t := &w.Tiles[y*w.Width+x]
			if !w.IsBuildable(x, y) {
				continue
			}
			if preferredIsland > 0 && t.IslandID != preferredIsland {
				continue
			}
			d := math.Hypot(float64(x-cx), float64(y-cy))
			if d < bestDist {
				bestDist = d
				bestX, bestY = x, y
				found = true
			}
		}
	}
	if !found && preferredIsland > 0 {
		return w.FindNearestLand(cx, cy, 0)
	}
	return bestX, bestY, found
}

// FindSeaPath computes an 8-directional ocean BFS route strictly over ocean water
// (never crossing land or entering rivers). If (gx, gy) is on land, it routes to
// the nearest coastal water tile of that island and appends the buildable beach tile.
func (w *World) FindSeaPath(sx, sy, gx, gy int) [][2]int {
	startX, startY := sx, sy
	if !w.IsWater(startX, startY) {
		wx, wy, ok := w.FindAdjacentWater(sx, sy)
		if !ok {
			return nil
		}
		startX, startY = wx, wy
	}

	endX, endY := gx, gy
	landX, landY := -1, -1

	if !w.IsWater(gx, gy) {
		gt := w.At(gx, gy)
		if gt == nil || gt.IslandID == 0 {
			return nil
		}
		// If the exact goal is already a coastal buildable tile (e.g., a Dock), land right there.
		if w.IsBuildable(gx, gy) {
			if wx, wy, ok := w.FindAdjacentWater(gx, gy); ok {
				endX, endY = wx, wy
				landX, landY = gx, gy
			}
		}
		// Otherwise pick the coastal beach of that island closest to the boat's current position.
		if landX < 0 {
			bestDist := 1e9
			dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
			for y := 1; y < w.Height-1; y++ {
				for x := 1; x < w.Width-1; x++ {
					t := &w.Tiles[y*w.Width+x]
					if t.IslandID != gt.IslandID || !w.IsBuildable(x, y) {
						continue
					}
					for _, d := range dirs {
						wx, wy := x+d[0], y+d[1]
						if !w.IsWater(wx, wy) {
							continue
						}
						dist := math.Hypot(float64(wx-startX), float64(wy-startY))
						if dist < bestDist {
							bestDist = dist
							endX, endY = wx, wy
							landX, landY = x, y
						}
					}
				}
			}
			if landX < 0 {
				return nil
			}
		}
	}

	if startX == endX && startY == endY {
		if landX >= 0 {
			return [][2]int{{startX, startY}, {landX, landY}}
		}
		return [][2]int{{startX, startY}}
	}

	total := w.Width * w.Height
	parent := make([]int32, total)
	for i := range parent {
		parent[i] = -1
	}

	startIdx := int32(startY*w.Width + startX)
	endIdx := int32(endY*w.Width + endX)
	parent[startIdx] = -2

	queue := make([]int32, 0, 2048)
	queue = append(queue, startIdx)

	dirs := [8][2]int{
		{1, 0}, {-1, 0}, {0, 1}, {0, -1},
		{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
	}

	found := false
	for head := 0; head < len(queue); head++ {
		curr := queue[head]
		if curr == endIdx {
			found = true
			break
		}
		cx := int(curr) % w.Width
		cy := int(curr) / w.Width

		for _, d := range dirs {
			nx, ny := cx+d[0], cy+d[1]
			if nx < 0 || ny < 0 || nx >= w.Width || ny >= w.Height {
				continue
			}
			nIdx := int32(ny*w.Width + nx)
			if parent[nIdx] != -1 {
				continue
			}
			if !w.IsWater(nx, ny) {
				continue
			}
			// Prevent diagonal corner-cutting across beaches or headlands.
			if d[0] != 0 && d[1] != 0 {
				if !w.IsWater(cx+d[0], cy) || !w.IsWater(cx, cy+d[1]) {
					continue
				}
			}
			parent[nIdx] = curr
			queue = append(queue, nIdx)
		}
	}
	if !found {
		return nil
	}

	var rev [][2]int
	for curr := endIdx; curr != -2; curr = parent[curr] {
		rev = append(rev, [2]int{int(curr) % w.Width, int(curr) / w.Width})
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	if landX >= 0 {
		rev = append(rev, [2]int{landX, landY})
	}
	return rev
}

func (w *World) FindSpawnPoint() (int, int) {
	cx, cy := w.Width/2, w.Height/2
	bestX, bestY := cx, cy
	bestScore := -1e9

	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			t := &w.Tiles[y*w.Width+x]
			if t.IslandID != 1 || t.Biome != BiomePlains {
				continue
			}
			dist := math.Hypot(float64(x-cx), float64(y-cy))
			if dist > float64(w.Width)*0.18 {
				continue
			}

			nearRiver := 0.0
			flatCount := 0.0
			for dy := -4; dy <= 4; dy++ {
				for dx := -4; dx <= 4; dx++ {
					nt := w.At(x+dx, y+dy)
					if nt == nil {
						continue
					}
					if nt.Biome == BiomeRiver {
						nearRiver = 28.0
					} else if nt.Biome == BiomePlains {
						flatCount++
					}
				}
			}

			score := t.Food*0.9 + flatCount*1.4 + nearRiver - dist*2.8
			if score > bestScore {
				bestScore = score
				bestX, bestY = x, y
			}
		}
	}
	return bestX, bestY
}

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

func (w *World) FindCoastNear(cx, cy, islandID int) (int, int, bool) {
	bestX, bestY := 0, 0
	bestDist := 1e9
	found := false
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			t := &w.Tiles[y*w.Width+x]
			if t.IslandID != islandID || !w.IsBuildable(x, y) {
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

func (w *World) FindExploreTarget(rng *rand.Rand, homeIsland int) (int, int, bool) {
	var unchartedWater []int
	var unchartedLand []int
	var outerCoast []int
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for i := range w.Tiles {
		t := &w.Tiles[i]
		if t.X < 6 || t.Y < 6 || t.X >= w.Width-6 || t.Y >= w.Height-6 {
			continue
		}
		if !t.Discovered {
			if t.IslandID > 0 && t.IslandID != homeIsland && w.IsBuildable(t.X, t.Y) {
				unchartedLand = append(unchartedLand, i)
			} else if w.IsWater(t.X, t.Y) {
				unchartedWater = append(unchartedWater, i)
			}
		} else if t.IslandID > 0 && t.IslandID != homeIsland && w.IsBuildable(t.X, t.Y) {
			for _, d := range dirs {
				if w.IsWater(t.X+d[0], t.Y+d[1]) {
					outerCoast = append(outerCoast, i)
					break
				}
			}
		}
	}

	if len(unchartedLand) > 0 {
		idx := unchartedLand[rng.Intn(len(unchartedLand))]
		return w.Tiles[idx].X, w.Tiles[idx].Y, true
	}
	if len(outerCoast) > 0 {
		idx := outerCoast[rng.Intn(len(outerCoast))]
		return w.Tiles[idx].X, w.Tiles[idx].Y, true
	}
	if len(unchartedWater) > 0 {
		idx := unchartedWater[rng.Intn(len(unchartedWater))]
		return w.Tiles[idx].X, w.Tiles[idx].Y, true
	}
	return 0, 0, false
}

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

func (w *World) RestoreMaxResources() {
	ref := Generate(w.Seed, w.Width, w.Height)
	if len(ref.Tiles) != len(w.Tiles) {
		return
	}
	hasAnyOil := false
	for i := range w.Tiles {
		if w.Tiles[i].Oil > 0 {
			hasAnyOil = true
			break
		}
	}
	for i := range w.Tiles {
		w.Tiles[i].MaxFood = ref.Tiles[i].MaxFood
		w.Tiles[i].MaxWood = ref.Tiles[i].MaxWood
		w.Tiles[i].MaxStone = ref.Tiles[i].MaxStone
		w.Tiles[i].MaxOre = ref.Tiles[i].MaxOre
		w.Tiles[i].MaxOil = ref.Tiles[i].MaxOil
		if !hasAnyOil {
			w.Tiles[i].Oil = ref.Tiles[i].Oil
		}
	}
}

func (w *World) Totals() Totals {
	var tot Totals
	maxIsland := 0
	for i := range w.Tiles {
		t := &w.Tiles[i]
		if t.Biome >= BiomeSand && t.Biome != BiomeRiver {
			tot.LandTiles++
		}
		if t.IslandID > maxIsland {
			maxIsland = t.IslandID
		}
		tot.Food += t.Food
		tot.Wood += t.Wood
		tot.Stone += t.Stone
		tot.Ore += t.Ore
		tot.Oil += t.Oil
	}
	tot.IslandCount = maxIsland
	tot.Food = math.Round(tot.Food)
	tot.Wood = math.Round(tot.Wood)
	tot.Stone = math.Round(tot.Stone)
	tot.Ore = math.Round(tot.Ore)
	tot.Oil = math.Round(tot.Oil)
	return tot
}

func smoothstep(edge0, edge1, x float64) float64 {
	t := clamp((x-edge0)/(edge1-edge0), 0, 1)
	return t * t * (3 - 2*t)
}

func angleDiff(a, b float64) float64 {
	d := a - b
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	for d < -math.Pi {
		d += 2 * math.Pi
	}
	return d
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
