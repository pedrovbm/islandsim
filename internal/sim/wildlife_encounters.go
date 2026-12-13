package sim

import "math"

func (e *Engine) considerWildlifeLocked(c *Citizen, grid map[animalCell][]*Animal) {
	if c.OnBoat || c.VehicleID > 0 || c.Indoors || c.ExpeditionID > 0 || len(grid) == 0 {
		return
	}
	looking := c.AgeYears() >= 15 && (c.Action == ActForage || c.Action == ActFarm || c.Action == ActWander) &&
		(e.tick+uint64(c.ID))%7 == 0
	threatened := c.LastWildlifeThreat > 0 && e.tick-c.LastWildlifeThreat <= 2
	x, y := int(math.Round(c.X)), int(math.Round(c.Y))
	var target *Animal
	action := c.Action
	best := 10
	nearbyAnimals(grid, &Animal{X: x, Y: y, IslandID: c.IslandID}, 3, func(a *Animal, distance int) {
		if a.OwnerID > 0 {
			return
		}
		if a.Brain.Dispersal != nil {
			return
		}
		wolfThreat := (a.Species == "wolf" || a.Species == "bear") && a.DomesticGeneration == 0 &&
			(threatened || a.Brain.Behavior == "Stalking a resident" || a.Brain.Behavior == "Attacking a resident")
		if wolfThreat && (c.AgeYears() < 15 || c.Traits.RiskTolerance < 0.75 || c.Health < 70) {
			if action != ActFlee || distance < best {
				target, best, action = a, distance, ActFlee
			}
			return
		}
		if !looking || action == ActFlee || distance >= best {
			return
		}
		kind := kindForAnimal(a.Species)
		hasOffering := e.hasTamingFoodLocked(c, a, kind)
		danger := a.Species == "bear" || a.Species == "boar" || (a.Species == "wolf" && a.Brain.Satiety < 62)
		switch {
		case kind.tame && hasOffering && c.Traits.Curiosity > 0.52 && c.Traits.Morality > 0.48:
			action = ActTame
		case danger && c.Traits.RiskTolerance < 0.48:
			action = ActFlee
		case c.FoodStock+c.MeatStock < 6 && c.Traits.RiskTolerance > 0.48 && c.Action == ActForage:
			action = ActHunt
		default:
			return
		}
		target, best = a, distance
	})
	if target != nil {
		c.Action = action
		c.AnimalTargetID = target.ID
		if c.Mind != nil {
			c.Mind.LastChoice = action.String()
			c.Mind.Reason = "Encountered a nearby " + target.Species
		}
	}
}

func (e *Engine) executeWildlifeActionLocked(c *Citizen) {
	if c.Action == ActTame && c.AnimalTargetID == 0 {
		if target := e.followTamingPlanLocked(c); target != nil {
			c.AnimalTargetID = target.ID
		} else {
			c.ClearGoal()
			return
		}
	}
	for _, a := range e.animals {
		if a.ID != c.AnimalTargetID || a.Brain.Health <= 0 || a.OwnerID > 0 || a.IslandID != c.IslandID {
			continue
		}
		x, y := float64(a.X), float64(a.Y)
		c.GoalLabel = c.Action.String() + " · " + a.Species
		if c.Action == ActFlee {
			dx, dy := c.X-x, c.Y-y
			if math.Hypot(dx, dy) < 0.1 {
				dx = 1
			}
			e.walkTowardLocked(c, c.X+dx*2, c.Y+dy*2, 1.1)
			break
		}
		e.walkTowardLocked(c, x, y, 0.9)
		if math.Hypot(c.X-x, c.Y-y) > 1.6 {
			break
		}
		if c.Action == ActTame {
			e.offerAnimalFoodLocked(c, a)
		} else if c.choiceNoise(e.rng) < 0.28+c.Traits.RiskTolerance*0.25 {
			a.Brain.Health = max(0, a.Brain.Health-32-c.Traits.WorkEthic*26)
			if a.Brain.Health == 0 {
				e.recordWildlifeEventLocked(a, wildlifeHunting)
				switch a.Species {
				case "deer", "boar", "goat", "aurochs", "cattle", "bear":
					c.MeatStock += 8
				default:
					c.MeatStock += 2
				}
				e.recordResearchEvidenceLocked(c, "forage", 0.02)
			}
		}
		break
	}
	c.AnimalTargetID = 0
}

func (e *Engine) offerAnimalFoodLocked(c *Citizen, a *Animal) {
	kind := kindForAnimal(a.Species)
	if !kind.tame {
		return
	}
	if !e.hasTamingFoodLocked(c, a, kind) {
		return
	}

	// A resident who already keeps several hungry animals has little incentive to adopt another.
	companions := 0
	for _, other := range e.animals {
		if other.OwnerID == c.ID && other.Brain.Health > 0 {
			companions++
		}
	}
	if companions >= 2 && c.choiceNoise(e.rng) > 1/float64(companions+1) {
		return
	}
	if kind.diet == "carnivore" && c.MeatStock >= 1 {
		c.MeatStock--
	} else if kind.diet == "carnivore" {
		index, capacity, available := e.animalFoodAtLocked(a.X, a.Y, "small game")
		e.consumeAnimalFoodLocked(a, "small game", index, capacity, available, .7)
	} else {
		index, capacity, available := e.grassAtLocked(a.X, a.Y)
		e.consumeAnimalFoodLocked(a, "herbivore", index, capacity, available, .65)
	}
	a.Brain.Satiety = math.Min(100, a.Brain.Satiety+26)
	if a.Brain.BondID != c.ID || e.tick-a.Brain.LastBondDay > 90 {
		a.Brain.BondID, a.Brain.Bond = c.ID, 0
	}
	a.Brain.LastBondDay = e.tick
	a.Brain.Bond += 0.25 + (1-a.Brain.Boldness)*0.12
	a.Brain.Behavior = "Accepting food"
	if c.Mind != nil {
		c.Mind.TameFocusID, c.Mind.TameFocusUntil = a.ID, e.tick+24
	}
	if a.Brain.Bond >= 1 {
		if c.Mind != nil {
			c.Mind.TameFocusID = 0
		}
		e.assignWildlifeOwnerLocked(a, c.ID)
		a.DomesticGeneration = max(1, a.DomesticGeneration)
		a.Brain.Behavior = "Bonded with a companion"
		c.AddLog(e.year, "Bonded with a "+a.Species)
		e.recordDecisionLocked(c, "Husbandry", "Tamed a "+a.Species, "Patient feeding earned the animal’s trust")
	}
}

func (e *Engine) hasTamingFoodLocked(c *Citizen, a *Animal, kind animalKind) bool {
	if kind.diet == "carnivore" {
		if c.MeatStock >= 1 {
			return true
		}
		if a.Species == "wildcat" && c.Food > 50 {
			_, _, available := e.animalFoodAtLocked(a.X, a.Y, "small game")
			return available >= .7
		}
		return false
	}
	_, _, grass := e.grassAtLocked(a.X, a.Y)
	return grass >= .65
}

func (e *Engine) followTamingPlanLocked(c *Citizen) *Animal {
	if c.Mind == nil || c.Mind.TameFocusID == 0 || c.OnBoat || c.VehicleID > 0 || c.ExpeditionID > 0 ||
		e.tick > c.Mind.TameFocusUntil {
		return nil
	}
	for _, a := range e.animals {
		if a.ID == c.Mind.TameFocusID && a.IslandID == c.IslandID && a.Brain.Health > 0 &&
			a.OwnerID == 0 && !a.Traveling && a.Brain.Dispersal == nil &&
			math.Hypot(c.X-float64(a.X), c.Y-float64(a.Y)) <= 12 &&
			e.hasTamingFoodLocked(c, a, kindForAnimal(a.Species)) {
			return a
		}
	}
	return nil
}

func (e *Engine) considerTamingOpportunityLocked(c *Citizen, grid map[animalCell][]*Animal, scores *ActionScores) {
	if c.Mind == nil || c.HomeID == 0 || c.AgeYears() < 16 || c.OnBoat || c.ExpeditionID > 0 ||
		c.Health < 58 || c.Food < 49 || c.Energy < 30 || c.Traits.Curiosity+c.Genome.FamilyDrive < .90 ||
		len(e.ownedWildlife[c.ID]) >= 4 || (c.Mind.TameFocusID != 0 && e.tick <= c.Mind.TameFocusUntil) ||
		(e.tick+uint64(c.ID))%5 != 0 {
		return
	}
	probe := &Animal{X: int(math.Round(c.X)), Y: int(math.Round(c.Y)), IslandID: c.IslandID}
	best := 65.0
	var candidate *Animal
	nearbyAnimals(grid, probe, 8, func(a *Animal, distance int) {
		if (a.Species != "wildcat" && a.Species != "junglefowl") || a.OwnerID > 0 ||
			a.Brain.Dispersal != nil || !e.hasTamingFoodLocked(c, a, kindForAnimal(a.Species)) {
			return
		}
		score := float64(distance)
		if a.Species == "junglefowl" && c.Genome.FamilyDrive > .55 {
			score -= 9
		}
		for _, companion := range e.ownedWildlife[c.ID] {
			if wildlifeLineage(a.Species) == wildlifeLineage(companion.Species) && a.Sex != companion.Sex && !closeAnimalKin(a, companion) {
				score -= 14
				break
			}
		}
		if score < best {
			candidate, best = a, score
		}
	})
	if candidate != nil {
		c.Mind.TameFocusID, c.Mind.TameFocusUntil = candidate.ID, e.tick+12
		scores[ActTame] = 40 + c.Traits.Curiosity*35 + c.Genome.FamilyDrive*26
	}
}
