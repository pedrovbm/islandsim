package sim

import (
	"fmt"
	"math"

	"islandsim/internal/world"
)

const wildlifeViewRadius = 6

// Wildlife incidents stay with an island across sessions.
type WildlifeIncidents struct {
	LastAttack uint64  `json:"lastAttack,omitempty"`
	Attacks    int     `json:"attacks,omitempty"`
	Fatalities int     `json:"fatalities,omitempty"`
	CropsEaten float64 `json:"cropsEaten,omitempty"`
	Structures int     `json:"structuresLost,omitempty"`
}

type wildlifeCitizenGrid map[[2]int][]*Citizen

func indexWildlifeCitizens(citizens []*Citizen) wildlifeCitizenGrid {
	grid := make(wildlifeCitizenGrid)
	for _, c := range citizens {
		if c.Health > 0 {
			key := [2]int{int(c.X) / 8, int(c.Y) / 8}
			grid[key] = append(grid[key], c)
		}
	}
	return grid
}

func (grid wildlifeCitizenGrid) nearby(x, y, radius int, visit func(*Citizen, float64) bool) {
	for yy := max(0, y-radius) / 8; yy <= (y+radius)/8; yy++ {
		for xx := max(0, x-radius) / 8; xx <= (x+radius)/8; xx++ {
			for _, c := range grid[[2]int{xx, yy}] {
				dx, dy := float64(x)-c.X, float64(y)-c.Y
				distance := dx*dx + dy*dy
				if c.Health > 0 && distance <= float64(radius*radius) && visit(c, distance) {
					return
				}
			}
		}
	}
}

type wildlifeSettlements struct {
	citizens    wildlifeCitizenGrid
	barriers    *wildlifeBarriers
	farmIslands map[int]bool
}

type wildlifeBarriers struct {
	edges    map[BoundarySegment]*Building
	enclosed map[[2]int]*Building
}

func activeWildlifeFence(wall *Building) bool {
	return wall != nil && !wall.OnFire && wall.Fortification != nil && wall.Fortification.Condition > 0
}

func (walls *wildlifeBarriers) at(x, y int) *Building {
	if walls != nil {
		if wall := walls.enclosed[[2]int{x, y}]; activeWildlifeFence(wall) {
			return wall
		}
	}
	return nil
}

func (walls *wildlifeBarriers) edge(x, y, nx, ny int) *Building {
	wall := walls.edges[BoundarySegment{X: min(x, nx), Y: min(y, ny), Across: x == nx}]
	if activeWildlifeFence(wall) {
		return wall
	}
	return nil
}

func (walls *wildlifeBarriers) crossing(x, y, nx, ny int) *Building {
	if walls == nil || (x == nx && y == ny) {
		return nil
	}
	if x == nx || y == ny {
		return walls.edge(x, y, nx, ny)
	}
	// A diagonal touches both routes around the corner post.
	if wall := walls.edge(x, y, nx, y); wall != nil {
		return wall
	}
	if wall := walls.edge(nx, y, nx, ny); wall != nil {
		return wall
	}
	if wall := walls.edge(x, y, x, ny); wall != nil {
		return wall
	}
	return walls.edge(x, ny, nx, ny)
}

func (walls *wildlifeBarriers) separates(x, y, tx, ty int) bool {
	for walls != nil && (x != tx || y != ty) {
		nx, ny := x+max(-1, min(1, tx-x)), y+max(-1, min(1, ty-y))
		if walls.crossing(x, y, nx, ny) != nil {
			return true
		}
		x, y = nx, ny
	}
	return false
}

func (e *Engine) wildlifeSettlementsLocked() wildlifeSettlements {
	sites := wildlifeSettlements{
		citizens: indexWildlifeCitizens(e.citizens), farmIslands: make(map[int]bool),
		barriers: e.wildlifeBarriersLocked(),
	}
	for _, b := range e.buildings {
		if b.Kind == "farm" && b.Level < 4 && !b.Fallow && b.FoodReserve >= 1 && !b.OnFire {
			sites.farmIslands[b.IslandID] = true
		}
	}
	return sites
}

func (e *Engine) wildlifeBarriersLocked() *wildlifeBarriers {
	var walls *wildlifeBarriers
	for _, b := range e.buildings {
		if !activeWildlifeFence(b) {
			continue
		}
		if walls == nil {
			walls = &wildlifeBarriers{edges: make(map[BoundarySegment]*Building), enclosed: make(map[[2]int]*Building)}
		}
		minX, maxX, minY, maxY := e.world.Width, -1, e.world.Height, -1
		for _, segment := range b.Fortification.Segments {
			walls.edges[segment] = b
			if segment.Across {
				minX, maxX = min(minX, segment.X), max(maxX, segment.X)
			} else {
				minY, maxY = min(minY, segment.Y), max(maxY, segment.Y)
			}
		}
		for y := minY; y <= maxY; y++ {
			for x := minX; x <= maxX; x++ {
				tile := e.world.At(x, y)
				if tile != nil && tile.IslandID == b.IslandID {
					walls.enclosed[[2]int{x, y}] = b
				}
			}
		}
	}
	return walls
}

func (e *Engine) unfencedWildlifeSiteLocked(x, y, island int, walls *wildlifeBarriers) *world.Tile {
	var nearest *world.Tile
	best := int(^uint(0) >> 1)
	for i := range e.world.Tiles {
		tile := &e.world.Tiles[i]
		if tile.IslandID <= 0 || !e.world.IsWalkable(tile.X, tile.Y) ||
			blockedWildlifeBuilding(e.buildingByTile[i], false) || walls.at(tile.X, tile.Y) != nil {
			continue
		}
		distance := animalDistance(x, y, tile.X, tile.Y)
		if tile.IslandID != island {
			distance += e.world.Width*e.world.Width + e.world.Height*e.world.Height
		}
		if distance < best {
			nearest, best = tile, distance
		}
	}
	return nearest
}

func (e *Engine) driveWildlifeOutLocked(a *Animal, walls *wildlifeBarriers) bool {
	if walls.at(a.X, a.Y) == nil || a.Traveling || a.Brain.Health <= 0 || kindForAnimal(a.Species).class == "fish" {
		return false
	}
	if owner := e.citizenByID[a.OwnerID]; owner != nil && owner.Health > 0 && owner.IslandID == a.IslandID {
		return false
	}
	a.OwnerID = 0
	if destination := e.unfencedWildlifeSiteLocked(a.X, a.Y, a.IslandID, walls); destination != nil {
		e.recordWildlifeMoveLocked(a, a.IslandID, destination.IslandID)
		a.X, a.Y, a.IslandID = destination.X, destination.Y, destination.IslandID
		a.Brain.Dispersal, a.Brain.Courtship = nil, nil
		a.Brain.Behavior = "Driven outside the fence"
	}
	return true
}

func (e *Engine) clearFencedWildlifeLocked(walls *wildlifeBarriers) {
	if walls == nil {
		return
	}
	for _, a := range e.animals {
		e.driveWildlifeOutLocked(a, walls)
	}
}

func (e *Engine) recordWildlifeIncidentLocked(island int, update func(*WildlifeIncidents)) {
	row := e.wildlifeIncidents[island]
	update(&row)
	if e.wildlifeIncidents == nil {
		e.wildlifeIncidents = make(map[int]WildlifeIncidents)
	}
	e.wildlifeIncidents[island] = row
}

// Wild wolves will risk approaching an exposed person when ordinary prey is scarce.
func (e *Engine) seekHumanPreyLocked(a *Animal, sites wildlifeSettlements) bool {
	if (a.Species != "wolf" && a.Species != "bear") || a.DomesticGeneration > 0 || a.OwnerID != 0 ||
		a.AgeDays < kindForAnimal(a.Species).maturity || a.Brain.Satiety >= 32 || (a.Species == "bear" && (e.tick+uint64(a.ID))%5 != 0) ||
		e.tick < a.Brain.HumanAvoidUntil {
		return false
	}
	var target *Citizen
	best := 25.0
	sites.citizens.nearby(a.X, a.Y, 5, func(c *Citizen, distance float64) bool {
		x, y := int(math.Round(c.X)), int(math.Round(c.Y))
		if c.IslandID == a.IslandID && distance < best && !c.OnBoat && !c.Indoors && c.VehicleID == 0 && c.JailedDays == 0 &&
			(c.LastWildlifeThreat == 0 || e.tick-c.LastWildlifeThreat > 3) &&
			sites.barriers.at(x, y) == nil && !sites.barriers.separates(a.X, a.Y, x, y) {
			best, target = distance, c
		}
		return false
	})
	if target == nil {
		return false
	}
	if best > 2.25 {
		a.Brain.Behavior = "Stalking a resident"
		e.moveAnimalWithBarriersLocked(a, int(math.Round(target.X)), int(math.Round(target.Y)), sites.barriers)
		return true
	}
	a.Brain.Behavior = "Attacking a resident"
	a.Brain.HumanAvoidUntil = e.tick + 22 + uint64(a.roll()*18)
	target.Health = max(0, target.Health-12-a.Brain.Boldness*14)
	target.Happiness = max(0, target.Happiness-12)
	target.LastWildlifeThreat = e.tick
	target.AddLog(e.year, "Injured by a wild "+a.Species)
	if target.Health == 0 {
		a.Brain.MeatCache += 12
		e.addChronicleLocked("society", fmt.Sprintf("%s died after a wild %s attack.", target.FullName(), a.Species))
	} else {
		// A survivor drives the wolf off. The daily citizen phase can then react.
		a.Brain.Health = max(1, a.Brain.Health-8-target.Traits.RiskTolerance*12)
	}
	e.recordWildlifeIncidentLocked(target.IslandID, func(row *WildlifeIncidents) {
		row.Attacks++
		row.LastAttack = e.tick
		if target.Health == 0 {
			row.Fatalities++
		}
	})
	return true
}

func (e *Engine) seekCropsLocked(a *Animal, sites wildlifeSettlements) bool {
	if a.OwnerID != 0 || a.Brain.Satiety >= 57 || !sites.farmIslands[a.IslandID] || (a.Species != "boar" && a.Species != "deer" && a.Species != "goat" && a.Species != "aurochs" && a.Species != "rabbit") {
		return false
	}
	var plot *Building
	best := 10
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			tile := e.world.At(a.X+dx, a.Y+dy)
			if tile == nil || tile.IslandID != a.IslandID {
				continue
			}
			b := e.buildingByTile[tile.Y*e.world.Width+tile.X]
			dist := dx*dx + dy*dy
			if b != nil && b.Kind == "farm" && b.Level < 4 && !b.Fallow && !b.OnFire && b.FoodReserve >= 1 && dist < best &&
				sites.barriers.at(b.X, b.Y) == nil && !sites.barriers.separates(a.X, a.Y, b.X, b.Y) {
				best, plot = dist, b
			}
		}
	}
	if plot == nil || e.tick < a.Brain.CropAvoidUntil {
		return false
	}
	if best > 2 {
		a.Brain.Behavior = "Approaching crops"
		e.moveAnimalWithBarriersLocked(a, plot.X, plot.Y, sites.barriers)
		return true
	}
	if plot.CropFence > 0 {
		// Boars occasionally damage timber. An intact fence protects the harvest.
		if a.Species == "boar" && a.roll() < 0.22 {
			plot.CropFence = max(0, plot.CropFence-11)
			e.damageFromWildlifeLocked(a, plot, 3)
		}
		a.Brain.CropAvoidUntil = e.tick + 12
		a.Brain.Behavior = "Turning away from a crop fence"
		return true
	}
	taken := math.Min(plot.FoodReserve, 1.5+a.Brain.Boldness*1.5)
	plot.FoodReserve -= taken
	plot.CropLoss += taken
	a.Brain.Satiety = min(100, a.Brain.Satiety+taken*14)
	a.Brain.Behavior = "Eating crops"
	e.recordWildlifeIncidentLocked(a.IslandID, func(row *WildlifeIncidents) { row.CropsEaten += taken })
	if a.Species == "boar" || a.Species == "deer" {
		e.damageFromWildlifeLocked(a, plot, 5)
	}
	return true
}

func (e *Engine) damageFromWildlifeLocked(a *Animal, b *Building, damage float64) {
	if e.buildingByID[b.ID] != b || b.OnFire || b.Level >= 3 {
		return
	}
	switch b.Kind {
	case "farm", "hut", "workshop", "campfire", "market", "waste_yard":
		b.AnimalDamage += damage
		b.LastAnimalDamage = e.tick
		if b.AnimalDamage >= 100 {
			e.recordWildlifeIncidentLocked(b.IslandID, func(row *WildlifeIncidents) { row.Structures++ })
			e.destroyBuildingLocked(b, "was destroyed by wild "+a.Species)
		}
	}
}

func wildlifeProtectionNeed(b *Building) float64 {
	if b.OnFire {
		return 0
	}
	damageNeed := 0.0
	if b.AnimalDamage >= 20 {
		damageNeed = b.AnimalDamage
	}
	if b.Kind == "farm" && b.Level < 4 && b.CropFence < 45 && b.CropLoss-b.FencedAtLoss >= 6 {
		return max(24, damageNeed)
	}
	if b.Kind == "farm" && b.Level < 4 && b.CropFence > 0 && b.CropFence < 45 {
		return max(24, damageNeed)
	}
	return damageNeed
}

func (e *Engine) executeWildlifeProtectionLocked(c *Citizen, rx, ry int, techBonus float64) {
	var target *Building
	priority := 0.0
	for _, b := range e.buildings {
		if b.IslandID != c.IslandID || wildlifeProtectionNeed(b) <= 0 {
			continue
		}
		score := wildlifeProtectionNeed(b) - math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y))*0.2
		if target == nil || score > priority {
			target, priority = b, score
		}
	}
	if target == nil {
		c.BuildProject = ProjectNone
		c.ClearGoal()
		return
	}
	fence := target.Kind == "farm" && target.Level < 4 && target.CropFence < 45 &&
		(target.CropLoss-target.FencedAtLoss >= 6 || target.CropFence > 0)
	wood := 6 + math.Floor(target.AnimalDamage/20)
	if fence {
		wood += 5
		c.GoalLabel = "Fencing a farm plot"
	} else {
		c.GoalLabel = "Repairing " + target.DisplayName()
	}
	if !e.ensureWoodLocked(c, rx, ry, wood, techBonus) {
		return
	}
	e.walkTowardLocked(c, float64(target.X), float64(target.Y), 0.78)
	if math.Hypot(c.X-float64(target.X), c.Y-float64(target.Y)) >= 1.5 {
		return
	}
	c.WoodStock -= wood
	target.AnimalDamage = 0
	if fence {
		target.CropFence, target.FencedAtLoss = 100, target.CropLoss
	}
	c.BuildProject = ProjectNone
	c.ClearGoal()
	e.dayGDP += wood * 2
}

type WildlifeCarrion struct {
	Meals   int    `json:"meals"`
	Expires uint64 `json:"expires"`
}

func (e *Engine) leaveWildlifeCarrionLocked(a *Animal) {
	switch a.Species {
	case "deer", "goat", "boar":
		if !a.Traveling {
			if e.wildCarrion == nil {
				e.wildCarrion = make(map[int]WildlifeCarrion)
			}
			key := a.Y*e.world.Width + a.X
			body := e.wildCarrion[key]
			if body.Expires <= e.tick {
				body.Meals = 0
			}
			body.Meals, body.Expires = min(24, body.Meals+12), e.tick+55
			e.wildCarrion[key] = body
		}
	}
}

func (e *Engine) seekWildlifeCarrionLocked(a *Animal, barriers *wildlifeBarriers) bool {
	if len(e.wildCarrion) == 0 || (a.Species != "wolf" && a.Species != "fox" && a.Species != "bear" && a.Species != "wildcat") {
		return false
	}
	x, y, best := a.X, a.Y, 65
	for dy := -8; dy <= 8; dy++ {
		for dx := -8; dx <= 8; dx++ {
			dist := dx*dx + dy*dy
			if dist >= best {
				continue
			}
			t := e.world.At(a.X+dx, a.Y+dy)
			if t == nil || t.IslandID != a.IslandID {
				continue
			}
			key := t.Y*e.world.Width + t.X
			if carcass := e.wildCarrion[key]; carcass.Meals > 0 && carcass.Expires > e.tick &&
				(a.OwnerID != 0 || !barriers.separates(a.X, a.Y, t.X, t.Y)) {
				x, y, best = t.X, t.Y, dist
			}
		}
	}
	if best == 65 {
		return false
	}
	if best > 2 {
		a.Brain.Behavior = "Following a carrion scent"
		e.moveAnimalWithBarriersLocked(a, x, y, barriers)
		return true
	}
	key := y*e.world.Width + x
	carcass := e.wildCarrion[key]
	meal := min(carcass.Meals, 3)
	carcass.Meals -= meal
	if carcass.Meals == 0 {
		delete(e.wildCarrion, key)
	} else {
		e.wildCarrion[key] = carcass
	}
	a.Brain.MeatCache += float64(meal - 1)
	a.Brain.Satiety = min(100, a.Brain.Satiety+25)
	a.Brain.LastMeatMeal = e.tick
	a.Brain.Behavior = "Scavenging"
	return true
}
