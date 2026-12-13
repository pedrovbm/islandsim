package sim

import (
	"math"

	"islandsim/internal/world"
)

func (e *Engine) voyageInvitationLocked(c *Citizen) *Citizen {
	if c.Mind.InviteUntil < e.tick {
		return nil
	}
	leader := e.citizenByID[c.Mind.InviteFrom]
	if leader == nil || leader.ExpeditionID == 0 || c.IslandID != leader.IslandID || !leader.HasTarget {
		return nil
	}
	return leader
}

func (e *Engine) migrationPullLocked(c *Citizen) (float64, bool) {
	m := c.Mind
	friends, pressure := 0.0, 0.0
	for id, relation := range m.Relationships {
		other := e.citizenByID[id]
		if other == nil || other.IslandID != c.IslandID {
			continue
		}
		affinity := float64(relation.Affinity)
		friends += math.Max(0, affinity-18) / 95
		pressure += math.Max(0, -affinity-12) / 65
	}
	pull := c.Traits.Curiosity*35 + c.Traits.RiskTolerance*28 + c.Genome.MobilityDrive*30
	pull += math.Min(33, pressure*16) + (55-c.Happiness)*0.40 - math.Min(20, friends*8)
	if c.HomeID > 0 {
		pull -= 9
	}
	invited := e.voyageInvitationLocked(c) != nil
	if invited {
		affinity := float64(m.Relationships[m.InviteFrom].Affinity)
		if m.InviteFrom == c.SpouseID || m.InviteFrom == c.MotherID || m.InviteFrom == c.FatherID {
			affinity += 45
		}
		pull += clamp(affinity*0.48, -35, 44)
	}
	return pull, invited
}

func (e *Engine) planVoyageLocked(c *Citizen, rx, ry int) bool {
	m := c.Mind
	desire, invited := e.migrationPullLocked(c)
	settlementAppeal := (65-c.Happiness)*0.72 + c.Genome.MobilityDrive*23 + c.Traits.Ambition*13
	if c.HomeID == 0 {
		settlementAppeal += 16
	}
	settlementAppeal += math.Max(0, desire-60) * 0.70
	if invited {
		settlementAppeal += 5
	}
	if leader := e.voyageInvitationLocked(c); leader != nil {
		c.ExpeditionID = leader.ExpeditionID
		c.TargetX, c.TargetY = leader.TargetX, leader.TargetY
		m.DepartX, m.DepartY = leader.Mind.DepartX, leader.Mind.DepartY
		m.InviteFrom, m.InviteUntil = 0, 0
		m.Plan = "Travel with " + leader.FirstName
	} else {
		if dock := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "dock"); dock != nil {
			m.DepartX, m.DepartY = dock.X, dock.Y
		} else {
			cx, cy, found := e.world.FindCoastNear(rx, ry, c.IslandID)
			if !found {
				m.VoyageUntil = e.tick + 60
				return false
			}
			m.DepartX, m.DepartY = cx, cy
		}
		x, y, ok := e.chooseForeignCoastLocked(c)
		if !ok {
			m.VoyageUntil = e.tick + 60
			return false
		}
		c.ExpeditionID = e.nextExpeditionID
		e.nextExpeditionID++
		c.TargetX, c.TargetY = float64(x), float64(y)
		m.Plan = "Explore beyond the island"
		if desire, _ := e.migrationPullLocked(c); desire > 60 {
			for id, relationship := range m.Relationships {
				if relationship.Affinity >= 25 {
					e.inviteOnVoyageLocked(c, id)
				}
			}
			e.inviteOnVoyageLocked(c, c.SpouseID)
			for _, id := range c.ChildrenIDs {
				e.inviteOnVoyageLocked(c, id)
			}
			e.inviteOnVoyageLocked(c, c.MotherID)
			e.inviteOnVoyageLocked(c, c.FatherID)
		}
	}
	if settlementAppeal >= 24+m.roll()*32 {
		m.Plan = "Seek a new home"
	}
	c.HasTarget = true
	m.PlanUntil = e.tick + 120
	reason := "Curiosity and supplies made a voyage appealing"
	if invited {
		reason = "Someone nearby invited the resident on a voyage"
	} else if desire > 64 {
		reason = "Conditions at home raised the appeal of leaving"
	}
	e.recordDecisionLocked(c, "Voyage", m.Plan, reason)
	e.voyagesPlanned++
	return true
}

func (e *Engine) inviteOnVoyageLocked(c *Citizen, id int) {
	other := e.citizenByID[id]
	if other == nil || other.IslandID != c.IslandID || other.AgeYears() < 15 || other.ExpeditionID > 0 ||
		other.OnBoat || other.JailedDays > 0 || math.Hypot(other.X-c.X, other.Y-c.Y) > 20 {
		return
	}
	if other.Mind.InviteUntil > e.tick {
		return
	}
	other.Mind.InviteFrom = c.ID
	other.Mind.InviteUntil = e.tick + 30
}

func (e *Engine) decideSettlementLocked(c *Citizen, coast *world.Tile) bool {
	m := c.Mind
	pull, _ := e.migrationPullLocked(c)
	if m.Plan == "Seek a new home" {
		pull += 22
	}
	// Arriving together can make staying attractive. Each traveler still evaluates the site.
	for _, id := range []int{c.SpouseID, c.MotherID, c.FatherID} {
		if relative := e.citizenByID[id]; relative != nil && relative.IslandID == coast.IslandID {
			pull += 19
		}
	}
	for id, relation := range m.Relationships {
		if relation.Affinity >= 25 {
			if friend := e.citizenByID[id]; friend != nil && friend.IslandID == coast.IslandID {
				pull += 9
			}
		}
	}
	pull += math.Min(18, coast.Food*0.45) + math.Min(10, c.FoodStock*0.50)
	if c.HomeID > 0 && c.Happiness > 55 {
		pull -= 15
	}
	return pull >= 57+m.roll()*44
}

func (e *Engine) returnFromVoyageLocked(c *Citizen, rx, ry int) {
	c.ReturningHome = true
	c.SeaPath, c.SeaPathIdx = nil, 0
	c.HasTarget = false
	c.Mind.Plan = "Return home"
	if dock := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "dock"); dock != nil {
		c.TargetX, c.TargetY, c.HasTarget = float64(dock.X), float64(dock.Y), true
	} else if lx, ly, ok := e.world.FindNearestLand(rx, ry, c.IslandID); ok {
		c.TargetX, c.TargetY, c.HasTarget = float64(lx), float64(ly), true
	}
}

func (e *Engine) finishVoyageLocked(c *Citizen, reward float64) {
	c.HasTarget = false
	c.ExpeditionID = 0
	c.Mind.Plan = ""
	c.Mind.PlanUntil = 0
	c.Mind.VoyageUntil = e.tick + 28 + uint64(c.Mind.roll()*42)
	c.Mind.learn(mindArm(ActSail), c.mindContext(), reward)
	c.ClearGoal()
}

func (e *Engine) chooseForeignCoastLocked(c *Citizen) (int, int, bool) {
	if e.shoreline == nil {
		e.shoreline = make([]int, 0)
		for i := range e.world.Tiles {
			tile := &e.world.Tiles[i]
			if tile.IslandID > 0 && e.world.IsBuildable(tile.X, tile.Y) {
				if _, _, coast := e.world.FindAdjacentWater(tile.X, tile.Y); coast {
					e.shoreline = append(e.shoreline, i)
				}
			}
		}
	}

	// The navigator samples bearings. Shorter crossings are favored when supplies are scarce.
	m := c.Mind
	var destination *world.Tile
	best := math.Inf(-1)
	for range min(48, len(e.shoreline)) {
		tile := &e.world.Tiles[e.shoreline[int(m.roll()*float64(len(e.shoreline)))]]
		if tile.IslandID == c.IslandID {
			continue
		}
		distance := math.Hypot(float64(tile.X-m.DepartX), float64(tile.Y-m.DepartY))
		penalty := 2.4 / (1 + c.FoodStock/12)
		if !e.hasTechLocked("sailing") {
			penalty *= 1.7
		}
		score := 20*m.roll() - distance*penalty
		if !tile.Discovered {
			score += 10 * c.Traits.Curiosity
		}
		if score > best {
			destination, best = tile, score
		}
	}
	if destination == nil {
		return 0, 0, false
	}
	return destination.X, destination.Y, true
}
