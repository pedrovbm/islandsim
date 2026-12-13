package sim

import "islandsim/internal/world"

type AnimalCourtship struct {
	X     int    `json:"x"`
	Y     int    `json:"y"`
	Until uint64 `json:"until"`
}

// Animals retain a short-lived cue about a nearby mate or spawning ground.
func (e *Engine) planAnimalCourtshipLocked(a *Animal, x, y int, barriers map[int]*Building) {
	a.Brain.Courtship = &AnimalCourtship{X: x, Y: y, Until: e.tick + 7}
	e.continueAnimalCourtshipLocked(a, barriers)
}

func (e *Engine) continueAnimalCourtshipLocked(a *Animal, barriers map[int]*Building) bool {
	plan := a.Brain.Courtship
	if plan == nil {
		return false
	}
	if e.tick >= plan.Until || a.NextMateDay > e.tick || a.Pregnancy != nil ||
		a.Brain.Satiety < 44 || a.Brain.Health < 55 || animalDistance(a.X, a.Y, plan.X, plan.Y) <= 1 {
		a.Brain.Courtship = nil
		return false
	}
	x, y := a.X, a.Y
	e.moveAnimalWithBarriersLocked(a, plan.X, plan.Y, barriers)
	if a.X == x && a.Y == y {
		a.Brain.Courtship = nil
		return false
	}
	a.Brain.Behavior = "Seeking a mate"
	return true
}

func (e *Engine) seekCodNurseryLocked(a *Animal, barriers map[int]*Building) {
	bestX, bestY, distance := 0, 0, 17
	for y := a.Y - 4; y <= a.Y+4; y++ {
		for x := a.X - 4; x <= a.X+4; x++ {
			tile := e.world.At(x, y)
			d := animalDistance(a.X, a.Y, x, y)
			if tile != nil && tile.Biome == world.BiomeShallowWater && d < distance {
				bestX, bestY, distance = x, y, d
			}
		}
	}
	if distance < 17 {
		a.Brain.Courtship = &AnimalCourtship{X: bestX, Y: bestY, Until: e.tick + 10}
		e.moveAnimalWithBarriersLocked(a, bestX, bestY, barriers)
		a.Brain.Behavior = "Seeking shallow spawning water"
	}
}

func (e *Engine) predatorForageSupportLocked(a *Animal) float64 {
	diet := "small game"
	if a.Species == "hawk" {
		diet = "field prey"
	}
	support := 0.0
	for _, edge := range [5][2]int{{0, 0}, {-3, 0}, {3, 0}, {0, -3}, {0, 3}} {
		_, _, available := e.animalFoodAtLocked(a.X+edge[0], a.Y+edge[1], diet)
		support += available
	}
	return support
}
