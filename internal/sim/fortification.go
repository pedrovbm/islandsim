package sim

import (
	"fmt"
	"math"
)

type BoundarySegment struct {
	X      int  `json:"x"`
	Y      int  `json:"y"`
	Across bool `json:"across,omitempty"`
}

type Fortification struct {
	Condition int               `json:"condition"`
	Segments  []BoundarySegment `json:"segments"`
}

func (e *Engine) fortificationLocked(island int) *Building {
	for _, b := range e.buildings {
		if b.IslandID == island && b.Fortification != nil {
			return b
		}
	}
	return nil
}

func (e *Engine) fortificationLevelLocked() int {
	switch {
	case e.hasTechLocked("engineering") && e.hasTechLocked("civic_law"):
		return 3
	case e.hasTechLocked("masonry"):
		return 2
	default:
		return 1
	}
}

func (e *Engine) exposedSettlementLocked(island int) bool {
	id := e.islandPolity[island]
	if id == 0 {
		return false
	}
	for _, r := range e.relations {
		if r.PolityA != id && r.PolityB != id {
			continue
		}
		if r.ActiveWarID > 0 || (r.State == RelRivalry && r.TruceUntilYear < e.year) {
			return true
		}
	}
	return false
}

func (e *Engine) buildPerimeterLocked(island int, cx, cy int) []BoundarySegment {
	radius := 3
	for _, b := range e.buildings {
		if b.IslandID == island && isResidentialKind(b.Kind) {
			dist := max(max(b.X-cx, cx-b.X), max(b.Y-cy, cy-b.Y))
			if dist <= 9 {
				radius = max(radius, dist+1)
			}
		}
	}
	segments := make([]BoundarySegment, 0, radius*8)
	add := func(x, y int, across bool) {
		tile := e.world.At(x, y)
		if tile == nil || tile.IslandID != island || !e.world.IsWalkable(x, y) {
			return
		}
		key := y*e.world.Width + x
		// Roads and occupied sites remain open entrances.
		crossing := (across && x%BlockSize == 0) || (!across && y%BlockSize == 0)
		if e.roadByTile[key] == nil && e.buildingByTile[key] == nil && !crossing {
			segments = append(segments, BoundarySegment{X: x, Y: y, Across: across})
		}
	}
	for n := -radius; n <= radius; n++ {
		add(cx+n, cy-radius, true)
		add(cx+n, cy+radius, true)
		if n > -radius && n < radius {
			add(cx-radius, cy+n, false)
			add(cx+radius, cy+n, false)
		}
	}
	return segments
}

func (e *Engine) finishFortificationLocked(c *Citizen, b *Building, rx, ry int, techBonus float64) {
	level, repairing := 1, false
	var x, y int
	if b != nil {
		if b.OnFire {
			c.BuildProject = ProjectNone
			c.ClearGoal()
			return
		}
		level, x, y = b.Level+1, b.X, b.Y
		if b.Fortification.Condition < 65 {
			repairing, level = true, b.Level
		} else if level > e.fortificationLevelLocked() {
			c.BuildProject = ProjectNone
			c.ClearGoal()
			return
		}
	} else {
		var ok bool
		cx, cy := e.islandAnchorLocked(c.IslandID, rx, ry)
		x, y, ok = e.findBuildSiteLocked(cx, cy, c.IslandID, "fortification")
		if !ok {
			c.BuildProject = ProjectNone
			c.ClearGoal()
			return
		}
	}

	wood, stone := 20.0, 0.0
	if level > 1 {
		wood, stone = 12, float64(level*9)
	}
	if repairing {
		wood, stone = wood/2, stone/2
	}
	c.GoalLabel = "Constructing " + buildingDisplayName("fortification", level)
	if repairing {
		c.GoalLabel = "Repairing " + b.DisplayName()
	}
	if !e.ensureWoodLocked(c, rx, ry, wood, techBonus) {
		return
	}
	if c.StoneStock < stone {
		e.gatherStoneLocked(c, rx, ry, techBonus)
		return
	}
	e.walkTowardLocked(c, float64(x), float64(y), 0.78)
	if math.Hypot(c.X-float64(x), c.Y-float64(y)) >= 1.5 {
		return
	}

	c.WoodStock -= wood
	c.StoneStock -= stone
	if b == nil {
		b = e.createBuildingLocked("fortification", level, x, y, c.IslandID)
		b.Fortification = &Fortification{}
	}
	cx, cy := e.islandAnchorLocked(c.IslandID, x, y)
	b.Fortification = &Fortification{Condition: 100, Segments: e.buildPerimeterLocked(c.IslandID, cx, cy)}
	b.Level = level
	c.BuildProject = ProjectNone
	c.ClearGoal()
	e.dayGDP += 45
	e.recordResearchEvidenceLocked(c, "build", 0.42)
	if !repairing {
		e.addChronicleLocked("society", fmt.Sprintf("%s completed %s on Island #%d.", c.FullName(), b.DisplayName(), c.IslandID))
	}
}

// Protection modifies the game's resolved battle at the defended settlement.
func (e *Engine) settlementProtectionLocked(b *Building) float64 {
	if b == nil || b.OnFire || b.Fortification == nil {
		return 0
	}
	active := 0
	for _, segment := range b.Fortification.Segments {
		index := segment.Y*e.world.Width + segment.X
		if e.buildingByTile[index] == nil && e.roadByTile[index] == nil {
			active++
		}
	}
	coverage := math.Min(1, float64(active)/16)
	return float64(b.Level) * 0.17 * coverage * clamp(float64(b.Fortification.Condition)/100, 0, 1)
}
