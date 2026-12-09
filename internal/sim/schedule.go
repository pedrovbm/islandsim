package sim

import (
	"fmt"
	"math"
)

const (
	ScheduleWork    = "Workday"
	ScheduleLeisure = "Leisure Day"
	ScheduleRest    = "Rest Day"
)

func schedulePhaseFor(routineDay int) string {
	switch routineDay {
	case 5:
		return ScheduleLeisure
	case 6:
		return ScheduleRest
	default:
		return ScheduleWork
	}
}

func applyScheduleBias(c *Citizen, routineDay int, scores *ActionScores) {
	phase := schedulePhaseFor(routineDay)

	switch phase {
	case ScheduleWork:
		for _, act := range []Action{
			ActFarm, ActBuild, ActTrade, ActStudy, ActPatrol,
			ActHeal, ActTeach, ActAttendSchool, ActWorkFactory,
			ActWorkPower, ActWorkOffice, ActWorkOil, ActWorkGas,
		} {
			if scores[act] > 0 {
				scores[act] += 12.0
			}
		}
		if scores[ActWander] > 0 {
			scores[ActWander] *= 0.45
		}

	case ScheduleLeisure:
		if scores[ActLeisure] > 0 {
			scores[ActLeisure] += 30.0
		}
		if scores[ActSocialize] > 0 {
			scores[ActSocialize] += 18.0
		}
		if scores[ActWander] > 0 {
			scores[ActWander] *= 0.65
		}

	case ScheduleRest:
		if c.HomeID > 0 && scores[ActRest] > 0 {
			scores[ActRest] += 22.0
		}
		if scores[ActLeisure] > 0 {
			scores[ActLeisure] += 16.0
		}
		if c.ReligionID > 0 && scores[ActPreach] > 0 {
			scores[ActPreach] += 16.0
		}
		if scores[ActWander] > 0 {
			scores[ActWander] *= 0.55
		}
	}
}

func stepCitizenLeisureDrainLocked(c *Citizen) {
	if c.Leisure <= 0 && c.AgeDays == 0 {
		c.Leisure = 75
	}
	drain := 4.2
	switch c.Action {
	case ActLeisure, ActSocialize:
		drain = 0
	case ActRest, ActWander:
		drain = 1.4
	case ActWorkFactory, ActWorkPower, ActWorkOil, ActBuild:
		drain = 6.2
	case ActStudy, ActWorkOffice, ActFarm, ActForage:
		drain = 5.0
	case ActJailed:
		drain = 7.0
	}
	if !c.Genome.isZero() {
		drain *= 0.75 + c.Genome.LeisureDrive*0.50
	}
	c.Leisure = clamp(c.Leisure-drain, 0, 100)
}

func isOpenAirVenue(kind string) bool {
	return kind == "park" || kind == "campfire" || kind == "farm" || kind == "dock" || kind == "oil_rig"
}

func (e *Engine) enterBuildingLocked(c *Citizen, b *Building, label string) {
	if c == nil || b == nil || b.OnFire {
		return
	}
	if isOpenAirVenue(b.Kind) {
		c.Indoors = false
		c.IndoorBuildingID = 0
		c.IndoorPlace = ""
		if label != "" {
			c.GoalLabel = label
		}
		return
	}
	c.X = float64(b.X)
	c.Y = float64(b.Y)
	c.RiverBoat = false
	c.WalkPath = nil
	c.WalkPathIdx = 0
	c.Indoors = true
	c.IndoorBuildingID = b.ID
	c.IndoorPlace = b.DisplayName()
	if label != "" {
		c.GoalLabel = label
	} else {
		c.GoalLabel = "Inside " + b.DisplayName()
	}
}

func (e *Engine) leaveBuildingLocked(c *Citizen) {
	if c == nil || !c.Indoors {
		return
	}
	b := e.buildingByID[c.IndoorBuildingID]
	c.Indoors = false
	c.IndoorBuildingID = 0
	c.IndoorPlace = ""

	if b == nil {
		return
	}

	dirs := [4][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}
	for _, d := range dirs {
		nx, ny := b.X+d[0], b.Y+d[1]
		if nx >= 0 && ny >= 0 && nx < e.world.Width && ny < e.world.Height {
			if _, hasRoad := e.roadByTile[ny*e.world.Width+nx]; hasRoad {
				c.X = float64(nx)
				c.Y = float64(ny)
				return
			}
		}
	}
	for _, d := range dirs {
		nx, ny := b.X+d[0], b.Y+d[1]
		if canWalkOnFoot(e.world, nx, ny) {
			if _, hasBld := e.buildingByTile[ny*e.world.Width+nx]; !hasBld {
				c.X = float64(nx)
				c.Y = float64(ny)
				return
			}
		}
	}
}

func (e *Engine) syncIndoorPresenceLocked(c *Citizen) {
	if !c.Indoors {
		return
	}
	b := e.buildingByID[c.IndoorBuildingID]
	if b == nil || b.OnFire || c.OnBoat || c.VehicleID > 0 {
		e.leaveBuildingLocked(c)
		return
	}

	switch c.Action {
	case ActRest, ActWorkFactory, ActWorkPower, ActWorkOffice, ActWorkGas,
		ActStudy, ActTeach, ActAttendSchool, ActHeal, ActTrade,
		ActLeisure, ActPreach, ActJailed, ActWorkshop:
		if math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y)) > 2.2 {
			e.leaveBuildingLocked(c)
		}
	default:
		e.leaveBuildingLocked(c)
	}
}

func (e *Engine) executeLeisureLocked(c *Citizen, powerMult float64) {
	var venues []*Building
	for _, b := range e.buildings {
		if b.IslandID != c.IslandID || b.OnFire {
			continue
		}
		if isEntertainmentKind(b.Kind) || b.Kind == "campfire" || b.Kind == "market" {
			venues = append(venues, b)
		} else if b.Kind == "shrine" && c.ReligionID > 0 && b.ReligionID == c.ReligionID {
			venues = append(venues, b)
		}
	}

	if len(venues) == 0 {
		e.leaveBuildingLocked(c)
		if home := e.buildingByID[c.HomeID]; home != nil && home.IslandID == c.IslandID && !home.OnFire {
			c.GoalLabel = "Unwinding at home"
			e.travelToLocked(c, float64(home.X), float64(home.Y), 0.72, "Home")
			if c.VehicleID == 0 && math.Hypot(c.X-float64(home.X), c.Y-float64(home.Y)) < 1.8 {
				e.enterBuildingLocked(c, home, "Unwinding at home")
				c.Leisure = clamp(c.Leisure+16, 0, 100)
				c.Happiness = clamp(c.Happiness+1.5, 0, 100)
			}
			return
		}
		e.townStrollLocked(c)
		c.Leisure = clamp(c.Leisure+10, 0, 100)
		return
	}

	venue := venues[(c.ID+int(e.tick/20))%len(venues)]
	if c.Indoors && c.IndoorBuildingID != venue.ID {
		e.leaveBuildingLocked(c)
	}

	activityVerb := "Visiting"
	switch venue.Kind {
	case "stadium":
		activityVerb = "Watching match at"
	case "theater":
		activityVerb = "Watching show at"
	case "mall":
		activityVerb = "Shopping at"
	case "tavern":
		activityVerb = "Relaxing at"
	case "park":
		activityVerb = "Strolling in"
	case "campfire":
		activityVerb = "Sharing stories at"
	case "shrine":
		activityVerb = "Reflecting at"
	}

	c.GoalLabel = fmt.Sprintf("%s %s", activityVerb, venue.DisplayName())
	e.travelToLocked(c, float64(venue.X), float64(venue.Y), 0.76, venue.DisplayName())
	if c.VehicleID > 0 || math.Hypot(c.X-float64(venue.X), c.Y-float64(venue.Y)) >= 2.0 {
		return
	}

	if !isOpenAirVenue(venue.Kind) {
		e.enterBuildingLocked(c, venue, c.GoalLabel)
	}

	leisureGain := 18.0
	happyGain := 2.2
	ticketSpend := 0.0

	switch venue.Kind {
	case "stadium":
		leisureGain = 36.0 * (0.65 + 0.35*powerMult)
		happyGain = 5.0
		ticketSpend = 2.5
	case "mall":
		leisureGain = 30.0 * (0.65 + 0.35*powerMult)
		happyGain = 4.0
		ticketSpend = 3.0
	case "theater":
		leisureGain = 28.0 * (0.65 + 0.35*powerMult)
		happyGain = 3.8
		ticketSpend = 2.0
	case "tavern":
		leisureGain = 24.0
		happyGain = 3.0
		ticketSpend = 1.2
	case "park":
		leisureGain = 22.0
		happyGain = 2.6
	case "shrine":
		leisureGain = 20.0
		happyGain = 2.8
	}

	c.Leisure = clamp(c.Leisure+leisureGain, 0, 100)
	c.Happiness = clamp(c.Happiness+happyGain, 0, 100)
	c.Energy = clamp(c.Energy+4.0, 0, 100)

	if ticketSpend > 0 && c.Wealth >= ticketSpend {
		c.Wealth -= ticketSpend
		e.dayGDP += ticketSpend * 1.6
	}
	e.recordResearchEvidenceLocked(c, "social", 0.0018)
}

func (e *Engine) townStrollLocked(c *Citizen) {
	e.leaveBuildingLocked(c)

	if c.GoalX >= 0 && c.GoalY >= 0 {
		if math.Hypot(c.X-c.GoalX, c.Y-c.GoalY) < 1.4 {
			c.GoalX = -1
			c.GoalY = -1
			c.Leisure = clamp(c.Leisure+6, 0, 100)
			c.Happiness = clamp(c.Happiness+0.6, 0, 100)
		} else {
			c.GoalLabel = "Strolling through town"
			e.walkTowardLocked(c, c.GoalX, c.GoalY, 0.62)
			return
		}
	}

	if e.islandHasRoadsLocked(c.IslandID) {
		var localRoads []*Road
		for _, r := range e.roads {
			if r.IslandID != c.IslandID || r.Bridge {
				continue
			}
			d := math.Hypot(float64(r.X)-c.X, float64(r.Y)-c.Y)
			if d >= 2.0 && d <= 14.0 {
				localRoads = append(localRoads, r)
			}
		}
		if len(localRoads) > 0 {
			pick := localRoads[e.rng.Intn(len(localRoads))]
			c.GoalX = float64(pick.X)
			c.GoalY = float64(pick.Y)
			c.GoalLabel = "Walking along street"
			e.walkTowardLocked(c, c.GoalX, c.GoalY, 0.62)
			return
		}
	}

	ax, ay := e.islandAnchorLocked(c.IslandID, int(math.Round(c.X)), int(math.Round(c.Y)))
	for tries := 0; tries < 6; tries++ {
		tx := ax + e.rng.Intn(9) - 4
		ty := ay + e.rng.Intn(9) - 4
		if canWalkOnFoot(e.world, tx, ty) {
			if _, hasBld := e.buildingByTile[ty*e.world.Width+tx]; !hasBld {
				c.GoalX = float64(tx)
				c.GoalY = float64(ty)
				c.GoalLabel = "Visiting town center"
				e.walkTowardLocked(c, c.GoalX, c.GoalY, 0.60)
				return
			}
		}
	}
}

func (e *Engine) buildCitizenRenderLocked(c *Citizen) CitizenRender {
	var boat uint8
	if c.OnBoat {
		boat = 1
	} else if c.RiverBoat {
		boat = 2
	}
	return CitizenRender{
		ID:        c.ID,
		X:         math.Round(c.X*100) / 100,
		Y:         math.Round(c.Y*100) / 100,
		Prof:      c.Profession,
		Action:    c.Action,
		Child:     c.AgeYears() < 15,
		Sick:      c.SickDays > 0,
		Boat:      boat,
		ShipTier:  e.citizenShipTierLocked(c),
		Jailed:    c.JailedDays > 0,
		InVehicle: c.VehicleID > 0 || c.Indoors,
		Indoors:   c.Indoors,
	}
}
