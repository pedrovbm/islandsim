package sim

import (
	"math"
)

func earlyCivicBuilding(kind string) bool {
	switch kind {
	case "police", "school", "university", "city_hall", "fire_station", "dock", "market", "hospital", "guild_hall", "tavern", "theater":
		return true
	}
	return false
}

func (b *Building) architectureName() string {
	switch b.Architecture {
	case "framed":
		return "Timber frame"
	case "stone":
		return "Stone masonry"
	case "estate":
		return "Traditional estate"
	case "steam":
		return "Steam machinery"
	case "modern":
		return "Electrical-era construction"
	default:
		return "Early timber and thatch"
	}
}

func (b *Building) architecturalDisplayName() string {
	switch b.Kind {
	case "hut":
		if b.Level == 1 && b.Architecture == "framed" {
			return "Timber-frame Cottage"
		}
		if b.Level == 2 {
			return "Stone House"
		}
	case "farm":
		if b.Level == 3 && b.Architecture != "steam" {
			return "Estate Farm"
		}
	case "police":
		if b.Architecture != "modern" {
			return "Town Watchhouse"
		}
	case "fire_station":
		if b.Architecture != "modern" {
			return "Fire Watch"
		}
	case "city_hall":
		if b.Architecture != "modern" {
			return "Council Hall"
		}
	case "school":
		if b.Architecture != "modern" {
			return "Schoolhouse"
		}
	}
	return buildingDisplayName(b.Kind, b.Level)
}

func (e *Engine) renovationTechniqueLocked(b *Building) (style, tech, name string) {
	switch {
	case b.Kind == "hut" && b.Level == 1 && b.Architecture != "framed":
		return "framed", timberFraming, "Timber Framing"
	case b.Kind == "farm" && b.Level == 3 && b.Architecture != "steam":
		return "steam", "steam_power", "Steam Power"
	case earlyCivicBuilding(b.Kind):
		switch b.Architecture {
		case "modern":
		case "stone":
			return "modern", "electricity", "Electricity"
		case "framed":
			if e.knowsPracticeLocked(b.IslandID, "electricity") && !e.knowsPracticeLocked(b.IslandID, "masonry") {
				return "modern", "electricity", "Electricity"
			}
			return "stone", "masonry", "Stone Masonry"
		default:
			return "framed", timberFraming, "Timber Framing"
		}
	}
	return "", "", ""
}

func (e *Engine) renovationAvailableLocked(b *Building) bool {
	_, tech, _ := e.renovationTechniqueLocked(b)
	return !b.OnFire && tech != "" && e.knowsPracticeLocked(b.IslandID, tech)
}

func (e *Engine) finishRenovationLocked(c *Citizen, x, y int, bonus float64) {
	target := e.buildingByID[c.HomeID]
	if target == nil || target.IslandID != c.IslandID || !e.renovationAvailableLocked(target) {
		target = nil
		for _, b := range e.buildings {
			if b.IslandID == c.IslandID && e.renovationAvailableLocked(b) &&
				(target == nil || math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y)) < math.Hypot(c.X-float64(target.X), c.Y-float64(target.Y))) {
				target = b
			}
		}
	}
	if target == nil {
		c.BuildProject = ProjectNone
		c.ClearGoal()
		return
	}
	style, _, technique := e.renovationTechniqueLocked(target)
	wood, stone := 6.0, 0.0
	switch style {
	case "stone":
		stone = 8
	case "modern", "steam":
		wood, stone = 12, 10
	}
	c.GoalLabel = "Renovating " + target.DisplayName()
	if !e.ensureWoodLocked(c, x, y, wood, bonus) {
		return
	}
	if c.StoneStock < stone {
		e.gatherStoneLocked(c, x, y, bonus)
		return
	}
	e.walkTowardLocked(c, float64(target.X), float64(target.Y), .78)
	if math.Hypot(c.X-float64(target.X), c.Y-float64(target.Y)) >= 1.5 {
		return
	}
	c.WoodStock -= wood
	c.StoneStock -= stone
	target.Architecture = style
	target.RenovatedYear = e.year
	c.Wealth += 8
	e.dayGDP += 20
	e.recordResearchEvidenceLocked(c, "build", .28)
	e.recordDecisionLocked(c, "Construction", "Renovated "+target.DisplayName(), "Applied "+technique+" using locally available materials")
	c.BuildProject = ProjectNone
	c.ClearGoal()
}
