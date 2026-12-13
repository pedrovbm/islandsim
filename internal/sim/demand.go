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
	ProjectUpgradeFarm
	ProjectMarket
	ProjectShrine
	ProjectCampfire
	ProjectFarm
	ProjectCityHall
	ProjectSchool
	ProjectUniversity
	ProjectLab
	ProjectHospital
	ProjectPolice
	ProjectFireStation
	ProjectTavern
	ProjectGuildHall
	ProjectTheater
	ProjectMall
	ProjectStadium
	ProjectAirport
	ProjectFactory
	ProjectPower
	ProjectFusion
	ProjectOffice
	ProjectArcology
	ProjectSpaceport
	ProjectPark
	ProjectDock
	ProjectOilRig
	ProjectGasStation
	ProjectWasteYard
	ProjectGraveyard
	ProjectFortification
	ProjectWildlifeProtection
	ProjectWindmill
	ProjectRenovate
)

type IslandDemand struct {
	WindmillCount    int `json:"windmills"`
	WindmillNeed     int `json:"windmillNeed"`
	RenovationNeed   int `json:"renovationNeed"`
	IslandID         int `json:"islandId"`
	Population       int `json:"pop"`
	Homeless         int `json:"homeless"`
	HousingCap       int `json:"housingCap"`
	OpenBeds         int `json:"openBeds"`
	ResidentialCount int `json:"residential"`
	UpgradeableHomes int `json:"upgradeable"`
	FarmCount        int `json:"farms"`
	UpgradeableFarms int `json:"upgradeableFarms"`

	CampfireCount          int     `json:"campfires"`
	CityHallCount          int     `json:"cityHalls"`
	SchoolCount            int     `json:"schools"`
	UniversityCount        int     `json:"universities"`
	LabCount               int     `json:"labs"`
	HospitalCount          int     `json:"hospitals"`
	PoliceCount            int     `json:"police"`
	FireStationCount       int     `json:"fireStations"`
	TavernCount            int     `json:"taverns"`
	GuildHallCount         int     `json:"guildHalls"`
	TheaterCount           int     `json:"theaters"`
	MallCount              int     `json:"malls"`
	StadiumCount           int     `json:"stadiums"`
	AirportCount           int     `json:"airports"`
	FactoryCount           int     `json:"factories"`
	PowerPlantCount        int     `json:"powerPlants"`
	FusionCount            int     `json:"fusions"`
	OfficeCount            int     `json:"offices"`
	ArcologyCount          int     `json:"arcologies"`
	SpaceportCount         int     `json:"spaceports"`
	ParkCount              int     `json:"parks"`
	MarketCount            int     `json:"markets"`
	ShrineCount            int     `json:"shrines"`
	DockCount              int     `json:"docks"`
	OilRigCount            int     `json:"oilRigs"`
	GasStationCount        int     `json:"gasStations"`
	WorkshopCount          int     `json:"workshops"`
	WasteYardCount         int     `json:"wasteYards"`
	FortificationLevel     int     `json:"fortificationLevel"`
	FortificationCondition int     `json:"fortificationCondition"`
	GraveyardCount         int     `json:"graveyards"`
	VacantHomes            int     `json:"vacantHomes"`
	WasteBacklog           float64 `json:"wasteBacklog"`
	PendingBurials         int     `json:"pendingBurials"`

	ActiveFires  int     `json:"activeFires"`
	PowerDemand  int     `json:"powerDemand"`
	PowerSupply  int     `json:"powerSupply"`
	PowerRatio   float64 `json:"powerRatio"`
	Blackout     bool    `json:"blackout"`
	CrudeStock   int     `json:"crudeStock"`
	FuelStock    int     `json:"fuelStock"`
	FuelShortage bool    `json:"fuelShortage"`
	CrimeRate    float64 `json:"crimeRate"`

	HousingDeficit         int               `json:"housingDeficit"`
	CampfireNeed           int               `json:"campfireNeed"`
	FarmNeed               int               `json:"farmNeed"`
	CityHallNeed           int               `json:"cityHallNeed"`
	SchoolNeed             int               `json:"schoolNeed"`
	UniversityNeed         int               `json:"universityNeed"`
	LabNeed                int               `json:"labNeed"`
	HospitalNeed           int               `json:"hospitalNeed"`
	PoliceNeed             int               `json:"policeNeed"`
	FireStationNeed        int               `json:"fireStationNeed"`
	TavernNeed             int               `json:"tavernNeed"`
	GuildHallNeed          int               `json:"guildHallNeed"`
	TheaterNeed            int               `json:"theaterNeed"`
	MallNeed               int               `json:"mallNeed"`
	StadiumNeed            int               `json:"stadiumNeed"`
	AirportNeed            int               `json:"airportNeed"`
	FactoryNeed            int               `json:"factoryNeed"`
	PowerNeed              int               `json:"powerNeed"`
	FusionNeed             int               `json:"fusionNeed"`
	OfficeNeed             int               `json:"officeNeed"`
	ArcologyNeed           int               `json:"arcologyNeed"`
	SpaceportNeed          int               `json:"spaceportNeed"`
	ParkNeed               int               `json:"parkNeed"`
	MarketNeed             int               `json:"marketNeed"`
	ShrineNeed             int               `json:"shrineNeed"`
	DockNeed               int               `json:"dockNeed"`
	OilRigNeed             int               `json:"oilRigNeed"`
	GasStationNeed         int               `json:"gasStationNeed"`
	WasteYardNeed          int               `json:"wasteYardNeed"`
	WildlifeProtectionNeed int               `json:"wildlifeProtectionNeed"`
	Wildlife               WildlifeIncidents `json:"wildlife"`
	FortificationNeed      int               `json:"fortificationNeed"`
	GraveyardNeed          int               `json:"graveyardNeed"`

	HousingPressure   int `json:"housingPressure"`
	FoodPressure      int `json:"foodPressure"`
	HealthPressure    int `json:"healthPressure"`
	SafetyPressure    int `json:"safetyPressure"`
	FirePressure      int `json:"firePressure"`
	EducationPressure int `json:"educationPressure"`
	PowerPressure     int `json:"powerPressure"`
	FuelPressure      int `json:"fuelPressure"`
	LeisurePressure   int `json:"leisurePressure"`
}

func (d IslandDemand) EntertainmentCount() int {
	return d.ParkCount + d.TavernCount + d.TheaterCount + d.MallCount + d.StadiumCount
}

func (d IslandDemand) CivicNeedsTotal() int {
	return d.CampfireNeed + d.FarmNeed + d.CityHallNeed + d.SchoolNeed +
		d.UniversityNeed + d.LabNeed + d.HospitalNeed + d.PoliceNeed +
		d.FireStationNeed + d.TavernNeed + d.GuildHallNeed + d.TheaterNeed +
		d.MallNeed + d.StadiumNeed + d.AirportNeed + d.FactoryNeed +
		d.PowerNeed + d.FusionNeed + d.OfficeNeed + d.ArcologyNeed +
		d.SpaceportNeed + d.ParkNeed + d.MarketNeed + d.DockNeed +
		d.OilRigNeed + d.GasStationNeed + d.WasteYardNeed + d.GraveyardNeed + d.FortificationNeed + d.WildlifeProtectionNeed + d.WindmillNeed + d.RenovationNeed
}

func (d IslandDemand) ConstructionDemand() float64 {
	score := 0.0
	if d.HousingDeficit > 0 {
		score += math.Min(1.0, float64(d.HousingDeficit)/12.0)
	}
	if civic := d.CivicNeedsTotal(); civic > 0 {
		score += math.Min(0.85, float64(civic)*0.22)
	}
	if d.PowerNeed > 0 || d.FusionNeed > 0 || d.OilRigNeed > 0 || d.GasStationNeed > 0 || d.FarmNeed > 0 {
		score += 0.35
	}
	if d.UpgradeableHomes > 0 || d.UpgradeableFarms > 0 {
		score += 0.22
	}
	return clamp(score, 0, 1)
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
		if c.HomeID == 0 && !c.OnBoat && c.JailedDays == 0 {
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

	totalBuildingsByIsland := make(map[int]int)

	for _, b := range e.buildings {
		d := ensure(b.IslandID)
		totalBuildingsByIsland[b.IslandID]++
		if b.OnFire {
			d.ActiveFires++
		}
		d.PowerDemand += buildingPowerDraw(b)
		if wildlifeProtectionNeed(b) > 0 {
			d.WildlifeProtectionNeed++
		}
		if isResidentialKind(b.Kind) && !b.OnFire && len(b.Occupants) == 0 {
			d.VacantHomes++
		}

		if e.renovationAvailableLocked(b) {
			d.RenovationNeed++
		}
		switch b.Kind {
		case "windmill":
			d.WindmillCount++
		case "hut":
			if b.OnFire {
				continue
			}
			d.ResidentialCount++
			capBeds := buildingCapacity(b.Kind, b.Level)
			d.HousingCap += capBeds
			if free := capBeds - len(b.Occupants); free > 0 {
				d.OpenBeds += free
			}
			if b.Level < e.maxHomeLevelAtLocked(b.X, b.Y, b.IslandID) {
				d.UpgradeableHomes++
			}
		case "arcology":
			d.ArcologyCount++
			if b.OnFire {
				continue
			}
			d.ResidentialCount++
			capBeds := buildingCapacity(b.Kind, b.Level)
			d.HousingCap += capBeds
			if free := capBeds - len(b.Occupants); free > 0 {
				d.OpenBeds += free
			}
		case "farm":
			d.FarmCount++
			if !b.OnFire {
				foodStockSum[b.IslandID] += b.FoodReserve
			}
			if b.Level < e.maxFarmLevelLocked(b.IslandID) {
				d.UpgradeableFarms++
			}
		case "campfire":
			d.CampfireCount++
		case "city_hall":
			d.CityHallCount++
		case "school":
			d.SchoolCount++
		case "university":
			d.UniversityCount++
		case "lab":
			d.LabCount++
		case "hospital":
			d.HospitalCount++
		case "police":
			d.PoliceCount++
		case "fire_station":
			d.FireStationCount++
		case "tavern":
			d.TavernCount++
		case "guild_hall":
			d.GuildHallCount++
		case "theater":
			d.TheaterCount++
		case "mall":
			d.MallCount++
		case "stadium":
			d.StadiumCount++
		case "airport":
			d.AirportCount++
		case "factory":
			d.FactoryCount++
		case "power":
			d.PowerPlantCount++
		case "fusion":
			d.FusionCount++
		case "office":
			d.OfficeCount++
		case "spaceport":
			d.SpaceportCount++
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
		case "workshop":
			d.WorkshopCount++
		case "waste_yard":
			d.WasteYardCount++
		case "fortification":
			if b.Fortification != nil && !b.OnFire {
				d.FortificationLevel = b.Level
				d.FortificationCondition = b.Fortification.Condition
			}
		case "graveyard":
			if b.Burials < gravesPerYard {
				d.GraveyardCount++
			}
		}
	}

	result := make(map[int]IslandDemand, len(demands))

	for id, d := range demands {
		maxFarmLvl := e.maxFarmLevelLocked(id)
		hasDomestication := e.knowsPracticeLocked(id, "domestication")
		hasSailing := e.knowsPracticeLocked(id, "sailing")
		hasCurrency := e.knowsPracticeLocked(id, "currency")
		hasWriting := e.knowsPracticeLocked(id, "writing")
		hasMetallurgy := e.knowsPracticeLocked(id, "metallurgy")
		hasCivicLaw := e.knowsPracticeLocked(id, "civic_law")
		hasScholarship := e.knowsPracticeLocked(id, "scholarship")
		hasMedicine := e.knowsPracticeLocked(id, "medicine")
		hasFireTech := e.knowsPracticeLocked(id, "sanitation_fire")
		hasSteam := e.knowsPracticeLocked(id, "steam_power")
		hasElectricity := e.knowsPracticeLocked(id, "electricity")
		hasMassCulture := e.knowsPracticeLocked(id, "mass_culture")
		hasComputing := e.knowsPracticeLocked(id, "computing")
		hasAviation := e.knowsPracticeLocked(id, "aviation")
		hasFusion := e.knowsPracticeLocked(id, "fusion_power")
		hasArcology := e.knowsPracticeLocked(id, "arcology")
		hasOrbital := e.knowsPracticeLocked(id, "orbital_launch")
		hasOil := e.knowsPracticeLocked(id, "oil_drilling")
		hasCombustion := e.knowsPracticeLocked(id, "combustion")
		hasSkyscrapers := e.knowsPracticeLocked(id, "steel_framing")
		if d.FarmCount >= 2 && d.WindmillCount == 0 && e.knowsPracticeLocked(id, "engineering") {
			d.WindmillNeed = 1
		}
		if d.Population == 0 {
			result[id] = *d
			continue
		}

		islandCrime := 0.0
		if e.crimeByIsland != nil {
			islandCrime = (e.crimeByIsland[id] / math.Max(12.0, float64(d.Population))) * 14.0
		}
		d.CrimeRate = math.Round(islandCrime*10) / 10

		if d.PowerPlantCount > 0 || d.FusionCount > 0 {
			maxSupply := d.PowerPlantCount*140 + d.FusionCount*420
			supply := d.PowerPlantCount*40 + d.FusionCount*240 + engineersByIsland[id]*32
			if supply > maxSupply {
				supply = maxSupply
			}
			d.PowerSupply = supply
		}
		if d.PowerDemand > 0 && hasElectricity {
			d.PowerRatio = clamp(float64(d.PowerSupply)/float64(d.PowerDemand), 0, 1)
			d.Blackout = d.PowerSupply < d.PowerDemand
		} else {
			d.PowerRatio = 1.0
			d.Blackout = false
		}

		crude := e.crudeByIsland[id]
		fuel := e.fuelByIsland[id]
		d.CrudeStock = int(math.Round(crude))
		d.FuelStock = int(math.Round(fuel))
		if hasCombustion && d.Population >= 14 {
			d.FuelShortage = d.GasStationCount == 0 || fuel < 4.0
		}

		// Construction supplies only the beds existing residences cannot provide.
		d.HousingDeficit = max(0, d.Homeless-d.OpenBeds)
		d.WasteBacklog = math.Round(e.wasteByIsland[id]*10) / 10
		d.PendingBurials = e.pendingBurials[id]
		if d.ResidentialCount > 0 {
			d.Wildlife = e.wildlifeIncidents[id]
			recentWildlifeAttack := d.Wildlife.Attacks > 0 && e.tick-min(e.tick, d.Wildlife.LastAttack) < 3*DaysPerYear
			desired := 0
			if recentWildlifeAttack {
				desired = 1
			}
			if e.exposedSettlementLocked(id) {
				desired = e.fortificationLevelLocked(id)
			}
			if d.FortificationLevel < desired || (d.FortificationLevel > 0 && d.FortificationCondition < 65) {
				d.FortificationNeed = 1
			}
			if d.WasteBacklog >= 12 {
				d.WasteYardNeed = max(0, (d.Population+79)/80-d.WasteYardCount)
			}
			if d.PendingBurials > 0 && d.GraveyardCount == 0 {
				d.GraveyardNeed = 1
			}
		}

		// Step 2: Colony Bootstrap + 6-Era Tech-Gated Unlocks.
		if d.ResidentialCount > 0 {
			// Tribal Campfire Circle (early research & storytelling hub before Schools exist).
			if !hasWriting && d.SchoolCount == 0 && d.Population >= 10 && d.CampfireCount == 0 {
				d.CampfireNeed = 1
			}

			// Visible Farm Plots unlock as soon as Crop Domestication is discovered.
			if hasDomestication && d.Population >= 4 {
				popPerFarm := 22 + maxFarmLvl*7
				targetFarms := 1 + d.Population/popPerFarm
				if foodStockSum[id] < float64(d.Population)*3 {
					targetFarms += d.Population / (2 * popPerFarm)
				}
				if d.FarmCount < targetFarms {
					d.FarmNeed = targetFarms - d.FarmCount
				}
			}

			if hasSailing && d.Population >= 4 {
				targetDock := 1
				if d.Population >= 120 {
					targetDock = 2
				}
				if d.DockCount < targetDock {
					d.DockNeed = targetDock - d.DockCount
				}
			}

			if hasCurrency && d.Population >= 10 {
				target := 1 + d.Population/65
				if d.MarketCount < target {
					d.MarketNeed = target - d.MarketCount
				}
			}

			if hasWriting && d.Population >= 14 {
				target := 1 + d.Population/95
				if d.SchoolCount < target {
					d.SchoolNeed = target - d.SchoolCount
				}
			}

			if d.Population >= 14 {
				if (hasCurrency || hasCivicLaw) && d.Population >= 18 {
					target := 1 + d.Population/95
					if target > 3 {
						target = 3
					}
					if d.TavernCount < target {
						d.TavernNeed = target - d.TavernCount
					}
				}
				if hasCivicLaw && hasMetallurgy && d.Population >= 26 {
					target := 1 + d.Population/120
					if target > 2 {
						target = 2
					}
					if d.GuildHallCount < target {
						d.GuildHallNeed = target - d.GuildHallCount
					}
				}
				if hasScholarship && d.Population >= 30 {
					target := 1 + d.Population/130
					if target > 2 {
						target = 2
					}
					if d.UniversityCount < target {
						d.UniversityNeed = target - d.UniversityCount
					}
				}
				if hasComputing && d.Population >= 42 {
					target := 1 + d.Population/140
					if target > 2 {
						target = 2
					}
					if d.LabCount < target {
						d.LabNeed = target - d.LabCount
					}
				}

				if hasCivicLaw && d.Population >= 22 && d.ResidentialCount >= 3 && d.CityHallCount == 0 {
					d.CityHallNeed = 1
				}
				if hasMedicine && (d.Population >= 20 || sickCount[id] >= 3) {
					target := 1 + d.Population/110
					if d.HospitalCount < target {
						d.HospitalNeed = target - d.HospitalCount
					}
				}
				if hasCivicLaw && (d.Population >= 26 || (d.Population >= 16 && islandCrime >= 5.0)) {
					target := 1 + d.Population/115
					if d.PoliceCount < target {
						d.PoliceNeed = target - d.PoliceCount
					}
				}
				if (hasFireTech && totalBuildingsByIsland[id] >= 6) || (e.knowsPracticeLocked(id, "masonry") && d.ActiveFires > 0) {
					target := 1 + totalBuildingsByIsland[id]/36
					if d.FireStationCount < target {
						d.FireStationNeed = target - d.FireStationCount
					}
				}
				if hasSteam && d.Population >= 24 {
					target := 1 + d.Population/75
					if d.FactoryCount < target {
						d.FactoryNeed = target - d.FactoryCount
					}
				}

				// Power grid: Fusion Reactors supersede Energy Towers once Nuclear Fusion unlocks.
				if hasFusion {
					neededFusion := 1
					if d.PowerDemand > 0 {
						neededFusion = int(math.Ceil(float64(d.PowerDemand+40) / 320.0))
					}
					if d.FusionCount < neededFusion {
						d.FusionNeed = neededFusion - d.FusionCount
					}
				} else if hasElectricity {
					neededPlants := 1
					if d.PowerDemand > 0 {
						neededPlants = int(math.Ceil(float64(d.PowerDemand+25) / 95.0))
					}
					if d.PowerPlantCount < neededPlants {
						d.PowerNeed = neededPlants - d.PowerPlantCount
					}
				}

				if hasOil && e.world.CountOilTiles(id) > 0 {
					targetRigs := 1 + d.Population/85
					if targetRigs > 4 {
						targetRigs = 4
					}
					if d.OilRigCount < targetRigs {
						d.OilRigNeed = targetRigs - d.OilRigCount
					}
				}
				if hasCombustion {
					targetGas := 1 + d.Population/75
					if targetGas > 5 {
						targetGas = 5
					}
					if d.GasStationCount < targetGas {
						d.GasStationNeed = targetGas - d.GasStationCount
					}
				}
				if hasSkyscrapers && d.Population >= 34 {
					target := 1 + d.Population/85
					if d.OfficeCount < target {
						d.OfficeNeed = target - d.OfficeCount
					}
				}

				// Industrial & Modern Entertainment Landmarks
				if hasElectricity && d.Population >= 38 {
					target := 1 + d.Population/120
					if target > 2 {
						target = 2
					}
					if d.TheaterCount < target {
						d.TheaterNeed = target - d.TheaterCount
					}
				}
				if hasMassCulture && d.Population >= 50 {
					target := 1 + d.Population/140
					if target > 2 {
						target = 2
					}
					if d.MallCount < target {
						d.MallNeed = target - d.MallCount
					}
				}
				if hasMassCulture && d.Population >= 70 && d.StadiumCount == 0 {
					d.StadiumNeed = 1
				}
				if hasAviation && d.Population >= 45 && d.AirportCount == 0 {
					d.AirportNeed = 1
				}

				// Future Era Capstone Landmarks
				if hasArcology && d.Population >= 75 {
					target := 1 + d.Population/140
					if target > 3 {
						target = 3
					}
					if d.ArcologyCount < target {
						d.ArcologyNeed = target - d.ArcologyCount
					}
				}
				if hasOrbital && d.Population >= 85 && d.SpaceportCount == 0 {
					d.SpaceportNeed = 1
				}

				if hasCivicLaw && d.Population >= 26 {
					target := 1 + d.Population/60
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
			}
		}

		// Step 3: Normalized 0..100 pressure bars.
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

		safetyBase := islandCrime * 4.5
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
		if d.SchoolCount+d.UniversityCount > 0 {
			eduBase *= 0.65
		}
		d.EducationPressure = int(math.Round(clamp(eduBase, 0, 100)))

		if hasElectricity && d.PowerDemand > 0 {
			d.PowerPressure = int(math.Round(clamp((1.0-d.PowerRatio)*100.0, 0, 100)))
			if d.PowerSupply < d.PowerDemand+15 && d.PowerPressure < 30 {
				d.PowerPressure = 30
			}
		}

		if hasCombustion && d.Population >= 14 {
			if d.GasStationCount == 0 || d.OilRigCount == 0 {
				d.FuelPressure = 95
			} else {
				d.FuelPressure = int(math.Round(clamp(100.0-fuel, 0, 100)))
			}
		}

		// Leisure & Culture pressure rises as towns grow without Parks, Taverns, Theaters, Malls, or Stadiums.
		if d.Population >= 18 {
			leisureCap := float64(d.ParkCount*22 + d.TavernCount*28 + d.TheaterCount*45 + d.MallCount*65 + d.StadiumCount*110)
			ratio := leisureCap / float64(d.Population)
			d.LeisurePressure = int(math.Round(clamp((1.0-ratio)*100.0, 0, 100)))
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
