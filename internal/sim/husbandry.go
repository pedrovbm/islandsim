package sim

import (
	"math"
	"slices"
)

func isFowl(a *Animal) bool {
	return wildlifeLineage(a.Species) == "junglefowl"
}

func (e *Engine) indexOwnedWildlifeLocked() {
	clear(e.ownedWildlife)
	for _, a := range e.animals {
		if a.OwnerID > 0 && a.Brain.Health > 0 {
			if e.ownedWildlife == nil {
				e.ownedWildlife = make(map[int][]*Animal)
			}
			e.ownedWildlife[a.OwnerID] = append(e.ownedWildlife[a.OwnerID], a)
		}
	}
}

func (e *Engine) assignWildlifeOwnerLocked(a *Animal, owner int) {
	if a.OwnerID == owner {
		return
	}
	previous := a.OwnerID
	if e.ownedWildlife == nil {
		e.ownedWildlife = make(map[int][]*Animal)
	}
	if previous > 0 {
		e.ownedWildlife[previous] = slices.DeleteFunc(e.ownedWildlife[previous], func(other *Animal) bool { return other == a })
	}
	a.OwnerID = owner
	a.PenID = 0
	if owner > 0 {
		e.ownedWildlife[owner] = append(e.ownedWildlife[owner], a)
	}
}

func (e *Engine) husbandryScoreLocked(c *Citizen) float64 {
	if c.HomeID == 0 || len(e.ownedWildlife[c.ID]) == 0 || c.Health < 52 || c.Food < 44 || c.Energy < 29 {
		return 0
	}
	var ready, hungry int
	for _, a := range e.ownedWildlife[c.ID] {
		if !isFowl(a) || a.Traveling || a.IslandID != c.IslandID {
			continue
		}
		if a.Brain.Satiety < 59 {
			hungry++
		}
		if a.Sex == "female" && a.AgeDays >= kindForAnimal(a.Species).maturity && e.tick >= a.NextEggDay {
			ready++
		}
	}
	livestock := e.livestockScoreLocked(c)
	if ready+hungry == 0 {
		return livestock
	}
	return max(livestock, 19+c.Traits.WorkEthic*27+c.Genome.FamilyDrive*29+float64(min(5, ready+hungry))*7)
}

func (e *Engine) executeHusbandryLocked(c *Citizen) {
	home := e.buildingByID[c.HomeID]
	if home == nil || home.IslandID != c.IslandID || home.OnFire {
		c.ClearGoal()
		return
	}
	if e.livestockScoreLocked(c) > 0 && e.tendLivestockLocked(c, home) {
		return
	}
	c.GoalLabel = "Tending the household flock"
	e.walkTowardLocked(c, float64(home.X), float64(home.Y), .83)
	if math.Hypot(c.X-float64(home.X), c.Y-float64(home.Y)) > 2 {
		return
	}
	if home.Household == nil {
		home.Household = &HouseholdStock{}
	}
	pantry := home.Household
	tended, eggs := 0, 0
	for _, a := range e.ownedWildlife[c.ID] {
		if !isFowl(a) || a.Traveling || a.IslandID != c.IslandID || animalDistance(a.X, a.Y, home.X, home.Y) > 16 {
			continue
		}
		if a.Brain.Satiety < 65 && c.FoodStock >= 2 {
			c.FoodStock -= .75
			a.Brain.Satiety = min(100, a.Brain.Satiety+26)
			tended++
		}
		if a.Sex == "female" && a.AgeDays >= kindForAnimal(a.Species).maturity && a.Brain.Health >= 65 &&
			a.Brain.Satiety >= 52 && e.tick >= a.NextEggDay && pantry.Food < float64(home.Capacity()*4) {
			a.NextEggDay = e.tick + uint64(5+int(a.roll()*5))
			pantry.Food += 1
			pantry.EggsCollected++
			eggs++
		}
	}
	if eggs > 0 || tended > 0 {
		c.Energy = max(0, c.Energy-3)
		c.GoalLabel = "Feeding and collecting eggs"
		e.recordResearchEvidenceLocked(c, "farm", .004)
	}
	if e.tick >= c.Mind.LastHusbandryDecision+90 && eggs+tended > 0 {
		c.Mind.LastHusbandryDecision = e.tick
		e.recordDecisionLocked(c, "Husbandry", "Tended household fowl", "The flock needed feed or had eggs ready for the pantry")
	}
}

func healthyBreedingAnimal(a *Animal, owner *Citizen) bool {
	return a.OwnerID == owner.ID && a.IslandID == owner.IslandID && !a.Traveling &&
		a.DomesticGeneration > 0 && a.AgeDays >= kindForAnimal(a.Species).maturity &&
		a.Brain.Health > 65 && a.Brain.Satiety > 40 && a.Pregnancy == nil &&
		(isFowl(a) || isLivestock(a) || wildlifeLineage(a.Species) == "wildcat" || wildlifeLineage(a.Species) == "wolf")
}

func (e *Engine) breedingPairLocked(owner *Citizen, surplus bool) [2]*Animal {
	animals := e.ownedWildlife[owner.ID]
	for _, female := range animals {
		if female.Sex != "female" || !healthyBreedingAnimal(female, owner) {
			continue
		}
		for _, male := range animals {
			if male.Sex != "male" || !healthyBreedingAnimal(male, owner) ||
				!breedsTogether(female, male) || closeAnimalKin(female, male) {
				continue
			}
			if !surplus || retainBreedingPair(owner, animals, female, male) {
				return [2]*Animal{female, male}
			}
		}
	}
	return [2]*Animal{}
}

func retainBreedingPair(owner *Citizen, animals []*Animal, removedFemale, removedMale *Animal) bool {
	for _, female := range animals {
		if female == removedFemale || female.Sex != "female" || !healthyBreedingAnimal(female, owner) || !breedsTogether(removedFemale, female) {
			continue
		}
		for _, male := range animals {
			if male != removedMale && male.Sex == "male" && healthyBreedingAnimal(male, owner) &&
				breedsTogether(female, male) && !closeAnimalKin(female, male) {
				return true
			}
		}
	}
	return false
}

func (e *Engine) tradeBreedingPairLocked(buyer *Citizen) bool {
	if buyer.HomeID == 0 || buyer.AgeYears() < 18 || buyer.Food < 55 ||
		len(e.ownedWildlife[buyer.ID]) > 2 || buyer.Genome.FamilyDrive+buyer.Traits.Social < .91 ||
		(e.tick+uint64(buyer.ID))%67 != 0 {
		return false
	}
	for _, seller := range e.citizens {
		if seller.ID == buyer.ID || seller.IslandID != buyer.IslandID || seller.Health <= 0 ||
			!canTrade(seller) || math.Hypot(seller.X-buyer.X, seller.Y-buyer.Y) > 8 || len(e.ownedWildlife[seller.ID]) < 4 {
			continue
		}
		pair := e.breedingPairLocked(seller, true)
		if pair[0] == nil || buyer.choiceNoise(e.rng) > .55 || seller.choiceNoise(e.rng) > .35+seller.Traits.Social*.4 {
			continue
		}
		if e.hasTechLocked("currency") {
			if buyer.Wealth < 22 {
				continue
			}
			buyer.Wealth -= 12
			seller.Wealth += 12
		} else {
			if buyer.FoodStock < 9 {
				continue
			}
			buyer.FoodStock -= 4
			seller.FoodStock += 4
		}
		for _, a := range pair {
			e.assignWildlifeOwnerLocked(a, buyer.ID)
			a.Brain.Behavior = "Joining another household"
		}
		e.dayGDP += 12
		e.recordDecisionLocked(buyer, "Husbandry", "Bought a pair of "+pair[0].Species, "Could afford to establish a breeding pair at home")
		e.recordDecisionLocked(seller, "Husbandry", "Sold a pair of "+pair[0].Species, "The household kept another breeding pair")
		return true
	}
	return false
}

func (e *Engine) loadVoyageAnimalsLocked(c *Citizen, x, y int) {
	if c.Mind.Plan != "Seek a new home" || c.FoodStock < 7 || c.Genome.FamilyDrive+c.Traits.Curiosity < .99 {
		return
	}
	pair := e.breedingPairLocked(c, false)
	home := e.buildingByID[c.HomeID]
	if pair[0] == nil || home == nil ||
		animalDistance(pair[0].X, pair[0].Y, home.X, home.Y) > 25 ||
		animalDistance(pair[1].X, pair[1].Y, home.X, home.Y) > 25 {
		return
	}
	for _, a := range pair {
		a.PenID = 0
		a.X, a.Y, a.Traveling = x, y, true
		a.Brain.Behavior = "Traveling with a breeding pair"
	}
	c.FoodStock -= 2
	e.recordDecisionLocked(c, "Voyage", "Boarded with a pair of "+pair[0].Species, "Planned to establish a household on another island")
}
