package sim

import (
	"math"

	"islandsim/internal/world"
)

type grassUse struct {
	Missing float64 `json:"missing"`
	At      uint64  `json:"at"`
}

func (e *Engine) grassAtLocked(x, y int) (int, float64, float64) {
	return e.animalFoodAtLocked(x, y, "herbivore")
}

// Resource keys occupy separate ranges in the persisted forage map.
func (e *Engine) animalFoodAtLocked(x, y int, diet string) (int, float64, float64) {
	tile := e.world.At(x, y)
	if tile == nil {
		return 0, 0, 0
	}
	index := y*e.world.Width + x
	capacity, regrowth := 0.0, 0.18
	switch diet {
	case "small game":
		index += 3 * len(e.world.Tiles)
		regrowth = 0.009
		if (tile.Biome == world.BiomeForest || tile.Biome == world.BiomePlains) &&
			e.buildingByTile[y*e.world.Width+x] == nil {
			capacity = 1.08
		}
	case "field prey":
		index += 5 * len(e.world.Tiles)
		regrowth = .016
		if tile.Biome == world.BiomePlains && (x/3+y/3)%3 != 0 &&
			e.buildingByTile[y*e.world.Width+x] == nil {
			capacity = 1.20
		}
	case "bottom prey":
		index += 4 * len(e.world.Tiles)
		regrowth = .017
		if tile.Biome == world.BiomeShallowWater {
			capacity = .83
			if (x/3+y/3)%3 == 0 {
				capacity = 1.55
			}
		} else if tile.Biome == world.BiomeDeepWater && (x/3+2*(y/3))%8 == 0 {
			capacity = .95
		}
	case "planktivore":
		index += 2 * len(e.world.Tiles)
		regrowth = 0.10
		if tile.Biome == world.BiomeShallowWater {
			capacity = 3.4
		} else if tile.Biome == world.BiomeDeepWater {
			capacity = .80
		}
	case "ground insects":
		if !e.world.IsWalkable(x, y) || e.roadByTile[index] != nil || blockedWildlifeBuilding(e.buildingByTile[index], true) {
			return index, 0, 0
		}
		index += 6 * len(e.world.Tiles)
		regrowth = .028
		if tile.Biome == world.BiomeHills {
			capacity = .95
		} else if e.wildlifeCoverLocked(tile) > .50 {
			capacity = .76
		}
	default:
		if !e.world.IsWalkable(x, y) || e.roadByTile[index] != nil || blockedWildlifeBuilding(e.buildingByTile[index], diet == "insectivore") {
			return index, 0, 0
		}
		if diet == "insectivore" {
			available := e.insectFoodAtLocked(x, y)
			return index, available, available
		} else {
			switch tile.Biome {
			case world.BiomePlains:
				capacity = 5
			case world.BiomeForest, world.BiomeHills:
				capacity = 2.8
			case world.BiomeSand:
				capacity = 0.8
			}
		}
	}
	if seasonForDay(e.day) == "Winter" {
		regrowth *= 0.4
	}
	use := e.wildGrass[index]
	elapsed := float64(e.tick - min(e.tick, use.At))
	return index, capacity, math.Max(0, capacity-math.Max(0, use.Missing-elapsed*regrowth))
}

func (e *Engine) stepAnimalLocked(a *Animal, grid map[animalCell][]*Animal, sites wildlifeSettlements) {
	kind := kindForAnimal(a.Species)
	a.AgeDays++
	metabolism := 3.5
	if kind.diet == "carnivore" {
		metabolism = 1.8
	}
	if kind.class == "reptile" {
		metabolism *= 0.62
		if seasonForDay(e.day) == "Winter" {
			metabolism *= .46
		}
	}
	if kind.class == "fish" {
		metabolism *= 0.80
	}
	switch a.Species {
	case "fox", "hawk", "cod", "wildcat", "cat":
		metabolism *= 0.58
	case "bear":
		if seasonForDay(e.day) == "Winter" {
			metabolism *= .32
		}
	case "pheasant", "junglefowl", "chicken":
		metabolism *= .83
	case "wolf":
		metabolism *= 0.75
		if a.AgeDays < kind.maturity {
			metabolism *= .82
		}
	}
	a.Brain.Satiety = math.Max(0, a.Brain.Satiety-metabolism)
	if a.Pregnancy != nil {
		a.Brain.Satiety = math.Max(0, a.Brain.Satiety-0.6)
	}
	if a.Brain.Satiety <= 0 {
		a.Brain.Health -= 3
	} else if a.Brain.Satiety > 40 {
		a.Brain.Health = math.Min(100, a.Brain.Health+0.6)
	}
	if a.AgeDays >= kind.maxAge || a.Brain.Health <= 0 {
		cause := wildlifeStarvation
		if a.AgeDays >= kind.maxAge {
			cause = wildlifeOldAge
		}
		e.recordWildlifeEventLocked(a, cause)
		e.leaveWildlifeCarrionLocked(a)
		a.Brain.Health = 0
		return
	}
	owner := e.citizenByID[a.OwnerID]
	if owner != nil && owner.Health > 0 {
		x, y := int(math.Round(owner.X)), int(math.Round(owner.Y))
		if owner.OnBoat && (a.Traveling || (a.PenID == 0 && a.IslandID == owner.IslandID && animalDistance(a.X, a.Y, x, y) <= 9)) {
			a.Traveling = true
			a.X, a.Y = x, y
			a.Brain.Behavior = "Traveling with companion"
			e.feedCompanionLocked(a, owner, kind)
			return
		}
		if a.Traveling && !owner.OnBoat {
			if tile := e.world.At(x, y); tile != nil && tile.IslandID == owner.IslandID && e.world.IsBuildable(x, y) {
				e.recordWildlifeMoveLocked(a, a.IslandID, owner.IslandID)
				a.X, a.Y, a.IslandID = x, y, owner.IslandID
				a.Traveling = false
			} else {
				return
			}
		}
	} else if a.Traveling {
		a.Traveling = false
		x, y, ok := e.world.FindCoastNear(a.X, a.Y, a.IslandID)
		if !ok {
			e.recordWildlifeEventLocked(a, wildlifeTravel)
			a.Brain.Health = 0
			return
		}
		a.X, a.Y = x, y
	}

	if pen := e.animalPenLocked(a); pen != nil {
		e.stepPennedAnimalLocked(a, kind, pen, sites.barriers)
		return
	}
	if e.driveWildlifeOutLocked(a, sites.barriers) {
		return
	}
	if e.stepAnimalDispersalLocked(a, kind, grid, sites.barriers) ||
		e.stepLandDispersalLocked(a, kind, grid, sites.barriers) || e.stepCodMigrationLocked(a, grid) {
		return
	}

	var predator *Animal
	seeksCover := a.Species == "pheasant" || a.Species == "junglefowl" || a.Species == "lizard" || a.Species == "rabbit"
	threatRadius := 3
	if seeksCover {
		threatRadius = 5
	}
	threatDist := threatRadius*threatRadius + 1
	if a.OwnerID == 0 && wildlifeCanBePrey(a.Species) && !e.smallPreyHasCoverLocked(a) {
		nearbyAnimals(grid, a, threatRadius, func(other *Animal, dist int) {
			if dist < threatDist && other.OwnerID == 0 && other.Brain.Satiety < 72 && animalCanPreyOn(other, a) {
				predator, threatDist = other, dist
			}
		})
	}
	if predator != nil && (seeksCover || threatDist > 0) && a.roll() > a.Brain.Boldness*0.45 {
		if seeksCover && e.seekWildlifeRefugeLocked(a, predator, sites.barriers) {
			return
		}
		if threatDist > 0 {
			a.Brain.Behavior = "Fleeing a predator"
			e.moveAnimalWithBarriersLocked(a, 2*a.X-predator.X, 2*a.Y-predator.Y, sites.barriers)
			return
		}
	}

	if owner == nil || owner.Health <= 0 || owner.IslandID != a.IslandID {
		a.OwnerID = 0
		owner = nil
	} else if owner.OnBoat {
		owner = nil
	}
	if e.continueAnimalCourtshipLocked(a, sites.barriers) {
		return
	}
	if a.Brain.Satiety < 72 && (kind.diet == "carnivore" || a.Species == "bear") {
		if a.Brain.MeatCache >= 1 {
			a.Brain.MeatCache--
			a.Brain.LastMeatMeal = e.tick
			a.Brain.Satiety = math.Min(100, a.Brain.Satiety+27)
			a.Brain.Behavior = "Eating meat"
			return
		}
		if owner != nil && animalDistance(a.X, a.Y, int(math.Round(owner.X)), int(math.Round(owner.Y))) <= 9 &&
			e.feedCompanionLocked(a, owner, kind) {
			return
		}
		huntThreshold := 55.0
		if a.Species == "wolf" || a.Species == "dog" {
			huntThreshold = 66
		}
		if a.Brain.Satiety < huntThreshold {
			if e.seekWildlifeCarrionLocked(a, sites.barriers) {
				return
			}
			if a.Species == "hawk" && a.Brain.Satiety < 43 &&
				e.seekAnimalFoodLocked(a, animalKind{diet: "field prey"}, sites.barriers) {
				return
			}
			if a.Brain.Satiety < 28 && opportunisticSmallPrey(a.Species) &&
				e.seekAnimalFoodLocked(a, animalKind{diet: "small game"}, sites.barriers) {
				return
			}
			if a.Species == "cod" && a.Brain.Satiety < 51 &&
				e.seekAnimalFoodLocked(a, animalKind{diet: "bottom prey"}, sites.barriers) {
				return
			}
			if (a.Species != "bear" || a.Brain.Satiety < 38) &&
				(e.seekPreyLocked(a, grid, sites.barriers) || e.seekHumanPreyLocked(a, sites)) {
				return
			}
			if a.Brain.Satiety < 40 && opportunisticSmallPrey(a.Species) &&
				e.seekAnimalFoodLocked(a, animalKind{diet: "small game"}, sites.barriers) {
				return
			}
		}
	}
	if a.Brain.Satiety < 55 && (a.Species == "junglefowl" || a.Species == "pheasant" || a.Species == "chicken") &&
		e.seekAnimalFoodLocked(a, animalKind{diet: "insectivore", habitat: kind.habitat}, sites.barriers) {
		return
	}
	if a.Brain.Satiety < 75 && kind.diet != "carnivore" {
		if e.seekCropsLocked(a, sites) || e.seekAnimalFoodLocked(a, kind, sites.barriers) {
			return
		}
		if a.Species == "lizard" && a.Brain.Satiety < 65 &&
			e.seekAnimalFoodLocked(a, animalKind{diet: "ground insects", habitat: kind.habitat}, sites.barriers) {
			return
		}
	}

	if kind.diet == "omnivore" && a.Brain.Satiety < 40 && e.seekPreyLocked(a, grid, sites.barriers) {
		return
	}

	if owner != nil {
		x, y := int(math.Round(owner.X)), int(math.Round(owner.Y))
		if isFowl(a) {
			if home := e.buildingByID[owner.HomeID]; home != nil && home.IslandID == a.IslandID {
				x, y = home.X, home.Y
			}
		}
		if animalDistance(a.X, a.Y, x, y) > 4 {
			a.Brain.Behavior = "Following companion"
			e.moveAnimalWithBarriersLocked(a, x, y, sites.barriers)
		} else {
			a.Brain.Behavior = "Resting near companion"
		}
		return
	}
	if (a.Species == "rabbit" || a.Species == "lizard") && a.Brain.Satiety >= 60 {
		if e.smallPreyHasCoverLocked(a) {
			a.Brain.Behavior = "Sheltering"
			return
		}
		if e.seekWildlifeRefugeLocked(a, nil, sites.barriers) {
			return
		}
	}
	if (a.Species == "wolf" || a.Species == "dog") && a.Brain.Satiety > 55 {
		var packmate *Animal
		best := 401
		nearbyAnimals(grid, a, 20, func(other *Animal, dist int) {
			if other.ID < a.ID && other.OwnerID == 0 && other.Brain.Satiety > 35 && breedsTogether(a, other) && dist < best {
				packmate, best = other, dist
			}
		})
		if packmate != nil && best > 9 {
			a.Brain.Behavior = "Keeping with the pack"
			e.moveAnimalWithBarriersLocked(a, packmate.X, packmate.Y, sites.barriers)
			return
		}
	}
	if a.roll() < 0.60 {
		a.Brain.Behavior = "Roaming"
		x, y := a.X+int(a.roll()*3)-1, a.Y+int(a.roll()*3)-1
		if a.Species == "pheasant" || a.Species == "junglefowl" || a.Species == "lizard" {
			tile := e.world.At(x, y)
			if tile == nil || (tile.Biome != kind.habitat && a.roll() < 0.90) {
				return
			}
		}
		e.moveAnimalWithBarriersLocked(a, x, y, sites.barriers)
	} else {
		a.Brain.Behavior = "Resting"
	}
}

func (e *Engine) seekWildlifeRefugeLocked(a, predator *Animal, barriers *wildlifeBarriers) bool {
	var refuge *world.Tile
	best := 0.0
	checkFence := barriers != nil && a.OwnerID == 0
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			tile := e.world.At(a.X+dx, a.Y+dy)
			if tile == nil || tile.IslandID != a.IslandID || !e.world.IsWalkable(tile.X, tile.Y) {
				continue
			}
			key := tile.Y*e.world.Width + tile.X
			if e.buildingByTile[key] != nil ||
				(checkFence && (barriers.at(tile.X, tile.Y) != nil || barriers.separates(a.X, a.Y, tile.X, tile.Y))) {
				continue
			}
			score := float64(dx*dx+dy*dy) * -.28
			if e.wildlifeRefugeLocked(a.Species, tile) {
				score += 12
			}
			if predator != nil {
				score += float64(animalDistance(tile.X, tile.Y, predator.X, predator.Y)) * .33
			}
			if score > best {
				refuge, best = tile, score
			}
		}
	}
	if refuge == nil {
		return false
	}
	x, y := a.X, a.Y
	e.moveAnimalWithBarriersLocked(a, refuge.X, refuge.Y, barriers)
	if a.X == x && a.Y == y {
		return false
	}
	a.Brain.Behavior = "Returning to shelter"
	if predator != nil {
		a.Brain.Behavior = "Fleeing a predator"
		e.moveAnimalWithBarriersLocked(a, refuge.X, refuge.Y, barriers)
	}
	return true
}

func (e *Engine) feedCompanionLocked(a *Animal, owner *Citizen, kind animalKind) bool {
	if isFowl(a) && a.Traveling && a.Brain.Satiety < 54 && owner.FoodStock >= 2 {
		owner.FoodStock -= .75
		a.Brain.Satiety = min(100, a.Brain.Satiety+24)
		return true
	}
	if a.Brain.Satiety >= 72 || kind.diet != "carnivore" || owner.MeatStock < 1 {
		return false
	}
	owner.MeatStock--
	a.Brain.Satiety = math.Min(100, a.Brain.Satiety+27)
	a.Brain.Behavior = "Eating provisions from companion"
	return true
}

func (e *Engine) seekAnimalFoodLocked(a *Animal, kind animalKind, barriers *wildlifeBarriers) bool {
	foraging, searching := "Grazing", "Seeking grass"
	switch kind.diet {
	case "planktivore":
		foraging, searching = "Feeding on plankton", "Seeking plankton"
	case "bottom prey":
		foraging, searching = "Searching the seabed", "Seeking bottom prey"
	case "field prey", "small game":
		foraging, searching = "Catching small prey", "Looking for small prey"
	case "insectivore", "ground insects":
		foraging, searching = "Eating insects", "Seeking insects"
	}
	index, capacity, available := e.animalFoodAtLocked(a.X, a.Y, kind.diet)
	if available >= 0.68 {
		taken := math.Min(0.85, available)
		e.consumeAnimalFoodLocked(a, kind.diet, index, capacity, available, taken)
		a.Brain.Satiety = math.Min(100, a.Brain.Satiety+taken*22)
		if kind.diet == "small game" || kind.diet == "field prey" || kind.diet == "bottom prey" {
			a.Brain.LastMeatMeal = e.tick
		}
		a.Brain.Behavior = foraging
		return true
	}
	best := 0.0
	x, y := a.X, a.Y
	checkFence := barriers != nil && a.OwnerID == 0 && kindForAnimal(a.Species).class != "fish"
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			tx, ty := a.X+dx, a.Y+dy
			tile := e.world.At(tx, ty)
			if tile == nil || tile.IslandID != a.IslandID {
				continue
			}
			_, _, available := e.animalFoodAtLocked(tx, ty, kind.diet)
			score := available - float64(dx*dx+dy*dy)*0.16
			if (a.Species == "pheasant" || a.Species == "lizard") && tile.Biome == kind.habitat {
				score += 2.2
			}
			if (a.Species == "rabbit" || a.Species == "lizard") && e.wildlifeRefugeLocked(a.Species, tile) {
				score += .9
			}
			if available >= 0.55 && score > best &&
				(!checkFence || (barriers.at(tx, ty) == nil && !barriers.separates(a.X, a.Y, tx, ty))) {
				best, x, y = score, tx, ty
			}
		}
	}
	if best <= 0 {
		return false
	}
	if a.X == x && a.Y == y {
		// A marginal patch can still supply a small meal.
		taken := math.Min(0.85, available)
		e.consumeAnimalFoodLocked(a, kind.diet, index, capacity, available, taken)
		a.Brain.Satiety = math.Min(100, a.Brain.Satiety+taken*22)
		a.Brain.Behavior = foraging
	} else {
		startX, startY := a.X, a.Y
		e.moveAnimalWithBarriersLocked(a, x, y, barriers)
		if a.X == startX && a.Y == startY {
			return false
		}
		a.Brain.Behavior = searching
	}
	return true
}

func (e *Engine) consumeAnimalFoodLocked(a *Animal, diet string, index int, capacity, available, taken float64) {
	if diet == "insectivore" {
		e.eatInsectsLocked(a.X, a.Y, taken)
		return
	}
	e.wildGrass[index] = grassUse{Missing: capacity - available + taken, At: e.tick}
}

func opportunisticSmallPrey(species string) bool {
	switch species {
	case "wolf", "hawk", "fox", "wildcat", "cat":
		return true
	default:
		return false
	}
}

func wildlifeCanBePrey(species string) bool {
	switch species {
	case "boar", "deer", "goat", "aurochs", "cattle", "rabbit", "pheasant", "junglefowl", "chicken", "lizard", "herring":
		return true
	default:
		return false
	}
}

func animalCanPreyOn(predator, prey *Animal) bool {
	switch predator.Species {
	case "wolf", "dog":
		return prey.Species == "deer" || prey.Species == "goat" || prey.Species == "boar" || isLivestock(prey) && prey.AgeDays < 300
	case "fox":
		return prey.Species == "rabbit" || prey.Species == "lizard" ||
			((prey.Species == "pheasant" || prey.Species == "junglefowl" || prey.Species == "chicken") && prey.AgeDays < 190)
	case "hawk":
		return prey.Species == "rabbit" || prey.Species == "lizard" || prey.Species == "pheasant" || prey.Species == "chicken"
	case "boar":
		return prey.Species == "rabbit" && prey.AgeDays < 60
	case "bear":
		return (prey.Species == "deer" || isLivestock(prey)) && prey.AgeDays < 190
	case "wildcat", "cat":
		return prey.Species == "rabbit" || ((prey.Species == "pheasant" || prey.Species == "junglefowl" || prey.Species == "chicken") && prey.AgeDays < 105)
	case "cod":
		return prey.Species == "herring"
	default:
		return false
	}
}

func (e *Engine) smallPreyHasCoverLocked(prey *Animal) bool {
	return e.wildlifeRefugeLocked(prey.Species, e.world.At(prey.X, prey.Y))
}

func (e *Engine) wildlifeRefugeLocked(species string, tile *world.Tile) bool {
	if tile == nil {
		return false
	}
	switch species {
	case "lizard":
		key := tile.Y*e.world.Width + tile.X
		return (tile.Biome == world.BiomeHills && e.roadByTile[key] == nil && e.buildingByTile[key] == nil) ||
			(e.wildlifeCoverLocked(tile) > .52 && (tile.X+tile.Y)%3 != 0)
	case "pheasant", "junglefowl":
		return e.wildlifeCoverLocked(tile) >= .53 || (tile.Biome == world.BiomeHills && (tile.X/3+tile.Y/3)%3 == 0)
	case "herring":
		return tile.Biome == world.BiomeDeepWater
	case "rabbit":
		// Established burrows are spread over dry grassland, away from buildings.
		key := tile.Y*e.world.Width + tile.X
		return tile.Biome == world.BiomePlains && (tile.X/3+tile.Y/3)%3 != 0 &&
			e.buildingByTile[key] == nil && e.roadByTile[key] == nil
	default:
		return false
	}
}

func (e *Engine) seekPreyLocked(a *Animal, grid map[animalCell][]*Animal, barriers *wildlifeBarriers) bool {
	radius := 24
	switch a.Species {
	case "boar":
		radius = 6
	case "cod", "bear":
		radius = 16
	case "hawk", "fox":
		radius = 20
	}
	type preyGroup struct {
		nearest  *Animal
		distance int
		count    int
	}
	groups := make(map[string]preyGroup, 4)
	wildHunter := a.OwnerID == 0
	nearbyAnimals(grid, a, radius, func(other *Animal, dist int) {
		if (other.OwnerID == 0 || wildHunter) && other.Brain.Dispersal == nil &&
			animalCanPreyOn(a, other) && !e.smallPreyHasCoverLocked(other) {
			if wildHunter && (barriers.at(other.X, other.Y) != nil ||
				(dist <= 4 && barriers.separates(a.X, a.Y, other.X, other.Y))) {
				return
			}
			group := groups[other.Species]
			group.count++
			if (group.nearest == nil || dist < group.distance) && (other.ID != a.Brain.AvoidPreyID || a.Brain.AvoidPreyUntil <= e.tick) {
				group.distance, group.nearest = dist, other
			}
			groups[other.Species] = group
		}
	})
	var prey *Animal
	best, opportunities := 0, 0
	bestCost := math.Inf(1)
	// A familiar, plentiful prey species is easier to find and follow than scattered individuals.
	for _, group := range groups {
		if group.nearest == nil {
			continue
		}
		cost := float64(group.distance+8) / clamp(.20+float64(group.count)*.12, .32, 1)
		if cost < bestCost || (cost == bestCost && group.nearest.ID < prey.ID) {
			prey, best, opportunities, bestCost = group.nearest, group.distance, group.count, cost
		}
	}
	if prey == nil {
		return false
	}
	a.Brain.Behavior = "Hunting"
	if best > 4 {
		x, y := a.X, a.Y
		e.moveAnimalWithBarriersLocked(a, prey.X, prey.Y, barriers)
		if a.Species != "boar" && best > 9 {
			e.moveAnimalWithBarriersLocked(a, prey.X, prey.Y, barriers)
		}
		if x == a.X && y == a.Y {
			a.Brain.AvoidPreyID, a.Brain.AvoidPreyUntil = prey.ID, e.tick+12
			return false
		}
	} else {
		chance := (0.22 + a.Brain.Boldness*0.24) * clamp(0.30+float64(opportunities)*0.09, 0.35, 1)
		tile := e.world.At(prey.X, prey.Y)
		// Cover and school dispersal give prey a chance to recover and breed.
		if tile != nil && (tile.Biome == world.BiomeForest || tile.Biome == world.BiomeHills) {
			chance *= 0.64
			if (prey.Species == "lizard" && tile.Biome == world.BiomeHills) || prey.Species == "pheasant" || prey.Species == "rabbit" {
				chance *= 0.48
			}
		}
		if prey.Brain.Behavior == "Fleeing a predator" {
			chance *= 0.55
		}
		if (a.Species == "wolf" || a.Species == "dog") && prey.AgeDays >= kindForAnimal(prey.Species).maturity {
			// Healthy adults are harder to bring down without another hunter close by.
			support := 0
			nearbyAnimals(grid, a, 5, func(other *Animal, _ int) {
				if breedsTogether(a, other) && other.Brain.Behavior == "Hunting" && other.Brain.Health >= 55 {
					support++
				}
			})
			chance *= min(.86, .48+float64(support)*.19)
			if prey.Species == "boar" {
				chance *= .78
			}
		}
		if a.roll() > chance {
			if opportunities < 4 && a.roll() < 0.36 {
				a.Brain.AvoidPreyID, a.Brain.AvoidPreyUntil = prey.ID, e.tick+7
			}
			return true
		}
		prey.Brain.Health -= 49
		if prey.Brain.Health <= 0 {
			e.recordWildlifeEventLocked(prey, wildlifePredation)
			a.Brain.LastMeatMeal = e.tick
			a.Brain.MeatCache += 9
			if prey.Species == "deer" || prey.Species == "goat" || prey.Species == "boar" {
				a.Brain.MeatCache += 12
			}
			nearbyAnimals(grid, a, 6, func(other *Animal, _ int) {
				if other.Brain.Satiety < 66 && other.Brain.MeatCache < 2 &&
					breedsTogether(a, other) && a.Brain.MeatCache >= 6 {
					a.Brain.MeatCache -= 4
					other.Brain.MeatCache += 4
				}
			})
			a.Brain.Satiety = math.Min(100, a.Brain.Satiety+25)
		}
	}
	return true
}

func blockedWildlifeBuilding(b *Building, insects bool) bool {
	return b != nil && !(b.Fallow && b.Level < 4 && !b.OnFire && (b.CropFence == 0 || insects))
}

func (e *Engine) moveAnimalWithBarriersLocked(a *Animal, tx, ty int, barriers *wildlifeBarriers) {
	class := kindForAnimal(a.Species).class
	pen := e.animalPenLocked(a)
	dx, dy := max(-1, min(1, tx-a.X)), max(-1, min(1, ty-a.Y))
	for _, step := range [3][2]int{{dx, dy}, {dx, 0}, {0, dy}} {
		x, y := a.X+step[0], a.Y+step[1]
		if x == a.X && y == a.Y {
			continue
		}
		tile := e.world.At(x, y)
		if class == "fish" {
			if e.world.IsWater(x, y) {
				a.X, a.Y, a.IslandID = x, y, tile.IslandID
				return
			}
			continue
		}
		if tile == nil || tile.IslandID != a.IslandID || (class != "bird" && !e.world.IsWalkable(x, y)) {
			continue
		}
		if pen != nil && insidePen(pen, a.X, a.Y) && !insidePen(pen, x, y) {
			continue
		}
		if a.OwnerID == 0 {
			if barrier := barriers.crossing(a.X, a.Y, x, y); barrier != nil {
				e.stressTimberFenceLocked(a, barrier)
				continue
			}
			if barriers.at(x, y) != nil {
				continue
			}
		}
		key := y*e.world.Width + x
		if class != "bird" {
			if b := e.buildingByTile[key]; b != pen && blockedWildlifeBuilding(b, false) {
				if a.OwnerID == 0 && (a.Species == "boar" || a.Species == "deer") &&
					e.tick >= a.Brain.NextImpact && a.roll() < 0.16 {
					a.Brain.NextImpact = e.tick + 30
					e.damageFromWildlifeLocked(a, b, 5+a.Brain.Boldness*3)
				}
				continue
			}
		}
		a.X, a.Y = x, y
		return
	}
}

func breedsTogether(a, b *Animal) bool {
	family := wildlifeLineage(a.Species)
	if family != wildlifeLineage(b.Species) {
		return false
	}
	switch family {
	case "wolf", "wildcat", "junglefowl", "aurochs", "goat":
		return (a.DomesticGeneration > 0) == (b.DomesticGeneration > 0)
	default:
		return true
	}
}

func wildlifeLineage(species string) string {
	switch species {
	case "dog":
		return "wolf"
	case "cat":
		return "wildcat"
	case "chicken":
		return "junglefowl"
	case "cattle":
		return "aurochs"
	default:
		return species
	}
}

func closeAnimalKin(a, b *Animal) bool {
	return a.FatherID == b.ID || a.MotherID == b.ID || b.FatherID == a.ID || b.MotherID == a.ID ||
		(a.MotherID > 0 && a.MotherID == b.MotherID) || (a.FatherID > 0 && a.FatherID == b.FatherID)
}

func (e *Engine) findAnimalMateLocked(female *Animal, grid map[animalCell][]*Animal, barriers *wildlifeBarriers) {
	kind := kindForAnimal(female.Species)
	minSatiety := 46.0
	if female.Species == "cod" {
		minSatiety = 38
	}
	if female.AgeDays < kind.maturity || female.Brain.Health < 55 || female.Brain.Satiety < minSatiety || female.NextMateDay > e.tick {
		return
	}
	var mate *Animal
	radius := 5
	if kind.diet == "carnivore" || female.Species == "bear" {
		radius = 25
	} else if kind.class == "fish" || kind.class == "bird" {
		radius = 18
	} else if female.Species == "rabbit" || kind.class == "reptile" {
		radius = 9
	}
	best, nearby, preyNearby := radius*radius+1, 0, 0
	territory := 12 * 12
	switch female.Species {
	case "hawk", "wolf":
		territory = 22 * 22
	case "fox", "wildcat":
		territory = 17 * 17
	}
	nearbyAnimals(grid, female, radius, func(other *Animal, dist int) {
		if !breedsTogether(female, other) {
			if animalCanPreyOn(female, other) && other.OwnerID == 0 {
				preyNearby++
			}
			return
		}
		if (kind.class == "bird" && kind.diet != "carnivore" && dist <= 64) ||
			(kind.class != "bird" && kind.diet != "carnivore") ||
			(kind.diet == "carnivore" && dist <= territory) {
			nearby++
		}
		if dist < best && other.Sex == "male" && other.AgeDays >= kindForAnimal(other.Species).maturity &&
			other.Brain.Health >= 55 && other.Brain.Satiety >= 42 && other.NextMateDay <= e.tick &&
			other.Brain.Dispersal == nil && !closeAnimalKin(female, other) {
			best, mate = dist, other
		}
	})
	if mate == nil {
		return
	}
	if best > 4 {
		e.planAnimalCourtshipLocked(female, mate.X, mate.Y, barriers)
		return
	}
	female.Brain.Courtship = nil
	crowding := 3.2
	if female.Species == "tortoise" {
		crowding = 2.1
	}
	chance := 0.46
	if kind.class == "fish" {
		crowding, chance = 4.5, .61
		if female.Species == "cod" {
			tile := e.world.At(female.X, female.Y)
			if tile == nil || tile.Biome != world.BiomeShallowWater {
				e.seekCodNurseryLocked(female, barriers)
				return
			}
			crowding, chance = 3.2, .42
			if seasonForDay(e.day) == "Spring" {
				chance *= 1.45
			}
			// Young cod can also eat small crustaceans on a productive seabed.
			_, _, bottomPrey := e.animalFoodAtLocked(tile.X, tile.Y, "bottom prey")
			chance *= clamp((float64(preyNearby)+2+bottomPrey*2)/(float64(nearby)*.8+5), .32, 1)
		}
	} else if kind.diet == "carnivore" {
		crowding, chance = 6, 0.66
		if female.Species == "fox" {
			crowding, chance = 3.0, 0.56
		} else if female.Species == "hawk" {
			crowding, chance = 2.8, 0.48
		} else if female.Species == "wolf" {
			crowding, chance = 5.2, 0.63
		}
	}
	condition := math.Min(female.Brain.Satiety, mate.Brain.Satiety) / 100
	if female.DomesticGeneration == 0 && (female.Species == "wolf" || female.Species == "fox" || female.Species == "hawk" || female.Species == "wildcat") {
		// Small prey and scavenged food can also support young, when the territory provides it.
		support := e.predatorForageSupportLocked(female)
		foodForYoung := (float64(preyNearby) + 1.5 + support) / (float64(nearby)*1.7 + 3)
		condition *= clamp(foodForYoung, 0.10, 1)
		if female.Brain.LastMeatMeal == 0 || e.tick-female.Brain.LastMeatMeal > 150 {
			condition *= 0.28
		}
	}
	if female.roll() > chance*condition/(1+math.Pow(float64(nearby)/crowding, 2)) {
		return
	}

	domestic := 0
	if female.DomesticGeneration > 0 && mate.DomesticGeneration > 0 {
		domestic = min(female.DomesticGeneration, mate.DomesticGeneration) + 1
	}
	female.Pregnancy = &AnimalPregnancy{
		Due: e.tick + uint64(kind.gestation), FatherID: mate.ID,
		Generation: max(female.Generation, mate.Generation) + 1, DomesticGeneration: domestic,
		Boldness: clamp((female.Brain.Boldness+mate.Brain.Boldness)/2+(female.roll()-0.5)*0.18, 0.05, 0.95),
	}
	female.NextMateDay = e.tick + uint64(kind.birthInterval)
	mate.NextMateDay = e.tick + uint64(kind.gestation/3+12)
	female.Brain.Behavior = "Mating"
}

func (e *Engine) deliverAnimalLocked(mother *Animal) *Animal {
	pregnancy := mother.Pregnancy
	species := mother.Species
	switch wildlifeLineage(species) {
	case "wolf":
		if pregnancy.DomesticGeneration >= dogGenerations {
			species = "dog"
		}
	case "wildcat":
		if pregnancy.DomesticGeneration >= catGenerations {
			species = "cat"
		}
	case "junglefowl":
		if pregnancy.DomesticGeneration >= chickenGenerations {
			species = "chicken"
		}
	case "aurochs":
		if pregnancy.DomesticGeneration >= cattleGenerations {
			species = "cattle"
		}
	}
	child := e.newAnimalLocked(kindForAnimal(species), mother.X, mother.Y, mother.IslandID)
	child.Generation, child.DomesticGeneration = pregnancy.Generation, pregnancy.DomesticGeneration
	child.MotherID, child.FatherID = mother.ID, pregnancy.FatherID
	child.Brain.Boldness = pregnancy.Boldness
	if child.DomesticGeneration > 0 {
		child.OwnerID = mother.OwnerID
		child.PenID = mother.PenID
		if isLivestock(mother) {
			mother.MilkUntil = e.tick + 130
			mother.NextMilkDay = e.tick + 7
		}
	}
	mother.Pregnancy = nil
	mother.Brain.Courtship = nil
	mother.Brain.Behavior = "Caring for offspring"
	return child
}
