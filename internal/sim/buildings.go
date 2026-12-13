package sim

import (
	"fmt"
	"math"

	"islandsim/internal/world"
)

func isResidentialKind(kind string) bool {
	return kind == "hut" || kind == "arcology"
}

func isEntertainmentKind(kind string) bool {
	switch kind {
	case "park", "tavern", "theater", "mall", "stadium":
		return true
	default:
		return false
	}
}

func isResearchHubKind(kind string) bool {
	switch kind {
	case "campfire", "school", "university", "lab":
		return true
	default:
		return false
	}
}

// buildingCapacity returns housing beds for residential structures across eras.
func buildingCapacity(kind string, level int) int {
	switch kind {
	case "hut":
		switch level {
		case 1:
			return 6
		case 2:
			return 10
		case 3:
			return 16
		default:
			return 26
		}
	case "arcology":
		return 60
	default:
		return 0
	}
}

// buildingDisplayName returns era- and level-appropriate display labels for every building.
func buildingDisplayName(kind string, level int) string {
	switch kind {
	case "fortification":
		return [...]string{"Timber Fence", "Stone Wall", "City Wall"}[max(1, min(3, level))-1]
	case "windmill":
		return "Windmill"
	case "livestock_pen":
		return "Livestock Pen"
	case "workshop":
		return "Workshop"
	case "waste_yard":
		return "Waste Yard"
	case "graveyard":
		return "Graveyard"
	case "hut":
		names := []string{"", "Wooden Hut", "Suburban House", "Brick Apartment", "High-Rise Tower"}
		if level >= 1 && level < len(names) {
			return names[level]
		}
		return "Residence"
	case "farm":
		names := []string{
			"",
			"Tribal Garden Plot",
			"Plowed Wheat Farm",
			"Mechanized Estate Farm",
			"Hydroponic Greenhouse",
			"Vertical Bio-Farm",
		}
		if level >= 1 && level < len(names) {
			return names[level]
		}
		return "Farm Plot"
	case "campfire":
		return "Campfire Circle"
	case "city_hall":
		return "City Hall"
	case "school":
		return "School"
	case "university":
		return "University"
	case "lab":
		return "Research Lab"
	case "hospital":
		return "Hospital"
	case "police":
		return "Police Station"
	case "fire_station":
		return "Fire Station"
	case "tavern":
		return "Tavern Plaza"
	case "guild_hall":
		return "Guild Hall"
	case "theater":
		return "Grand Theater"
	case "mall":
		return "Shopping Mall"
	case "stadium":
		return "Sports Stadium"
	case "airport":
		return "Airport"
	case "factory":
		return "Factory"
	case "power":
		return "Energy Tower"
	case "fusion":
		return "Fusion Reactor"
	case "office":
		return "Business Center"
	case "arcology":
		return "Arcology Mega-Tower"
	case "spaceport":
		return "Orbital Spaceport"
	case "park":
		return "City Park"
	case "market":
		return "Market Square"
	case "shrine":
		names := []string{"", "Sacred Grove", "Ancient Temple", "Church / Sanctuary", "Grand Cathedral", "Cosmic Sanctuary"}
		if level >= 1 && level < len(names) {
			return names[level]
		}
		return "Sacred Site"
	case "dock":
		return "Coastal Dock"
	case "oil_rig":
		return "Oil Pumpjack"
	case "gas_station":
		return "Gas Station"
	default:
		return kind
	}
}

func buildingPowerDraw(b *Building) int {
	switch b.Kind {
	case "hut":
		if b.Level == 3 {
			return 3
		}
		if b.Level >= 4 {
			return 6
		}
		return 0
	case "farm":
		if b.Level == 4 {
			return 4
		}
		if b.Level >= 5 {
			return 8
		}
		return 0
	case "hospital", "police", "fire_station", "school", "university", "city_hall", "dock", "gas_station", "theater":
		return 4
	case "oil_rig", "guild_hall":
		return 5
	case "factory", "mall", "lab":
		return 9
	case "office", "stadium", "airport":
		return 12
	case "arcology":
		return 16
	case "spaceport":
		return 20
	default:
		return 0
	}
}

func civicProjectSpec(p BuildProject) (kind, chronCat string, woodCost, gdpVal float64) {
	switch p {
	case ProjectWasteYard:
		return "waste_yard", "society", 12, 30
	case ProjectGraveyard:
		return "graveyard", "society", 10, 25
	case ProjectCampfire:
		return "campfire", "society", 8, 20
	case ProjectFarm:
		return "farm", "economy", 10, 35
	case ProjectWindmill:
		return "windmill", "economy", 23, 75
	case ProjectCityHall:
		return "city_hall", "society", 24, 95
	case ProjectSchool:
		return "school", "society", 20, 75
	case ProjectUniversity:
		return "university", "era", 26, 120
	case ProjectLab:
		return "era", "era", 28, 160 // corrected below
	case ProjectHospital:
		return "hospital", "society", 22, 85
	case ProjectPolice:
		return "police", "society", 20, 70
	case ProjectFireStation:
		return "fire_station", "society", 20, 70
	case ProjectTavern:
		return "tavern", "society", 16, 55
	case ProjectGuildHall:
		return "guild_hall", "economy", 22, 95
	case ProjectTheater:
		return "theater", "society", 22, 100
	case ProjectMall:
		return "mall", "economy", 28, 150
	case ProjectStadium:
		return "stadium", "society", 32, 180
	case ProjectAirport:
		return "airport", "colony", 32, 190
	case ProjectDock:
		return "dock", "colony", 22, 85
	case ProjectOilRig:
		return "oil_rig", "economy", 24, 125
	case ProjectGasStation:
		return "gas_station", "economy", 22, 115
	case ProjectFactory:
		return "factory", "economy", 24, 110
	case ProjectPower:
		return "power", "economy", 26, 130
	case ProjectFusion:
		return "fusion", "era", 34, 240
	case ProjectOffice:
		return "office", "economy", 26, 140
	case ProjectArcology:
		return "arcology", "era", 36, 260
	case ProjectSpaceport:
		return "spaceport", "era", 40, 320
	case ProjectPark:
		return "park", "society", 12, 45
	default:
		return "market", "economy", 18, 60
	}
}

func projectBuildingKind(p BuildProject) string {
	if p == ProjectLab {
		return "lab"
	}
	kind, _, _, _ := civicProjectSpec(p)
	return kind
}

// maxFarmLevelLocked returns the highest Farm Plot tier unlocked by discovered technologies.
// Estate farms can adopt steam machinery as a separate renovation.
func (e *Engine) maxFarmLevelLocked(island int) int {
	switch {
	case e.knowsPracticeLocked(island, "arcology"):
		return 5
	case e.knowsPracticeLocked(island, "hydroponics"):
		return 4
	case e.knowsPracticeLocked(island, "engineering") || e.knowsPracticeLocked(island, "steam_power"):
		return 3
	case e.knowsPracticeLocked(island, "agriculture"):
		return 2
	case e.knowsPracticeLocked(island, "domestication"):
		return 1
	default:
		return 0
	}
}

// maxHomeLevelAtLocked enforces Downtown vs. Suburb zoning so skyscrapers cluster in
// the urban core while outer neighborhoods stay colorful low-rise suburban homes.
func (e *Engine) maxHomeLevelAtLocked(x, y, islandID int) int {
	techMax := e.maxHomeLevelLocked(islandID)
	if techMax <= 2 {
		return techMax
	}

	ax, ay := e.islandAnchorLocked(islandID, x, y)
	dist := math.Hypot(float64(x-ax), float64(y-ay))

	// Suburban ring (> 14.5 tiles from town center): strictly low-rise suburban homes.
	if dist > 14.5 {
		return 2
	}
	// Mid-rise belt (9.5..14.5 tiles): caps at Brick Apartments (Lvl 3).
	if dist > 9.5 {
		if techMax > 3 {
			return 3
		}
		return techMax
	}

	// Downtown core (<= 9.5 tiles): allow High-Rise Towers up to a balanced skyline cap.
	if techMax >= 4 {
		highRises := 0
		pop := 0
		for _, b := range e.buildings {
			if b.IslandID == islandID && b.Kind == "hut" && b.Level >= 4 {
				highRises++
			}
		}
		for _, c := range e.citizens {
			if c.IslandID == islandID {
				pop++
			}
		}
		maxTowers := 5 + pop/45
		if highRises >= maxTowers {
			return 3
		}
	}
	return techMax
}

// findBuildSiteLocked places every 6-Era building type in its appropriate urban,
// suburban, agricultural, industrial, or coastal zone.
func (e *Engine) findBuildSiteLocked(cx, cy, islandID int, kind string) (int, int, bool) {
	bestX, bestY := 0, 0
	bestScore := -1e9
	found := false

	anchorX, anchorY := e.islandAnchorLocked(islandID, cx, cy)
	hasRoads := e.islandHasRoadsLocked(islandID)

	// 1. Oil Pumpjacks sit directly on rich subterranean oil deposits.
	if kind == "oil_rig" {
		for y := 2; y < e.world.Height-2; y++ {
			for x := 2; x < e.world.Width-2; x++ {
				if isRoadCorridor(x, y) {
					continue
				}
				t := e.world.At(x, y)
				if t == nil || t.IslandID != islandID || t.Oil < 10 || !e.world.IsBuildable(x, y) {
					continue
				}
				idx := y*e.world.Width + x
				if _, taken := e.buildingByTile[idx]; taken || e.inLivestockPenLocked(x, y, islandID) {
					continue
				}
				if _, hasRoad := e.roadByTile[idx]; hasRoad {
					continue
				}
				tooClose := false
				for _, b := range e.buildings {
					if b.Kind == "oil_rig" && b.IslandID == islandID && math.Hypot(float64(b.X-x), float64(b.Y-y)) < 6 {
						tooClose = true
						break
					}
				}
				if tooClose {
					continue
				}
				distAnchor := math.Hypot(float64(x-anchorX), float64(y-anchorY))
				score := t.Oil*0.3 - distAnchor*1.4
				if touchesRoadCorridor(x, y) {
					score += 10.0
				}
				if score > bestScore {
					bestScore = score
					bestX, bestY = x, y
					found = true
				}
			}
		}
		return bestX, bestY, found
	}

	// 2. Coastal Docks sit directly on buildable shoreline touching ocean water, spaced apart.
	if kind == "dock" {
		dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
		for y := 2; y < e.world.Height-2; y++ {
			for x := 2; x < e.world.Width-2; x++ {
				if isRoadCorridor(x, y) {
					continue
				}
				t := e.world.At(x, y)
				if t == nil || t.IslandID != islandID || !e.world.IsBuildable(x, y) {
					continue
				}
				idx := y*e.world.Width + x
				if _, taken := e.buildingByTile[idx]; taken || e.inLivestockPenLocked(x, y, islandID) {
					continue
				}
				if _, hasRoad := e.roadByTile[idx]; hasRoad {
					continue
				}
				tooClose := false
				for _, b := range e.buildings {
					if b.Kind == "dock" && b.IslandID == islandID && math.Hypot(float64(b.X-x), float64(b.Y-y)) < 6 {
						tooClose = true
						break
					}
				}
				if tooClose {
					continue
				}
				touchesOcean := false
				for _, d := range dirs {
					if e.world.IsWater(x+d[0], y+d[1]) {
						touchesOcean = true
						break
					}
				}
				if !touchesOcean {
					continue
				}
				distAnchor := math.Hypot(float64(x-anchorX), float64(y-anchorY))
				score := 100.0 - distAnchor*1.8
				if e.hasAdjacentRoadLocked(x, y) {
					score += 16.0
				} else if touchesRoadCorridor(x, y) {
					score += 6.0
				}
				if score > bestScore {
					bestScore = score
					bestX, bestY = x, y
					found = true
				}
			}
		}
		return bestX, bestY, found
	}

	// 3. Farm Plots form a fertile agricultural greenbelt outside the downtown core.
	if kind == "farm" {
		for dy := -24; dy <= 24; dy++ {
			for dx := -24; dx <= 24; dx++ {
				x, y := anchorX+dx, anchorY+dy
				if isRoadCorridor(x, y) {
					continue
				}
				t := e.world.At(x, y)
				if t == nil || t.IslandID != islandID || t.Biome != world.BiomePlains {
					continue
				}
				idx := y*e.world.Width + x
				if _, taken := e.buildingByTile[idx]; taken || e.inLivestockPenLocked(x, y, islandID) {
					continue
				}
				if _, hasRoad := e.roadByTile[idx]; hasRoad {
					continue
				}

				distAnchor := math.Hypot(float64(dx), float64(dy))
				if distAnchor < 4.5 {
					continue
				}

				// Encourage tidy farm clusters next to other farms or rural roads.
				adjFarms := 0
				adjUrban := 0
				for _, off := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nx, ny := x+off[0], y+off[1]
					if nx >= 0 && ny >= 0 && nx < e.world.Width && ny < e.world.Height {
						if nb, occ := e.buildingByTile[ny*e.world.Width+nx]; occ {
							if nb.Kind == "farm" {
								adjFarms++
							} else {
								adjUrban++
							}
						}
					}
				}

				distPref := math.Abs(distAnchor - 11.5)
				score := 85.0 + t.Food*0.25 - distPref*2.2 + float64(adjFarms)*14.0 - float64(adjUrban)*10.0
				if e.hasAdjacentRoadLocked(x, y) {
					score += 12.0
				} else if touchesRoadCorridor(x, y) {
					score += 6.0
				}
				if score > bestScore {
					bestScore = score
					bestX, bestY = x, y
					found = true
				}
			}
		}
		return bestX, bestY, found
	}

	// 4. Urban, Suburban, Civic & Landmark Zoning
	resCount := 0
	for _, b := range e.buildings {
		if b.IslandID == islandID && b.Kind == "hut" {
			resCount++
		}
	}

	idealRadius := 5.0
	switch kind {
	case "hut":
		// Early homes cluster tightly; as population grows, new homes expand into leafy suburbs.
		idealRadius = clamp(3.5+float64(resCount)*0.55, 3.5, 18.0)
	case "campfire", "city_hall", "park", "market", "tavern":
		idealRadius = 3.0
	case "office", "arcology", "mall", "guild_hall":
		idealRadius = 5.0
	case "school", "university", "lab", "hospital", "police", "fire_station", "shrine", "gas_station", "theater":
		idealRadius = 8.0
	case "windmill":
		idealRadius = 11.5
	case "stadium":
		idealRadius = 11.0
	case "factory", "power", "fusion", "waste_yard", "graveyard":
		idealRadius = 14.5
	case "airport", "spaceport":
		idealRadius = 18.0
	}

	searchRad := 26
	if kind == "airport" || kind == "spaceport" {
		searchRad = 30
	}

	for dy := -searchRad; dy <= searchRad; dy++ {
		for dx := -searchRad; dx <= searchRad; dx++ {
			x, y := anchorX+dx, anchorY+dy
			if isRoadCorridor(x, y) {
				continue
			}
			if kind != "park" && !touchesRoadCorridor(x, y) {
				continue
			}
			t := e.world.At(x, y)
			if t == nil || t.IslandID != islandID || !e.world.IsBuildable(x, y) {
				continue
			}
			idx := y*e.world.Width + x
			if _, taken := e.buildingByTile[idx]; taken || e.inLivestockPenLocked(x, y, islandID) {
				continue
			}
			if _, hasRoad := e.roadByTile[idx]; hasRoad {
				continue
			}

			adjRoad := e.hasAdjacentRoadLocked(x, y)
			if kind == "gas_station" && hasRoads && !adjRoad {
				continue
			}

			// Major outer landmarks (Airport / Spaceport / Stadium) prefer open surrounding tiles.
			openBonus := 0.0
			if kind == "airport" || kind == "spaceport" || kind == "stadium" {
				openTiles := 0
				for oy := -1; oy <= 1; oy++ {
					for ox := -1; ox <= 1; ox++ {
						if ox == 0 && oy == 0 {
							continue
						}
						nt := e.world.At(x+ox, y+oy)
						if nt != nil && nt.IslandID == islandID && e.world.IsBuildable(x+ox, y+oy) {
							if _, occ := e.buildingByTile[(y+oy)*e.world.Width+(x+ox)]; !occ {
								openTiles++
							}
						}
					}
				}
				openBonus = float64(openTiles) * 3.0
			}

			adjCount := 0
			industrialPenalty := 0.0
			for _, off := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+off[0], y+off[1]
				if nx >= 0 && ny >= 0 && nx < e.world.Width && ny < e.world.Height {
					if nb, occ := e.buildingByTile[ny*e.world.Width+nx]; occ {
						adjCount++
						if kind == "hut" && (nb.Kind == "factory" || nb.Kind == "power" || nb.Kind == "oil_rig" || nb.Kind == "airport") {
							industrialPenalty += 22.0
						}
					}
				}
			}

			distAnchor := math.Hypot(float64(x-anchorX), float64(y-anchorY))
			distPref := math.Abs(distAnchor - idealRadius)
			distCitizen := math.Hypot(float64(x-cx), float64(y-cy))

			score := 80.0 - distPref*2.0 - distCitizen*0.12 - float64(adjCount)*4.0 - industrialPenalty + openBonus
			if adjRoad {
				score += 24.0
			} else if hasRoads {
				distRoad := math.Min(16.0, e.nearestRoadDistLocked(x, y, islandID))
				score -= distRoad * 3.8
			}
			if (kind == "factory" || kind == "power" || kind == "fusion") && y < anchorY-3 {
				score += 8.0
			}
			if t.Biome == world.BiomePlains {
				score += 6.0
			}
			if score > bestScore {
				bestScore = score
				bestX, bestY = x, y
				found = true
			}
		}
	}
	return bestX, bestY, found
}

// executeFarmPlotLocked assigns farmers to real visible Farm Plots (Lvl 1..5) so citizens
// cultivate structured fields instead of wandering randomly across empty grass.
func (e *Engine) executeFarmPlotLocked(c *Citizen, season string, techBonus, powerMult float64, workers map[int]int) bool {
	plot := e.buildingByID[c.WorkFarmID]
	hasFarm := plot != nil && plot.Kind == "farm" && plot.IslandID == c.IslandID && !plot.OnFire
	if !hasFarm || workers[plot.ID] >= plot.Level+2 {
		var best *Building
		bestCost := math.Inf(1)
		for _, farm := range e.buildings {
			if farm.Kind != "farm" || farm.IslandID != c.IslandID || farm.OnFire {
				continue
			}
			cost := math.Hypot(c.X-float64(farm.X), c.Y-float64(farm.Y)) + float64(workers[farm.ID])*2.8
			cost += farm.FoodReserve / float64(farm.Level*55)
			if cost < bestCost {
				best, bestCost = farm, cost
			}
		}
		plot = best
	}
	if plot == nil || (c.Food < 36 && c.FoodStock < 1 &&
		math.Hypot(c.X-float64(plot.X), c.Y-float64(plot.Y)) >= 3) {
		c.Action = ActForage
		c.GoalX, c.GoalY = -1, -1
		return false
	}
	c.WorkFarmID = plot.ID
	workers[plot.ID]++
	c.GoalLabel = fmt.Sprintf("Working %s", plot.DisplayName())
	e.travelToLocked(c, float64(plot.X), float64(plot.Y), 0.76, plot.DisplayName())
	if c.VehicleID > 0 || math.Hypot(c.X-float64(plot.X), c.Y-float64(plot.Y)) >= 1.8 {
		return true
	}

	// Weather resilience scales by farm era: Lvl 4 Hydroponics & Lvl 5 Bio-Farms are winter-proof.
	seasonMult := 1.0
	if season == "Winter" && plot.Level < 4 {
		seasonMult = 0.62 + float64(plot.Level-1)*0.11
	}

	// Level-scaled productivity: each upgraded farm tier feeds dramatically more citizens.
	levelMult := 1.0
	switch plot.Level {
	case 1:
		levelMult = 1.05
	case 2:
		levelMult = 1.45
	case 3:
		levelMult = 1.95
		// Mechanized estate farms gain a tractor/logistics boost when fuel is stocked.
		if plot.Architecture == "steam" && e.fuelByIsland[c.IslandID] >= 4.0 {
			levelMult += 0.35
		}
	case 4:
		levelMult = 2.75 * (0.65 + 0.35*powerMult)
	default: // Level 5 Vertical Bio-Farm Tower
		levelMult = 3.90 * (0.70 + 0.30*powerMult)
	}

	// Crowded plots have less room to work. Higher tiers support more workers.
	roomToWork := clamp(float64(plot.Level+2)/float64(workers[plot.ID]), 0.35, 1)
	plot.LastFarmWork, plot.Fallow = e.tick, false
	yield := (6.1 + c.Traits.WorkEthic*2.6) * techBonus * seasonMult * levelMult * roomToWork
	if insects := e.insectPatchAtLocked(plot.X, plot.Y); insects != nil && plot.Level < 4 {
		pollination := yield * min(.21, insects.Pollinators*.026)
		loss := yield * min(.30, math.Max(0, insects.Pests-2)*.031)
		plot.PollinationGain += pollination
		plot.InsectCropLoss += loss
		yield += pollination - loss
	}
	if plot.Level == 2 || plot.Level == 3 {
		if mill := e.findNearestBuildingLocked(float64(plot.X), float64(plot.Y), plot.IslandID, "windmill"); mill != nil && !mill.OnFire && math.Hypot(float64(mill.X-plot.X), float64(mill.Y-plot.Y)) <= 12 {
			yield *= 1.10
		}
	}
	kept := math.Min(yield*0.4, math.Max(0, 24-c.FoodStock))
	c.FoodStock += kept
	funded := math.Min(plot.FarmCash, yield*0.72)
	plot.FarmCash -= funded
	c.Wealth += funded
	plot.FoodReserve = math.Min(float64(plot.Level)*160, plot.FoodReserve+yield-kept)
	e.dayGDP += yield * 1.25
	c.Energy = clamp(c.Energy-5, 0, 100)
	e.recordResearchEvidenceLocked(c, "farm", 0.0028+float64(plot.Level)*0.0005)
	return true
}
