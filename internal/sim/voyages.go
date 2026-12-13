package sim

import (
	"math"
	"slices"

	"islandsim/internal/world"
)

func (e *Engine) voyageInvitationLocked(c *Citizen) *Citizen {
	if c.Mind.InviteUntil < e.tick {
		return nil
	}
	leader := e.citizenByID[c.Mind.InviteFrom]
	if leader == nil || leader.ExpeditionID == 0 || c.IslandID != leader.IslandID || !leader.HasTarget || leader.ReturningHome || leader.Health <= 0 {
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
		cx, cy, found := e.world.FindCoastNear(rx, ry, c.IslandID)
		if dock := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "dock"); dock != nil && !dock.OnFire {
			if _, _, water := e.world.FindAdjacentWater(dock.X, dock.Y); water &&
				(!found || math.Hypot(c.X-float64(dock.X), c.Y-float64(dock.Y)) <= math.Hypot(c.X-float64(cx), c.Y-float64(cy))+8) {
				cx, cy, found = dock.X, dock.Y, true
			}
		}
		if !found {
			e.voyageOutcome.NoRoute++
			m.VoyageUntil = e.tick + 60
			return false
		}
		m.DepartX, m.DepartY = cx, cy
		x, y, ok := e.chooseForeignCoastLocked(c)
		if !ok {
			e.voyageOutcome.NoRoute++
			m.VoyageUntil = e.tick + 60
			return false
		}
		c.ExpeditionID = e.nextExpeditionID
		e.nextExpeditionID++
		c.TargetX, c.TargetY = float64(x), float64(y)
		m.Plan = "Explore beyond the island"
		if settlementAppeal >= 26 || desire > 60 {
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
	other.Mind.InviteUntil = e.tick + 120
}

func (e *Engine) decideSettlementLocked(c *Citizen, coast *world.Tile) bool {
	m := c.Mind
	pull, _ := e.migrationPullLocked(c)
	if m.Plan == "Seek a new home" {
		pull += 22
	}
	// Arriving together can make staying attractive. Each traveler still evaluates the site.
	for _, id := range []int{c.SpouseID, c.MotherID, c.FatherID} {
		if relative := e.citizenByID[id]; relative != nil && e.companionNearLandingLocked(c, relative, coast) {
			pull += 19
		}
	}
	for id, relation := range m.Relationships {
		if relation.Affinity >= 25 {
			if friend := e.citizenByID[id]; friend != nil && e.companionNearLandingLocked(c, friend, coast) {
				pull += 9
			}
		}
	}
	pull += math.Min(18, coast.Food*0.45) + math.Min(10, c.FoodStock*0.50)
	if !e.discoveredIslands[coast.IslandID] {
		pull += c.Traits.Ambition*16 + c.Genome.MobilityDrive*8
	}
	if c.HomeID > 0 && c.Happiness > 55 {
		pull -= 15
	}
	return pull >= 57+m.roll()*44
}

func (e *Engine) companionNearLandingLocked(c, other *Citizen, coast *world.Tile) bool {
	return other.Health > 0 && (other.IslandID == coast.IslandID ||
		c.ExpeditionID != 0 && other.ExpeditionID == c.ExpeditionID && other.OnBoat && !other.ReturningHome &&
			math.Hypot(other.X-float64(coast.X), other.Y-float64(coast.Y)) <= 14)
}

func voyageReachedLand(c *Citizen, x, y int) bool {
	if len(c.SeaPath) == 0 {
		return c.HasTarget && float64(x) == c.TargetX && float64(y) == c.TargetY
	}
	end := c.SeaPath[len(c.SeaPath)-1]
	return c.SeaPathIdx >= len(c.SeaPath)-1 && end == [2]int{x, y}
}

type VoyageOutcome struct {
	NoRoute   int `json:"noRoute"`
	Abandoned int `json:"abandoned"`
	Landed    int `json:"landed"`
	Declined  int `json:"declined"`
}

type SettlementFounder struct {
	CitizenID int    `json:"citizenId"`
	Name      string `json:"name"`
	Origin    int    `json:"originIslandId"`
	Year      int    `json:"year"`
}

func (e *Engine) gatherVoyageProvisionsLocked(c *Citizen, x, y int) {
	c.GoalLabel = "Gathering provisions for a voyage"

	fx, fy, ok := e.findNearbyTile(x, y, 16, c.IslandID, func(tile *world.Tile) bool {
		return e.world.IsWalkable(tile.X, tile.Y) && tile.Food >= 2
	})
	if !ok {
		return
	}
	e.walkTowardLocked(c, float64(fx), float64(fy), .80)
	if math.Hypot(c.X-float64(fx), c.Y-float64(fy)) >= 1.5 {
		return
	}
	tile := e.world.At(fx, fy)
	food := min(tile.Food, 3+c.Traits.WorkEthic*2)
	tile.Food -= food
	c.FoodStock += food
	e.recordResearchEvidenceLocked(c, "forage", .007)
}

func (e *Engine) returnFromVoyageLocked(c *Citizen, rx, ry int) {
	c.ReturningHome = true
	c.SeaPath, c.SeaPathIdx = nil, 0
	c.HasTarget = false
	c.Mind.Plan = "Return home"
	home := [2]int{c.Mind.DepartX, c.Mind.DepartY}
	if tile := e.world.At(home[0], home[1]); tile == nil || tile.IslandID != c.IslandID || !e.world.IsBuildable(home[0], home[1]) {
		x, y, ok := e.world.FindCoastNear(rx, ry, c.IslandID)
		if !ok {
			return
		}
		home = [2]int{x, y}
	}
	c.TargetX, c.TargetY, c.HasTarget = float64(home[0]), float64(home[1]), true
}

func (e *Engine) finishVoyageLocked(c *Citizen, reward float64) {
	c.HasTarget = false
	c.ExpeditionID = 0
	c.Mind.VoyageDestination = 0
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
	type bearing struct {
		tile  *world.Tile
		score float64
	}
	var bearings []bearing
	seen := make(map[int]bool)
	wx, wy, water := e.world.FindAdjacentWater(m.DepartX, m.DepartY)
	if !water {
		return 0, 0, false
	}
	for range min(96, len(e.shoreline)) {
		idx := e.shoreline[int(m.roll()*float64(len(e.shoreline)))]
		tile := &e.world.Tiles[idx]
		if tile.IslandID == c.IslandID || seen[idx] {
			continue
		}
		seen[idx] = true
		distance := math.Hypot(float64(tile.X-m.DepartX), float64(tile.Y-m.DepartY))
		penalty := 2.4 / (1 + c.FoodStock/12)
		if !e.knowsPracticeLocked(c.IslandID, "sailing") {
			penalty *= 1.7
		}
		score := 20*m.roll() - distance*penalty
		if !tile.Discovered {
			score += 10 * c.Traits.Curiosity
		}
		bearings = append(bearings, bearing{tile, score})
	}
	slices.SortStableFunc(bearings, func(a, b bearing) int {
		if a.score > b.score {
			return -1
		}
		if a.score < b.score {
			return 1
		}
		return 0
	})
	for _, candidate := range bearings[:min(4, len(bearings))] {
		tile := candidate.tile
		path := e.world.FindSeaPath(wx, wy, tile.X, tile.Y)
		if len(path) >= 2 {
			return tile.X, tile.Y, true
		}
	}
	return 0, 0, false
}
