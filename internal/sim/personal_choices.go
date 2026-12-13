package sim

import (
	"fmt"
	"math"
)

func (e *Engine) canVoyageLocked(island int) bool {
	return e.knowsPracticeLocked(island, "dugout_canoes") || e.knowsPracticeLocked(island, "sailing")
}

func (e *Engine) evaluatePersonalChoicesLocked(c *Citizen, demand IslandDemand, scores *ActionScores) {
	m := c.Mind
	if m == nil || c.AgeYears() < 15 || c.Health < 45 || c.Energy < 28 || c.Food < 42 {
		return
	}
	scores[ActHusbandry] = e.husbandryScoreLocked(c)
	if a := e.followTamingPlanLocked(c); a != nil {
		scores[ActTame] = 40 + c.Traits.Curiosity*32 + c.Genome.FamilyDrive*21 + a.Brain.Bond*18
	}
	voyage, invited := e.migrationPullLocked(c)
	if e.canVoyageLocked(c.IslandID) && e.tick >= m.VoyageUntil && c.Health >= 58 && (c.FoodStock >= 4 || c.Food >= 68) {
		if c.Profession == ProfExplorer {
			voyage += 22
		}
		voyage += math.Min(12, c.FoodStock/2) + c.Traits.Ambition*6
		voyage += 52 * c.Traits.Curiosity * c.Traits.RiskTolerance * c.Genome.MobilityDrive
		scores[ActSail] = math.Max(0, voyage)
	}
	if e.hasTechLocked("stone_tools") && !invited {
		craft := 12 + c.Traits.WorkEthic*33 + c.Traits.Ambition*20 + float64(m.Skills[0])*0.20
		if c.Profession == ProfBuilder || c.Profession == ProfTrader || c.Profession == ProfEngineer {
			craft += 23
		}
		if demand.WorkshopCount == 0 && c.WoodStock < workshopWood && c.Profession != ProfBuilder {
			craft -= 16
		}
		if m.Plan == "Establish a workshop" {
			craft += 25
		}
		scores[ActWorkshop] = craft
		if m.Plan == "Find customers for the workshop" {
			scores[ActTrade] = math.Max(scores[ActTrade], 48+c.Traits.Social*33)
		}
	}
	rival := e.localRivalLocked(c)
	if rival == nil || e.tick < m.ConflictUntil {
		return
	}
	grievance := -float64(m.Relationships[rival.ID].Affinity)
	scores[ActReconcile] = grievance*0.60 + c.Traits.Morality*44 + c.Traits.Social*18 - 26
	if grievance >= 48 {
		scores[ActAttack] = grievance*0.93 + c.Traits.RiskTolerance*38 - c.Traits.Morality*87 - float64(demand.PoliceCount)*6
	}
}

func (e *Engine) localRivalLocked(c *Citizen) *Citizen {
	var rival *Citizen
	lowest := float32(-22)
	for id, memory := range c.Mind.Relationships {
		other := e.citizenByID[id]
		if other == nil || other.IslandID != c.IslandID || other.Health <= 0 ||
			other.OnBoat || other.VehicleID > 0 || other.JailedDays > 0 || other.AgeYears() < 15 ||
			math.Hypot(other.X-c.X, other.Y-c.Y) > 18 {
			continue
		}
		if memory.Affinity < lowest || (rival != nil && memory.Affinity == lowest && id < rival.ID) {
			lowest, rival = memory.Affinity, other
		}
	}
	return rival
}

func (e *Engine) executeRivalryLocked(c *Citizen) {
	other := e.localRivalLocked(c)
	if other == nil || c.Mind.ConflictUntil > e.tick {
		c.ClearGoal()
		return
	}
	e.leaveBuildingLocked(c)
	c.GoalLabel = c.Action.String() + " · " + other.FirstName
	e.walkTowardLocked(c, other.X, other.Y, 0.85)
	if math.Hypot(c.X-other.X, c.Y-other.Y) >= 1.7 {
		return
	}

	c.Mind.ConflictUntil = e.tick + 12
	c.ClearGoal()
	if c.Action == ActReconcile {
		trust := float64(other.Mind.Relationships[c.ID].Affinity)
		accept := 0.24 + other.Traits.Morality*0.55 + trust/200
		if other.Mind.roll() < accept {
			c.Mind.remember(other.ID, 22, e.tick)
			other.Mind.remember(c.ID, 20, e.tick)
			c.AddLog(e.year, "Made peace with "+other.FirstName)
			return
		}
		c.Mind.remember(other.ID, -3, e.tick)
		return
	}

	// An abstract simulation incident, resolved with health and community consequences.
	other.Health = math.Max(0, other.Health-32)
	other.Happiness = math.Max(0, other.Happiness-16)
	other.Mind.remember(c.ID, -55, e.tick)
	c.Mind.remember(other.ID, -9, e.tick)
	e.dayCrimes++
	e.crimeByIsland[c.IslandID] += 18
	c.AddLog(e.year, "Attacked "+other.FirstName+" after a feud")
	other.AddLog(e.year, "Was attacked by "+c.FirstName)
	if other.Health <= 0 {
		e.rivalryDeaths++
		e.addChronicleLocked("society", fmt.Sprintf("%s died after a feud with %s.", other.FullName(), c.FullName()))
	}
}

func (e *Engine) updateRelationshipLocked(c, other *Citizen) {
	compatibility := 1.0 - math.Abs(c.Traits.Morality-other.Traits.Morality) -
		math.Abs(c.Traits.Social-other.Traits.Social)*0.55
	delta := 0.6 + compatibility*2.1
	if compatibility < 0.45 {
		delta = -2.8
	}
	if c.Mind.roll() < 0.06 && c.ReligionID > 0 && other.ReligionID > 0 && c.ReligionID != other.ReligionID {
		delta -= c.Genome.TraditionBias * 8
	}
	c.Mind.remember(other.ID, delta, e.tick)
	other.Mind.remember(c.ID, delta*0.65, e.tick)

	if delta > 0 {
		for i := range c.Mind.Skills {
			if other.Mind.Skills[i]-c.Mind.Skills[i] > 12 {
				c.Mind.Skills[i] += 0.30
				c.Mind.MentorID = other.ID
			}
			if c.Mind.Skills[i]-other.Mind.Skills[i] > 12 {
				other.Mind.Skills[i] += 0.20
				other.Mind.MentorID = c.ID
			}
		}
	}
}
