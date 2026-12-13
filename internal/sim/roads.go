package sim

import (
	"container/heap"
	"fmt"
	"math"

	"islandsim/internal/world"
)

const (
	BlockSize = 4

	RoadDirt    uint8 = 1
	RoadPaved   uint8 = 2
	RoadAsphalt uint8 = 3
	RoadSmart   uint8 = 4

	RoadTierSide   uint8 = 0 // Residential side street
	RoadTierAvenue uint8 = 1 // Main avenue / arterial bridge
	RoadTierPlaza  uint8 = 2 // Paved concrete downtown plaza block
)

const (
	VehicleCart      uint8 = 0
	VehicleCar       uint8 = 1
	VehiclePolice    uint8 = 2
	VehicleFire      uint8 = 3
	VehicleAmbulance uint8 = 4
	VehicleTruck     uint8 = 5
	VehicleHover     uint8 = 6

	MaxActiveVehicles = 55
	MaxAgrarianCarts  = 12
)

type Road struct {
	X           int   `json:"x"`
	Y           int   `json:"y"`
	Level       uint8 `json:"l"`
	Tier        uint8 `json:"t,omitempty"`
	Bridge      bool  `json:"br,omitempty"`
	StoneBridge bool  `json:"sb,omitempty"`
	IslandID    int   `json:"i"`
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

type roadNode struct {
	idx  int32
	cost int
}

type roadPQ []roadNode

func (pq roadPQ) Len() int            { return len(pq) }
func (pq roadPQ) Less(i, j int) bool  { return pq[i].cost < pq[j].cost }
func (pq roadPQ) Swap(i, j int)       { pq[i], pq[j] = pq[j], pq[i] }
func (pq *roadPQ) Push(x interface{}) { *pq = append(*pq, x.(roadNode)) }
func (pq *roadPQ) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func isRoadCorridor(x, y int) bool {
	return x%BlockSize == 0 || y%BlockSize == 0
}

func isMajorAvenueCorridor(x, y int) bool {
	return x%(BlockSize*2) == 0 || y%(BlockSize*2) == 0
}

func touchesRoadCorridor(x, y int) bool {
	if isRoadCorridor(x, y) {
		return false
	}
	return isRoadCorridor(x+1, y) || isRoadCorridor(x-1, y) ||
		isRoadCorridor(x, y+1) || isRoadCorridor(x, y-1)
}

func (e *Engine) currentRoadLevelLocked() uint8 {
	switch {
	case e.hasTechLocked("vtol_maglev"):
		return RoadSmart
	case e.hasTechLocked("combustion"):
		return RoadAsphalt
	case e.hasTechLocked("masonry"):
		return RoadPaved
	default:
		return RoadDirt
	}
}

func (e *Engine) roadTierAtLocked(x, y, islandID int, isBridge bool) uint8 {
	if !isBridge && (e.hasTechLocked("steel_framing") || e.hasTechLocked("sanitation_fire")) {
		ax, ay := e.islandAnchorLocked(islandID, x, y)
		if math.Hypot(float64(x-ax), float64(y-ay)) <= 7.5 {
			return RoadTierPlaza
		}
	}
	if isBridge || isMajorAvenueCorridor(x, y) {
		return RoadTierAvenue
	}
	return RoadTierSide
}

func (e *Engine) canPlaceRoadLocked(x, y, islandID int) bool {
	t := e.world.At(x, y)
	if t == nil || t.IslandID != islandID {
		return false
	}
	if !e.world.IsBuildable(x, y) && t.Biome != world.BiomeRiver {
		return false
	}
	if _, hasBld := e.buildingByTile[y*e.world.Width+x]; hasBld || e.inLivestockPenLocked(x, y, islandID) {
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
		tier := e.roadTierAtLocked(x, y, islandID, existing.Bridge)
		if existing.Level < lvl || existing.Tier != tier {
			if existing.Level < lvl {
				existing.Level = lvl
			}
			existing.Tier = tier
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
		Tier:     e.roadTierAtLocked(x, y, islandID, isBridge),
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

func (e *Engine) hasAdjacentBuildingLocked(x, y int) bool {
	for _, off := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+off[0], y+off[1]
		if nx >= 0 && ny >= 0 && nx < e.world.Width && ny < e.world.Height {
			if _, ok := e.buildingByTile[ny*e.world.Width+nx]; ok {
				return true
			}
		}
	}
	return false
}

func (e *Engine) islandHasRoadsLocked(islandID int) bool {
	for _, r := range e.roads {
		if r.IslandID == islandID {
			return true
		}
	}
	return false
}

func (e *Engine) nearestRoadDistLocked(x, y, islandID int) float64 {
	best := 999.0
	for _, r := range e.roads {
		if r.IslandID != islandID {
			continue
		}
		d := math.Hypot(float64(r.X-x), float64(r.Y-y))
		if d < best {
			best = d
		}
	}
	return best
}

func (e *Engine) roadTileStepCostLocked(x, y int) int {
	t := e.world.At(x, y)
	corridor := isRoadCorridor(x, y)
	major := isMajorAvenueCorridor(x, y)
	if t != nil && t.Biome == world.BiomeRiver {
		if major {
			return 6
		}
		if corridor {
			return 10
		}
		return 40
	}
	if major {
		return 1
	}
	if corridor {
		return 3
	}
	return 26
}

func (e *Engine) findRoadBuildPathLocked(starts [][2]int, islandID, maxCost int) [][2]int {
	if len(starts) == 0 || !e.islandHasRoadsLocked(islandID) {
		return nil
	}

	w, h := e.world.Width, e.world.Height
	total := w * h
	dist := make([]int, total)
	parent := make([]int32, total)
	dirAt := make([]int8, total)
	for i := 0; i < total; i++ {
		dist[i] = math.MaxInt32
		parent[i] = -1
		dirAt[i] = -1
	}

	pq := &roadPQ{}
	heap.Init(pq)

	for _, st := range starts {
		sx, sy := st[0], st[1]
		if !e.canPlaceRoadLocked(sx, sy, islandID) {
			continue
		}
		idx := sy*w + sx
		c0 := e.roadTileStepCostLocked(sx, sy)
		if maxCost > 0 && c0 > maxCost {
			continue
		}
		if c0 < dist[idx] {
			dist[idx] = c0
			parent[idx] = -2
			heap.Push(pq, roadNode{idx: int32(idx), cost: c0})
		}
	}

	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	goalIdx := int32(-1)
	expanded := 0

	for pq.Len() > 0 && expanded < 5000 {
		cur := heap.Pop(pq).(roadNode)
		if cur.cost > dist[cur.idx] {
			continue
		}
		if maxCost > 0 && cur.cost > maxCost {
			break
		}
		expanded++

		if r, ok := e.roadByTile[int(cur.idx)]; ok && r.IslandID == islandID {
			goalIdx = cur.idx
			break
		}

		cx, cy := int(cur.idx)%w, int(cur.idx)/w
		for di, d := range dirs {
			nx, ny := cx+d[0], cy+d[1]
			if nx < 0 || ny < 0 || nx >= w || ny >= h {
				continue
			}
			nIdx := ny*w + nx

			if r, ok := e.roadByTile[nIdx]; ok && r.IslandID == islandID {
				if cur.cost < dist[nIdx] {
					dist[nIdx] = cur.cost
					parent[nIdx] = cur.idx
					heap.Push(pq, roadNode{idx: int32(nIdx), cost: cur.cost})
				}
				continue
			}

			if !e.canPlaceRoadLocked(nx, ny, islandID) {
				continue
			}

			stepCost := e.roadTileStepCostLocked(nx, ny)
			if dirAt[cur.idx] >= 0 && int(dirAt[cur.idx]) != di {
				stepCost++
			}
			nc := cur.cost + stepCost
			if maxCost > 0 && nc > maxCost {
				continue
			}
			if nc < dist[nIdx] {
				dist[nIdx] = nc
				parent[nIdx] = cur.idx
				dirAt[nIdx] = int8(di)
				heap.Push(pq, roadNode{idx: int32(nIdx), cost: nc})
			}
		}
	}

	if goalIdx < 0 {
		return nil
	}

	var rev [][2]int
	for curr := parent[goalIdx]; curr >= 0; curr = parent[curr] {
		rev = append(rev, [2]int{int(curr) % w, int(curr) / w})
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

func (e *Engine) connectBuildingToRoadsLocked(b *Building) {
	bx, by := b.X, b.Y
	w := e.world.Width

	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := bx+d[0], by+d[1]
		if nx >= 0 && ny >= 0 && nx < w && ny < e.world.Height {
			if r, ok := e.roadByTile[ny*w+nx]; ok && r.IslandID == b.IslandID {
				return
			}
		}
	}

	var starts [][2]int
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		rx, ry := bx+d[0], by+d[1]
		if isRoadCorridor(rx, ry) && e.canPlaceRoadLocked(rx, ry, b.IslandID) {
			starts = append(starts, [2]int{rx, ry})
		}
	}
	if len(starts) == 0 {
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			rx, ry := bx+d[0], by+d[1]
			if e.canPlaceRoadLocked(rx, ry, b.IslandID) {
				starts = append(starts, [2]int{rx, ry})
			}
		}
	}
	if len(starts) == 0 {
		return
	}

	if !e.islandHasRoadsLocked(b.IslandID) {
		best := starts[0]
		bestCost := e.roadTileStepCostLocked(best[0], best[1])
		for _, s := range starts[1:] {
			if c := e.roadTileStepCostLocked(s[0], s[1]); c < bestCost {
				best = s
				bestCost = c
			}
		}
		e.addRoadTileLocked(best[0], best[1], b.IslandID)
		return
	}

	path := e.findRoadBuildPathLocked(starts, b.IslandID, 0)
	if len(path) > 0 {
		for _, pt := range path {
			e.addRoadTileLocked(pt[0], pt[1], b.IslandID)
		}
		return
	}

	e.addRoadTileLocked(starts[0][0], starts[0][1], b.IslandID)
}

func (e *Engine) pruneOrphanRoadsLocked() {
	if len(e.roads) == 0 {
		return
	}
	w := e.world.Width

	bldsOnIsland := make(map[int]int)
	for _, b := range e.buildings {
		bldsOnIsland[b.IslandID]++
	}

	removeSet := make(map[int]bool)

	for _, r := range e.roads {
		if bldsOnIsland[r.IslandID] == 0 {
			removeSet[r.Y*w+r.X] = true
		}
	}

	isActiveRoad := func(x, y, islandID int) bool {
		if x < 0 || y < 0 || x >= w || y >= e.world.Height {
			return false
		}
		idx := y*w + x
		if removeSet[idx] {
			return false
		}
		r, ok := e.roadByTile[idx]
		return ok && r.IslandID == islandID
	}

	visited := make(map[int]bool, len(e.roads))
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for _, r := range e.roads {
		startIdx := r.Y*w + r.X
		if removeSet[startIdx] || visited[startIdx] {
			continue
		}
		comp := []int{startIdx}
		visited[startIdx] = true
		touchesBld := false

		for head := 0; head < len(comp); head++ {
			curr := comp[head]
			cx, cy := curr%w, curr/w
			if e.hasAdjacentBuildingLocked(cx, cy) {
				touchesBld = true
			}
			for _, d := range dirs {
				nx, ny := cx+d[0], cy+d[1]
				if !isActiveRoad(nx, ny, r.IslandID) {
					continue
				}
				nIdx := ny*w + nx
				if !visited[nIdx] {
					visited[nIdx] = true
					comp = append(comp, nIdx)
				}
			}
		}

		if !touchesBld {
			for _, idx := range comp {
				removeSet[idx] = true
			}
		}
	}

	changed := true
	for changed {
		changed = false
		for _, r := range e.roads {
			idx := r.Y*w + r.X
			if removeSet[idx] {
				continue
			}
			if e.hasAdjacentBuildingLocked(r.X, r.Y) {
				continue
			}

			deg := 0
			adjBridge := false
			for _, d := range dirs {
				nx, ny := r.X+d[0], r.Y+d[1]
				if isActiveRoad(nx, ny, r.IslandID) {
					deg++
					if nr := e.roadByTile[ny*w+nx]; nr != nil && nr.Bridge {
						adjBridge = true
					}
				}
			}

			if deg == 0 || (deg == 1 && !r.Bridge && !adjBridge) {
				removeSet[idx] = true
				changed = true
			}
		}
	}

	if len(removeSet) == 0 {
		return
	}

	kept := e.roads[:0]
	for _, r := range e.roads {
		idx := r.Y*w + r.X
		if removeSet[idx] {
			delete(e.roadByTile, idx)
			if r.Bridge {
				e.world.SetBridge(r.X, r.Y, false)
			}
			continue
		}
		kept = append(kept, r)
	}
	e.roads = kept
	e.roadsDirty = true

	if len(e.vehicles) > 0 {
		keptVeh := e.vehicles[:0]
		for _, v := range e.vehicles {
			valid := true
			for i := v.PathIdx; i < len(v.Path); i++ {
				if removeSet[v.Path[i][1]*w+v.Path[i][0]] {
					valid = false
					break
				}
			}
			if !valid {
				if drv := e.citizenByID[v.DriverID]; drv != nil {
					drv.VehicleID = 0
				}
				continue
			}
			keptVeh = append(keptVeh, v)
		}
		e.vehicles = keptVeh
	}
}

func (e *Engine) handlePendingBridgeLocked(c *Citizen) {
	bx, by := c.BridgeX, c.BridgeY
	c.PendingBridge = false

	t := e.world.At(bx, by)
	if t == nil || t.Biome != world.BiomeRiver || t.HasBridge {
		return
	}

	if _, _, exists := e.world.FindNearestBridge(bx, by, 10); exists {
		return
	}

	if !isRoadCorridor(bx, by) {
		snapped := false
		for dy := -2; dy <= 2 && !snapped; dy++ {
			for dx := -2; dx <= 2; dx++ {
				nx, ny := bx+dx, by+dy
				if !isRoadCorridor(nx, ny) {
					continue
				}
				if nt := e.world.At(nx, ny); nt != nil && nt.Biome == world.BiomeRiver && !nt.HasBridge {
					bx, by = nx, ny
					snapped = true
					break
				}
			}
		}
		if !snapped {
			c.RiverBoat = true
			return
		}
	}

	if !e.islandHasRoadsLocked(c.IslandID) || e.nearestRoadDistLocked(bx, by, c.IslandID) > 12.0 {
		c.RiverBoat = true
		return
	}

	traceAxis := func(dx, dy int) ([][2]int, [][2]int, bool) {
		var span [][2]int
		var banks [][2]int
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
				banks = append(banks, [2]int{x, y})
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
				banks = append(banks, [2]int{x, y})
				posEnd = true
			}
			break
		}
		return span, banks, negEnd && posEnd
	}

	var chosen [][2]int
	var banks [][2]int
	if by%BlockSize == 0 {
		if sp, bk, ok := traceAxis(1, 0); ok {
			chosen, banks = sp, bk
		}
	}
	if bx%BlockSize == 0 {
		if sp, bk, ok := traceAxis(0, 1); ok && (len(chosen) == 0 || len(sp) < len(chosen)) {
			chosen, banks = sp, bk
		}
	}
	if len(chosen) == 0 {
		c.RiverBoat = true
		return
	}

	connectPath := e.findRoadBuildPathLocked(banks, c.IslandID, 28)
	alreadyConnected := false
	for _, bk := range banks {
		if e.hasAdjacentRoadLocked(bk[0], bk[1]) {
			alreadyConnected = true
			break
		}
	}
	if !alreadyConnected && len(connectPath) == 0 {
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

	for _, pt := range connectPath {
		e.addRoadTileLocked(pt[0], pt[1], c.IslandID)
	}
	stoneBridge := e.knowsPracticeLocked(c.IslandID, "engineering") && e.knowsPracticeLocked(c.IslandID, "masonry") && c.StoneStock >= 8
	built := 0
	for _, pt := range chosen {
		if e.addRoadTileLocked(pt[0], pt[1], c.IslandID) {
			if road := e.roadByTile[pt[1]*e.world.Width+pt[0]]; stoneBridge && road.Bridge {
				road.StoneBridge = true
			}
			built++
		}
	}
	if built == 0 {
		c.RiverBoat = true
		return
	}

	if stoneBridge {
		c.StoneStock -= 8
	}
	e.dayGDP += 22
	e.recordResearchEvidenceLocked(c, "build", 0.35)
	c.AddLog(e.year, fmt.Sprintf("Built a bridge across the river at (%d,%d)", bx, by))
	if _, done := e.milestones["first_bridge"]; !done {
		e.milestones["first_bridge"] = e.year
		e.addChronicleLocked("economy", fmt.Sprintf("%s constructed the first bridge across the river!", c.FullName()))
	} else if e.year-e.milestones["last_bridge"] >= 15 {
		e.milestones["last_bridge"] = e.year
		e.addChronicleLocked("economy", fmt.Sprintf("%s built a new river bridge at (%d,%d).", c.FullName(), bx, by))
	}
}

func (e *Engine) upgradeRoadsLocked() {
	lvl := e.currentRoadLevelLocked()
	changed := false
	for _, r := range e.roads {
		tier := e.roadTierAtLocked(r.X, r.Y, r.IslandID, r.Bridge)
		if r.Level < lvl {
			r.Level = lvl
			changed = true
		}
		if r.Tier != tier {
			r.Tier = tier
			changed = true
		}
	}
	if changed {
		e.roadsDirty = true
	}
}

func (e *Engine) rebuildRoadsForExistingBuildingsLocked() {
	for _, b := range e.buildings {
		e.connectBuildingToRoadsLocked(b)
	}
	e.upgradeRoadsLocked()
	e.pruneOrphanRoadsLocked()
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
	if !e.hasTechLocked("combustion") {
		return false
	}
	return e.countBuildingsLocked("gas_station", islandID) > 0 && e.fuelByIsland[islandID] >= 1.0
}

func (e *Engine) canDriveHoverLocked(islandID int) bool {
	if !e.hasTechLocked("vtol_maglev") {
		return false
	}
	return e.countBuildingsLocked("fusion", islandID) > 0 || e.countBuildingsLocked("power", islandID) > 0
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
	if e.canDriveHoverLocked(c.IslandID) {
		switch c.Profession {
		case ProfFirefighter:
			return VehicleFire, true
		case ProfGuard:
			return VehiclePolice, true
		case ProfDoctor:
			return VehicleAmbulance, true
		default:
			return VehicleHover, true
		}
	}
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
	if e.hasTechLocked("wheel") && !e.hasTechLocked("combustion") {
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
	case VehicleHover:
		speed = 0.58
	}

	var path [][2]int
	refueling := false
	routeDestX, routeDestY := tx, ty
	routeLabel := destLabel

	needsGas := kind != VehicleCart && kind != VehicleHover
	if needsGas && c.CarFuel < 22.0 {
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
	} else if kind == VehicleHover {
		c.GoalLabel = "Hovering to " + destLabel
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

func (e *Engine) stepTrafficLocked(daysToRun int) {
	e.stepTransitLocked(daysToRun)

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

		usesGas := v.Kind != VehicleCart && v.Kind != VehicleHover
		if usesGas && !v.Refueling && driver.CarFuel <= 0.1 && !e.hasFuelForCarsLocked(v.IslandID) {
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
				if usesGas {
					driver.CarFuel = math.Max(0, driver.CarFuel-dist*0.75)
				}
			} else {
				v.X += (dx / dist) * remaining
				v.Y += (dy / dist) * remaining
				if usesGas {
					driver.CarFuel = math.Max(0, driver.CarFuel-remaining*0.75)
				}
				remaining = 0
			}
		}

		driver.X = v.X
		driver.Y = v.Y

		if v.PathIdx < len(v.Path) {
			kept = append(kept, v)
			continue
		}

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
