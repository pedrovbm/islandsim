package sim

import "math"

const (
	wastePerResident       = 0.12
	wasteYardDailyCapacity = 12.0
	gravesPerYard          = 160
)

func (e *Engine) stepServicesLocked(demands map[int]IslandDemand) {
	for island, demand := range demands {
		e.wasteByIsland[island] += float64(demand.Population) * wastePerResident
	}
	for _, building := range e.buildings {
		if building.OnFire {
			continue
		}
		island := building.IslandID
		switch building.Kind {
		case "waste_yard":
			disposed := math.Min(e.wasteByIsland[island], wasteYardDailyCapacity)
			e.wasteByIsland[island] -= disposed
			building.WasteProcessed += disposed
		case "graveyard":
			buried := min(e.pendingBurials[island], max(0, gravesPerYard-building.Burials), 4)
			e.pendingBurials[island] -= buried
			building.Burials += buried
		}
	}
}
