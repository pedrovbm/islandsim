package sim

import (
	"fmt"
	"math"
)

const (
	ShipCanoe     uint8 = 1 // Era 0: Dugout Canoe
	ShipSailboat  uint8 = 2 // Era 1: Timber Sailboat
	ShipCaravel   uint8 = 3 // Era 2: 1500s Oceanic Caravel / Galleon
	ShipSteamship uint8 = 4 // Era 3: Steamship / Ironclad
	ShipCargo     uint8 = 5 // Era 4: Modern Motor Cargo Ship
	ShipHydrofoil uint8 = 6 // Era 5: Autonomous Hydrofoil

	AirPropPlane uint8 = 1 // Modern Prop Plane
	AirJet       uint8 = 2 // Modern Jetliner
	AirVTOL      uint8 = 3 // Future VTOL Hovercraft
	AirShuttle   uint8 = 4 // Future Orbital Shuttle

	MaxActiveShips    = 18
	MaxActiveAircraft = 10
)

func shipTierName(tier uint8) string {
	switch tier {
	case ShipCanoe:
		return "Dugout Canoe"
	case ShipSailboat:
		return "Timber Sailboat"
	case ShipCaravel:
		return "Oceanic Caravel"
	case ShipSteamship:
		return "Steamship"
	case ShipCargo:
		return "Motor Cargo Ship"
	case ShipHydrofoil:
		return "Autonomous Hydrofoil"
	default:
		return "None"
	}
}

func aircraftKindName(kind uint8) string {
	switch kind {
	case AirPropPlane:
		return "Prop Plane"
	case AirJet:
		return "Jetliner"
	case AirVTOL:
		return "VTOL Hovercraft"
	case AirShuttle:
		return "Orbital Shuttle"
	default:
		return "None"
	}
}

// Ship represents an autonomous merchant, transport, or naval vessel sailing between ports.
type Ship struct {
	ID           int
	Tier         uint8
	Role         string // "trade", "ferry", "warship"
	Label        string
	Color        string
	OriginIsland int
	DestIsland   int
	X            float64
	Y            float64
	DirX         float64
	DirY         float64
	Speed        float64
	Path         [][2]int
	PathIdx      int
}

// ShipRender is serialized for the 3D maritime renderer and /api/analytics.
type ShipRender struct {
	ID           int     `json:"id"`
	Tier         uint8   `json:"t"`
	Role         string  `json:"r"`
	Label        string  `json:"l,omitempty"`
	Color        string  `json:"c,omitempty"`
	OriginIsland int     `json:"oi"`
	DestIsland   int     `json:"di"`
	X            float64 `json:"x"`
	Y            float64 `json:"y"`
	DX           float64 `json:"dx"`
	DY           float64 `json:"dy"`
}

// Aircraft represents a 3D airplane, VTOL hovercraft, or orbital shuttle flying between hubs.
type Aircraft struct {
	ID           int
	Kind         uint8
	Role         string // "passenger", "cargo", "sortie", "orbital"
	Label        string
	Color        string
	OriginIsland int
	DestIsland   int
	StartX       float64
	StartY       float64
	EndX         float64
	EndY         float64
	X            float64
	Y            float64
	Z            float64 // World altitude above sea level
	DirX         float64
	DirY         float64
	CruiseAlt    float64
	Progress     float64 // 0..1 along route
	Speed        float64 // progress units per tick
}

// AircraftRender is serialized for the 3D aviation renderer and /api/analytics.
type AircraftRender struct {
	ID           int     `json:"id"`
	Kind         uint8   `json:"k"`
	Role         string  `json:"r"`
	Label        string  `json:"l,omitempty"`
	Color        string  `json:"c,omitempty"`
	OriginIsland int     `json:"oi"`
	DestIsland   int     `json:"di"`
	X            float64 `json:"x"`
	Y            float64 `json:"y"`
	Z            float64 `json:"z"`
	DX           float64 `json:"dx"`
	DY           float64 `json:"dy"`
}

// TransitSummary exposes live sea, air, and road-hierarchy telemetry to Analytics & the 3D scene.
type TransitSummary struct {
	ShipTier       uint8            `json:"shipTier"`
	ShipTierName   string           `json:"shipTierName"`
	AirTier        uint8            `json:"airTier"`
	AirTierName    string           `json:"airTierName"`
	ActiveShips    int              `json:"activeShips"`
	ActiveAircraft int              `json:"activeAircraft"`
	HoverVehicles  int              `json:"hoverVehicles"`
	MainAvenues    int              `json:"mainAvenues"`
	SideStreets    int              `json:"sideStreets"`
	DowntownPlazas int              `json:"downtownPlazas"`
	RoadLevelName  string           `json:"roadLevelName"`
	Ships          []ShipRender     `json:"ships,omitempty"`
	Aircraft       []AircraftRender `json:"aircraft,omitempty"`
}

func (e *Engine) initTransitLocked() {
	e.ships = nil
	e.nextShipID = 1
	e.aircraft = nil
	e.nextAircraftID = 1
}

// currentOceanShipTierLocked returns the highest maritime vessel tier (0..6) unlocked by tech.
func (e *Engine) currentOceanShipTierLocked() uint8 {
	switch {
	case e.hasTechLocked("vtol_maglev"):
		return ShipHydrofoil
	case e.hasTechLocked("combustion") && (e.hasTechLocked("steel_framing") || e.hasTechLocked("electricity")):
		return ShipCargo
	case e.hasTechLocked("steam_power"):
		return ShipSteamship
	case e.hasTechLocked("caravels"):
		return ShipCaravel
	case e.hasTechLocked("sailing"):
		return ShipSailboat
	case e.hasTechLocked("dugout_canoes"):
		return ShipCanoe
	default:
		return 0
	}
}

// currentAircraftKindLocked returns the highest atmospheric/orbital craft unlocked (0..4).
func (e *Engine) currentAircraftKindLocked() uint8 {
	switch {
	case e.hasTechLocked("orbital_launch"):
		return AirShuttle
	case e.hasTechLocked("vtol_maglev"):
		return AirVTOL
	case e.hasTechLocked("aviation") && e.hasTechLocked("computing"):
		return AirJet
	case e.hasTechLocked("aviation"):
		return AirPropPlane
	default:
		return 0
	}
}

func (e *Engine) citizenShipTierLocked(c *Citizen) uint8 {
	if c == nil {
		return 0
	}
	if c.RiverBoat {
		return ShipCanoe
	}
	if !c.OnBoat {
		return 0
	}
	tier := e.currentOceanShipTierLocked()
	if tier < ShipSailboat {
		return ShipSailboat
	}
	return tier
}

func shipSpeedForTier(tier uint8) float64 {
	switch tier {
	case ShipCanoe:
		return 0.30
	case ShipSailboat:
		return 0.42
	case ShipCaravel:
		return 0.56
	case ShipSteamship:
		return 0.72
	case ShipCargo:
		return 0.88
	case ShipHydrofoil:
		return 1.18
	default:
		return 0.40
	}
}

func (e *Engine) polityColorForIslandLocked(islandID int) string {
	if p := e.polityForIslandLocked(islandID); p != nil && p.Color != "" {
		return p.Color
	}
	return "#38bdf8"
}

func (e *Engine) isIslandAtWarWithLocked(islA, islB int) bool {
	pa := e.polityForIslandLocked(islA)
	pb := e.polityForIslandLocked(islB)
	if pa == nil || pb == nil || pa.ID == pb.ID {
		return false
	}
	for _, w := range e.wars {
		if !w.Active {
			continue
		}
		if (w.AttackerID == pa.ID && w.DefenderID == pb.ID) ||
			(w.AttackerID == pb.ID && w.DefenderID == pa.ID) {
			return true
		}
	}
	return false
}

// dispatchTransitLocked spawns autonomous merchant ships, warships, airplanes, VTOLs,
// and orbital shuttles from operational Docks, Airports, and Spaceports.
func (e *Engine) dispatchTransitLocked() {
	if e.nextShipID == 0 {
		e.nextShipID = 1
	}
	if e.nextAircraftID == 0 {
		e.nextAircraftID = 1
	}

	// 1. Maritime Fleet Dispatch (requires at least Dugout Canoes or Sailing + 1 Dock).
	shipTier := e.currentOceanShipTierLocked()
	if shipTier >= ShipSailboat && len(e.ships) < MaxActiveShips {
		var docks []*Building
		for _, b := range e.buildings {
			if b.Kind == "dock" && !b.OnFire {
				docks = append(docks, b)
			}
		}
		if len(docks) >= 2 && e.rng.Float64() < 0.45 {
			origin := docks[e.rng.Intn(len(docks))]
			var dests []*Building
			for _, d := range docks {
				if d.IslandID != origin.IslandID {
					dests = append(dests, d)
				}
			}
			if len(dests) > 0 {
				dest := dests[e.rng.Intn(len(dests))]
				sx, sy, okS := e.world.FindAdjacentWater(origin.X, origin.Y)
				tx, ty, okT := e.world.FindAdjacentWater(dest.X, dest.Y)
				if okS && okT {
					path := e.world.FindSeaPath(sx, sy, tx, ty)
					if len(path) >= 3 {
						role := "trade"
						label := fmt.Sprintf("%s → Isle #%d", shipTierName(shipTier), dest.IslandID)
						if e.isIslandAtWarWithLocked(origin.IslandID, dest.IslandID) {
							role = "warship"
							label = fmt.Sprintf("Naval Raid → Isle #%d", dest.IslandID)
						}
						dx := float64(path[1][0] - path[0][0])
						dy := float64(path[1][1] - path[0][1])
						dlen := math.Hypot(dx, dy)
						if dlen > 0.001 {
							dx /= dlen
							dy /= dlen
						}
						sh := &Ship{
							ID:           e.nextShipID,
							Tier:         shipTier,
							Role:         role,
							Label:        label,
							Color:        e.polityColorForIslandLocked(origin.IslandID),
							OriginIsland: origin.IslandID,
							DestIsland:   dest.IslandID,
							X:            float64(path[0][0]),
							Y:            float64(path[0][1]),
							DirX:         dx,
							DirY:         dy,
							Speed:        shipSpeedForTier(shipTier),
							Path:         path,
							PathIdx:      1,
						}
						e.nextShipID++
						e.ships = append(e.ships, sh)
					}
				}
			}
		} else if len(docks) == 1 && len(e.ships) < 3 && e.rng.Float64() < 0.25 {
			// Single-island coastal patrol / fishing vessel along offshore waters.
			origin := docks[0]
			sx, sy, okS := e.world.FindAdjacentWater(origin.X, origin.Y)
			if okS {
				tx := sx + e.rng.Intn(29) - 14
				ty := sy + e.rng.Intn(29) - 14
				if e.world.IsWater(tx, ty) {
					path := e.world.FindSeaPath(sx, sy, tx, ty)
					if len(path) >= 4 {
						dx := float64(path[1][0] - path[0][0])
						dy := float64(path[1][1] - path[0][1])
						dlen := math.Hypot(dx, dy)
						if dlen > 0.001 {
							dx /= dlen
							dy /= dlen
						}
						sh := &Ship{
							ID:           e.nextShipID,
							Tier:         shipTier,
							Role:         "ferry",
							Label:        fmt.Sprintf("Coastal %s", shipTierName(shipTier)),
							Color:        e.polityColorForIslandLocked(origin.IslandID),
							OriginIsland: origin.IslandID,
							DestIsland:   origin.IslandID,
							X:            float64(path[0][0]),
							Y:            float64(path[0][1]),
							DirX:         dx,
							DirY:         dy,
							Speed:        shipSpeedForTier(shipTier) * 0.85,
							Path:         path,
							PathIdx:      1,
						}
						e.nextShipID++
						e.ships = append(e.ships, sh)
					}
				}
			}
		}
	}

	// 2. Aviation & Spaceport Dispatch (Airplanes, VTOLs, Orbital Shuttles).
	airTier := e.currentAircraftKindLocked()
	if airTier == 0 || len(e.aircraft) >= MaxActiveAircraft {
		return
	}

	var airports []*Building
	var spaceports []*Building
	for _, b := range e.buildings {
		if b.OnFire {
			continue
		}
		if b.Kind == "airport" {
			airports = append(airports, b)
		} else if b.Kind == "spaceport" {
			spaceports = append(spaceports, b)
		}
	}

	// 2a. Orbital Shuttle vertical launch from Spaceports.
	if len(spaceports) > 0 && e.hasTechLocked("orbital_launch") && e.rng.Float64() < 0.24 {
		sp := spaceports[e.rng.Intn(len(spaceports))]
		ac := &Aircraft{
			ID:           e.nextAircraftID,
			Kind:         AirShuttle,
			Role:         "orbital",
			Label:        fmt.Sprintf("Orbital Shuttle Launch (Isle #%d)", sp.IslandID),
			Color:        e.polityColorForIslandLocked(sp.IslandID),
			OriginIsland: sp.IslandID,
			DestIsland:   sp.IslandID,
			StartX:       float64(sp.X),
			StartY:       float64(sp.Y),
			EndX:         float64(sp.X) + 8.0,
			EndY:         float64(sp.Y) - 6.0,
			X:            float64(sp.X),
			Y:            float64(sp.Y),
			Z:            1.0,
			DirX:         0.8,
			DirY:         -0.6,
			CruiseAlt:    34.0,
			Progress:     0,
			Speed:        0.022,
		}
		e.nextAircraftID++
		e.aircraft = append(e.aircraft, ac)
		return
	}

	// 2b. Inter-island Airplane / VTOL flights between Airports (or Spaceports).
	hubs := append([]*Building(nil), airports...)
	hubs = append(hubs, spaceports...)
	if len(hubs) == 0 || e.rng.Float64() > 0.42 {
		return
	}

	flightKind := AirPropPlane
	cruiseAlt := 11.0
	speed := 0.026
	if e.hasTechLocked("vtol_maglev") {
		flightKind = AirVTOL
		cruiseAlt = 13.5
		speed = 0.036
	} else if e.hasTechLocked("computing") {
		flightKind = AirJet
		cruiseAlt = 14.5
		speed = 0.032
	}

	origin := hubs[e.rng.Intn(len(hubs))]
	var destX, destY float64
	destIsl := origin.IslandID
	role := "passenger"
	label := ""

	var remoteHubs []*Building
	for _, h := range hubs {
		if h.ID != origin.ID && math.Hypot(float64(h.X-origin.X), float64(h.Y-origin.Y)) >= 10 {
			remoteHubs = append(remoteHubs, h)
		}
	}

	if len(remoteHubs) > 0 {
		dest := remoteHubs[e.rng.Intn(len(remoteHubs))]
		destX, destY = float64(dest.X), float64(dest.Y)
		destIsl = dest.IslandID
		if e.isIslandAtWarWithLocked(origin.IslandID, dest.IslandID) {
			role = "sortie"
			label = fmt.Sprintf("Air Sortie → Isle #%d", destIsl)
		} else {
			label = fmt.Sprintf("%s → Isle #%d", aircraftKindName(flightKind), destIsl)
		}
	} else {
		// Single airport: fly a scenic/recon route across the archipelago toward another discovered island or coast.
		targetX, targetY := float64(origin.X)+24.0, float64(origin.Y)+18.0
		for isl, anc := range e.islandAnchors {
			if isl != origin.IslandID {
				targetX, targetY = float64(anc[0]), float64(anc[1])
				destIsl = isl
				break
			}
		}
		targetX = clamp(targetX, 6, float64(e.world.Width-7))
		targetY = clamp(targetY, 6, float64(e.world.Height-7))
		destX, destY = targetX, targetY
		role = "cargo"
		label = fmt.Sprintf("%s Charter Flight", aircraftKindName(flightKind))
	}

	dx := destX - float64(origin.X)
	dy := destY - float64(origin.Y)
	dist := math.Hypot(dx, dy)
	if dist < 4.0 {
		return
	}
	ac := &Aircraft{
		ID:           e.nextAircraftID,
		Kind:         flightKind,
		Role:         role,
		Label:        label,
		Color:        e.polityColorForIslandLocked(origin.IslandID),
		OriginIsland: origin.IslandID,
		DestIsland:   destIsl,
		StartX:       float64(origin.X),
		StartY:       float64(origin.Y),
		EndX:         destX,
		EndY:         destY,
		X:            float64(origin.X),
		Y:            float64(origin.Y),
		Z:            1.0,
		DirX:         dx / dist,
		DirY:         dy / dist,
		CruiseAlt:    cruiseAlt,
		Progress:     0,
		Speed:        clamp(speed*(38.0/math.Max(16.0, dist)), 0.012, 0.048),
	}
	e.nextAircraftID++
	e.aircraft = append(e.aircraft, ac)
}

// stepTransitLocked advances active ships and 3D aircraft smoothly alongside road traffic.
func (e *Engine) stepTransitLocked(daysToRun int) {
	mult := 1.0
	if daysToRun > 1 {
		mult = clamp(float64(daysToRun)*0.55, 1.0, 14.0)
	}

	// 1. Advance Maritime Ships along water paths.
	if len(e.ships) > 0 {
		kept := e.ships[:0]
		for _, sh := range e.ships {
			remaining := sh.Speed * mult
			for remaining > 0 && sh.PathIdx < len(sh.Path) {
				nx := float64(sh.Path[sh.PathIdx][0])
				ny := float64(sh.Path[sh.PathIdx][1])
				dx := nx - sh.X
				dy := ny - sh.Y
				dist := math.Hypot(dx, dy)
				if dist > 0.001 {
					sh.DirX = dx / dist
					sh.DirY = dy / dist
				}
				if dist <= remaining {
					sh.X = nx
					sh.Y = ny
					remaining -= dist
					sh.PathIdx++
				} else {
					sh.X += (dx / dist) * remaining
					sh.Y += (dy / dist) * remaining
					remaining = 0
				}
			}
			if sh.PathIdx < len(sh.Path) {
				kept = append(kept, sh)
			} else if sh.Role == "trade" {
				e.dayGDP += 14.0 + float64(sh.Tier)*6.0
				e.adoptFromContactLocked(sh.OriginIsland, sh.DestIsland, "visiting merchants", nil)
			}
		}
		e.ships = kept
	}

	// 2. Advance 3D Aircraft (smooth takeoff -> cruise -> descent arc, or vertical orbital ascent).
	if len(e.aircraft) > 0 {
		kept := e.aircraft[:0]
		for _, ac := range e.aircraft {
			ac.Progress += ac.Speed * mult
			if ac.Progress >= 1.0 {
				if ac.Role == "orbital" {
					e.dayGDP += 90.0
				} else if ac.Role != "sortie" {
					e.dayGDP += 28.0 + float64(ac.Kind)*10.0
				}
				continue
			}

			t := ac.Progress
			ac.X = ac.StartX + (ac.EndX-ac.StartX)*t
			ac.Y = ac.StartY + (ac.EndY-ac.StartY)*t
			if ac.Kind == AirShuttle {
				// Accelerating vertical-to-orbital climb.
				ac.Z = 1.2 + t*t*ac.CruiseAlt
			} else {
				// Smooth sine flight profile (climb -> cruise -> landing).
				ac.Z = 1.2 + math.Sin(t*math.Pi)*ac.CruiseAlt
			}
			kept = append(kept, ac)
		}
		e.aircraft = kept
	}
}

func (e *Engine) shipRendersLocked() []ShipRender {
	if len(e.ships) == 0 {
		return nil
	}
	out := make([]ShipRender, len(e.ships))
	for i, sh := range e.ships {
		out[i] = ShipRender{
			ID:           sh.ID,
			Tier:         sh.Tier,
			Role:         sh.Role,
			Label:        sh.Label,
			Color:        sh.Color,
			OriginIsland: sh.OriginIsland,
			DestIsland:   sh.DestIsland,
			X:            math.Round(sh.X*100) / 100,
			Y:            math.Round(sh.Y*100) / 100,
			DX:           math.Round(sh.DirX*100) / 100,
			DY:           math.Round(sh.DirY*100) / 100,
		}
	}
	return out
}

func (e *Engine) aircraftRendersLocked() []AircraftRender {
	if len(e.aircraft) == 0 {
		return nil
	}
	out := make([]AircraftRender, len(e.aircraft))
	for i, ac := range e.aircraft {
		out[i] = AircraftRender{
			ID:           ac.ID,
			Kind:         ac.Kind,
			Role:         ac.Role,
			Label:        ac.Label,
			Color:        ac.Color,
			OriginIsland: ac.OriginIsland,
			DestIsland:   ac.DestIsland,
			X:            math.Round(ac.X*100) / 100,
			Y:            math.Round(ac.Y*100) / 100,
			Z:            math.Round(ac.Z*100) / 100,
			DX:           math.Round(ac.DirX*100) / 100,
			DY:           math.Round(ac.DirY*100) / 100,
		}
	}
	return out
}

func (e *Engine) transitSummaryLocked() TransitSummary {
	shipTier := e.currentOceanShipTierLocked()
	airTier := e.currentAircraftKindLocked()

	avenues, sides, plazas := 0, 0, 0
	for _, r := range e.roads {
		switch r.Tier {
		case RoadTierPlaza:
			plazas++
		case RoadTierAvenue:
			avenues++
		default:
			sides++
		}
	}

	hovers := 0
	for _, v := range e.vehicles {
		if v.Kind == VehicleHover {
			hovers++
		}
	}

	roadLvlName := "Dirt Footpaths"
	switch e.currentRoadLevelLocked() {
	case RoadPaved:
		roadLvlName = "Cobblestone Streets"
	case RoadAsphalt:
		roadLvlName = "Asphalt Avenues"
	case RoadSmart:
		roadLvlName = "Smart Maglev Boulevards"
	}

	return TransitSummary{
		ShipTier:       shipTier,
		ShipTierName:   shipTierName(shipTier),
		AirTier:        airTier,
		AirTierName:    aircraftKindName(airTier),
		ActiveShips:    len(e.ships),
		ActiveAircraft: len(e.aircraft),
		HoverVehicles:  hovers,
		MainAvenues:    avenues,
		SideStreets:    sides,
		DowntownPlazas: plazas,
		RoadLevelName:  roadLvlName,
		Ships:          e.shipRendersLocked(),
		Aircraft:       e.aircraftRendersLocked(),
	}
}
