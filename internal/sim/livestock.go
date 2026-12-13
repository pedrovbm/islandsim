package sim

import (
	"fmt"
	"math"
	"slices"

	"islandsim/internal/world"
)

type LivestockPen struct {
	OwnerID int     `json:"ownerId"`
	HomeID  int     `json:"homeId"`
	Fodder  float64 `json:"fodder"`
	Milk    int     `json:"milk"`
	Culls   int     `json:"culls"`
}

func isLivestock(a *Animal) bool {
	return a.Species == "goat" || wildlifeLineage(a.Species) == "aurochs"
}

func insidePen(b *Building, x, y int) bool {
	return x >= b.X-1 && x <= b.X+1 && y >= b.Y-1 && y <= b.Y+1
}

func (e *Engine) animalPenLocked(a *Animal) *Building {
	b := e.buildingByID[a.PenID]
	if b == nil || b.Pen == nil || b.Pen.OwnerID != a.OwnerID || a.OwnerID == 0 ||
		b.IslandID != a.IslandID || !activeWildlifeFence(b) {
		return nil
	}
	return b
}

func (e *Engine) livePenLocked(c *Citizen) *Building {
	for _, b := range e.buildings {
		if b.Pen != nil && b.Pen.HomeID == c.HomeID && b.Pen.OwnerID == c.ID && b.IslandID == c.IslandID && !b.OnFire {
			return b
		}
	}
	return nil
}

func (e *Engine) selectPenSiteLocked(home *Building) (int, int, bool) {
	best, bx, by := 1e9, 0, 0
	for y := home.Y - 12; y <= home.Y+12; y++ {
		for x := home.X - 12; x <= home.X+12; x++ {
			distance := math.Hypot(float64(x-home.X), float64(y-home.Y))
			if distance < 4 || distance >= best || !e.clearPenEdgesLocked(x, y, home.IslandID) {
				continue
			}
			ok := true
			for yy := y - 1; yy <= y+1 && ok; yy++ {
				for xx := x - 1; xx <= x+1; xx++ {
					t := e.world.At(xx, yy)
					if t == nil || t.IslandID != home.IslandID || !t.Discovered ||
						(t.Biome != world.BiomePlains && t.Biome != world.BiomeHills) ||
						e.buildingByTile[yy*e.world.Width+xx] != nil || e.roadByTile[yy*e.world.Width+xx] != nil ||
						e.inLivestockPenLocked(xx, yy, home.IslandID) {
						ok = false
						break
					}
				}
			}
			if ok {
				best, bx, by = distance, x, y
			}
		}
	}
	return bx, by, best < 1e9
}

func (e *Engine) clearPenEdgesLocked(x, y, island int) bool {
	for offset := -1; offset <= 1; offset++ {
		for _, p := range [4][2]int{{x + offset, y - 2}, {x + offset, y + 2}, {x - 2, y + offset}, {x + 2, y + offset}} {
			tile := e.world.At(p[0], p[1])
			if tile == nil || tile.IslandID != island || !e.world.IsWalkable(p[0], p[1]) {
				return false
			}
		}
	}
	return true
}

func (e *Engine) inLivestockPenLocked(x, y, island int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if e.world.At(x+dx, y+dy) == nil {
				continue
			}
			b := e.buildingByTile[(y+dy)*e.world.Width+x+dx]
			if b != nil && b.Pen != nil && b.IslandID == island {
				return true
			}
		}
	}
	return false
}

func (e *Engine) livestockScoreLocked(c *Citizen) float64 {
	animals := e.ownedWildlife[c.ID]
	n := 0
	for _, a := range animals {
		if isLivestock(a) && a.IslandID == c.IslandID && a.Brain.Health > 0 && !a.Traveling {
			n++
		}
	}
	if n == 0 {
		return 0
	}
	pen := e.livePenLocked(c)
	if pen == nil && !e.knowsPracticeLocked(c.IslandID, timberFraming) {
		return 0
	}
	if pen == nil && c.Mind != nil && c.Mind.PenUntil > e.tick {
		return 0
	}
	need := 0.0
	if pen == nil || pen.Fortification.Condition == 0 {
		need = 12
	} else {
		for _, a := range animals {
			if isLivestock(a) && a.IslandID == c.IslandID &&
				(a.PenID != pen.ID || a.Brain.Satiety < 65 && pen.Pen.Fodder < 10 || a.MilkUntil > e.tick && a.NextMilkDay <= e.tick) {
				need += 7
			}
		}
		if need == 0 {
			return 0
		}
	}
	return 14 + c.Traits.WorkEthic*28 + c.Genome.FamilyDrive*27 + max(0, min(25, need))
}

func (e *Engine) tendLivestockLocked(c *Citizen, home *Building) bool {
	pen := e.livePenLocked(c)
	x, y := int(math.Round(c.X)), int(math.Round(c.Y))
	if pen == nil {
		bx, by, ok := e.selectPenSiteLocked(home)
		if !ok {
			c.Mind.PenUntil = e.tick + 120
			return false
		}
		c.GoalLabel = "Building a household livestock pen"
		if !e.ensureWoodLocked(c, x, y, 12, 1) {
			return true
		}
		e.walkTowardLocked(c, float64(bx), float64(by), .82)
		if math.Hypot(c.X-float64(bx), c.Y-float64(by)) > 1.5 {
			return true
		}
		c.WoodStock -= 12
		pen = e.createBuildingLocked("livestock_pen", 1, bx, by, c.IslandID)
		pen.Pen = &LivestockPen{OwnerID: c.ID, HomeID: home.ID}
		pen.Fortification = &Fortification{Condition: 100, Edges: true, Segments: e.perimeterEdgesLocked(bx, by, 1)}
		e.clearFencedWildlifeLocked(e.wildlifeBarriersLocked())
		e.recordDecisionLocked(c, "Husbandry", "Built a livestock pen", "Used learned timber framing to protect household animals")
		e.recordResearchEvidenceLocked(c, "build", .35)
	} else {
		c.GoalLabel = "Tending the household herd"
		if pen.Fortification.Condition == 0 {
			if !e.ensureWoodLocked(c, x, y, 6, 1) {
				return true
			}
		}
		e.walkTowardLocked(c, float64(pen.X), float64(pen.Y), .82)
		if math.Hypot(c.X-float64(pen.X), c.Y-float64(pen.Y)) > 2 {
			return true
		}
		if pen.Fortification.Condition == 0 {
			c.WoodStock -= 6
			pen.Fortification.Condition = 100
		}
	}
	e.learnPracticeLocked(c.IslandID, stockkeeping, "Livestock Keeping", "herd care by "+c.FullName())
	if home.Household == nil {
		home.Household = &HouseholdStock{}
	}
	if pen.Pen.Fodder < 18 && c.FoodStock > 6 {
		bags := min(6, c.FoodStock-6)
		pen.Pen.Fodder += bags
		c.FoodStock -= bags
	}
	kept := 0
	var surplus *Animal
	breeders := e.breedingPairLocked(c, false)
	for _, a := range e.ownedWildlife[c.ID] {
		if !isLivestock(a) || a.IslandID != c.IslandID || a.Traveling || a.Brain.Health <= 0 {
			continue
		}
		if kept >= 6 {
			if a != breeders[0] && a != breeders[1] && a.Pregnancy == nil &&
				a.AgeDays >= kindForAnimal(a.Species).maturity && a.MilkUntil <= e.tick {
				surplus = a
			}
			continue
		}
		a.PenID = pen.ID
		kept++
		if insidePen(pen, a.X, a.Y) && a.MilkUntil > e.tick && a.NextMilkDay <= e.tick && a.Brain.Satiety >= 60 &&
			home.Household.Food < float64(home.Capacity()*4) {
			a.NextMilkDay = e.tick + 7
			home.Household.Food++
			pen.Pen.Milk++
		}
	}
	if surplus != nil && breeders[0] != nil && c.FoodStock < 3 && home.Household.Food < 2 &&
		animalDistance(surplus.X, surplus.Y, pen.X, pen.Y) <= 9 &&
		c.choiceNoise(e.rng) < (1-c.Traits.Morality)*.36 {
		surplus.Brain.Health = 0
		c.MeatStock += 8
		pen.Pen.Culls++
		e.recordWildlifeEventLocked(surplus, wildlifeHunting)
		e.recordDecisionLocked(c, "Husbandry", "Butchered a surplus "+surplus.Species, "Food was scarce and the herd could retain its breeding pair")
	}
	c.Energy = max(0, c.Energy-3)
	e.recordResearchEvidenceLocked(c, "farm", .004)
	return true
}

func (e *Engine) inheritLivestockPenLocked(keeper *Citizen) {
	pen := e.livePenLocked(keeper)
	if pen == nil {
		return
	}
	home := e.buildingByID[pen.Pen.HomeID]
	if home == nil || home.OnFire {
		return
	}
	for _, id := range home.Occupants {
		heir := e.citizenByID[id]
		if heir == nil || heir.ID == keeper.ID || heir.AgeYears() < 15 || heir.Health <= 0 ||
			heir.OnBoat || heir.IslandID != pen.IslandID || heir.Genome.FamilyDrive+heir.Traits.WorkEthic < .75 {
			continue
		}
		pen.Pen.OwnerID = heir.ID
		for _, animal := range slices.Clone(e.ownedWildlife[keeper.ID]) {
			if animal.PenID == pen.ID && !animal.Traveling && animal.IslandID == pen.IslandID {
				e.assignWildlifeOwnerLocked(animal, heir.ID)
				animal.PenID = pen.ID
			}
		}
		heir.AddLog(e.year, "Chose to take over the household livestock pen")
		return
	}
}

func (e *Engine) stepPennedAnimalLocked(a *Animal, kind animalKind, pen *Building, barriers *wildlifeBarriers) {
	if !insidePen(pen, a.X, a.Y) {
		a.Brain.Behavior = "Heading to the livestock pen"
		e.moveAnimalWithBarriersLocked(a, pen.X, pen.Y, barriers)
		return
	}
	if a.Brain.Satiety < 62 && pen.Pen.Fodder >= .5 {
		pen.Pen.Fodder -= .5
		a.Brain.Satiety = min(100, a.Brain.Satiety+18)
		a.Brain.Behavior = "Eating stored fodder"
		return
	}
	if a.Brain.Satiety < 74 && e.seekAnimalFoodLocked(a, kind, barriers) {
		return
	}
	a.Brain.Behavior = fmt.Sprintf("Resting in the %s pen", a.Species)
}
