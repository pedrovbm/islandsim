package sim

import (
	"math"
	"sort"

	"islandsim/internal/world"
)

const insectPatchSize = 4

type HabitatDisturbance struct {
	Loss float64 `json:"loss"`
	At   uint64  `json:"at"`
}

type InsectPatch struct {
	X           int     `json:"x"`
	Y           int     `json:"y"`
	Island      int     `json:"island"`
	Pollinators float64 `json:"pollinators"`
	Pests       float64 `json:"pests"`
}

type WildlifeHabitatReport struct {
	FallowFields      int     `json:"fallowFields"`
	Island            int     `json:"island"`
	WoodlandCover     float64 `json:"woodlandCover"`
	PollinatorPatches int     `json:"pollinatorPatches"`
	PestPatches       int     `json:"pestPatches"`
	Pollinators       float64 `json:"pollinators"`
	Pests             float64 `json:"pests"`
}

func (e *Engine) wildlifeCoverLocked(tile *world.Tile) float64 {
	if tile == nil || tile.Biome != world.BiomeForest {
		return 0
	}
	key := tile.Y*e.world.Width + tile.X
	if e.buildingByTile[key] != nil || e.roadByTile[key] != nil {
		return 0
	}
	use := e.habitatDisturbance[key]
	// Empty woodland slowly recovers after cutting, construction or abandonment.
	loss := math.Max(0, use.Loss-float64(e.tick-min(e.tick, use.At))/1450)
	return 1 - loss
}

func (e *Engine) disturbHabitatLocked(tile *world.Tile, loss float64) {
	if tile == nil || tile.Biome != world.BiomeForest {
		return
	}
	if e.habitatDisturbance == nil {
		e.habitatDisturbance = make(map[int]HabitatDisturbance)
	}
	key := tile.Y*e.world.Width + tile.X
	e.habitatDisturbance[key] = HabitatDisturbance{Loss: min(1, 1-e.wildlifeCoverLocked(tile)+loss), At: e.tick}
}

func insectColumns(width int) int { return (width + insectPatchSize - 1) / insectPatchSize }

func (e *Engine) insectPatchAtLocked(x, y int) *InsectPatch {
	if e.world.At(x, y) == nil {
		return nil
	}
	index := y/insectPatchSize*insectColumns(e.world.Width) + x/insectPatchSize
	if index >= len(e.insectPatches) || e.insectPatches[index].Island == 0 {
		return nil
	}
	return &e.insectPatches[index]
}

func (e *Engine) initInsectPatchesLocked() {
	cols := insectColumns(e.world.Width)
	e.insectPatches = make([]InsectPatch, cols*insectColumns(e.world.Height))
	for i := range e.insectPatches {
		sx, sy := (i%cols)*insectPatchSize, (i/cols)*insectPatchSize
		p := &e.insectPatches[i]
		for y := sy; y < sy+insectPatchSize; y++ {
			for x := sx; x < sx+insectPatchSize; x++ {
				t := e.world.At(x, y)
				if t != nil && t.IslandID > 0 && e.world.IsWalkable(x, y) && (t.Biome == world.BiomePlains || t.Biome == world.BiomeForest || t.Biome == world.BiomeHills) {
					p.X, p.Y, p.Island = x, y, t.IslandID
				}
			}
		}
		if p.Island > 0 {
			nectar, pests := e.insectCapacityLocked(i)
			p.Pollinators, p.Pests = nectar*.55, pests*.45
		}
	}
}

func (e *Engine) insectCapacityLocked(index int) (float64, float64) {
	cols := insectColumns(e.world.Width)
	sx, sy := (index%cols)*insectPatchSize, (index/cols)*insectPatchSize
	nectar, pests := 0.0, 0.0
	for y := sy; y < sy+insectPatchSize; y++ {
		for x := sx; x < sx+insectPatchSize; x++ {
			tile := e.world.At(x, y)
			if tile == nil || !e.world.IsWalkable(x, y) {
				continue
			}
			key := y*e.world.Width + x
			if b := e.buildingByTile[key]; b != nil {
				if b.Kind == "farm" && b.Level < 4 && !b.OnFire {
					if b.Fallow {
						nectar += .62
						pests += .18
					} else {
						nectar += .25
						pests += 1.1 + min(2.5, b.FoodReserve/55)
					}
				}
				continue
			}
			if e.roadByTile[key] != nil {
				continue
			}
			switch tile.Biome {
			case world.BiomeForest:
				nectar += .12 + .48*e.wildlifeCoverLocked(tile)
				pests += .15
			case world.BiomePlains:
				nectar += .44
				pests += .16
			case world.BiomeHills:
				nectar += .28
				pests += .22
			}
		}
	}
	return nectar, pests
}

func (e *Engine) stepInsectsLocked(season string) {
	if len(e.insectPatches) == 0 || e.tick%12 != 0 {
		return
	}
	for _, b := range e.buildings {
		if b.Kind == "farm" && b.Level < 4 && !b.OnFire {
			b.Fallow = e.tick-min(e.tick, b.LastFarmWork) >= DaysPerYear
		}
	}
	growth, peak := .23, 1.0
	switch season {
	case "Winter":
		growth, peak = .09, .44
	case "Summer":
		growth, peak = .32, 1.14
	}
	previous := append([]InsectPatch(nil), e.insectPatches...)
	cols := insectColumns(e.world.Width)
	for i, before := range previous {
		if before.Island == 0 {
			continue
		}
		nectar, food := e.insectCapacityLocked(i)
		var neighborPoll, neighborPests float64
		for _, j := range [4]int{i - cols, i + cols, i - 1, i + 1} {
			if j >= 0 && j < len(previous) && previous[j].Island == before.Island &&
				(j == i-cols || j == i+cols || j/cols == i/cols) {
				neighborPoll += previous[j].Pollinators * .006
				neighborPests += previous[j].Pests * .008
			}
		}
		e.insectPatches[i].Pollinators = advanceInsectPopulation(before.Pollinators, nectar*peak, neighborPoll, growth)
		e.insectPatches[i].Pests = advanceInsectPopulation(before.Pests, food*peak, neighborPests, growth*1.3)
	}
}

func advanceInsectPopulation(population, capacity, immigration, growth float64) float64 {
	if capacity < .05 {
		return population * .7
	}
	change := growth * population * (1 - population/capacity)
	return math.Max(0, population+clamp(change, -population*.29, capacity*.21)+immigration)
}

func (e *Engine) insectFoodAtLocked(x, y int) float64 {
	p := e.insectPatchAtLocked(x, y)
	if p == nil {
		return 0
	}
	return min(3.4, p.Pests+p.Pollinators*.45)
}

func (e *Engine) eatInsectsLocked(x, y int, amount float64) {
	if p := e.insectPatchAtLocked(x, y); p != nil {
		amount *= .40
		pests := min(p.Pests, amount)
		p.Pests -= pests
		p.Pollinators = math.Max(0, p.Pollinators-(amount-pests)/.45)
	}
}

func (e *Engine) wildlifeHabitatReportLocked() []WildlifeHabitatReport {
	rows := make(map[int]*WildlifeHabitatReport)
	row := func(island int) *WildlifeHabitatReport {
		if rows[island] == nil {
			rows[island] = &WildlifeHabitatReport{Island: island}
		}
		return rows[island]
	}
	for i := range e.world.Tiles {
		tile := &e.world.Tiles[i]
		if tile.IslandID > 0 && tile.Biome == world.BiomeForest {
			row(tile.IslandID).WoodlandCover += e.wildlifeCoverLocked(tile)
		}
	}
	for _, p := range e.insectPatches {
		if p.Island <= 0 {
			continue
		}
		r := row(p.Island)
		r.Pollinators += p.Pollinators
		r.Pests += p.Pests
		if p.Pollinators >= .25 {
			r.PollinatorPatches++
		}
		if p.Pests >= .25 {
			r.PestPatches++
		}
	}
	for _, b := range e.buildings {
		if b.Fallow && b.Level < 4 && !b.OnFire {
			row(b.IslandID).FallowFields++
		}
	}
	out := make([]WildlifeHabitatReport, 0, len(rows))
	for _, r := range rows {
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Island < out[j].Island })
	return out
}

func (e *Engine) clearedWoodlandLocked() []int {
	cleared := make([]int, 0, len(e.habitatDisturbance))
	for key := range e.habitatDisturbance {
		if key >= 0 && key < len(e.world.Tiles) && e.wildlifeCoverLocked(&e.world.Tiles[key]) < .52 {
			cleared = append(cleared, key)
		}
	}
	return cleared
}
