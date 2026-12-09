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
		wolfThreat := a.Species == "wolf" && a.DomesticGeneration == 0 &&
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
		_, _, grass := e.grassAtLocked(a.X, a.Y)
		hasOffering := grass >= 0.65
		if kind.diet == "carnivore" {
			hasOffering = c.MeatStock >= 1
		}
		danger := a.Species == "boar" || (a.Species == "wolf" && a.Brain.Satiety < 62)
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
				switch a.Species {
				case "deer", "boar", "goat":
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
	grassIndex, capacity, grass := e.grassAtLocked(a.X, a.Y)
	if (kind.diet == "carnivore" && c.MeatStock < 1) || (kind.diet != "carnivore" && grass < 0.65) {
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
	if kind.diet == "carnivore" {
		c.MeatStock--
	} else {
		e.wildGrass[grassIndex] = grassUse{Missing: capacity - grass + 0.65, At: e.tick}
	}
	a.Brain.Satiety = math.Min(100, a.Brain.Satiety+26)
	if a.Brain.BondID != c.ID || e.tick-a.Brain.LastBondDay > 90 {
		a.Brain.BondID, a.Brain.Bond = c.ID, 0
	}
	a.Brain.LastBondDay = e.tick
	a.Brain.Bond += 0.25 + (1-a.Brain.Boldness)*0.12
	a.Brain.Behavior = "Accepting food"
	if a.Brain.Bond >= 1 {
		a.OwnerID = c.ID
		a.DomesticGeneration = max(1, a.DomesticGeneration)
		a.Brain.Behavior = "Bonded with a companion"
		c.AddLog(e.year, "Bonded with a "+a.Species)
	}
}
