package sim

import (
	"slices"

	"islandsim/internal/world"
)

type AnimalDispersal struct {
	X            int      `json:"x"`
	Y            int      `json:"y"`
	Path         [][2]int `json:"path,omitempty"`
	OriginIsland int      `json:"originIsland,omitempty"`
}

func (e *Engine) stepAnimalDispersalLocked(a *Animal, kind animalKind, grid map[animalCell][]*Animal, walls *wildlifeBarriers) bool {
	if kind.class != "bird" || a.DomesticGeneration > 0 {
		return false
	}
	trip := a.Brain.Dispersal
	if trip == nil {
		// Adults disperse when they have no viable mate or their territory is crowded.
		if a.AgeDays < kind.maturity || a.Brain.Satiety < 28 || (e.tick+uint64(a.ID))%77 != 0 {
			return false
		}
		mates, neighbors := 0, 0
		nearbyAnimals(grid, a, 18, func(other *Animal, _ int) {
			if !breedsTogether(a, other) {
				return
			}
			neighbors++
			if other.Sex != a.Sex && other.AgeDays >= kind.maturity && !closeAnimalKin(a, other) {
				mates++
			}
		})
		if mates > 0 && (neighbors < 10 || a.roll() > 0.18) {
			return false
		}
		trip = e.findBirdHabitatLocked(a, kind, grid, walls)
		if trip == nil {
			return false
		}
		trip.OriginIsland = a.IslandID
		a.Brain.Dispersal = trip
	}
	if wall := walls.at(trip.X, trip.Y); wall != nil {
		destination := e.unfencedWildlifeSiteLocked(trip.X, trip.Y, wall.IslandID, walls)
		if destination == nil {
			return true
		}
		trip.X, trip.Y, trip.Path = destination.X, destination.Y, nil
	}
	a.Brain.Behavior = "Flying to another habitat"
	nx, ny := a.X+max(-3, min(3, trip.X-a.X)), a.Y+max(-3, min(3, trip.Y-a.Y))
	if len(trip.Path) == 0 && !walls.separates(a.X, a.Y, nx, ny) && walls.at(nx, ny) == nil {
		a.X, a.Y = nx, ny
	} else {
		if len(trip.Path) == 0 || walls.separates(a.X, a.Y, trip.Path[0][0], trip.Path[0][1]) ||
			walls.at(trip.Path[0][0], trip.Path[0][1]) != nil {
			trip.Path = e.wildlifePathLocked(a, trip.X, trip.Y, walls, true)
		}
		for count := 0; count < 3 && len(trip.Path) > 0; count++ {
			next := trip.Path[0]
			if walls.crossing(a.X, a.Y, next[0], next[1]) != nil || walls.at(next[0], next[1]) != nil {
				break
			}
			a.X, a.Y, trip.Path = next[0], next[1], trip.Path[1:]
		}
	}
	if tile := e.world.At(a.X, a.Y); tile != nil {
		a.IslandID = tile.IslandID
	}
	if a.X == trip.X && a.Y == trip.Y {
		e.recordWildlifeMoveLocked(a, trip.OriginIsland, a.IslandID)
		a.Brain.Dispersal = nil
	}
	return true
}

func (e *Engine) findBirdHabitatLocked(a *Animal, kind animalKind, grid map[animalCell][]*Animal, walls *wildlifeBarriers) *AnimalDispersal {
	type patch struct {
		tile  *world.Tile
		score float64
	}
	patches := make(map[int]patch)
	for i := range e.world.Tiles {
		t := &e.world.Tiles[i]
		if t.IslandID <= 0 || t.IslandID == a.IslandID || t.Biome != kind.habitat || walls.at(t.X, t.Y) != nil ||
			(kind.habitat == world.BiomeForest && e.wildlifeCoverLocked(t) < .45) {
			continue
		}
		d := animalDistance(a.X, a.Y, t.X, t.Y)
		if d > 72*72 {
			continue
		}
		score := float64(d)
		for _, other := range grid[animalCell{t.IslandID, t.X / 8, t.Y / 8}] {
			if other.Species == a.Species && other.Sex != a.Sex && other.Brain.Health >= 55 &&
				other.AgeDays >= kind.maturity && breedsTogether(a, other) && !closeAnimalKin(a, other) {
				score -= 1700
				break
			}
		}
		if current, ok := patches[t.IslandID]; !ok || score < current.score {
			patches[t.IslandID] = patch{t, score}
		}
	}
	var destination *world.Tile
	best := 0.0
	for _, p := range patches {
		if destination == nil || p.score < best || (p.score == best && p.tile.IslandID < destination.IslandID) {
			destination, best = p.tile, p.score
		}
	}
	if destination == nil {
		return nil
	}
	return &AnimalDispersal{X: destination.X, Y: destination.Y}
}

// These wide-ranging animals can search past their local family for a mate.
func (e *Engine) stepLandDispersalLocked(a *Animal, kind animalKind, grid map[animalCell][]*Animal, barriers *wildlifeBarriers) bool {
	switch a.Species {
	case "wolf", "fox", "wildcat", "bear":
	default:
		return false
	}
	if a.DomesticGeneration > 0 {
		return false
	}
	if a.Brain.Dispersal != nil && len(a.Brain.Dispersal.Path) == 0 {
		a.Brain.Dispersal = nil
	}
	if a.Brain.Dispersal == nil {
		if a.AgeDays < kind.maturity || a.Brain.Satiety < 37 || (e.tick+uint64(a.ID))%112 != 0 {
			return false
		}
		nearMate, distance := false, 56*56+1
		var destination *Animal
		nearbyAnimals(grid, a, 56, func(other *Animal, d int) {
			if other.Species != a.Species || other.Sex == a.Sex || other.AgeDays < kind.maturity ||
				other.DomesticGeneration > 0 || closeAnimalKin(a, other) {
				return
			}
			nearMate = nearMate || d <= 15*15
			if d < distance {
				destination, distance = other, d
			}
		})
		if nearMate || destination == nil {
			return false
		}
		path := e.wildlifePathLocked(a, destination.X, destination.Y, barriers, false)
		if len(path) == 0 {
			return false
		}
		a.Brain.Dispersal = &AnimalDispersal{X: destination.X, Y: destination.Y, Path: path}
	}
	trip := a.Brain.Dispersal
	a.Brain.Behavior = "Searching for a new territory"
	next := trip.Path[0]
	e.moveAnimalWithBarriersLocked(a, next[0], next[1], barriers)
	if a.X != next[0] || a.Y != next[1] || len(trip.Path) == 1 {
		a.Brain.Dispersal = nil
	} else {
		trip.Path = trip.Path[1:]
	}
	return true
}

func (e *Engine) wildlifePathLocked(a *Animal, gx, gy int, barriers *wildlifeBarriers, flying bool) [][2]int {
	type tilepoint = [2]int
	start, goal := tilepoint{a.X, a.Y}, tilepoint{gx, gy}
	queue := []tilepoint{start}
	from := map[tilepoint]tilepoint{start: start}
	limit := 4200
	if flying {
		limit = len(e.world.Tiles)
	}
	for i := 0; i < len(queue) && i < limit; i++ {
		at := queue[i]
		if at == goal {
			var path []tilepoint
			for at != start {
				path = append(path, at)
				at = from[at]
			}
			slices.Reverse(path)
			return path
		}
		for _, step := range [4]tilepoint{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
			next := tilepoint{at[0] + step[0], at[1] + step[1]}
			if _, seen := from[next]; seen {
				continue
			}
			tile := e.world.At(next[0], next[1])
			if tile == nil || barriers.at(next[0], next[1]) != nil || barriers.crossing(at[0], at[1], next[0], next[1]) != nil {
				continue
			}
			key := tile.Y*e.world.Width + tile.X
			if !flying && (tile.IslandID != a.IslandID || !e.world.IsWalkable(next[0], next[1]) || e.buildingByTile[key] != nil) {
				continue
			}
			from[next] = at
			queue = append(queue, next)
		}
	}
	return nil
}

func (e *Engine) stepCodMigrationLocked(a *Animal, grid map[animalCell][]*Animal) bool {
	if a.Species != "cod" {
		return false
	}
	if a.Brain.Dispersal == nil {
		if a.AgeDays < kindForAnimal("cod").maturity || a.Brain.Satiety < 42 ||
			(e.tick+uint64(a.ID))%126 != 0 {
			return false
		}
		var destination *Animal
		best, localMates := 56*56+1, 0
		nearbyAnimals(grid, a, 56, func(other *Animal, distance int) {
			if other.Species != "cod" || other.Sex == a.Sex || closeAnimalKin(a, other) ||
				other.AgeDays < kindForAnimal("cod").maturity || other.Brain.Dispersal != nil {
				return
			}
			if distance < 14*14 {
				localMates++
			} else if distance < best && e.world.IsWater(other.X, other.Y) {
				destination, best = other, distance
			}
		})
		if localMates > 0 || destination == nil {
			return false
		}
		path := e.world.FindSeaPath(a.X, a.Y, destination.X, destination.Y)
		if len(path) < 2 || len(path) > 73 {
			return false
		}
		a.Brain.Dispersal = &AnimalDispersal{X: destination.X, Y: destination.Y, OriginIsland: e.wildlifeIslandLocked(a), Path: path[1:]}
	}
	trip := a.Brain.Dispersal
	a.Brain.Behavior = "Migrating between shoals"
	for range 2 {
		if len(trip.Path) == 0 {
			a.Brain.Dispersal = nil
			e.recordWildlifeMoveLocked(a, trip.OriginIsland, e.wildlifeIslandLocked(a))
			break
		}
		next := trip.Path[0]
		tile := e.world.At(next[0], next[1])
		if tile == nil || !e.world.IsWater(tile.X, tile.Y) {
			a.Brain.Dispersal = nil
			break
		}
		a.X, a.Y, a.IslandID = tile.X, tile.Y, tile.IslandID
		trip.Path = trip.Path[1:]
	}
	return true
}
