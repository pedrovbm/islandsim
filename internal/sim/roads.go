package sim

import (
	"fmt"
	"math"

	"islandsim/internal/world"
)

const (
	BlockSize = 4

	RoadDirt    uint8 = 1
	RoadPaved   uint8 = 2
	RoadAsphalt uint8 = 3
)

const (
	VehicleCart      uint8 = 0
	VehicleCar       uint8 = 1
	VehiclePolice    uint8 = 2
	VehicleFire      uint8 = 3
	VehicleAmbulance uint8 = 4
	VehicleTruck     uint8 = 5

	MaxActiveVehicles = 55
	MaxAgrarianCarts  = 12
)

type Road struct {
	X        int   `json:"x"`
	Y        int   `json:"y"`
	Level    uint8 `json:"l"`
	Bridge   bool  `json:"br,omitempty"`
	IslandID int   `json:"i"`
}

type Vehicle struct {
	ID         int
	DriverID   int
	DriverName string
	Kind       uint8
	ColorIdx   uint8
	IslandID   int

	X     float64
	Y     float64
	DirX  float64
	DirY  float64
	Speed float64

	Path       [][2]int
	PathIdx    int
	DestX      float64
	DestY      float64
	DestLabel  string
	Refueling  bool
	FinalX     float64
	FinalY     float64
	FinalLabel string
}

type VehicleRender struct {
	ID         int     `json:"id"`
	DriverID   int     `json:"did"`
	DriverName string  `json:"dn,omitempty"`
	DestLabel  string  `json:"dl,omitempty"`
	Refueling  bool    `json:"rf,omitempty"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	DX         float64 `json:"dx"`
	DY         float64 `json:"dy"`
	Kind       uint8   `json:"k"`
	ColorIdx   uint8   `json:"c"`
}

func isRoadCorridor(x, y int) bool {
	return x%BlockSize == 0 || y%BlockSize == 0
}

func (e *Engine) currentRoadLevelLocked() uint8 {
	switch e.era {
	case EraTribal:
		return RoadDirt
	case EraAgrarian:
		return RoadPaved
	default:
		return RoadAsphalt
	}
}

func nearestBlockCoord(v int) int {
	rem := v % BlockSize
	if rem < 0 {
		rem += BlockSize
	}
	if rem <= BlockSize/2 {
		return v - rem
	}
	return v + (BlockSize - rem)
}

func (e *Engine) canPlaceRoadLocked(x, y, islandID int) bool {
	t := e.world.At(x, y)
	if t == nil || t.IslandID != islandID {
		return false
	}
	if !e.world.IsBuildable(x, y) && t.Biome != world.BiomeRiver {
		return false
	}
	if _, hasBld := e.buildingByTile[y*e.world.Width+x]; hasBld {
		return false
	}
	return true
}

func (e *Engine) addRoadTileLocked(x, y, islandID int) bool {
	if !e.canPlaceRoadLocked(x, y, islandID) {
		return false
	}
	idx := y*e.world.Width + x
	lvl := e.currentRoadLevelLocked()
	if existing, ok := e.roadByTile[idx]; ok {
		if existing.Level < lvl {
			existing.Level = lvl
			e.roadsDirty = true
		}
		if existing.Bridge {
			e.world.SetBridge(x, y, true)
		}
		return true
	}

	t := e.world.At(x, y)
	isBridge := t != nil && t.Biome == world.BiomeRiver
	r := &Road{
		X:        x,
		Y:        y,
		Level:    lvl,
		Bridge:   isBridge,
		IslandID: islandID,
	}
	e.roads = append(e.roads, r)
	e.roadByTile[idx] = r
	if isBridge {
		e.world.SetBridge(x, y, true)
	}
	e.roadsDirty = true
	return true
}

func (e *Engine) handlePendingBridgeLocked(c *Citizen) {
	bx, by := c.BridgeX, c.BridgeY
	c.PendingBridge = false

	t := e.world.At(bx, by)
	if t == nil || t.Biome != world.BiomeRiver || t.HasBridge {
		return
	}

	if _, _, exists := e.world.FindNearestBridge(bx, by, 8); exists {
		return
	}

	traceAxis := func(dx, dy int) ([][2]int, bool) {
		var span [][2]int
		negEnd := false
		for step := 1; step <= 6; step++ {
			x, y := bx-dx*step, by-dy*step
			nt := e.world.At(x, y)
			if nt == nil {
				break
			}
			if nt.Biome == world.BiomeRiver {
				span = append(span, [2]int{x, y})
				continue
			}
			if e.world.IsWalkable(x, y) {
				span = append(span, [2]int{x, y})
				negEnd = true
			}
			break
		}
		span = append(span, [2]int{bx, by})
		posEnd := false
		for step := 1; step <= 6; step++ {
			x, y := bx+dx*step, by+dy*step
			nt := e.world.At(x, y)
			if nt == nil {
				break
			}
			if nt.Biome == world.BiomeRiver {
				span = append(span, [2]int{x, y})
				continue
			}
			if e.world.IsWalkable(x, y) {
				span = append(span, [2]int{x, y})
				posEnd = true
			}
			break
		}
		return span, negEnd && posEnd
	}

	hSpan, hOK := traceAxis(1, 0)
	vSpan, vOK := traceAxis(0, 1)

	var chosen [][2]int
	switch {
	case hOK && vOK:
		if len(hSpan) <= len(vSpan) {
			chosen = hSpan
		} else {
			chosen = vSpan
		}
	case hOK:
		chosen = hSpan
	case vOK:
		chosen = vSpan
	default:
		c.RiverBoat = true
		return
	}

	if c.WoodStock >= 4 {
		c.WoodStock -= 4
	} else if c.Wealth >= 6 {
		c.Wealth -= 6
	} else if c.Profession != ProfBuilder {
		c.RiverBoat = true
		return
	}

	built := 0
	for _, pt := range chosen {
		if e.addRoadTileLocked(pt[0], pt[1], c.IslandID) {
			built++
		}
	}
	if built == 0 {
		c.RiverBoat = true
		return
	}

	e.dayGDP += 22
	c.AddLog(e.year, fmt.Sprintf("Built a bridge across the river at (%d,%d)", bx, by))
	if _, done := e.milestones["first_bridge"]; !done {
		e.milestones["first_bridge"] = e.year
		e.addChronicleLocked("economy", fmt.Sprintf("%s constructed the first bridge across the river!", c.FullName()))
	} else if e.year-e.milestones["last_bridge"] >= 15 {
		e.milestones["last_bridge"] = e.year
		e.addChronicleLocked("economy", fmt.Sprintf("%s built a new river bridge at (%d,%d).", c.FullName(), bx, by))
	}
}

func (e *Engine) seedStarterRoadsLocked(cx, cy, islandID int) {
	ix := nearestBlockCoord(cx)
	iy := nearestBlockCoord(cy)
	for d := -BlockSize; d <= BlockSize; d++ {
		e.addRoadTileLocked(ix+d, iy, islandID)
		e.addRoadTileLocked(ix, iy+d, islandID)
	}
}

func (e *Engine) connectBuildingToRoadsLocked(b *Building) {
	bx, by := b.X, b.Y

	bestRX, bestRY := 0, 0
	bestDist := 1e9
	found := false

	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			rx, ry := bx+dx, by+dy
			if !isRoadCorridor(rx, ry) || !e.canPlaceRoadLocked(rx, ry, b.IslandID) {
				continue
			}
			d := math.Hypot(float64(dx), float64(dy))
			if d < bestDist {
				bestDist = d
				bestRX, bestRY = rx, ry
				found = true
			}
		}
	}
	if !found {
		return
	}

	var nearest *Road
	nearestDist := 1e9
	for _, r := range e.roads {
		if r.IslandID != b.IslandID {
			continue
		}
		d := math.Hypot(float64(r.X-bestRX), float64(r.Y-bestRY))
		if d < nearestDist {
			nearestDist = d
			nearest = r
		}
	}

	e.addRoadTileLocked(bestRX, bestRY, b.IslandID)

	targetX, targetY := nearestBlockCoord(e.spawnX), nearestBlockCoord(e.spawnY)
	if b.IslandID != 1 {
		targetX, targetY = nearestBlockCoord(bestRX), nearestBlockCoord(bestRY)
	}
	if nearest != nil {
		targetX, targetY = nearest.X, nearest.Y
	}

	ix1, iy1 := nearestBlockCoord(bestRX), nearestBlockCoord(bestRY)
	ix2, iy2 := nearestBlockCoord(targetX), nearestBlockCoord(targetY)

	e.layRoadSegmentLocked(bestRX, bestRY, ix1, iy1, b.IslandID)
	e.layRoadSegmentLocked(targetX, targetY, ix2, iy2, b.IslandID)

	scoreHV := e.countValidSegmentLocked(ix1, iy1, ix2, iy1, b.IslandID) +
		e.countValidSegmentLocked(ix2, iy1, ix2, iy2, b.IslandID)
	scoreVH := e.countValidSegmentLocked(ix1, iy1, ix1, iy2, b.IslandID) +
		e.countValidSegmentLocked(ix1, iy2, ix2, iy2, b.IslandID)

	if scoreHV >= scoreVH {
		e.layRoadSegmentLocked(ix1, iy1, ix2, iy1, b.IslandID)
		e.layRoadSegmentLocked(ix2, iy1, ix2, iy2, b.IslandID)
	} else {
		e.layRoadSegmentLocked(ix1, iy1, ix1, iy2, b.IslandID)
		e.layRoadSegmentLocked(ix1, iy2, ix2, iy2, b.IslandID)
	}
}

func (e *Engine) countValidSegmentLocked(x1, y1, x2, y2, islandID int) int {
	valid := 0
	x, y := x1, y1
	for i := 0; i < 160; i++ {
		if e.canPlaceRoadLocked(x, y, islandID) {
			valid++
		}
		if x == x2 && y == y2 {
			break
		}
		if x < x2 {
			x++
		} else if x > x2 {
			x--
		} else if y < y2 {
			y++
		} else if y > y2 {
			y--
		}
	}
	return valid
}

func (e *Engine) layRoadSegmentLocked(x1, y1, x2, y2, islandID int) {
	x, y := x1, y1
	for i := 0; i < 160; i++ {
		e.addRoadTileLocked(x, y, islandID)
		if x == x2 && y == y2 {
			break
		}
		if x < x2 {
			x++
		} else if x > x2 {
			x--
		} else if y < y2 {
			y++
		} else if y > y2 {
			y--
		}
	}
}

func (e *Engine) upgradeRoadsLocked() {
	lvl := e.currentRoadLevelLocked()
	changed := false
	for _, r := range e.roads {
		if r.Level < lvl {
			r.Level = lvl
			changed = true
		}
	}
	if changed {
		e.roadsDirty = true
	}
}

func (e *Engine) rebuildRoadsForExistingBuildingsLocked() {
	if len(e.roads) > 0 {
		return
	}
	e.seedStarterRoadsLocked(e.spawnX, e.spawnY, 1)
	for _, b := range e.buildings {
		e.connectBuildingToRoadsLocked(b)
	}
}

func (e *Engine) hasAdjacentRoadLocked(x, y int) bool {
	for _, off := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+off[0], y+off[1]
		if nx >= 0 && ny >= 0 && nx < e.world.Width && ny < e.world.Height {
			if _, ok := e.roadByTile[ny*e.world.Width+nx]; ok {
				return true
			}
		}
	}
	return false
}

func (e *Engine) roadNeighborsLocked(x, y int) [][2]int {
	var out [][2]int
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= e.world.Width || ny >= e.world.Height {
			continue
		}
		if _, ok := e.roadByTile[ny*e.world.Width+nx]; ok {
			out = append(out, [2]int{nx, ny})
		}
	}
	return out
}

func (e *Engine) hasFuelForCarsLocked(islandID int) bool {
	if e.era < EraIndustrial {
		return false
	}
	return e.countBuildingsLocked("gas_station", islandID) > 0 && e.fuelByIsland[islandID] >= 1.0
}

func (e *Engine) findNearestRoadTileLocked(fx, fy float64, islandID int, maxDist float64) (int, int, bool) {
	cx, cy := int(math.Round(fx)), int(math.Round(fy))
	rad := int(math.Ceil(maxDist))
	bestX, bestY := 0, 0
	bestD := maxDist + 0.01
	found := false

	for dy := -rad; dy <= rad; dy++ {
		for dx := -rad; dx <= rad; dx++ {
			x, y := cx+dx, cy+dy
			if x < 0 || y < 0 || x >= e.world.Width || y >= e.world.Height {
				continue
			}
			r, ok := e.roadByTile[y*e.world.Width+x]
			if !ok || r.IslandID != islandID {
				continue
			}
			d := math.Hypot(float64(x)-fx, float64(y)-fy)
			if d < bestD {
				bestD = d
				bestX, bestY = x, y
				found = true
			}
		}
	}
	return bestX, bestY, found
}

// findRoadPathLocked runs a bounded BFS over connected road tiles from (sx,sy) to (gx,gy).
func (e *Engine) findRoadPathLocked(sx, sy, gx, gy, islandID int) [][2]int {
	if sx == gx && sy == gy {
		return [][2]int{{sx, sy}}
	}
	w := e.world.Width
	startIdx := sy*w + sx
	goalIdx := gy*w + gx
	if _, ok := e.roadByTile[startIdx]; !ok {
		return nil
	}
	if _, ok := e.roadByTile[goalIdx]; !ok {
		return nil
	}

	parent := make(map[int]int, 128)
	parent[startIdx] = -1
	queue := []int{startIdx}
	found := false

	for head := 0; head < len(queue) && head < 900; head++ {
		curr := queue[head]
		if curr == goalIdx {
			found = true
			break
		}
		cx, cy := curr%w, curr/w
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := cx+d[0], cy+d[1]
			if nx < 0 || ny < 0 || nx >= w || ny >= e.world.Height {
				continue
			}
			nIdx := ny*w + nx
			if _, seen := parent[nIdx]; seen {
				continue
			}
			r, ok := e.roadByTile[nIdx]
			if !ok || r.IslandID != islandID {
				continue
			}
			parent[nIdx] = curr
			queue = append(queue, nIdx)
		}
	}
	if !found {
		return nil
	}

	var rev [][2]int
	for curr := goalIdx; curr != -1; curr = parent[curr] {
		rev = append(rev, [2]int{curr % w, curr / w})
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

func (e *Engine) vehicleKindForCitizenLocked(c *Citizen) (uint8, bool) {
	if e.hasFuelForCarsLocked(c.IslandID) {
		switch c.Profession {
		case ProfFirefighter:
			return VehicleFire, true
		case ProfGuard:
			return VehiclePolice, true
		case ProfDoctor:
			return VehicleAmbulance, true
		case ProfBuilder, ProfEngineer, ProfTrader:
			return VehicleTruck, true
		default:
			return VehicleCar, true
		}
	}
	// Pre-motorized Agrarian Era uses horse-drawn carts along paved streets.
	if e.era == EraAgrarian {
		carts := 0
		for _, v := range e.vehicles {
			if v.Kind == VehicleCart {
				carts++
			}
		}
		if carts < MaxAgrarianCarts {
			return VehicleCart, true
		}
	}
	// Industrial+ Era without Gas Stations or Fuel: no cars allowed; citizens must walk.
	return 0, false
}

func (e *Engine) refuelCitizenLocked(c *Citizen) bool {
	if e.fuelByIsland[c.IslandID] < 1.0 {
		return false
	}
	needed := clamp((100.0-c.CarFuel)/15.0, 1.0, 6.5)
	take := math.Min(e.fuelByIsland[c.IslandID], needed)
	e.fuelByIsland[c.IslandID] -= take
	c.CarFuel = clamp(c.CarFuel+take*15.0, 0, 100)

	cost := math.Min(c.Wealth, take*0.6)
	c.Wealth -= cost
	e.dayGDP += take * 1.6
	return true
}

// dispatchVehicleTripLocked puts a citizen into a real road vehicle routed from A to B
// (automatically stopping at a Gas Station first if their tank is low).
func (e *Engine) dispatchVehicleTripLocked(c *Citizen, tx, ty float64, destLabel string) bool {
	if c.VehicleID > 0 || len(e.vehicles) >= MaxActiveVehicles || len(e.roads) < 6 {
		return false
	}
	if c.AgeYears() < 16 || c.OnBoat || c.RiverBoat || c.JailedDays > 0 {
		return false
	}

	kind, ok := e.vehicleKindForCitizenLocked(c)
	if !ok {
		return false
	}

	srx, sry, okStart := e.findNearestRoadTileLocked(c.X, c.Y, c.IslandID, 4.5)
	erx, ery, okEnd := e.findNearestRoadTileLocked(tx, ty, c.IslandID, 4.5)
	if !okStart || !okEnd || (srx == erx && sry == ery) {
		return false
	}

	speed := 0.36
	switch kind {
	case VehicleCart:
		speed = 0.21
	case VehiclePolice, VehicleFire, VehicleAmbulance:
		speed = 0.50
	case VehicleTruck:
		speed = 0.32
	}

	var path [][2]int
	refueling := false
	routeDestX, routeDestY := tx, ty
	routeLabel := destLabel

	// Low-fuel motorized drivers stop at the nearest Gas Station before heading to B.
	if kind != VehicleCart && c.CarFuel < 22.0 {
		gs := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "gas_station")
		if gs == nil {
			return false
		}
		grx, gry, okGas := e.findNearestRoadTileLocked(float64(gs.X), float64(gs.Y), c.IslandID, 3.0)
		if !okGas {
			return false
		}
		if srx == grx && sry == gry {
			if !e.refuelCitizenLocked(c) {
				return false
			}
		} else {
			gasPath := e.findRoadPathLocked(srx, sry, grx, gry, c.IslandID)
			if len(gasPath) >= 2 {
				path = gasPath
				refueling = true
				routeDestX = float64(gs.X)
				routeDestY = float64(gs.Y)
				routeLabel = "Refueling at Gas Station"
			} else {
				return false
			}
		}
	}

	if len(path) == 0 {
		path = e.findRoadPathLocked(srx, sry, erx, ery, c.IslandID)
		if len(path) < 3 {
			return false
		}
	}

	dx := float64(path[1][0] - path[0][0])
	dy := float64(path[1][1] - path[0][1])

	v := &Vehicle{
		ID:         e.nextVehicleID,
		DriverID:   c.ID,
		DriverName: c.FullName(),
		Kind:       kind,
		ColorIdx:   uint8(c.ID % 6),
		IslandID:   c.IslandID,
		X:          float64(path[0][0]),
		Y:          float64(path[0][1]),
		DirX:       dx,
		DirY:       dy,
		Speed:      speed,
		Path:       path,
		PathIdx:    1,
		DestX:      routeDestX,
		DestY:      routeDestY,
		DestLabel:  routeLabel,
		Refueling:  refueling,
		FinalX:     tx,
		FinalY:     ty,
		FinalLabel: destLabel,
	}
	e.nextVehicleID++
	e.vehicles = append(e.vehicles, v)

	c.VehicleID = v.ID
	c.X = v.X
	c.Y = v.Y
	c.RiverBoat = false
	if refueling {
		c.GoalLabel = "Refueling at Gas Station"
	} else {
		c.GoalLabel = "Driving to " + destLabel
	}
	return true
}

func (e *Engine) findVehicleByIDLocked(id int) *Vehicle {
	for _, v := range e.vehicles {
		if v.ID == id {
			return v
		}
	}
	return nil
}

func (e *Engine) detachVehicleLocked(c *Citizen) {
	if c.VehicleID == 0 {
		return
	}
	vid := c.VehicleID
	c.VehicleID = 0
	kept := e.vehicles[:0]
	for _, v := range e.vehicles {
		if v.ID != vid {
			kept = append(kept, v)
		}
	}
	e.vehicles = kept
}

func (e *Engine) clearAllVehiclesLocked() {
	for _, v := range e.vehicles {
		if c := e.citizenByID[v.DriverID]; c != nil {
			c.VehicleID = 0
		}
	}
	e.vehicles = nil
}

// stepTrafficLocked advances every citizen-driven vehicle along its planned A->B road path.
func (e *Engine) stepTrafficLocked(daysToRun int) {
	if len(e.vehicles) == 0 {
		return
	}

	mult := 1.0
	if daysToRun > 1 {
		mult = clamp(float64(daysToRun)*0.55, 1.0, 18.0)
	}

	kept := e.vehicles[:0]
	for _, v := range e.vehicles {
		driver := e.citizenByID[v.DriverID]
		if driver == nil || driver.JailedDays > 0 || driver.OnBoat || driver.VehicleID != v.ID {
			continue
		}

		// Ground motorized cars immediately if fuel ran dry mid-trip without gas stations.
		if v.Kind != VehicleCart && !v.Refueling && driver.CarFuel <= 0.1 && !e.hasFuelForCarsLocked(v.IslandID) {
			driver.VehicleID = 0
			driver.GoalLabel = "Out of fuel — walking"
			continue
		}

		remaining := v.Speed * mult
		for remaining > 0 && v.PathIdx < len(v.Path) {
			nx := float64(v.Path[v.PathIdx][0])
			ny := float64(v.Path[v.PathIdx][1])
			dx := nx - v.X
			dy := ny - v.Y
			dist := math.Hypot(dx, dy)

			if dist > 0.001 {
				v.DirX = dx / dist
				v.DirY = dy / dist
			}

			if dist <= remaining {
				v.X = nx
				v.Y = ny
				remaining -= dist
				v.PathIdx++
				if v.Kind != VehicleCart {
					driver.CarFuel = math.Max(0, driver.CarFuel-dist*0.75)
				}
			} else {
				v.X += (dx / dist) * remaining
				v.Y += (dy / dist) * remaining
				if v.Kind != VehicleCart {
					driver.CarFuel = math.Max(0, driver.CarFuel-remaining*0.75)
				}
				remaining = 0
			}
		}

		driver.X = v.X
		driver.Y = v.Y

		// Still in transit along the road path
		if v.PathIdx < len(v.Path) {
			kept = append(kept, v)
			continue
		}

		// Reached Gas Station pit stop: refuel tank and route onward to final destination B.
		if v.Refueling {
			if e.refuelCitizenLocked(driver) {
				srx, sry := int(math.Round(v.X)), int(math.Round(v.Y))
				erx, ery, okEnd := e.findNearestRoadTileLocked(v.FinalX, v.FinalY, v.IslandID, 4.5)
				if okEnd {
					nextPath := e.findRoadPathLocked(srx, sry, erx, ery, v.IslandID)
					if len(nextPath) >= 2 {
						v.Refueling = false
						v.Path = nextPath
						v.PathIdx = 1
						v.DestX = v.FinalX
						v.DestY = v.FinalY
						v.DestLabel = v.FinalLabel
						v.DirX = float64(nextPath[1][0] - nextPath[0][0])
						v.DirY = float64(nextPath[1][1] - nextPath[0][1])
						driver.GoalLabel = "Driving to " + v.FinalLabel
						kept = append(kept, v)
						continue
					}
				}
			}
		}

		// Arrived at final destination: park car and step onto the destination lot.
		driver.VehicleID = 0
		if canWalkOnFoot(e.world, int(math.Round(v.DestX)), int(math.Round(v.DestY))) {
			driver.X = v.DestX
			driver.Y = v.DestY
		}
		driver.GoalLabel = v.DestLabel
	}
	e.vehicles = kept
}

func (e *Engine) vehicleRendersLocked() []VehicleRender {
	if len(e.vehicles) == 0 {
		return nil
	}
	out := make([]VehicleRender, len(e.vehicles))
	for i, v := range e.vehicles {
		out[i] = VehicleRender{
			ID:         v.ID,
			DriverID:   v.DriverID,
			DriverName: v.DriverName,
			DestLabel:  v.DestLabel,
			Refueling:  v.Refueling,
			X:          math.Round(v.X*100) / 100,
			Y:          math.Round(v.Y*100) / 100,
			DX:         math.Round(v.DirX*100) / 100,
			DY:         math.Round(v.DirY*100) / 100,
			Kind:       v.Kind,
			ColorIdx:   v.ColorIdx,
		}
	}
	return out
}
