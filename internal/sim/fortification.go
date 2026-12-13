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
	Condition          int               `json:"condition"`
	Segments           []BoundarySegment `json:"segments"`
	Edges              bool              `json:"edges,omitempty"`
	LastWildlifeImpact uint64            `json:"lastWildlifeImpact,omitempty"`
}

// A segment lies on the south edge of its tile when Across is true, or the east edge otherwise.
func (s BoundarySegment) adjacentTile() (int, int) {
	if s.Across {
		return s.X, s.Y + 1
	}
	return s.X + 1, s.Y
}

func (e *Engine) fortificationLocked(island int) *Building {
	for _, b := range e.buildings {
		if b.IslandID == island && b.Kind == "fortification" && b.Fortification != nil {
			return b
		}
	}
	return nil
}

func (e *Engine) fortificationLevelLocked(island int) int {
	switch {
	case e.knowsPracticeLocked(island, "engineering") && e.knowsPracticeLocked(island, "masonry") && e.knowsPracticeLocked(island, "civic_law"):
		return 3
	case e.knowsPracticeLocked(island, "masonry"):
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
	return e.perimeterEdgesLocked(cx, cy, radius)
}

func (e *Engine) perimeterEdgesLocked(cx, cy, radius int) []BoundarySegment {
	segments := make([]BoundarySegment, 0, radius*8+4)
	add := func(x, y int, across bool) {
		segment := BoundarySegment{X: x, Y: y, Across: across}
		nx, ny := segment.adjacentTile()
		if e.world.At(x, y) != nil && e.world.At(nx, ny) != nil {
			segments = append(segments, segment)
		}
	}
	for n := -radius; n <= radius; n++ {
		add(cx+n, cy-radius-1, true)
		add(cx+n, cy+radius, true)
		add(cx-radius-1, cy+n, false)
		add(cx+radius, cy+n, false)
	}
	return segments
}

func (e *Engine) hydrateFortificationsLocked() {
	for _, b := range e.buildings {
		if b.Fortification == nil || b.Fortification.Edges {
			continue
		}
		cx, cy := e.islandAnchorLocked(b.IslandID, b.X, b.Y)
		radius := 3
		for _, segment := range b.Fortification.Segments {
			radius = max(radius, max(segment.X-cx, cx-segment.X, segment.Y-cy, cy-segment.Y))
		}
		b.Fortification = &Fortification{
			Condition: b.Fortification.Condition,
			Segments:  e.perimeterEdgesLocked(cx, cy, min(radius, 10)),
			Edges:     true,
		}
	}
}

func (e *Engine) stressTimberFenceLocked(a *Animal, b *Building) {
	if b.Level != 1 || a.Species != "boar" || a.AgeDays < kindForAnimal(a.Species).maturity ||
		a.Brain.Satiety >= 40 || e.tick < a.Brain.NextImpact {
		return
	}
	state := *b.Fortification
	if state.LastWildlifeImpact > 0 && e.tick-min(e.tick, state.LastWildlifeImpact) < 3 {
		return
	}
	a.Brain.NextImpact = e.tick + 20
	state.LastWildlifeImpact = e.tick
	state.Condition = max(0, state.Condition-2)
	b.Fortification = &state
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
		} else if level > e.fortificationLevelLocked(c.IslandID) {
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
	b.Fortification = &Fortification{Condition: 100, Segments: e.buildPerimeterLocked(c.IslandID, cx, cy), Edges: true}
	b.Level = level
	e.clearFencedWildlifeLocked(e.wildlifeBarriersLocked())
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
		nx, ny := segment.adjacentTile()
		from, to := e.world.At(segment.X, segment.Y), e.world.At(nx, ny)
		if from != nil && to != nil && from.IslandID == b.IslandID && to.IslandID == b.IslandID &&
			(e.world.IsWalkable(segment.X, segment.Y) || e.world.IsBridge(segment.X, segment.Y)) &&
			(e.world.IsWalkable(nx, ny) || e.world.IsBridge(nx, ny)) {
			active++
		}
	}
	coverage := math.Min(1, float64(active)/16)
	return float64(b.Level) * 0.17 * coverage * clamp(float64(b.Fortification.Condition)/100, 0, 1)
}
