package sim

import (
	"math"
	"sort"
)

type BuildProject uint8

const (
	ProjectNone BuildProject = iota
	ProjectHouse
	ProjectUpgrade
	ProjectMarket
	ProjectShrine
	ProjectCityHall
	ProjectSchool
	ProjectHospital
	ProjectPolice
	ProjectFireStation
	ProjectFactory
	ProjectPower
	ProjectOffice
	ProjectPark
	ProjectDock
	ProjectOilRig
	ProjectGasStation
)

type IslandDemand struct {
	IslandID         int `json:"islandId"`
	Population       int `json:"pop"`
	Homeless         int `json:"homeless"`
	HousingCap       int `json:"housingCap"`
	OpenBeds         int `json:"openBeds"`
	ResidentialCount int `json:"residential"`
	UpgradeableHomes int `json:"upgradeable"`

	CityHallCount    int `json:"cityHalls"`
	SchoolCount      int `json:"schools"`
	HospitalCount    int `json:"hospitals"`
	PoliceCount      int `json:"police"`
	FireStationCount int `json:"fireStations"`
	FactoryCount     int `json:"factories"`
	PowerPlantCount  int `json:"powerPlants"`
	OfficeCount      int `json:"offices"`
	ParkCount        int `json:"parks"`
	MarketCount      int `json:"markets"`
	ShrineCount      int `json:"shrines"`
	DockCount        int `json:"docks"`
	OilRigCount      int `json:"oilRigs"`
	GasStationCount  int `json:"gasStations"`

	ActiveFires  int     `json:"activeFires"`
	PowerDemand  int     `json:"powerDemand"`
	PowerSupply  int     `json:"powerSupply"`
	PowerRatio   float64 `json:"powerRatio"`
	Blackout     bool    `json:"blackout"`
	CrudeStock   int     `json:"crudeStock"`
	FuelStock    int     `json:"fuelStock"`
	FuelShortage bool    `json:"fuelShortage"`

	HousingDeficit  int `json:"housingDeficit"`
	CityHallNeed    int `json:"cityHallNeed"`
	SchoolNeed      int `json:"schoolNeed"`
	HospitalNeed    int `json:"hospitalNeed"`
	PoliceNeed      int `json:"policeNeed"`
	FireStationNeed int `json:"fireStationNeed"`
	FactoryNeed     int `json:"factoryNeed"`
	PowerNeed       int `json:"powerNeed"`
	OfficeNeed      int `json:"officeNeed"`
	ParkNeed        int `json:"parkNeed"`
	MarketNeed      int `json:"marketNeed"`
	ShrineNeed      int `json:"shrineNeed"`
	DockNeed        int `json:"dockNeed"`
	OilRigNeed      int `json:"oilRigNeed"`
	GasStationNeed  int `json:"gasStationNeed"`

	HousingPressure   int `json:"housingPressure"`
	FoodPressure      int `json:"foodPressure"`
	HealthPressure    int `json:"healthPressure"`
	SafetyPressure    int `json:"safetyPressure"`
	FirePressure      int `json:"firePressure"`
	EducationPressure int `json:"educationPressure"`
	PowerPressure     int `json:"powerPressure"`
	FuelPressure      int `json:"fuelPressure"`
}

func (d IslandDemand) CivicNeedsTotal() int {
	return d.CityHallNeed + d.SchoolNeed + d.HospitalNeed + d.PoliceNeed +
		d.FireStationNeed + d.FactoryNeed + d.PowerNeed + d.OfficeNeed +
		d.ParkNeed + d.MarketNeed + d.DockNeed + d.OilRigNeed + d.GasStationNeed
}

func (d IslandDemand) ConstructionDemand() float64 {
	score := 0.0
	if d.HousingDeficit > 0 {
		score += math.Min(1.0, float64(d.HousingDeficit)/12.0)
	}
	if civic := d.CivicNeedsTotal(); civic > 0 {
		score += math.Min(0.75, float64(civic)*0.22)
	}
	if d.UpgradeableHomes > 0 {
		score += 0.2
	}
	return clamp(score, 0, 1)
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
	case "hospital", "police", "fire_station", "school", "city_hall", "dock", "gas_station":
		return 4
	case "oil_rig":
		return 6
	case "factory":
		return 10
	case "office":
		return 12
	default:
		return 0
	}
}

func (e *Engine) computeIslandDemandsLocked() map[int]IslandDemand {
	demands := make(map[int]*IslandDemand)
	ensure := func(islandID int) *IslandDemand {
		if islandID <= 0 {
			islandID = 1
		}
		d, ok := demands[islandID]
		if !ok {
			d = &IslandDemand{IslandID: islandID, PowerRatio: 1.0}
			demands[islandID] = d
		}
		return d
	}

	foodStockSum := make(map[int]float64)
	sickCount := make(map[int]int)
	faithSum := make(map[int]float64)
	childCount := make(map[int]int)
	eduSum := make(map[int]float64)
	engineersByIsland := make(map[int]int)

	for _, c := range e.citizens {
		d := ensure(c.IslandID)
		d.Population++
		if c.HomeID == 0 && !c.OnBoat {
			d.Homeless++
		}
		foodStockSum[c.IslandID] += c.FoodStock
		faithSum[c.IslandID] += c.Traits.Faith
		eduSum[c.IslandID] += c.Education
		if c.SickDays > 0 {
			sickCount[c.IslandID]++
		}
		if c.AgeYears() < 15 {
			childCount[c.IslandID]++
		}
		if c.Profession == ProfEngineer && c.JailedDays == 0 {
			engineersByIsland[c.IslandID]++
		}
	}

	maxHomeLvl := e.era + 1
	totalBuildingsByIsland := make(map[int]int)

	for _, b := range e.buildings {
		d := ensure(b.IslandID)
		totalBuildingsByIsland[b.IslandID]++
		if b.OnFire {
			d.ActiveFires++
		}
		d.PowerDemand += buildingPowerDraw(b)

		switch b.Kind {
		case "hut":
			d.ResidentialCount++
			capBeds := b.Capacity()
			d.HousingCap += capBeds
			if free := capBeds - len(b.Occupants); free > 0 {
				d.OpenBeds += free
			}
			if b.Level < maxHomeLvl {
				d.UpgradeableHomes++
			}
		case "city_hall":
			d.CityHallCount++
		case "school":
			d.SchoolCount++
		case "hospital":
			d.HospitalCount++
		case "police":
			d.PoliceCount++
		case "fire_station":
			d.FireStationCount++
		case "factory":
			d.FactoryCount++
		case "power":
			d.PowerPlantCount++
		case "office":
			d.OfficeCount++
		case "park":
			d.ParkCount++
		case "market":
			d.MarketCount++
		case "shrine":
			d.ShrineCount++
		case "dock":
			d.DockCount++
		case "oil_rig":
			d.OilRigCount++
		case "gas_station":
			d.GasStationCount++
		}
	}

	crimeRate := e.computeCrimeRateLocked()
	result := make(map[int]IslandDemand, len(demands))

	for id, d := range demands {
		if d.Population == 0 {
			result[id] = *d
			continue
		}

		if d.PowerPlantCount > 0 {
			maxSupply := d.PowerPlantCount * 90
			supply := d.PowerPlantCount*20 + engineersByIsland[id]*25
			if supply > maxSupply {
				supply = maxSupply
			}
			d.PowerSupply = supply
		}
		if d.PowerDemand > 0 && e.era >= EraIndustrial {
			d.PowerRatio = clamp(float64(d.PowerSupply)/float64(d.PowerDemand), 0, 1)
			d.Blackout = d.PowerSupply < d.PowerDemand
		} else {
			d.PowerRatio = 1.0
			d.Blackout = false
		}

		// Fuel & Crude Reserves (Industrial+ Era)
		crude := e.crudeByIsland[id]
		fuel := e.fuelByIsland[id]
		d.CrudeStock = int(math.Round(crude))
		d.FuelStock = int(math.Round(fuel))
		if e.era >= EraIndustrial {
			d.FuelShortage = d.GasStationCount == 0 || fuel < 4.0
		}

		baseDeficit := d.Homeless - d.OpenBeds
		if baseDeficit < 0 {
			baseDeficit = 0
		}
		buffer := 0
		if d.Population >= 12 && d.OpenBeds < 4 {
			buffer = 4 - d.OpenBeds
		}
		d.HousingDeficit = baseDeficit + buffer

		if d.Population >= 22 && d.CityHallCount == 0 {
			d.CityHallNeed = 1
		}
		if d.Population >= 20 {
			target := 1 + d.Population/95
			if d.SchoolCount < target {
				d.SchoolNeed = target - d.SchoolCount
			}
		}
		if d.Population >= 26 || sickCount[id] >= 3 {
			target := 1 + d.Population/110
			if d.HospitalCount < target {
				d.HospitalNeed = target - d.HospitalCount
			}
		}
		if d.Population >= 28 || crimeRate >= 5.0 {
			target := 1 + d.Population/115
			if d.PoliceCount < target {
				d.PoliceNeed = target - d.PoliceCount
			}
		}
		if totalBuildingsByIsland[id] >= 8 || d.ActiveFires > 0 {
			target := 1 + totalBuildingsByIsland[id]/38
			if d.FireStationCount < target {
				d.FireStationNeed = target - d.FireStationCount
			}
		}
		if e.era >= EraAgrarian && d.Population >= 20 {
			target := 1 + d.Population/60
			if d.MarketCount < target {
				d.MarketNeed = target - d.MarketCount
			}
		}
		if e.era >= EraAgrarian && d.Population >= 22 {
			target := 1
			if d.Population >= 120 {
				target = 2
			}
			if d.DockCount < target {
				d.DockNeed = target - d.DockCount
			}
		}
		if e.era >= EraAgrarian && d.Population >= 30 {
			target := 1 + d.Population/75
			if d.FactoryCount < target {
				d.FactoryNeed = target - d.FactoryCount
			}
		}
		if e.era >= EraIndustrial {
			neededPlants := 1
			if d.PowerDemand > 0 {
				neededPlants = int(math.Ceil(float64(d.PowerDemand+15) / 65.0))
			}
			if d.PowerPlantCount < neededPlants {
				d.PowerNeed = neededPlants - d.PowerPlantCount
			}

			// Oil Pumpjacks unlock in Industrial Era on islands with remaining crude deposits.
			if d.Population >= 20 && e.world.CountOilTiles(id) > 0 {
				targetRigs := 1 + d.Population/95
				if targetRigs > 3 {
					targetRigs = 3
				}
				if d.OilRigCount < targetRigs {
					d.OilRigNeed = targetRigs - d.OilRigCount
				}
			}

			// Gas Stations refine crude into usable fuel and are strictly required for cars.
			if d.Population >= 20 {
				targetGas := 1 + d.Population/85
				if d.GasStationCount < targetGas {
					d.GasStationNeed = targetGas - d.GasStationCount
				}
			}
		}
		if e.era >= EraIndustrial && d.Population >= 40 {
			target := 1 + d.Population/80
			if d.OfficeCount < target {
				d.OfficeNeed = target - d.OfficeCount
			}
		}
		if d.Population >= 32 {
			target := 1 + d.Population/55
			if d.ParkCount < target {
				d.ParkNeed = target - d.ParkCount
			}
		}

		avgFaith := faithSum[id] / float64(d.Population)
		if d.Population >= 18 && avgFaith >= 0.44 {
			target := 1 + d.Population/75
			if d.ShrineCount < target {
				d.ShrineNeed = target - d.ShrineCount
			}
		}

		if d.HousingDeficit > 0 {
			d.HousingPressure = int(math.Round(clamp(float64(d.HousingDeficit)/float64(d.Population)*180+20, 0, 100)))
		} else if d.HousingCap > 0 {
			occ := float64(d.Population) / float64(d.HousingCap)
			d.HousingPressure = int(math.Round(clamp((occ-0.75)*160, 0, 40)))
		}

		foodPerCap := foodStockSum[id] / float64(d.Population)
		d.FoodPressure = int(math.Round(clamp((16.0-foodPerCap)/16.0*100.0, 0, 100)))

		sickRatio := float64(sickCount[id]) / float64(d.Population)
		healthBase := sickRatio * 480.0
		if d.HospitalNeed > 0 {
			healthBase += 22.0
		}
		d.HealthPressure = int(math.Round(clamp(healthBase, 0, 100)))

		safetyBase := crimeRate * 4.5
		if d.PoliceNeed > 0 {
			safetyBase += 18.0
		}
		d.SafetyPressure = int(math.Round(clamp(safetyBase, 0, 100)))

		fireBase := float64(d.ActiveFires) * 45.0
		if d.FireStationNeed > 0 {
			fireBase += 25.0
		}
		d.FirePressure = int(math.Round(clamp(fireBase, 0, 100)))

		avgEdu := eduSum[id] / float64(d.Population)
		eduBase := (100.0-avgEdu)*0.7 + float64(childCount[id])/float64(d.Population)*40.0
		if d.SchoolCount > 0 {
			eduBase *= 0.65
		}
		d.EducationPressure = int(math.Round(clamp(eduBase, 0, 100)))

		if e.era >= EraIndustrial && d.PowerDemand > 0 {
			d.PowerPressure = int(math.Round(clamp((1.0-d.PowerRatio)*100.0, 0, 100)))
			if d.PowerDemand > 0 && d.PowerSupply < d.PowerDemand+12 && d.PowerPressure < 30 {
				d.PowerPressure = 30
			}
		}

		if e.era >= EraIndustrial {
			if d.GasStationCount == 0 || d.OilRigCount == 0 {
				d.FuelPressure = 95
			} else {
				d.FuelPressure = int(math.Round(clamp((100.0 - fuel), 0, 100)))
			}
		}

		result[id] = *d
	}

	return result
}

func (e *Engine) sortedIslandDemandsLocked() []IslandDemand {
	demands := e.computeIslandDemandsLocked()
	out := make([]IslandDemand, 0, len(demands))
	for _, d := range demands {
		if d.Population > 0 || d.ResidentialCount > 0 {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].IslandID < out[j].IslandID
	})
	return out
}
