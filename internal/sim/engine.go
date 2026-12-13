package sim

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"sync"
	"time"

	"islandsim/internal/world"
)

const (
	DefaultWidth    = 160
	DefaultHeight   = 160
	DaysPerYear     = 360
	FounderCount    = 30
	HutWoodCost     = 18.0
	CivicWoodCost   = 22.0
	BoatWoodCost    = 10.0
	PopulationLimit = 0 // Zero leaves population uncapped.
)

type PopStats struct {
	Population      int     `json:"pop"`
	PopulationLimit int     `json:"populationLimit"`
	Buildings       int     `json:"buildings"`
	Roads           int     `json:"roads"`
	Vehicles        int     `json:"vehicles"`
	Ships           int     `json:"ships"`
	Aircraft        int     `json:"aircraft"`
	ShipTier        uint8   `json:"shipTier"`
	Indoors         int     `json:"indoors"`
	AvgLeisure      int     `json:"avgLeisure"`
	HousingCap      int     `json:"housingCap"`
	Homeless        int     `json:"homeless"`
	Sick            int     `json:"sick"`
	ActiveFires     int     `json:"activeFires"`
	PowerSupply     int     `json:"powerSupply"`
	PowerDemand     int     `json:"powerDemand"`
	Blackout        bool    `json:"blackout"`
	CrudeStock      int     `json:"crudeStock"`
	FuelStock       int     `json:"fuelStock"`
	FuelShortage    bool    `json:"fuelShortage"`
	EducationPct    int     `json:"educationPct"`
	Births          int     `json:"births"`
	Deaths          int     `json:"deaths"`
	BirthsYear      int     `json:"birthsYear"`
	DeathsYear      int     `json:"deathsYear"`
	AvgLifespan     float64 `json:"avgLifespan"`
	Knowledge       int     `json:"knowledge"`
	TechCount       int     `json:"techCount"`
	TechTotal       int     `json:"techTotal"`
	ReligionCount   int     `json:"religionCount"`
	PolityCount     int     `json:"polityCount"`
	ActiveWars      int     `json:"activeWars"`
	Alliances       int     `json:"alliances"`
	MaxGen          int     `json:"maxGen"`
	Era             int     `json:"era"`
	EraName         string  `json:"eraName"`
	GDP             int     `json:"gdp"`
	Gini            float64 `json:"gini"`
	CrimeRate       float64 `json:"crimeRate"`
	FaithPct        int     `json:"faithPct"`
	Happiness       int     `json:"happiness"`
	Criminals       int     `json:"criminals"`
	Boats           int     `json:"boats"`
	Colonies        int     `json:"colonies"`
}

type InitMessage struct {
	Type  string       `json:"type"`
	World *world.World `json:"world"`
	State TickMessage  `json:"state"`
}

type TickMessage struct {
	Type            string           `json:"type"`
	Tick            uint64           `json:"tick"`
	Year            int              `json:"year"`
	Day             int              `json:"day"`
	Season          string           `json:"season"`
	Speed           int              `json:"speed"`
	Totals          world.Totals     `json:"totals"`
	Stats           PopStats         `json:"stats"`
	Buildings       []*Building      `json:"buildings"`
	Roads           []*Road          `json:"roads,omitempty"`
	Animals         []AnimalRender   `json:"animals"`
	ClearedWoodland []int            `json:"clearedWoodland"`
	Citizens        []CitizenRender  `json:"citizens"`
	Vehicles        []VehicleRender  `json:"vehicles,omitempty"`
	Ships           []ShipRender     `json:"ships,omitempty"`
	Aircraft        []AircraftRender `json:"aircraft,omitempty"`
	Revealed        []int            `json:"revealed,omitempty"`
	Events          []string         `json:"events,omitempty"`
	Anomalies       []AnomalyStatus  `json:"anomalies"`
}

type Engine struct {
	mu     sync.RWMutex
	rng    *rand.Rand
	world  *world.World
	tick   uint64
	year   int
	day    int
	speed  int
	dayAcc float64

	nextCitizenID      int
	nextBuildingID     int
	nextExpeditionID   int
	voyagesPlanned     int
	voyagesDeparted    int
	voyagesReturned    int
	voyageOutcome      VoyageOutcome
	settlementFounders map[int]SettlementFounder
	settlersMoved      int
	rivalryDeaths      int
	citizens           []*Citizen
	citizenByID        map[int]*Citizen
	namesByID          map[int]string
	shoreline          []int
	buildings          []*Building
	buildingByID       map[int]*Building
	buildingByTile     map[int]*Building

	roads          []*Road
	roadByTile     map[int]*Road
	roadsDirty     bool
	vehicles       []*Vehicle
	nextVehicleID  int
	ships          []*Ship
	nextShipID     int
	aircraft       []*Aircraft
	nextAircraftID int

	crudeByIsland      map[int]float64
	fuelByIsland       map[int]float64
	woodByIsland       map[int]float64
	stoneByIsland      map[int]float64
	crimeByIsland      map[int]float64
	wasteByIsland      map[int]float64
	pendingBurials     map[int]int
	animals            []*Animal
	wildGrass          map[int]grassUse
	wildlifeIncidents  map[int]WildlifeIncidents
	wildCarrion        map[int]WildlifeCarrion
	wildlifeEvents     map[int]map[string]WildlifeEvents
	wildlifeHistory    []WildlifeYear
	wildlifeCoasts     []int
	habitatDisturbance map[int]HabitatDisturbance
	insectPatches      []InsectPatch
	ownedWildlife      map[int][]*Animal
	nextAnimalID       int
	islandAnchors      map[int][2]int

	techUnlocked        map[string]TechRecord
	islandPractices     map[int]map[string]bool
	techProgress        map[string]float64
	researchEvidence    map[int]map[string]float64
	lastStudyTick       map[string]uint64
	dailyResearchEffort map[string]float64
	dailyResearchLoss   float64

	religions      []*Religion
	religionByID   map[int]*Religion
	nextReligionID int

	founderGenome PolicyGenome
	genomeHistory []GenomeSample

	polities     []*Polity
	polityByID   map[int]*Polity
	islandPolity map[int]int
	nextPolityID int

	relations      []*DiplomaticRelation
	relationByPair map[int64]*DiplomaticRelation
	wars           []*WarRecord
	nextWarID      int
	totalWarDead   int
	atomicStrikes  int

	totalBirths int
	totalDeaths int
	knowledge   float64
	era         int
	spawnX      int
	spawnY      int

	gdpWindow   [DaysPerYear]float64
	crimeWindow [DaysPerYear]int
	birthWindow [DaysPerYear]int
	deathWindow [DaysPerYear]int
	windowIdx   int
	dayGDP      float64
	dayCrimes   int
	dayBirths   int
	dayDeaths   int
	deathAges   []float64

	chronicle   []ChronicleEntry
	nextChronID int
	history     []HistorySample
	milestones  map[string]int

	anomalies   []*anomalySlot
	anomalyByID map[string]*anomalySlot

	idleSleepAfter  time.Duration
	maxCatchUpDays  int
	populationLimit int
	lastViewerAt    time.Time
	lastSimAt       time.Time
	sleeping        bool
	dirty           bool

	discoveredIslands map[int]bool
	recentEvents      []string
	pendingRevealed   []int

	subMu sync.Mutex
	subs  map[chan []byte]struct{}
}

func NewEngine(seed int64) *Engine {
	now := time.Now().UTC()
	e := &Engine{
		speed:           1,
		anomalyByID:     make(map[string]*anomalySlot),
		maxCatchUpDays:  DefaultMaxCatchUpDays,
		populationLimit: PopulationLimit,
		lastViewerAt:    now,
		lastSimAt:       now,
		subs:            make(map[chan []byte]struct{}),
		dirty:           true,
	}
	e.initWorldLocked(seed)
	return e
}

func (e *Engine) initWorldLocked(seed int64) {
	e.rng = rand.New(rand.NewSource(seed + 1337))
	e.world = world.Generate(seed, DefaultWidth, DefaultHeight)
	e.shoreline = nil
	e.wasteByIsland = make(map[int]float64)
	e.pendingBurials = make(map[int]int)
	e.tick = 0
	e.year = 1
	e.day = 1
	e.dayAcc = 0

	e.nextCitizenID = 1
	e.nextBuildingID = 1
	e.nextExpeditionID = 1
	e.voyagesPlanned, e.settlersMoved, e.rivalryDeaths = 0, 0, 0
	e.voyagesDeparted, e.voyagesReturned = 0, 0
	e.voyageOutcome = VoyageOutcome{}
	e.settlementFounders = make(map[int]SettlementFounder)
	e.citizens = nil
	e.citizenByID = make(map[int]*Citizen)
	e.namesByID = make(map[int]string)
	e.buildings = nil
	e.buildingByID = make(map[int]*Building)
	e.buildingByTile = make(map[int]*Building)

	e.roads = nil
	e.roadByTile = make(map[int]*Road)
	e.initWildlifeLocked()
	e.roadsDirty = true
	e.vehicles = nil
	e.nextVehicleID = 1
	e.initTransitLocked()

	e.crudeByIsland = make(map[int]float64)
	e.fuelByIsland = make(map[int]float64)
	e.woodByIsland = map[int]float64{1: 24}
	e.stoneByIsland = make(map[int]float64)
	e.crimeByIsland = make(map[int]float64)

	e.totalBirths = 0
	e.totalDeaths = 0
	e.initTechStateLocked()
	e.initReligionsLocked()
	e.initPolitiesLocked()
	e.initDiplomacyLocked()

	e.gdpWindow = [DaysPerYear]float64{}
	e.crimeWindow = [DaysPerYear]int{}
	e.birthWindow = [DaysPerYear]int{}
	e.deathWindow = [DaysPerYear]int{}
	e.windowIdx = 0
	e.dayGDP = 0
	e.dayCrimes = 0
	e.dayBirths = 0
	e.dayDeaths = 0
	e.deathAges = nil

	e.chronicle = nil
	e.nextChronID = 0
	e.history = nil
	e.milestones = make(map[string]int)

	e.discoveredIslands = map[int]bool{1: true}
	e.recentEvents = nil
	e.pendingRevealed = nil

	e.spawnX, e.spawnY = e.world.FindSpawnPoint()
	e.islandAnchors = map[int][2]int{1: {e.spawnX, e.spawnY}}
	e.resetAnomaliesLocked()
	e.spawnFoundersLocked()
	e.captureFounderGenomeLocked()
	e.addChronicleLocked("society", "30 founding settlers landed in the river valley with only stone-age survival instincts.")
	e.recordHistorySampleLocked()
}

func (e *Engine) CitizenDetail(id int) (CitizenDetail, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	c, ok := e.citizenByID[id]
	if !ok {
		name, existed := e.namesByID[id]
		if !existed {
			return CitizenDetail{}, false
		}
		return CitizenDetail{ID: id, Name: name, Alive: false}, true
	}

	gen := c.Generation
	if gen <= 0 {
		gen = 1
	}
	routineDay := int((e.tick + uint64(c.ID)) % 7)

	detail := CitizenDetail{
		ID:            c.ID,
		Name:          c.FullName(),
		Sex:           c.Sex,
		Age:           c.AgeYears(),
		Generation:    gen,
		Alive:         true,
		Profession:    c.Profession.String(),
		Action:        c.Action.String(),
		Goal:          c.GoalLabel,
		SchedulePhase: schedulePhaseFor(routineDay),
		Indoors:       c.Indoors,
		IndoorPlace:   c.IndoorPlace,
		Food:          int(math.Round(c.Food)),
		Energy:        int(math.Round(c.Energy)),
		Health:        int(math.Round(c.Health)),
		Happiness:     int(math.Round(c.Happiness)),
		Education:     int(math.Round(c.Education)),
		Leisure:       int(math.Round(c.Leisure)),
		Wealth:        int(math.Round(c.Wealth)),
		FoodStock:     int(math.Round(c.FoodStock)),
		MeatStock:     int(math.Round(c.MeatStock)),
		WoodStock:     int(math.Round(c.WoodStock)),
		StoneStock:    int(math.Round(c.StoneStock)),
		GoodsStock:    int(math.Round(c.GoodsStock)),
		IslandID:      c.IslandID,
		Sick:          c.SickDays > 0,
		OnBoat:        c.OnBoat || c.RiverBoat,
		InVehicle:     c.VehicleID > 0,
		CarFuel:       int(math.Round(c.CarFuel)),
		Jailed:        c.JailedDays > 0,
		HasHome:       c.HomeID > 0,
		Traits:        c.Traits,
		Genome:        c.Genome,
		History:       append([]string(nil), c.History...),
		Mind:          e.mindDetailLocked(c),
	}
	if tier := e.citizenShipTierLocked(c); tier > 0 {
		detail.ShipTierName = shipTierName(tier)
	}
	if p := e.polityForCitizenLocked(c); p != nil && p.FallenYear == 0 {
		islands := e.polityOwnedIslandsLocked(p.ID)
		detail.PolityID = p.ID
		detail.PolityName = p.Name
		detail.PolityGov = polityDisplayGov(p, len(islands))
		detail.PolityColor = p.Color
		if p.LeaderID == c.ID {
			detail.LeaderTitle = p.LeaderTitle
		}
	}
	if rel := e.religionForCitizenLocked(c); rel != nil && rel.ExtinctYear == 0 {
		detail.ReligionName = rel.Name
		detail.ReligionType = rel.Type
		detail.ReligionColor = rel.Color
	}
	if c.SpouseID > 0 {
		detail.SpouseName = e.namesByID[c.SpouseID]
	}
	if c.MotherID > 0 {
		detail.Parents = append(detail.Parents, e.namesByID[c.MotherID])
	}
	if c.FatherID > 0 {
		detail.Parents = append(detail.Parents, e.namesByID[c.FatherID])
	}
	for _, cid := range c.ChildrenIDs {
		if n, exists := e.namesByID[cid]; exists {
			detail.Children = append(detail.Children, n)
		}
	}
	return detail, true
}

func (e *Engine) stepDayLocked() {
	e.tick++
	e.day++
	if e.day > DaysPerYear {
		e.closeWildlifeYearLocked()
		e.day = 1
		e.year++
	}
	season := seasonForDay(e.day)
	e.stepInsectsLocked(season)

	if e.tick%5 == 0 {
		e.world.RegenerateResources(season)
	}
	e.tickAnomaliesLocked()

	for isl, val := range e.crimeByIsland {
		if val <= 0.05 {
			delete(e.crimeByIsland, isl)
		} else {
			e.crimeByIsland[isl] = val * 0.985
		}
	}

	e.dayGDP = 0
	e.dayCrimes = 0
	e.dayBirths = 0
	e.dayDeaths = 0

	encounterGrid := e.stepWildlifeLocked()

	if len(e.citizens) == 0 {
		e.commitWindowsLocked()
		e.checkMilestonesLocked()
		return
	}

	clear(e.dailyResearchEffort)
	e.dailyResearchLoss = 0
	e.stepTechResearchLocked()
	e.stepReligionsLocked(season)
	e.stepPolitiesLocked()
	e.stepDiplomacyAndWarLocked()
	e.stepFiresLocked(season)
	e.assignHomelessCitizensLocked()

	if e.tick%12 == 0 {
		e.dispatchTransitLocked()
	}
	if e.tick%60 == 0 {
		e.upgradeRoadsLocked()
	}

	demands := e.computeIslandDemandsLocked()
	e.stepFuelEconomyLocked(demands)
	e.stepServicesLocked(demands)

	availableFood := make(map[int]float64)
	staffByIsland := make(map[int]*islandStaff)
	getStaff := func(isl int) *islandStaff {
		s, ok := staffByIsland[isl]
		if !ok {
			s = &islandStaff{}
			staffByIsland[isl] = s
		}
		return s
	}

	for _, c := range e.citizens {
		availableFood[c.IslandID] += math.Min(24, c.FoodStock+c.MeatStock)
		st := getStaff(c.IslandID)
		if c.SickDays > 0 {
			st.sick++
		}
		if c.AgeYears() >= 15 && !c.OnBoat && c.JailedDays == 0 {
			st.adults++
			adjustStaffCount(st, c.Profession, 1)
		}
	}

	for _, b := range e.buildings {
		if b.OnFire {
			continue
		}
		if b.Kind == "farm" {
			availableFood[b.IslandID] += b.FoodReserve
		} else if b.Household != nil && len(b.Occupants) > 0 {
			availableFood[b.IslandID] += b.Household.Food
		}
	}
	gini := e.computeGiniLocked()

	reservedBeds := make(map[int]int)
	reservedProj := make(map[int]map[BuildProject]int)
	resCount := func(isl int, p BuildProject) int {
		if m, ok := reservedProj[isl]; ok {
			return m[p]
		}
		return 0
	}
	incRes := func(isl int, p BuildProject) {
		m, ok := reservedProj[isl]
		if !ok {
			m = make(map[BuildProject]int)
			reservedProj[isl] = m
		}
		m[p]++
	}

	newHomeBeds := func(c *Citizen) int {
		if c.StoneStock >= 8 && e.knowsPracticeLocked(c.IslandID, "masonry") {
			return 10
		}
		return 6
	}

	projectNeed := func(d IslandDemand, p BuildProject) int {
		switch p {
		case ProjectCampfire:
			return d.CampfireNeed
		case ProjectRenovate:
			return d.RenovationNeed
		case ProjectWindmill:
			return d.WindmillNeed
		case ProjectFarm:
			return d.FarmNeed
		case ProjectCityHall:
			return d.CityHallNeed
		case ProjectSchool:
			return d.SchoolNeed
		case ProjectUniversity:
			return d.UniversityNeed
		case ProjectLab:
			return d.LabNeed
		case ProjectHospital:
			return d.HospitalNeed
		case ProjectPolice:
			return d.PoliceNeed
		case ProjectFireStation:
			return d.FireStationNeed
		case ProjectFortification:
			return d.FortificationNeed
		case ProjectWildlifeProtection:
			return d.WildlifeProtectionNeed
		case ProjectTavern:
			return d.TavernNeed
		case ProjectGuildHall:
			return d.GuildHallNeed
		case ProjectTheater:
			return d.TheaterNeed
		case ProjectMall:
			return d.MallNeed
		case ProjectStadium:
			return d.StadiumNeed
		case ProjectAirport:
			return d.AirportNeed
		case ProjectFactory:
			return d.FactoryNeed
		case ProjectPower:
			return d.PowerNeed
		case ProjectFusion:
			return d.FusionNeed
		case ProjectOffice:
			return d.OfficeNeed
		case ProjectArcology:
			return d.ArcologyNeed
		case ProjectSpaceport:
			return d.SpaceportNeed
		case ProjectMarket:
			return d.MarketNeed
		case ProjectPark:
			return d.ParkNeed
		case ProjectDock:
			return d.DockNeed
		case ProjectOilRig:
			return d.OilRigNeed
		case ProjectGasStation:
			return d.GasStationNeed
		case ProjectWasteYard:
			return d.WasteYardNeed
		case ProjectGraveyard:
			return d.GraveyardNeed
		case ProjectShrine:
			return d.ShrineNeed
		default:
			return 0
		}
	}

	for _, c := range e.citizens {
		if c.BuildProject == ProjectNone {
			continue
		}
		if c.JailedDays > 0 || c.OnBoat || c.ExpeditionID > 0 {
			c.BuildProject = ProjectNone
			continue
		}
		d := demands[c.IslandID]
		switch c.BuildProject {
		case ProjectHouse:
			if reservedBeds[c.IslandID] < d.HousingDeficit {
				reservedBeds[c.IslandID] += newHomeBeds(c)
			} else {
				c.BuildProject = ProjectNone
			}
		case ProjectUpgrade:
			if d.UpgradeableHomes == 0 {
				c.BuildProject = ProjectNone
			}
		case ProjectUpgradeFarm:
			if d.UpgradeableFarms == 0 {
				c.BuildProject = ProjectNone
			}
		default:
			if resCount(c.IslandID, c.BuildProject) < projectNeed(d, c.BuildProject) {
				incRes(c.IslandID, c.BuildProject)
			} else {
				c.BuildProject = ProjectNone
			}
		}
	}

	civicPriority := []BuildProject{
		ProjectFarm,
		ProjectFusion,
		ProjectPower,
		ProjectOilRig,
		ProjectGasStation,
		ProjectDock,
		ProjectCampfire,
		ProjectGraveyard,
		ProjectWasteYard,
		ProjectFortification,
		ProjectWildlifeProtection,
		ProjectFireStation,
		ProjectHospital,
		ProjectSchool,
		ProjectUniversity,
		ProjectLab,
		ProjectCityHall,
		ProjectPolice,
		ProjectMarket,
		ProjectTavern,
		ProjectGuildHall,
		ProjectFactory,
		ProjectOffice,
		ProjectTheater,
		ProjectMall,
		ProjectStadium,
		ProjectAirport,
		ProjectArcology,
		ProjectSpaceport,
		ProjectPark,
		ProjectWindmill,
		ProjectRenovate,
	}

	nextUnreservedCivic := func(isl int, d IslandDemand) BuildProject {
		for _, p := range civicPriority {
			if projectNeed(d, p)-resCount(isl, p) > 0 {
				return p
			}
		}
		return ProjectNone
	}

	var anomCtx *AnomalyContext
	if e.hasActiveAnomaliesLocked() {
		anomCtx = e.anomalyCtxLocked()
	}

	var newborns []*Citizen
	var deadIDs []int

	// Rotate first access to finite food, jobs and partners so older IDs are not always served first.
	farmWorkers := make(map[int]int)
	start := int(e.tick % uint64(max(1, len(e.citizens))))
	for i := range e.citizens {
		c := e.citizens[(start+i)%len(e.citizens)]
		if c.Health <= 0 {
			continue
		}
		if c.Mind.Plan != "" && c.Mind.PlanUntil <= e.tick && c.ExpeditionID == 0 && !c.OnBoat {
			c.Mind.Plan = ""
			c.HasWorkshopSite = false
		}
		c.AgeDays++
		if c.BirthCooldown > 0 {
			c.BirthCooldown--
		}

		if c.JailedDays > 0 {
			e.detachVehicleLocked(c)
			c.JailedDays--
			c.Action = ActJailed
			c.GoalLabel = "Serving jail sentence"
			c.BuildProject = ProjectNone
			c.RiverBoat = false
			c.PendingBridge = false
			c.ExpeditionID = 0
			c.Food = math.Max(c.Food, 55)
			c.Energy = math.Max(c.Energy, 65)
			c.Happiness = clamp(c.Happiness-0.8, 0, 100)
			if ps := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "police"); ps != nil {
				e.enterBuildingLocked(c, ps, "Serving jail sentence")
			}
			if c.JailedDays == 0 {
				e.leaveBuildingLocked(c)
				c.ClearGoal()
				c.AddLog(e.year, "Released from jail")
			}
			continue
		}

		d := demands[c.IslandID]
		foodPerCapita := availableFood[c.IslandID] / float64(max(1, d.Population))
		st := getStaff(c.IslandID)
		builderRatio := 0.0
		if d.Population > 0 {
			builderRatio = float64(st.builders) / float64(d.Population)
		}
		ctx := SocietyContext{
			ConstructionDemand: d.ConstructionDemand(),
			BuilderRatio:       builderRatio,
			FoodPerCapita:      foodPerCapita,
			Gini:               gini,
			CrimeRate:          d.CrimeRate,
			Era:                e.era,
			Year:               e.year,
			Demand:             d,
			DoctorCount:        st.doctors,
			FirefighterCount:   st.firefighters,
			TeacherCount:       st.teachers,
			EngineerCount:      st.engineers,
			ExecutiveCount:     st.executives,
			PoliceCount:        st.police,
			WorkingAdults:      st.adults,
			FarmerCount:        st.farmers,
			ForagerCount:       st.foragers,
		}

		recheckInterval := uint64(90)
		if d.Blackout || d.FuelShortage || d.ResidentialCount == 0 || d.FarmNeed > 0 || foodPerCapita < 4.0 {
			recheckInterval = 25
		}
		if c.AgeDays == 15*DaysPerYear {
			st.adults++
		}
		if (c.AgeDays == 15*DaysPerYear) || (c.AgeYears() >= 15 && c.VehicleID == 0 && (e.tick+uint64(c.ID))%recheckInterval == 0) {
			prev := c.Profession
			c.ChooseProfession(e.rng, ctx)
			if prev != c.Profession {
				adjustStaffCount(st, prev, -1)
				adjustStaffCount(st, c.Profession, 1)
				e.recordDecisionLocked(c, "Work", "Became "+c.Profession.String(), careerDecisionReason(c, ctx))
			}
		}

		hungerDrain := 9.5
		if season == "Winter" {
			hungerDrain = 11.0
		}
		if age := c.AgeYears(); age < 6 {
			hungerDrain *= 0.65
		} else if age < 15 {
			hungerDrain *= 0.83
		}
		c.Food = clamp(c.Food-hungerDrain, 0, 100)
		c.Energy = clamp(c.Energy-6.5, 0, 100)
		stepCitizenLeisureDrainLocked(c)

		if c.Food < 75 {
			if c.FoodStock >= 1.0 {
				c.FoodStock -= 1.0
				c.Food = clamp(c.Food+28, 0, 100)
			} else if c.MeatStock >= 1 {
				c.MeatStock--
				c.Food = clamp(c.Food+28, 0, 100)
			} else if e.useHouseholdMealLocked(c) || e.buyMealLocked(c) {
				c.Food = clamp(c.Food+28, 0, 100)
			} else if (c.Food < 35 || (c.AgeYears() < 12 && c.Food < 46)) && e.gleanMealLocked(c) {
				c.Food = clamp(c.Food+28, 0, 100)
			}
		}

		e.shareFamilyFoodLocked(c)
		e.contributeToHouseholdLocked(c)

		happyTarget := 46.0
		if c.HomeID > 0 {
			happyTarget += 18
			if b := e.buildingByID[c.HomeID]; b != nil {
				if b.Kind == "arcology" {
					happyTarget += 18
				} else {
					happyTarget += float64(b.Level-1) * 5
				}
			}
		}
		if c.Food > 60 {
			happyTarget += 12
		} else if c.Food < 25 {
			happyTarget -= 22
		}
		if c.Leisure > 70 {
			happyTarget += 6
		} else if c.Leisure < 25 {
			happyTarget -= 12
		}
		if c.Wealth > 30 {
			happyTarget += 10
		}
		if c.SpouseID > 0 {
			happyTarget += 8
		}
		if leisure := d.ParkCount*4 + d.TavernCount*5 + d.TheaterCount*7 + d.MallCount*8 + d.StadiumCount*12; leisure > 0 {
			happyTarget += math.Min(18, float64(leisure))
		}
		if d.CityHallCount > 0 {
			happyTarget += 4
		}
		happyTarget -= math.Min(12, d.WasteBacklog/float64(max(1, d.Population))*10)
		if d.Blackout {
			happyTarget -= 16
		}
		if d.ActiveFires > 0 {
			happyTarget -= 10
		}
		if c.SickDays > 0 {
			happyTarget -= 18
		}
		c.Happiness = clamp(c.Happiness+(happyTarget-c.Happiness)*0.08, 0, 100)

		if c.VehicleID > 0 && c.Food < 32 && c.FoodStock < 1 {
			e.detachVehicleLocked(c)
			c.ClearGoal()
		}
		if c.VehicleID > 0 {
			if e.findVehicleByIDLocked(c.VehicleID) != nil {
				if e.updateHealthAndCheckDeathLocked(c, season, d) {
					deadIDs = append(deadIDs, c.ID)
				}
				continue
			}
			c.VehicleID = 0
		}

		canUpgradeOwn, canRenovateOwn := false, false
		if b := e.buildingByID[c.HomeID]; b != nil && b.Kind == "hut" && b.IslandID == c.IslandID && !b.OnFire {
			canUpgradeOwn = b.Level < e.maxHomeLevelAtLocked(b.X, b.Y, b.IslandID)
			canRenovateOwn = e.renovationAvailableLocked(b)
		}
		hasHouseNeed := c.BuildProject == ProjectHouse || (d.HousingDeficit-reservedBeds[c.IslandID]) > 0
		nextCivic := nextUnreservedCivic(c.IslandID, d)
		hasCivicNeed := (c.BuildProject >= ProjectMarket && c.BuildProject != ProjectShrine) || nextCivic != ProjectNone
		hasUpgradeNeed := c.BuildProject == ProjectUpgrade || c.BuildProject == ProjectUpgradeFarm ||
			(d.UpgradeableFarms > 0 && c.Profession == ProfBuilder) ||
			(d.UpgradeableHomes > 0 && (c.Profession == ProfBuilder || canUpgradeOwn)) || canRenovateOwn
		hasAnyBuildNeed := hasHouseNeed || hasCivicNeed || hasUpgradeNeed

		keepGoal := c.GoalDays > 0 && c.GoalAction != ActIdle
		if keepGoal {
			if c.OnBoat || c.ExpeditionID > 0 {
				c.GoalAction = ActSail
			} else if c.Food < 37 && c.FoodStock < 1 && c.GoalAction != ActForage && c.GoalAction != ActFarm {
				keepGoal = false
			} else if c.Energy < 16 && c.GoalAction != ActRest {
				keepGoal = false
			} else if d.ActiveFires > 0 && c.Profession == ProfFirefighter && c.GoalAction != ActFightFire {
				keepGoal = false
			} else if c.GoalAction == ActFightFire && d.ActiveFires == 0 {
				keepGoal = false
			} else if c.GoalAction == ActBuild && !hasAnyBuildNeed {
				keepGoal = false
			} else if c.GoalAction == ActRest && c.Energy >= 92 && c.SickDays == 0 {
				keepGoal = false
			} else if c.GoalAction == ActLeisure && c.Leisure >= 92 {
				keepGoal = false
			}
		}

		if keepGoal {
			c.Action = c.GoalAction
			c.GoalDays--
		} else {
			modFn := func(scores *ActionScores) {
				e.considerTamingOpportunityLocked(c, encounterGrid, scores)
				e.evaluatePersonalChoicesLocked(c, d, scores)
				if anomCtx != nil {
					e.modifyCitizenUtilityLocked(anomCtx, c, scores)
				}
			}
			routineDay := int((e.tick + uint64(c.ID)) % 7)
			nextAct := c.DecideAction(
				e.rng,
				season,
				routineDay,
				hasHouseNeed,
				hasCivicNeed,
				hasUpgradeNeed,
				d.ActiveFires > 0,
				st.sick > 0,
				ctx,
				modFn,
			)
			if nextAct != c.GoalAction || c.GoalDays <= 0 {
				c.GoalAction = nextAct
				c.GoalDays = goalDurationFor(nextAct, e.rng)
				c.GoalX = -1
				c.GoalY = -1
				c.WalkPath = nil
				c.WalkPathIdx = 0
				c.GoalLabel = nextAct.String()
			}
			c.Action = nextAct
		}

		e.considerWildlifeLocked(c, encounterGrid)

		if c.Action == ActBuild {
			if c.BuildProject == ProjectNone {
				urgentHousing := d.HousingCap == 0 || (d.Homeless-reservedBeds[c.IslandID]) >= 6
				urgentGrid := nextCivic == ProjectFarm || nextCivic == ProjectFusion ||
					nextCivic == ProjectPower || nextCivic == ProjectOilRig || nextCivic == ProjectGasStation
				if urgentHousing && hasHouseNeed {
					c.BuildProject = ProjectHouse
					reservedBeds[c.IslandID] += newHomeBeds(c)
				} else if urgentGrid {
					c.BuildProject = nextCivic
					incRes(c.IslandID, nextCivic)
				} else if canRenovateOwn && !hasHouseNeed && projectNeed(d, ProjectRenovate) > resCount(c.IslandID, ProjectRenovate) && c.choiceNoise(e.rng) < c.Traits.Ambition*.45 {
					c.BuildProject = ProjectRenovate
					incRes(c.IslandID, ProjectRenovate)
				} else if nextCivic != ProjectNone {
					c.BuildProject = nextCivic
					incRes(c.IslandID, nextCivic)
				} else if d.UpgradeableFarms > 0 && c.Profession == ProfBuilder && e.rng.Float64() < 0.55 {
					c.BuildProject = ProjectUpgradeFarm
				} else if hasHouseNeed && d.UpgradeableHomes > 0 && d.ResidentialCount >= 8 && e.rng.Float64() < 0.45 {
					c.BuildProject = ProjectUpgrade
					reservedBeds[c.IslandID] += 4
				} else if hasHouseNeed {
					c.BuildProject = ProjectHouse
					reservedBeds[c.IslandID] += newHomeBeds(c)
				} else if d.UpgradeableFarms > 0 && c.Profession == ProfBuilder {
					c.BuildProject = ProjectUpgradeFarm
				} else if d.UpgradeableHomes > 0 {
					c.BuildProject = ProjectUpgrade
				}
			}
		} else if c.Action != ActPreach && c.Action != ActRest {
			c.BuildProject = ProjectNone
		}

		arm := mindArm(c.Action)
		observing := arm > 0 && (e.tick+uint64(c.ID))%4 == 0
		var context [mindInputs]float32
		var before float64
		if observing {
			context = c.mindContext()
			before = c.actionSatisfaction()
		}
		e.executeActionLocked(c, season, d, resCount, incRes, farmWorkers)
		if observing {
			after := c.actionSatisfaction()
			c.Mind.learn(arm, context, (after-before)/4)
		}
		e.syncIndoorPresenceLocked(c)
		if c.PendingBridge {
			e.handlePendingBridgeLocked(c)
		}

		if e.updateHealthAndCheckDeathLocked(c, season, d) {
			deadIDs = append(deadIDs, c.ID)
			continue
		}

		if baby := e.tryReproduceLocked(c, len(newborns)); baby != nil {
			newborns = append(newborns, baby)
			e.nextCitizenID++
		}
	}

	for _, c := range e.citizens {
		if c.Health <= 0 {
			deadIDs = append(deadIDs, c.ID)
		}
	}
	if len(deadIDs) > 0 {
		deadSet := make(map[int]struct{}, len(deadIDs))
		for _, id := range deadIDs {
			if _, already := deadSet[id]; already {
				continue
			}
			deadSet[id] = struct{}{}
			e.handleDeathCleanupLocked(id)
		}
		alive := e.citizens[:0]
		for _, c := range e.citizens {
			if _, dead := deadSet[c.ID]; !dead {
				alive = append(alive, c)
			}
		}
		e.citizens = alive
	}

	for _, baby := range newborns {
		e.registerCitizenLocked(baby)
		e.totalBirths++
		e.dayBirths++
	}

	e.commitWindowsLocked()
	e.checkMilestonesLocked()
	if e.tick%90 == 0 {
		e.recordHistorySampleLocked()
	}
}

func (e *Engine) executeSailLocked(c *Citizen, rx, ry int) {
	if !e.canVoyageLocked(c.IslandID) && !c.OnBoat {
		e.finishVoyageLocked(c, -0.25)
		return
	}

	if !c.OnBoat {
		if c.ExpeditionID == 0 && !e.planVoyageLocked(c, rx, ry) {
			c.ClearGoal()
			return
		}
		if e.tick > c.Mind.PlanUntil || c.Health < 45 || c.Food < 28 {
			e.voyageOutcome.Abandoned++
			e.finishVoyageLocked(c, -0.35)
			return
		}
		if c.FoodStock < 5 {
			e.gatherVoyageProvisionsLocked(c, rx, ry)
			return
		}
		if c.WoodStock < BoatWoodCost && c.Wealth < 18 {
			c.GoalLabel = "Gathering timber for a boat"
			e.ensureWoodLocked(c, rx, ry, BoatWoodCost, 1.0)
			return
		}

		cx, cy := c.Mind.DepartX, c.Mind.DepartY
		c.GoalLabel = "Heading to the departure shore"
		e.walkTowardLocked(c, float64(cx), float64(cy), 0.90)
		if math.Hypot(c.X-float64(cx), c.Y-float64(cy)) >= 1.8 {
			return
		}

		wx, wy, waterOK := e.world.FindAdjacentWater(cx, cy)
		if !waterOK || !c.HasTarget {
			e.finishVoyageLocked(c, -0.4)
			return
		}
		seaPath := e.world.FindSeaPath(wx, wy, int(math.Round(c.TargetX)), int(math.Round(c.TargetY)))
		if len(seaPath) < 2 {
			e.voyageOutcome.NoRoute++
			e.finishVoyageLocked(c, -0.5)
			return
		}

		if c.WoodStock >= BoatWoodCost {
			c.WoodStock -= BoatWoodCost
		} else {
			c.Wealth -= 18
		}
		e.detachVehicleLocked(c)
		e.loadVoyageAnimalsLocked(c, wx, wy)
		c.X, c.Y = float64(wx), float64(wy)
		c.OnBoat, c.RiverBoat, c.ReturningHome = true, false, false
		c.SeaPath, c.SeaPathIdx = seaPath, 1
		c.Mind.VoyageDestination = 0
		c.GoalLabel = "Sailing across open sea"
		c.AddLog(e.year, "Chose to leave the island on a voyage")
		e.voyagesDeparted++
		e.addChronicleLocked("colony", c.FullName()+" set sail.")
		return
	}

	c.Energy = min(100, c.Energy+5) // A sea journey includes stops to rest and fish.
	if c.FoodStock < 5 && (e.tick+uint64(c.ID))%3 == 0 {
		c.FoodStock += 1.4
	}
	if !c.ReturningHome && (c.Health < 48 || c.Food < 26) {
		e.returnFromVoyageLocked(c, rx, ry)
	}

	if len(c.SeaPath) == 0 || c.SeaPathIdx >= len(c.SeaPath) {
		if !c.HasTarget {
			e.returnFromVoyageLocked(c, rx, ry)
		}

		if c.HasTarget {
			path := e.world.FindSeaPath(rx, ry, int(math.Round(c.TargetX)), int(math.Round(c.TargetY)))
			if len(path) >= 2 {
				c.SeaPath = path
				c.SeaPathIdx = 1
			} else {
				c.ReturningHome = true
				if lx, ly, landOK := e.world.FindNearestLand(rx, ry, 0); landOK {
					c.TargetX, c.TargetY = float64(lx), float64(ly)
					c.SeaPath = e.world.FindSeaPath(rx, ry, lx, ly)
					c.SeaPathIdx = 1
				}
			}
		}
	}

	if c.ReturningHome {
		c.GoalLabel = "Sailing back to harbor"
	} else {
		c.GoalLabel = fmt.Sprintf("Sailing toward (%d,%d)", int(c.TargetX), int(c.TargetY))
	}

	speed := 0.78
	if e.knowsPracticeLocked(c.IslandID, "caravels") {
		speed = 0.96
	}
	if e.knowsPracticeLocked(c.IslandID, "steam_power") {
		speed = 1.15
	}
	if e.knowsPracticeLocked(c.IslandID, "vtol_maglev") {
		speed = 1.40
	}

	if len(c.SeaPath) > 0 && c.SeaPathIdx < len(c.SeaPath) {
		remaining := speed
		for remaining > 0 && c.SeaPathIdx < len(c.SeaPath) {
			wx := float64(c.SeaPath[c.SeaPathIdx][0])
			wy := float64(c.SeaPath[c.SeaPathIdx][1])
			dx := wx - c.X
			dy := wy - c.Y
			dist := math.Hypot(dx, dy)
			if dist <= remaining {
				c.X = wx
				c.Y = wy
				remaining -= dist
				c.SeaPathIdx++
			} else {
				c.X += (dx / dist) * remaining
				c.Y += (dy / dist) * remaining
				remaining = 0
			}
		}
	} else {
		moveBoatToward(e.world, c, c.TargetX, c.TargetY, speed)
	}

	e.recordResearchEvidenceLocked(c, "sail_coast", 0.0055)
	nx, ny := int(math.Round(c.X)), int(math.Round(c.Y))
	if newly := e.world.RevealAround(nx, ny, 7); len(newly) > 0 {
		e.pendingRevealed = append(e.pendingRevealed, newly...)
		e.recordResearchEvidenceLocked(c, "sail_coast", float64(len(newly))*0.045)
	}

	if !c.ReturningHome {
		tgtTile := e.world.At(int(math.Round(c.TargetX)), int(math.Round(c.TargetY)))
		alreadyHeadingToForeign := tgtTile != nil && tgtTile.IslandID > 0 && tgtTile.IslandID != c.IslandID
		if !alreadyHeadingToForeign {
			for dy := -7; dy <= 7; dy++ {
				spotted := false
				for dx := -7; dx <= 7; dx++ {
					t := e.world.At(nx+dx, ny+dy)
					if t != nil && t.IslandID > 0 && t.IslandID != c.IslandID && e.world.IsBuildable(t.X, t.Y) {
						if p := e.world.FindSeaPath(nx, ny, t.X, t.Y); len(p) >= 2 {
							c.TargetX = float64(t.X)
							c.TargetY = float64(t.Y)
							c.HasTarget = true
							c.SeaPath = p
							c.SeaPathIdx = 1
							spotted = true
							break
						}
					}
				}
				if spotted {
					break
				}
			}
		}
	}

	curr := e.world.At(nx, ny)
	if curr != nil && curr.IslandID > 0 && e.world.IsBuildable(nx, ny) && voyageReachedLand(c, nx, ny) {
		c.X, c.Y = float64(nx), float64(ny)
		if curr.IslandID != c.IslandID {
			if !c.ReturningHome {
				e.voyageOutcome.Landed++
				c.Mind.VoyageDestination = curr.IslandID
			}
			if !c.ReturningHome && !e.decideSettlementLocked(c, curr) {
				e.voyageOutcome.Declined++
				c.AddLog(e.year, "Explored a foreign coast and chose to return home")
				e.recordDecisionLocked(c, "Voyage", "Returned after exploring", "Settling on the new coast scored lower than returning home")
				e.returnFromVoyageLocked(c, nx, ny)
				return
			}
			// A route may touch another shore on the way home; that is not a settlement.
			if !c.ReturningHome {
				originIsland := c.IslandID
				e.adoptFromContactLocked(originIsland, curr.IslandID, "settlers including "+c.FullName(), c)
				e.vacateHomeLocked(c)
				c.WorkFarmID = 0
				c.HasWorkshopSite = false
				c.IslandID = curr.IslandID
				c.OnBoat, c.RiverBoat = false, false
				c.SeaPath = nil
				e.finishVoyageLocked(c, 0.8)
				e.settlersMoved++
				c.AddLog(e.year, fmt.Sprintf("Chose to settle on Island #%d", curr.IslandID))
				e.recordDecisionLocked(c, "Voyage", fmt.Sprintf("Settled on Island #%d", curr.IslandID), "The new coast offered a better chance to settle given food, traits and companions")
				if newly := e.world.RevealIsland(curr.IslandID); len(newly) > 0 {
					e.pendingRevealed = append(e.pendingRevealed, newly...)
				}
				e.islandAnchorLocked(curr.IslandID, nx, ny)
				e.assignColonizedIslandPolityLocked(curr.IslandID, originIsland)
				if !e.discoveredIslands[curr.IslandID] {
					e.discoveredIslands[curr.IslandID] = true
					if e.settlementFounders == nil {
						e.settlementFounders = make(map[int]SettlementFounder)
					}
					e.settlementFounders[curr.IslandID] = SettlementFounder{c.ID, c.FullName(), originIsland, e.year}
					c.AddLog(e.year, fmt.Sprintf("Founded the settlement on Island #%d", curr.IslandID))
					e.addChronicleLocked("colony", fmt.Sprintf("%s founded a settlement on Island #%d.", c.FullName(), curr.IslandID))
					e.notifyAnomaliesLocked(WorldEvent{Kind: "colony_founded", CitizenID: c.ID, IslandID: curr.IslandID})
				}
				return
			}
		} else if c.ReturningHome {
			e.adoptFromContactLocked(c.Mind.VoyageDestination, c.IslandID, "returning explorers", c)
			c.Mind.VoyageDestination = 0
			c.OnBoat, c.RiverBoat, c.ReturningHome = false, false, false
			c.SeaPath = nil
			e.finishVoyageLocked(c, 0.25)
			c.AddLog(e.year, "Returned home from exploration")
			e.voyagesReturned++
			return
		}
	}

	if len(c.SeaPath) > 0 && c.SeaPathIdx >= len(c.SeaPath) {
		c.SeaPath = nil
		c.HasTarget = false
	} else if len(c.SeaPath) == 0 && math.Hypot(c.X-c.TargetX, c.Y-c.TargetY) < 1.8 {
		c.HasTarget = false
	}
}

func (e *Engine) spawnFoundersLocked() {
	const initialFounders = 30
	for i := 0; i < initialFounders; i++ {
		sex := "M"
		if i%2 == 1 {
			sex = "F"
		}
		ageYears := 18 + e.rng.Intn(14)
		fx := float64(e.spawnX) + (e.rng.Float64()-0.5)*4.0
		fy := float64(e.spawnY) + (e.rng.Float64()-0.5)*4.0
		if !e.world.IsWalkable(int(math.Round(fx)), int(math.Round(fy))) {
			fx, fy = float64(e.spawnX), float64(e.spawnY)
		}

		c := &Citizen{
			ID:         e.nextCitizenID,
			FirstName:  randomFirstName(e.rng, sex),
			FamilyName: randomFamilyName(e.rng),
			Sex:        sex,
			BirthYear:  1 - ageYears,
			AgeDays:    ageYears * DaysPerYear,
			Generation: 1,
			X:          fx,
			Y:          fy,
			IslandID:   1,
			Traits:     randomTraits(e.rng),
			Genome:     randomGenome(e.rng),
			Profession: ProfForager,
			Action:     ActForage,
			Food:       82,
			Energy:     86,
			Health:     92,
			Happiness:  72,
			Education:  10,
			Leisure:    78,
			Wealth:     12,
			FoodStock:  14,
			WoodStock:  6,
		}
		c.AddLog(1, "Arrived as a Gen-1 founding settler")
		e.registerCitizenLocked(c)
	}
}

func (e *Engine) birthLimitReachedLocked(pendingBirths int) bool {
	return e.populationLimit > 0 && len(e.citizens)+pendingBirths >= e.populationLimit
}

func (e *Engine) tryReproduceLocked(mother *Citizen, pendingBirths int) *Citizen {
	if mother.Sex != "F" || mother.SpouseID == 0 || mother.BirthCooldown > 0 || mother.OnBoat {
		return nil
	}
	age := mother.AgeYears()
	if age < 18 || age > 44 || e.birthLimitReachedLocked(pendingBirths) {
		return nil
	}
	if mother.HomeID == 0 || mother.Food < 50 || mother.Health < 55 {
		return nil
	}
	father := e.citizenByID[mother.SpouseID]
	if father == nil || father.Health < 45 || father.Food < 40 || father.OnBoat || father.JailedDays > 0 ||
		mother.JailedDays > 0 || father.SpouseID != mother.ID || father.IslandID != mother.IslandID {
		return nil
	}

	familyDrive := 0.5
	if !mother.Genome.isZero() || !father.Genome.isZero() {
		familyDrive = (mother.Genome.FamilyDrive + father.Genome.FamilyDrive) / 2
	}
	dependents := 0
	for _, id := range mother.ChildrenIDs {
		if child := e.citizenByID[id]; child != nil && child.Health > 0 && child.AgeYears() < 15 {
			dependents++
		}
	}
	// A household balances the wish for another child against the children already relying on it.
	room := 0.75
	if home := e.buildingByID[mother.HomeID]; home != nil && len(home.Occupants) < home.Capacity() {
		room = 1.12
	}
	support := 1 / (1 + math.Pow(float64(dependents)/(2.8+familyDrive*5), 2))
	nutrition := clamp((min(mother.Food, father.Food)-25)/50, 0.3, 1)
	chance := 0.0070 * (0.55 + 0.8*familyDrive) * support * nutrition * room
	if mother.choiceNoise(e.rng) > chance {
		return nil
	}

	parentGen := mother.Generation
	if father.Generation > parentGen {
		parentGen = father.Generation
	}
	if parentGen <= 0 {
		parentGen = 1
	}

	sex := "M"
	if e.rng.Float64() < 0.5 {
		sex = "F"
	}
	baby := &Citizen{
		ID:         e.nextCitizenID,
		FirstName:  randomFirstName(e.rng, sex),
		FamilyName: father.FamilyName,
		Sex:        sex,
		BirthYear:  e.year,
		AgeDays:    0,
		Generation: parentGen + 1,
		X:          mother.X,
		Y:          mother.Y,
		IslandID:   mother.IslandID,
		Traits:     inheritTraits(e.rng, mother.Traits, father.Traits),
		Genome:     crossoverGenome(e.rng, mother.Genome, father.Genome),
		Profession: ProfChild,
		Action:     ActRest,
		Food:       90,
		Energy:     95,
		Health:     95,
		Happiness:  80,
		Education:  5,
		Leisure:    85,
		Wealth:     4,
		FoodStock:  8,
		MotherID:   mother.ID,
		FatherID:   father.ID,
	}
	e.inheritChildReligionLocked(mother, father, baby)
	baby.AddLog(e.year, fmt.Sprintf("Born (Gen %d) to %s & %s", baby.Generation, mother.FirstName, father.FirstName))

	if hut := e.buildingByID[mother.HomeID]; hut != nil && len(hut.Occupants) < hut.Capacity() {
		e.assignHomeLocked(baby, hut)
	}

	mother.ChildrenIDs = append(mother.ChildrenIDs, baby.ID)
	father.ChildrenIDs = append(father.ChildrenIDs, baby.ID)
	mother.BirthCooldown = int(460 + (1-familyDrive)*190 + mother.choiceNoise(e.rng)*100)
	mother.AddLog(e.year, fmt.Sprintf("Gave birth to %s (Gen %d)", baby.FirstName, baby.Generation))
	father.AddLog(e.year, fmt.Sprintf("Welcomed child %s (Gen %d)", baby.FirstName, baby.Generation))
	return baby
}

func (e *Engine) destroyBuildingLocked(b *Building, reason string) {
	e.disturbHabitatLocked(e.world.At(b.X, b.Y), 1)
	delete(e.buildingByID, b.ID)
	delete(e.buildingByTile, b.Y*e.world.Width+b.X)
	kept := e.buildings[:0]
	for _, item := range e.buildings {
		if item.ID != b.ID {
			kept = append(kept, item)
		}
	}
	e.buildings = kept

	for _, c := range e.citizens {
		if c.Indoors && c.IndoorBuildingID == b.ID {
			e.leaveBuildingLocked(c)
		}
		if c.HomeID == b.ID {
			c.HomeID = 0
			c.Happiness = clamp(c.Happiness-20, 0, 100)
			c.AddLog(e.year, fmt.Sprintf("Lost home when %s %s", b.DisplayName(), reason))
		}
	}
	e.pruneOrphanRoadsLocked()
	e.addChronicleLocked("society", fmt.Sprintf("A %s on Island #%d %s!", b.DisplayName(), b.IslandID, reason))
}

func (e *Engine) addEventLocked(text string) {
	e.addChronicleLocked("society", text)
}

func (e *Engine) isAnomalyActiveLocked(id string) bool {
	if slot, ok := e.anomalyByID[id]; ok {
		return slot.active
	}
	return false
}

func (e *Engine) registerCitizenLocked(c *Citizen) {
	e.nextCitizenID = max(e.nextCitizenID, c.ID+1)
	if c.Mind == nil {
		c.Mind = newCitizenMind(e.world.Seed, c.ID)
	}
	e.citizens = append(e.citizens, c)
	e.citizenByID[c.ID] = c
	e.namesByID[c.ID] = c.FullName()
}

func (e *Engine) Subscribe() chan []byte {
	ch := make(chan []byte, 16)
	e.subMu.Lock()
	e.subs[ch] = struct{}{}
	e.subMu.Unlock()
	return ch
}

func (e *Engine) Unsubscribe(ch chan []byte) {
	e.subMu.Lock()
	if _, ok := e.subs[ch]; ok {
		delete(e.subs, ch)
		close(ch)
	}
	e.subMu.Unlock()
}

func (e *Engine) ViewerCount() int {
	e.subMu.Lock()
	n := len(e.subs)
	e.subMu.Unlock()
	return n
}

func (e *Engine) SetIdleSleep(d time.Duration) {
	e.mu.Lock()
	e.idleSleepAfter = d
	e.mu.Unlock()
}

func (e *Engine) SetMaxCatchUpDays(days int) {
	if days > 0 {
		e.mu.Lock()
		e.maxCatchUpDays = days
		e.mu.Unlock()
	}
}

func (e *Engine) IsDirty() bool {
	e.mu.RLock()
	d := e.dirty
	e.mu.RUnlock()
	return d
}

func (e *Engine) MarkClean() {
	e.mu.Lock()
	e.dirty = false
	e.mu.Unlock()
}

func (e *Engine) Wake() (int, time.Duration) {
	e.mu.Lock()
	now := time.Now().UTC()
	e.lastViewerAt = now
	if !e.sleeping {
		e.mu.Unlock()
		return 0, 0
	}
	elapsed := now.Sub(e.lastSimAt)
	e.sleeping = false
	e.clearAllVehiclesLocked()
	e.mu.Unlock()

	return e.CatchUp(elapsed)
}

func (e *Engine) broadcast(payload []byte) {
	e.subMu.Lock()
	defer e.subMu.Unlock()
	for ch := range e.subs {
		select {
		case ch <- payload:
		default:
		}
	}
}

func (e *Engine) InitJSON() ([]byte, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	st := e.tickStateLocked(nil)
	st.Roads = e.roads
	return json.Marshal(InitMessage{
		Type:  "init",
		World: e.world,
		State: st,
	})
}

func (e *Engine) SetPopulationLimit(limit int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.populationLimit = max(0, limit)
}

func (e *Engine) SetSpeed(speed int) {
	switch speed {
	case 0, 1, 10, 50, 200:
	default:
		return
	}

	e.mu.Lock()
	e.speed = speed
	e.dirty = true
	msg, err := json.Marshal(e.tickStateLocked(nil))
	e.mu.Unlock()

	if err == nil {
		e.broadcast(msg)
	}
}

func (e *Engine) ResetWorld(seed int64) {
	e.mu.Lock()
	e.initWorldLocked(seed)
	e.dirty = true
	st := e.tickStateLocked(nil)
	st.Roads = e.roads
	e.roadsDirty = false
	msg, err := json.Marshal(InitMessage{
		Type:  "init",
		World: e.world,
		State: st,
	})
	e.mu.Unlock()

	if err == nil {
		e.broadcast(msg)
	}
}

func (e *Engine) Run(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.stepFrame()
		}
	}
}

func (e *Engine) stepAcceleratedDayLocked() {
	e.stepDayLocked()
	e.stepTrafficLocked(5)
}

func (e *Engine) stepFrame() {
	viewers := e.ViewerCount()

	e.mu.Lock()
	now := time.Now().UTC()
	if viewers > 0 {
		e.lastViewerAt = now
		e.sleeping = false
	} else if e.idleSleepAfter > 0 && now.Sub(e.lastViewerAt) >= e.idleSleepAfter {
		e.sleeping = true
		e.mu.Unlock()
		return
	}

	if e.speed == 0 {
		e.mu.Unlock()
		return
	}

	e.dayAcc += float64(e.speed) * 0.2
	daysToRun := int(e.dayAcc)
	if daysToRun > 0 {
		e.dayAcc -= float64(daysToRun)
		if daysToRun == 1 {
			e.stepDayLocked()
		} else {
			for i := 0; i < daysToRun; i++ {
				e.stepAcceleratedDayLocked()
			}
		}
		e.lastSimAt = now
		e.dirty = true
	}

	// Accelerated days advance traffic inside the loop so trips can finish between decisions.
	if daysToRun <= 1 {
		e.stepTrafficLocked(daysToRun)
	}
	if daysToRun == 0 && len(e.vehicles) == 0 && !e.roadsDirty {
		e.mu.Unlock()
		return
	}

	revealed := e.pendingRevealed
	e.pendingRevealed = nil

	st := e.tickStateLocked(revealed)
	if e.roadsDirty {
		st.Roads = e.roads
		e.roadsDirty = false
	}
	msg, err := json.Marshal(st)
	e.mu.Unlock()

	if err == nil {
		e.broadcast(msg)
	}
}

type islandStaff struct {
	builders     int
	farmers      int
	foragers     int
	doctors      int
	firefighters int
	teachers     int
	engineers    int
	executives   int
	police       int
	adults       int
	sick         int
}

func (e *Engine) executeActionLocked(
	c *Citizen,
	season string,
	demand IslandDemand,
	resCount func(int, BuildProject) int,
	incRes func(int, BuildProject),
	farmWorkers map[int]int,
) {
	if !c.OnBoat {
		e.ensureDryLandLocked(c)
	}

	eduMult := 1.0 + (c.Education/100.0)*0.45
	powerMult := 0.35 + 0.65*demand.PowerRatio
	techBonus := (1.0 + float64(e.era)*0.26 + math.Min(0.6, float64(len(e.techUnlocked))/40.0)) * eduMult
	rx, ry := int(math.Round(c.X)), int(math.Round(c.Y))

	switch c.Action {
	case ActRest:
		if b := e.buildingByID[c.HomeID]; b != nil && b.IslandID == c.IslandID && !b.OnFire {
			if c.Energy < 30 && math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y)) > 5 {
				c.GoalLabel = "Resting near work"
				c.Energy = clamp(c.Energy+24, 0, 100)
				break
			}
			c.GoalLabel = "Resting at home"
			e.travelToLocked(c, float64(b.X), float64(b.Y), 0.78, "Home")
			if c.VehicleID == 0 && math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y)) < 1.6 {
				e.enterBuildingLocked(c, b, "Resting at home")
				c.Energy = clamp(c.Energy+42+float64(b.Level)*3, 0, 100)
				if c.Food > 40 {
					c.Health = clamp(c.Health+2.5+float64(b.Level)*0.5, 0, 100)
				}
				return
			}
		} else {
			e.leaveBuildingLocked(c)
			c.GoalLabel = "Catching breath"
		}
		c.Energy = clamp(c.Energy+22, 0, 100)

	case ActForage:
		e.executeForageLocked(c, rx, ry, techBonus)

	case ActHunt, ActTame, ActFlee:
		e.leaveBuildingLocked(c)
		e.executeWildlifeActionLocked(c)

	case ActFarm:
		e.leaveBuildingLocked(c)
		if !e.executeFarmPlotLocked(c, season, techBonus, powerMult, farmWorkers) {
			e.executeForageLocked(c, rx, ry, techBonus)
		}

	case ActBuild:
		e.leaveBuildingLocked(c)
		e.executeBuildLocked(c, rx, ry, techBonus)

	case ActTrade:
		c.GoalLabel = "Trading goods"
		e.executeTradeLocked(c)

	case ActStudy:
		e.executeStudyLocked(c, powerMult)

	case ActSteal:
		e.leaveBuildingLocked(c)
		c.GoalLabel = "Looking for a mark"
		e.executeStealLocked(c)

	case ActPatrol:
		e.leaveBuildingLocked(c)
		c.GoalLabel = "Patrolling the city"
		e.executePatrolLocked(c, demand)

	case ActPreach:
		c.GoalLabel = "Preaching at Sacred Site"
		e.executePreachLocked(c, rx, ry, demand, resCount, incRes)
		if c.VehicleID == 0 && c.BuildProject == ProjectNone {
			if site := e.findReligionSiteLocked(c.X, c.Y, c.IslandID, c.ReligionID); site != nil && site.Level >= 2 && math.Hypot(c.X-float64(site.X), c.Y-float64(site.Y)) < 2.2 {
				e.enterBuildingLocked(c, site, "Leading service at "+site.DisplayName())
			}
		}
		e.recordResearchEvidenceLocked(c, "social", 0.0018)

	case ActSail:
		e.leaveBuildingLocked(c)
		e.executeSailLocked(c, rx, ry)

	case ActWorkshop:
		e.executeWorkshopLocked(c, rx, ry, techBonus)

	case ActHusbandry:
		e.leaveBuildingLocked(c)
		e.executeHusbandryLocked(c)

	case ActAttack, ActReconcile:
		e.executeRivalryLocked(c)

	case ActHeal:
		c.GoalLabel = "On medical rounds"
		e.executeHealLocked(c, powerMult)
		if c.VehicleID == 0 {
			if hosp := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "hospital"); hosp != nil && math.Hypot(c.X-float64(hosp.X), c.Y-float64(hosp.Y)) < 2.2 {
				e.enterBuildingLocked(c, hosp, "Treating patients at Hospital")
			}
		}
		e.recordResearchEvidenceLocked(c, "heal", 0.0065)

	case ActFightFire:
		e.leaveBuildingLocked(c)
		c.GoalLabel = "Fire brigade duty"
		e.executeFightFireLocked(c)

	case ActTeach:
		c.GoalLabel = "Teaching"
		e.executeTeachLocked(c, eduMult)
		e.recordResearchEvidenceLocked(c, "study", 0.0085)

	case ActAttendSchool:
		c.GoalLabel = "Attending School"
		e.executeAttendSchoolLocked(c)

	case ActWorkFactory:
		c.GoalLabel = "Working Factory shift"
		e.executeWorkFactoryLocked(c, techBonus, powerMult)
		if c.VehicleID == 0 {
			if fac := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "factory"); fac != nil && math.Hypot(c.X-float64(fac.X), c.Y-float64(fac.Y)) < 2.2 {
				e.enterBuildingLocked(c, fac, "Working Factory shift")
			}
		}
		e.recordResearchEvidenceLocked(c, "industry", 0.0040)

	case ActWorkPower:
		c.GoalLabel = "Operating Power Grid"
		e.executeWorkPowerLocked(c, techBonus)
		e.recordResearchEvidenceLocked(c, "industry", 0.0045)

	case ActWorkOffice:
		c.GoalLabel = "Working at Business Center"
		e.executeWorkOfficeLocked(c, techBonus, powerMult)
		e.recordResearchEvidenceLocked(c, "study", 0.0045)

	case ActWorkOil:
		e.leaveBuildingLocked(c)
		c.GoalLabel = "Operating Oil Pumpjack"
		e.executeWorkOilLocked(c, techBonus, powerMult)
		e.recordResearchEvidenceLocked(c, "industry", 0.0045)

	case ActWorkGas:
		c.GoalLabel = "Running Gas Station"
		e.executeWorkGasLocked(c, techBonus, powerMult)
		e.recordResearchEvidenceLocked(c, "industry", 0.0038)

	case ActLeisure:
		if c.GoodsStock >= 1 && c.Leisure < 52 && c.Genome.SavingsDrive < 0.64 {
			c.GoodsStock--
			c.Leisure = math.Min(100, c.Leisure+7)
		}
		e.executeLeisureLocked(c, powerMult)

	case ActSocialize:
		e.leaveBuildingLocked(c)
		e.socializeAndCourtLocked(c)
		e.recordResearchEvidenceLocked(c, "social", 0.0016)

	default:
		e.townStrollLocked(c)
	}
}

func adjustStaffCount(st *islandStaff, p Profession, delta int) {
	switch p {
	case ProfBuilder:
		st.builders += delta
	case ProfDoctor:
		st.doctors += delta
	case ProfFirefighter:
		st.firefighters += delta
	case ProfTeacher:
		st.teachers += delta
	case ProfEngineer:
		st.engineers += delta
	case ProfExecutive:
		st.executives += delta
	case ProfGuard:
		st.police += delta
	case ProfFarmer:
		st.farmers += delta
	case ProfForager:
		st.foragers += delta
	}
}

// stepFiresLocked handles urban fire outbreaks, spread to neighbors, and building collapse.
func (e *Engine) stepFiresLocked(season string) {
	if len(e.buildings) == 0 {
		return
	}

	droughtMult := 1.0
	if e.isAnomalyActiveLocked("drought") {
		droughtMult = 3.0
	} else if season == "Summer" {
		droughtMult = 1.45
	} else if season == "Winter" {
		droughtMult = 0.75
	}

	var destroyed []*Building
	var newlyIgnited []*Building

	for _, b := range e.buildings {
		if b.Kind == "park" || b.Kind == "fire_station" {
			continue
		}

		if b.OnFire {
			b.FireProgress += 12
			if b.FireProgress >= 45 && e.rng.Float64() < 0.08*droughtMult {
				// Fire jumps to a nearby building if unchecked.
				for _, other := range e.buildings {
					if other.ID == b.ID || other.OnFire || other.Kind == "park" || other.Kind == "fire_station" {
						continue
					}
					if other.IslandID == b.IslandID && math.Hypot(float64(b.X-other.X), float64(b.Y-other.Y)) <= 3.2 {
						newlyIgnited = append(newlyIgnited, other)
						break
					}
				}
			}
			if b.FireProgress >= 100 {
				destroyed = append(destroyed, b)
			}
			continue
		}

		// Spontaneous fire risk: only once town has at least 6 buildings so founders aren't wiped on Day 1.
		if len(e.buildings) < 6 {
			continue
		}
		risk := 0.000045 * droughtMult
		if b.Kind == "factory" || b.Kind == "power" {
			risk *= 2.4
		} else if b.Kind == "hut" && b.Level == 1 {
			risk *= 1.5
		}
		if e.rng.Float64() < risk {
			b.OnFire = true
			b.FireProgress = 12
			e.addChronicleLocked("society", fmt.Sprintf("Fire broke out at a %s on Island #%d!", b.DisplayName(), b.IslandID))
		}
	}

	for _, b := range newlyIgnited {
		if !b.OnFire {
			b.OnFire = true
			b.FireProgress = 10
		}
	}

	for _, b := range destroyed {
		e.destroyBuildingLocked(b, "burned down in an unchecked fire")
	}
}

func (e *Engine) fillNewHomeLocked(hut *Building, builder *Citizen) {
	if builder != nil && builder.HomeID == 0 && len(hut.Occupants) < hut.Capacity() {
		e.assignHomeLocked(builder, hut)
	}
	if builder != nil && builder.SpouseID > 0 && len(hut.Occupants) < hut.Capacity() {
		if sp := e.citizenByID[builder.SpouseID]; sp != nil && sp.IslandID == hut.IslandID && sp.HomeID == 0 {
			e.assignHomeLocked(sp, hut)
		}
	}
	if builder != nil {
		for _, cid := range builder.ChildrenIDs {
			if len(hut.Occupants) >= hut.Capacity() {
				return
			}
			if kid := e.citizenByID[cid]; kid != nil && kid.IslandID == hut.IslandID && kid.HomeID == 0 {
				e.assignHomeLocked(kid, hut)
			}
		}
	}
	for _, other := range e.citizens {
		if len(hut.Occupants) >= hut.Capacity() {
			return
		}
		if other.HomeID == 0 && !other.OnBoat && other.IslandID == hut.IslandID {
			e.assignHomeLocked(other, hut)
		}
	}
}

func (e *Engine) vacateHomeLocked(c *Citizen) {
	if c.HomeID == 0 {
		return
	}
	if b := e.buildingByID[c.HomeID]; b != nil {
		kept := b.Occupants[:0]
		for _, occ := range b.Occupants {
			if occ != c.ID {
				kept = append(kept, occ)
			}
		}
		b.Occupants = kept
	}
	c.HomeID = 0
}

func (e *Engine) commitWindowsLocked() {
	e.gdpWindow[e.windowIdx] = e.dayGDP
	e.crimeWindow[e.windowIdx] = e.dayCrimes
	e.birthWindow[e.windowIdx] = e.dayBirths
	e.deathWindow[e.windowIdx] = e.dayDeaths
	e.windowIdx = (e.windowIdx + 1) % DaysPerYear
}

func (e *Engine) shareFamilyFoodLocked(c *Citizen) {
	if c.FoodStock < 5 {
		return
	}
	if c.SpouseID > 0 {
		if sp := e.citizenByID[c.SpouseID]; sp != nil && sp.IslandID == c.IslandID && sp.FoodStock < 3 {
			c.FoodStock -= 2
			sp.FoodStock += 2
		}
	}
	for _, cid := range c.ChildrenIDs {
		if c.FoodStock < 3 {
			break
		}
		if kid := e.citizenByID[cid]; kid != nil && kid.Health > 0 && kid.IslandID == c.IslandID && kid.FoodStock < 4 &&
			(kid.AgeYears() < 15 || kid.Food < 35) {
			c.FoodStock -= 2
			kid.FoodStock += 2
		}
	}
}

func (e *Engine) findNearestBuildingLocked(x, y float64, islandID int, kind string) *Building {
	var best *Building
	bestDist := 1e9
	for _, b := range e.buildings {
		if b.IslandID != islandID || b.Kind != kind || b.OnFire {
			continue
		}
		d := math.Hypot(x-float64(b.X), y-float64(b.Y))
		if d < bestDist {
			bestDist = d
			best = b
		}
	}
	return best
}

func (e *Engine) executeHealLocked(c *Citizen, powerMult float64) {
	wage := (3.4 + float64(e.era)*1.0) * powerMult
	c.Wealth += wage
	e.dayGDP += wage * 1.5

	var patient *Citizen
	bestDist := 42.0
	for _, other := range e.citizens {
		if other.ID == c.ID || other.IslandID != c.IslandID || other.SickDays <= 0 || other.VehicleID > 0 {
			continue
		}
		d := math.Hypot(c.X-other.X, c.Y-other.Y)
		if d < bestDist {
			bestDist = d
			patient = other
		}
	}

	if patient != nil {
		e.travelToLocked(c, patient.X, patient.Y, 0.95, "Patient "+patient.FirstName)
		if c.VehicleID == 0 && math.Hypot(c.X-patient.X, c.Y-patient.Y) < 2.2 {
			cureDays := int(math.Max(2, math.Round(5.0*powerMult)))
			patient.SickDays -= cureDays
			if patient.SickDays < 0 {
				patient.SickDays = 0
			}
			patient.Health = clamp(patient.Health+9.0*powerMult, 0, 100)
			if patient.SickDays == 0 {
				patient.AddLog(e.year, fmt.Sprintf("Cured by Dr. %s", c.FirstName))
			}
			c.Energy = clamp(c.Energy-3, 0, 100)
		}
		return
	}

	if hosp := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "hospital"); hosp != nil {
		e.travelToLocked(c, float64(hosp.X), float64(hosp.Y), 0.65, "Hospital")
	} else {
		e.wanderStepLocked(c)
	}
}

func (e *Engine) executeFightFireLocked(c *Citizen) {
	if c.Profession == ProfFirefighter {
		c.Wealth += 3.0 + float64(e.era)*0.8
		e.dayGDP += 3.2
	}

	var blaze *Building
	bestDist := 1e9
	for _, b := range e.buildings {
		if b.IslandID != c.IslandID || !b.OnFire {
			continue
		}
		d := math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y))
		if d < bestDist {
			bestDist = d
			blaze = b
		}
	}

	if blaze != nil {
		e.travelToLocked(c, float64(blaze.X), float64(blaze.Y), 1.25, "Fire at "+blaze.DisplayName())
		if c.VehicleID == 0 && math.Hypot(c.X-float64(blaze.X), c.Y-float64(blaze.Y)) < 2.5 {
			suppress := 46
			if c.Profession != ProfFirefighter {
				suppress = 20
			}
			blaze.FireProgress -= suppress
			c.Energy = clamp(c.Energy-5, 0, 100)
			if blaze.FireProgress <= 0 {
				blaze.OnFire = false
				blaze.FireProgress = 0
				c.Wealth += 8
				c.AddLog(e.year, fmt.Sprintf("Extinguished fire at %s", blaze.DisplayName()))
				e.addChronicleLocked("society", fmt.Sprintf("%s extinguished the fire at a %s!", c.FullName(), blaze.DisplayName()))
			}
		}
		return
	}

	if st := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "fire_station"); st != nil {
		e.travelToLocked(c, float64(st.X), float64(st.Y), 0.65, "Fire Station")
	} else {
		e.wanderStepLocked(c)
	}
}

func (e *Engine) executeWorkFactoryLocked(c *Citizen, techBonus, powerMult float64) {
	fac := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "factory")
	if fac == nil {
		e.wanderStepLocked(c)
		return
	}
	e.travelToLocked(c, float64(fac.X), float64(fac.Y), 0.78, "Factory")
	if c.VehicleID == 0 && math.Hypot(c.X-float64(fac.X), c.Y-float64(fac.Y)) < 2.5 {
		output := (5.2 + c.Traits.WorkEthic*3.2) * techBonus * powerMult
		c.Wealth += output * 0.85
		e.dayGDP += output * 2.6
		c.Energy = clamp(c.Energy-6, 0, 100)
		c.GoodsStock = math.Min(24, c.GoodsStock+output*0.35)
	}
}

func (e *Engine) executeTeachLocked(c *Citizen, eduMult float64) {
	hub := e.assignedFacilityLocked(c, "school", "university")
	if hub == nil {
		e.townStrollLocked(c)
		return
	}
	c.GoalLabel = "Teaching at " + hub.DisplayName()
	e.travelToLocked(c, float64(hub.X), float64(hub.Y), 0.78, hub.DisplayName())
	if c.VehicleID == 0 && math.Hypot(c.X-float64(hub.X), c.Y-float64(hub.Y)) < 2.5 {
		e.enterBuildingLocked(c, hub, "Teaching at "+hub.DisplayName())
		wage := (3.8 + float64(e.era)*1.1) * eduMult
		if hub.Kind == "university" {
			wage *= 1.35
		}
		c.Wealth += wage
		e.dayGDP += wage * 1.5
		c.Energy = clamp(c.Energy-4, 0, 100)
		for _, other := range e.citizens {
			if other.ID == c.ID || other.IslandID != c.IslandID || other.OnBoat {
				continue
			}
			if math.Hypot(other.X-float64(hub.X), other.Y-float64(hub.Y)) < 4.5 && other.Education < 100 {
				gain := 0.9
				if hub.Kind == "university" {
					gain = 1.4
				}
				other.Education = clamp(other.Education+gain, 0, 100)
			}
		}
	}
}

func (e *Engine) executeAttendSchoolLocked(c *Citizen) {
	hub := e.schoolForLocked(c)
	if hub == nil {
		e.townStrollLocked(c)
		return
	}
	c.GoalLabel = "Attending " + hub.DisplayName()
	e.travelToLocked(c, float64(hub.X), float64(hub.Y), 0.78, hub.DisplayName())
	if c.VehicleID == 0 && math.Hypot(c.X-float64(hub.X), c.Y-float64(hub.Y)) < 2.5 {
		e.enterBuildingLocked(c, hub, "Attending "+hub.DisplayName())
		c.Education = clamp(c.Education+1.2+c.Traits.Curiosity*0.8, 0, 100)
		c.Happiness = clamp(c.Happiness+0.5, 0, 100)
		c.Energy = clamp(c.Energy-3, 0, 100)
	}
}

func (e *Engine) executeWorkPowerLocked(c *Citizen, techBonus float64) {
	plant := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "fusion")
	if plant == nil {
		plant = e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "power")
	}
	if plant == nil {
		e.townStrollLocked(c)
		return
	}
	c.GoalLabel = "Operating " + plant.DisplayName()
	e.travelToLocked(c, float64(plant.X), float64(plant.Y), 0.82, plant.DisplayName())
	if c.VehicleID == 0 && math.Hypot(c.X-float64(plant.X), c.Y-float64(plant.Y)) < 2.5 {
		e.enterBuildingLocked(c, plant, "Operating "+plant.DisplayName())
		wage := (4.8 + c.Traits.WorkEthic*2.4) * techBonus
		if plant.Kind == "fusion" {
			wage *= 1.5
		}
		c.Wealth += wage
		e.dayGDP += wage * 2.2
		c.Energy = clamp(c.Energy-5, 0, 100)
	}
}

func (e *Engine) executeWorkOfficeLocked(c *Citizen, techBonus, powerMult float64) {
	hub := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "office")
	if hub == nil {
		hub = e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "guild_hall")
	}
	if hub == nil {
		e.townStrollLocked(c)
		return
	}
	c.GoalLabel = "Working at " + hub.DisplayName()
	e.travelToLocked(c, float64(hub.X), float64(hub.Y), 0.82, hub.DisplayName())
	if c.VehicleID == 0 && math.Hypot(c.X-float64(hub.X), c.Y-float64(hub.Y)) < 2.5 {
		e.enterBuildingLocked(c, hub, "Working at "+hub.DisplayName())
		wage := (6.0 + c.Traits.Ambition*3.5) * techBonus * powerMult
		if hub.Kind == "guild_hall" {
			wage *= 0.85
		}
		c.Wealth += wage
		e.dayGDP += wage * 2.6
		c.Energy = clamp(c.Energy-4, 0, 100)
	}
}

func (e *Engine) executeWorkGasLocked(c *Citizen, techBonus, powerMult float64) {
	st := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "gas_station")
	if st == nil {
		e.townStrollLocked(c)
		return
	}
	e.travelToLocked(c, float64(st.X), float64(st.Y), 0.8, "Gas Station")
	if c.VehicleID == 0 && math.Hypot(c.X-float64(st.X), c.Y-float64(st.Y)) < 2.5 {
		e.enterBuildingLocked(c, st, "Running Gas Station")
		crude := e.crudeByIsland[c.IslandID]
		if crude > 0.2 {
			refined := math.Min(crude, (4.6+c.Traits.WorkEthic*2.6)*techBonus*powerMult)
			e.crudeByIsland[c.IslandID] -= refined
			e.fuelByIsland[c.IslandID] = math.Min(500, e.fuelByIsland[c.IslandID]+refined*1.35)
			wage := refined * 1.3
			c.Wealth += wage
			e.dayGDP += refined * 3.0
		} else {
			c.Wealth += 2.0
		}
		c.Energy = clamp(c.Energy-4, 0, 100)
	}
}

func (e *Engine) travelToLocked(c *Citizen, tx, ty, walkStep float64, destLabel string) {
	if c.VehicleID > 0 {
		return
	}
	if c.Indoors && math.Hypot(tx-c.X, ty-c.Y) >= 2.0 {
		e.leaveBuildingLocked(c)
	}
	if math.Hypot(tx-c.X, ty-c.Y) >= 5.5 && (c.Food >= 32 || c.FoodStock >= 1) &&
		(e.hasTechLocked("wheel") || e.hasTechLocked("combustion")) {
		if e.dispatchVehicleTripLocked(c, tx, ty, destLabel) {
			return
		}
	}
	e.walkTowardLocked(c, tx, ty, walkStep)
}

func (e *Engine) walkTowardLocked(c *Citizen, tx, ty, step float64) {
	if c.Indoors && math.Hypot(tx-c.X, ty-c.Y) >= 2.0 {
		e.leaveBuildingLocked(c)
	}
	destIX, destIY := int(math.Round(tx)), int(math.Round(ty))
	dist := math.Hypot(tx-c.X, ty-c.Y)

	if len(c.WalkPath) > 0 && math.Hypot(float64(destIX-c.WalkDestX), float64(destIY-c.WalkDestY)) > 2.5 {
		c.WalkPath = nil
		c.WalkPathIdx = 0
	}

	if len(c.WalkPath) == 0 && dist >= 4.5 && e.islandHasRoadsLocked(c.IslandID) {
		srx, sry, okS := e.findNearestRoadTileLocked(c.X, c.Y, c.IslandID, 4.0)
		erx, ery, okE := e.findNearestRoadTileLocked(tx, ty, c.IslandID, 4.0)
		if okS && okE && (srx != erx || sry != ery) {
			if rp := e.findRoadPathLocked(srx, sry, erx, ery, c.IslandID); len(rp) >= 3 {
				c.WalkPath = rp
				c.WalkPathIdx = 0
				c.WalkDestX = destIX
				c.WalkDestY = destIY
			}
		}
	}

	if len(c.WalkPath) > 0 && c.WalkPathIdx < len(c.WalkPath) {
		wx := float64(c.WalkPath[c.WalkPathIdx][0])
		wy := float64(c.WalkPath[c.WalkPathIdx][1])
		e.stepAvoidingBuildingsLocked(c, wx, wy, step, destIX, destIY)
		if math.Hypot(c.X-wx, c.Y-wy) < 0.85 {
			c.WalkPathIdx++
			if c.WalkPathIdx >= len(c.WalkPath) {
				c.WalkPath = nil
				c.WalkPathIdx = 0
			}
		}
		return
	}

	e.stepAvoidingBuildingsLocked(c, tx, ty, step, destIX, destIY)
}

func (e *Engine) wanderStepLocked(c *Citizen) {
	e.townStrollLocked(c)
}

func (e *Engine) socializeAndCourtLocked(c *Citizen) {
	wantPartner := c.SpouseID == 0 && c.AgeYears() >= 18 && c.AgeYears() <= 50
	var target, partner *Citizen
	bestDist, partnerScore := 24.0, 26.0

	for _, other := range e.citizens {
		if other.ID == c.ID || other.Health <= 0 || other.IslandID != c.IslandID ||
			other.OnBoat || other.JailedDays > 0 || other.VehicleID > 0 {
			continue
		}
		d := math.Hypot(c.X-other.X, c.Y-other.Y)
		relation := c.Mind.Relationships[other.ID].Affinity
		if relation <= -30 || d > 30 {
			continue
		}
		score := d - float64(relation)*0.11
		if score < bestDist {
			target, bestDist = other, score
		}
		if wantPartner && other.SpouseID == 0 && c.Sex != other.Sex &&
			other.AgeYears() >= 18 && other.AgeYears() <= 50 && !areCloseKin(c, other) &&
			other.Mind.Relationships[c.ID].Affinity > -25 {
			score += math.Abs(float64(c.AgeYears()-other.AgeYears())) * 0.65
			if score < partnerScore {
				partner, partnerScore = other, score
			}
		}
	}
	if partner != nil {
		target = partner
	}

	// Rotate citizens cleanly across unlocked entertainment & gathering venues.
	if target == nil || (!wantPartner && e.rng.Float64() < 0.45) {
		var venues []*Building
		for _, b := range e.buildings {
			if b.IslandID != c.IslandID || b.OnFire {
				continue
			}
			if isEntertainmentKind(b.Kind) || b.Kind == "campfire" || b.Kind == "market" || b.Kind == "city_hall" || b.Kind == "shrine" {
				venues = append(venues, b)
			}
		}
		if len(venues) > 0 {
			hub := venues[(c.ID+int(e.tick/15))%len(venues)]
			c.GoalLabel = "Visiting " + hub.DisplayName()
			e.travelToLocked(c, float64(hub.X), float64(hub.Y), 0.72, hub.DisplayName())
			if c.VehicleID == 0 && math.Hypot(c.X-float64(hub.X), c.Y-float64(hub.Y)) < 2.2 {
				boost := 1.6
				if hub.Kind == "stadium" || hub.Kind == "theater" || hub.Kind == "mall" {
					boost = 3.2
				} else if hub.Kind == "tavern" || hub.Kind == "park" {
					boost = 2.4
				}
				c.Happiness = clamp(c.Happiness+boost, 0, 100)
			}
			return
		}
		if target == nil {
			e.wanderStepLocked(c)
			return
		}
	}

	if partner == target {
		c.GoalLabel = "Courting " + target.FirstName
	} else {
		c.GoalLabel = "Chatting with " + target.FirstName
	}

	e.walkTowardLocked(c, target.X, target.Y, 0.72)
	if math.Hypot(c.X-target.X, c.Y-target.Y) < 2.0 {
		c.Happiness = clamp(c.Happiness+1.2, 0, 100)
		e.updateRelationshipLocked(c, target)

		if c.ReligionID != target.ReligionID {
			if c.ReligionID > 0 {
				e.tryConvertCitizenLocked(c, target, 0.045)
			} else if target.ReligionID > 0 {
				e.tryConvertCitizenLocked(target, c, 0.045)
			}
		}

		if partner == target && target.SpouseID == 0 && c.SpouseID == 0 &&
			c.Health >= 45 && target.Health >= 45 {

			compat := 1.0 - math.Abs(c.Traits.Morality-target.Traits.Morality)*0.4 -
				math.Abs(c.Traits.Faith-target.Traits.Faith)*0.25
			if c.ReligionID > 0 && c.ReligionID == target.ReligionID {
				compat += 0.12
			}
			initiate := 0.48 * compat * (0.62 + c.Traits.Social*0.55)
			accept := clamp(0.45+target.Traits.Social*0.22+target.Genome.FamilyDrive*0.20+
				float64(target.Mind.Relationships[c.ID].Affinity)/215, 0.10, 0.96)
			if c.Mind.roll() < initiate && target.Mind.roll() < accept {
				c.SpouseID = target.ID
				target.SpouseID = c.ID
				c.AddLog(e.year, fmt.Sprintf("Married %s", target.FullName()))
				target.AddLog(e.year, fmt.Sprintf("Married %s", c.FullName()))
				c.ClearGoal()
				target.ClearGoal()
				if c.HomeID > 0 && target.HomeID == 0 {
					if hut := e.buildingByID[c.HomeID]; hut != nil && len(hut.Occupants) < hut.Capacity() {
						e.assignHomeLocked(target, hut)
					}
				} else if target.HomeID > 0 && c.HomeID == 0 {
					if hut := e.buildingByID[target.HomeID]; hut != nil && len(hut.Occupants) < hut.Capacity() {
						e.assignHomeLocked(c, hut)
					}
				}
			}
		}
	}
}

func (e *Engine) executePatrolLocked(c *Citizen, demand IslandDemand) {
	c.Wealth += 2.6 + float64(e.era)*0.7
	e.dayGDP += 2.8

	patrolRange := 20.0
	if demand.PoliceCount > 0 {
		patrolRange = 36.0
	}

	var suspect *Citizen
	bestDist := patrolRange
	for _, other := range e.citizens {
		if other.ID == c.ID || other.IslandID != c.IslandID || other.JailedDays > 0 || other.VehicleID > 0 || other.OnBoat {
			continue
		}
		if other.Profession != ProfCriminal && other.Action != ActSteal && other.Action != ActAttack {
			continue
		}
		d := math.Hypot(c.X-other.X, c.Y-other.Y)
		if d < bestDist {
			bestDist = d
			suspect = other
		}
	}

	if suspect == nil {
		if st := e.assignedFacilityLocked(c, "police"); st != nil && math.Hypot(c.X-float64(st.X), c.Y-float64(st.Y)) > 9 {
			e.travelToLocked(c, float64(st.X), float64(st.Y), 0.65, "Police Station")
		} else {
			e.wanderStepLocked(c)
		}
		return
	}

	speed := 0.95
	if demand.PoliceCount > 0 {
		speed = 1.15
	}
	e.travelToLocked(c, suspect.X, suspect.Y, speed, "Pursuing "+suspect.FirstName)
	if c.VehicleID == 0 && math.Hypot(c.X-suspect.X, c.Y-suspect.Y) < 2.2 {
		e.detachVehicleLocked(suspect)
		suspect.JailedDays = 45 + e.rng.Intn(55)
		suspect.Action = ActJailed
		suspect.BuildProject = ProjectNone
		fine := suspect.Wealth * 0.45
		suspect.Wealth -= fine
		c.Wealth += 4 + fine*0.35
		c.AddLog(e.year, fmt.Sprintf("Arrested %s", suspect.FullName()))
		suspect.AddLog(e.year, fmt.Sprintf("Arrested by Officer %s", c.FirstName))
	}
}

func (e *Engine) executeBuildLocked(c *Citizen, rx, ry int, techBonus float64) {
	switch c.BuildProject {
	case ProjectRenovate:
		e.finishRenovationLocked(c, rx, ry, techBonus)
	case ProjectFortification:
		e.finishFortificationLocked(c, e.fortificationLocked(c.IslandID), rx, ry, techBonus)
	case ProjectWildlifeProtection:
		e.executeWildlifeProtectionLocked(c, rx, ry, techBonus)
	case ProjectUpgrade:
		var target *Building
		if b := e.buildingByID[c.HomeID]; b != nil && b.Kind == "hut" && b.IslandID == c.IslandID && b.Level < e.maxHomeLevelAtLocked(b.X, b.Y, b.IslandID) {
			target = b
		} else {
			for _, b := range e.buildings {
				if b.Kind == "hut" && b.IslandID == c.IslandID && b.Level < e.maxHomeLevelAtLocked(b.X, b.Y, b.IslandID) {
					target = b
					break
				}
			}
		}
		if target == nil {
			c.BuildProject = ProjectNone
			c.ClearGoal()
			return
		}

		c.GoalLabel = fmt.Sprintf("Upgrading %s", target.DisplayName())
		stoneNeeded := float64(target.Level) * 8.0
		wealthNeeded := float64(target.Level) * 18.0
		if c.StoneStock < stoneNeeded {
			if !e.gatherStoneLocked(c, rx, ry, techBonus) {
				if c.Wealth >= 12 {
					c.Wealth -= 12
					c.StoneStock += stoneNeeded
				}
			}
			return
		}

		e.walkTowardLocked(c, float64(target.X), float64(target.Y), 0.78)
		if math.Hypot(c.X-float64(target.X), c.Y-float64(target.Y)) < 1.5 {
			c.StoneStock -= stoneNeeded
			if c.Wealth >= wealthNeeded*0.5 {
				c.Wealth -= wealthNeeded * 0.5
			}
			target.Level++
			target.RenovatedYear = e.year
			if target.Kind == "hut" && target.Level == 2 {
				target.Architecture = "stone"
			}
			if target.Kind == "farm" && target.Level == 3 {
				target.Architecture = "estate"
			}
			c.BuildProject = ProjectNone
			c.ClearGoal()
			e.dayGDP += 40 * float64(target.Level)
			c.Wealth += 10 * float64(target.Level)
			e.recordResearchEvidenceLocked(c, "build", 0.45)
			c.AddLog(e.year, fmt.Sprintf("Upgraded building to %s", target.DisplayName()))
			if target.Level == 4 {
				if _, done := e.milestones["first_tower"]; !done {
					e.milestones["first_tower"] = e.year
					e.addChronicleLocked("economy", fmt.Sprintf("%s raised the first Downtown High-Rise Tower!", c.FullName()))
				}
			}
			e.fillNewHomeLocked(target, nil)
		}

	case ProjectUpgradeFarm:
		maxFarmLvl := e.maxFarmLevelLocked(c.IslandID)
		var target *Building
		for _, b := range e.buildings {
			if b.Kind == "farm" && b.IslandID == c.IslandID && b.Level < maxFarmLvl {
				if target == nil || b.Level < target.Level {
					target = b
				}
			}
		}
		if target == nil {
			c.BuildProject = ProjectNone
			c.ClearGoal()
			return
		}

		c.GoalLabel = fmt.Sprintf("Upgrading %s", target.DisplayName())
		woodNeed := float64(target.Level) * 6.0
		if !e.ensureWoodLocked(c, rx, ry, woodNeed, techBonus) {
			return
		}
		e.walkTowardLocked(c, float64(target.X), float64(target.Y), 0.78)
		if math.Hypot(c.X-float64(target.X), c.Y-float64(target.Y)) < 1.6 {
			c.WoodStock -= woodNeed
			target.Level++
			target.RenovatedYear = e.year
			if target.Kind == "hut" && target.Level == 2 {
				target.Architecture = "stone"
			}
			if target.Kind == "farm" && target.Level == 3 {
				target.Architecture = "estate"
			}
			c.BuildProject = ProjectNone
			c.ClearGoal()
			c.Wealth += 14 * float64(target.Level)
			e.dayGDP += 38 * float64(target.Level)
			e.recordResearchEvidenceLocked(c, "farm", 0.35)
			c.AddLog(e.year, fmt.Sprintf("Modernized farm into %s", target.DisplayName()))
		}

	case ProjectHouse:
		if !e.needsNewHomeLocked(c.IslandID) {
			c.BuildProject = ProjectNone
			c.ClearGoal()
			return
		}
		c.GoalLabel = "Building new home"
		if !e.ensureWoodLocked(c, rx, ry, HutWoodCost, techBonus) {
			c.GoalLabel = "Gathering timber for home"
			return
		}
		bx, by, ok := e.findBuildSiteLocked(rx, ry, c.IslandID, "hut")
		if !ok {
			c.BuildProject = ProjectNone
			c.ClearGoal()
			return
		}
		e.walkTowardLocked(c, float64(bx), float64(by), 0.78)
		if math.Hypot(c.X-float64(bx), c.Y-float64(by)) < 1.5 {
			c.WoodStock -= HutWoodCost
			startLvl := 1
			if c.StoneStock >= 8 && e.knowsPracticeLocked(c.IslandID, "masonry") {
				c.StoneStock -= 8
				startLvl = 2
			}
			hut := e.createBuildingLocked("hut", startLvl, bx, by, c.IslandID)
			c.BuildProject = ProjectNone
			c.ClearGoal()
			c.Wealth += 12
			e.dayGDP += 35
			e.recordResearchEvidenceLocked(c, "build", 0.35)
			c.AddLog(e.year, fmt.Sprintf("Built a %s at (%d,%d)", hut.DisplayName(), bx, by))
			if _, done := e.milestones["first_hut"]; !done {
				e.milestones["first_hut"] = e.year
				e.addChronicleLocked("society", fmt.Sprintf("%s built the first shelter on the island.", c.FullName()))
			}
			e.fillNewHomeLocked(hut, c)
		}

	case ProjectNone, ProjectShrine:
		e.wanderStepLocked(c)

	default:
		_, cat, woodCost, gdpVal := civicProjectSpec(c.BuildProject)
		kind := projectBuildingKind(c.BuildProject)
		startLvl := 1
		if kind == "farm" {
			startLvl = e.maxFarmLevelLocked(c.IslandID)
			if startLvl < 1 {
				startLvl = 1
			}
		}
		label := buildingDisplayName(kind, startLvl)
		c.GoalLabel = "Constructing " + label
		if !e.ensureWoodLocked(c, rx, ry, woodCost, techBonus) {
			c.GoalLabel = "Gathering timber for " + label
			return
		}
		bx, by, ok := e.findBuildSiteLocked(rx, ry, c.IslandID, kind)
		if !ok {
			c.BuildProject = ProjectNone
			c.ClearGoal()
			return
		}
		e.walkTowardLocked(c, float64(bx), float64(by), 0.8)
		if math.Hypot(c.X-float64(bx), c.Y-float64(by)) < 1.5 {
			c.WoodStock -= woodCost
			b := e.createBuildingLocked(kind, startLvl, bx, by, c.IslandID)
			c.BuildProject = ProjectNone
			c.ClearGoal()
			c.Wealth += 24
			e.dayGDP += gdpVal
			e.recordResearchEvidenceLocked(c, "build", 0.55)
			c.AddLog(e.year, fmt.Sprintf("Constructed a %s", b.DisplayName()))
			e.addChronicleLocked(cat, fmt.Sprintf("%s built a %s on Island #%d.", c.FullName(), b.DisplayName(), c.IslandID))
			if isResidentialKind(b.Kind) {
				e.fillNewHomeLocked(b, nil)
			}
		}
	}
}

func (e *Engine) needsNewHomeLocked(island int) bool {
	homeless, vacant := 0, 0
	for _, c := range e.citizens {
		if c.IslandID == island && c.HomeID == 0 && !c.OnBoat && c.JailedDays == 0 {
			homeless++
		}
	}
	for _, b := range e.buildings {
		if b.IslandID == island && isResidentialKind(b.Kind) && !b.OnFire {
			vacant += max(0, b.Capacity()-len(b.Occupants))
		}
	}
	return homeless > vacant
}

func (e *Engine) assignHomelessCitizensLocked() {
	for _, c := range e.citizens {
		if home := e.buildingByID[c.HomeID]; home != nil && (home.IslandID != c.IslandID || home.OnFire) {
			e.vacateHomeLocked(c)
		}
		if c.HomeID > 0 || c.OnBoat || c.JailedDays > 0 {
			continue
		}
		var best *Building
		bestDist := 1e9
		for _, b := range e.buildings {
			if !isResidentialKind(b.Kind) || b.IslandID != c.IslandID || b.OnFire {
				continue
			}
			if len(b.Occupants) >= b.Capacity() {
				continue
			}
			d := math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y))
			if d < bestDist {
				bestDist = d
				best = b
			}
		}
		if best != nil {
			e.assignHomeLocked(c, best)
		}
	}
}

func (e *Engine) executeStealLocked(c *Citizen) {
	var target *Citizen
	bestScore := -1e9
	for _, other := range e.citizens {
		if other.ID == c.ID || other.IslandID != c.IslandID || other.Profession == ProfGuard || other.JailedDays > 0 || other.OnBoat || other.VehicleID > 0 {
			continue
		}
		if other.Wealth < 8 && other.FoodStock < 6 {
			continue
		}
		d := math.Hypot(c.X-other.X, c.Y-other.Y)
		if d > 14 {
			continue
		}
		sc := other.Wealth + other.FoodStock - d*2.5
		if sc > bestScore {
			bestScore = sc
			target = other
		}
	}
	if target == nil {
		e.wanderStepLocked(c)
		return
	}

	e.walkTowardLocked(c, target.X, target.Y, 0.85)
	if math.Hypot(c.X-target.X, c.Y-target.Y) < 1.6 {
		loot := math.Min(target.Wealth, 6+e.rng.Float64()*10)
		foodLoot := math.Min(target.FoodStock, 3)
		target.Wealth -= loot
		target.FoodStock -= foodLoot
		target.Happiness = clamp(target.Happiness-16, 0, 100)
		c.Wealth += loot
		c.FoodStock += foodLoot
		e.dayCrimes++
		e.crimeByIsland[c.IslandID] += 12.0
		e.notifyAnomaliesLocked(WorldEvent{Kind: "crime", CitizenID: c.ID, IslandID: c.IslandID})
		c.Traits.Morality = clamp(c.Traits.Morality-0.015, 0.02, 0.98)
		c.AddLog(e.year, fmt.Sprintf("Stole %.0f coins from %s", loot, target.FirstName))
		target.AddLog(e.year, fmt.Sprintf("Robbed by %s", c.FirstName))
		target.Mind.remember(c.ID, -31, e.tick)
	}
}

func (e *Engine) executePreachLocked(
	c *Citizen,
	rx, ry int,
	demand IslandDemand,
	resCount func(int, BuildProject) int,
	incRes func(int, BuildProject),
) {
	e.executeReligionPreachLocked(c, rx, ry, demand, resCount, incRes)
}

func (e *Engine) ensureWoodLocked(c *Citizen, rx, ry int, needed, techBonus float64) bool {
	if c.WoodStock >= needed {
		return true
	}
	if depot := e.woodByIsland[c.IslandID]; depot > 0 {
		take := math.Min(needed-c.WoodStock, depot)
		e.woodByIsland[c.IslandID] -= take
		c.WoodStock += take
		if c.WoodStock >= needed {
			return true
		}
	}

	tx, ty, ok := e.findNearbyTile(rx, ry, 28, c.IslandID, func(t *world.Tile) bool {
		return t.Biome >= world.BiomePlains && t.Biome <= world.BiomeHills && t.Wood >= 4
	})
	if ok {
		e.walkTowardLocked(c, float64(tx), float64(ty), 0.78)
		if math.Hypot(c.X-float64(tx), c.Y-float64(ty)) < 1.5 {
			t := e.world.At(tx, ty)
			chop := math.Min(t.Wood, (4.4+c.Traits.WorkEthic*2.2)*techBonus)
			t.Wood -= chop
			e.disturbHabitatLocked(t, chop/math.Max(12, t.MaxWood))
			c.WoodStock += chop
			if c.WoodStock > needed+10 {
				surplus := c.WoodStock - (needed + 4)
				c.WoodStock -= surplus
				e.woodByIsland[c.IslandID] = math.Min(400, e.woodByIsland[c.IslandID]+surplus)
			}
			e.dayGDP += chop * 1.1
			c.Energy = clamp(c.Energy-5, 0, 100)
			e.recordResearchEvidenceLocked(c, "wood_stone", 0.0028)
		}
	}
	return false
}

func (e *Engine) gatherStoneLocked(c *Citizen, rx, ry int, techBonus float64) bool {
	if depot := e.stoneByIsland[c.IslandID]; depot >= 6 {
		take := math.Min(12.0, depot)
		e.stoneByIsland[c.IslandID] -= take
		c.StoneStock += take
		return true
	}

	tx, ty, ok := e.findNearbyTile(rx, ry, 55, c.IslandID, func(t *world.Tile) bool {
		return (t.Biome == world.BiomeHills || t.Biome == world.BiomeMountain) && t.Stone >= 3
	})
	if !ok {
		return false
	}
	e.walkTowardLocked(c, float64(tx), float64(ty), 0.78)
	if math.Hypot(c.X-float64(tx), c.Y-float64(ty)) < 1.5 {
		t := e.world.At(tx, ty)
		mine := math.Min(t.Stone, (3.4+c.Traits.WorkEthic*2.0)*techBonus)
		t.Stone -= mine
		c.StoneStock += mine
		e.stoneByIsland[c.IslandID] = math.Min(400, e.stoneByIsland[c.IslandID]+mine*0.4)
		e.dayGDP += mine * 1.4
		c.Energy = clamp(c.Energy-6, 0, 100)
		e.recordResearchEvidenceLocked(c, "wood_stone", 0.0036)
	}
	return true
}

func (e *Engine) handleDeathCleanupLocked(id int) {
	c := e.citizenByID[id]
	if c == nil {
		return
	}
	e.onCitizenDeathTechDecayLocked(c)
	e.inheritLivestockPenLocked(c)
	e.detachVehicleLocked(c)
	e.totalDeaths++
	e.dayDeaths++
	if c.IslandID > 0 {
		e.pendingBurials[c.IslandID]++
	}
	e.deathAges = append(e.deathAges, float64(c.AgeDays)/float64(DaysPerYear))
	if len(e.deathAges) > MaxDeathAgeWindow {
		e.deathAges = e.deathAges[len(e.deathAges)-MaxDeathAgeWindow:]
	}
	if c.AgeYears() >= 75 && e.year-e.milestones["elder"] >= 10 {
		e.milestones["elder"] = e.year
		e.addChronicleLocked("society", fmt.Sprintf("Elder %s passed away at age %d.", c.FullName(), c.AgeYears()))
	}

	delete(e.citizenByID, id)

	if c.Wealth > 0 {
		if sp := e.citizenByID[c.SpouseID]; sp != nil {
			sp.Wealth += c.Wealth
		} else {
			for _, cid := range c.ChildrenIDs {
				if kid := e.citizenByID[cid]; kid != nil {
					kid.Wealth += c.Wealth
					break
				}
			}
		}
	}

	if c.SpouseID > 0 {
		if sp := e.citizenByID[c.SpouseID]; sp != nil {
			sp.SpouseID = 0
			sp.AddLog(e.year, fmt.Sprintf("Widowed after %s passed away", c.FirstName))
		}
	}
	e.vacateHomeLocked(c)
}

func (e *Engine) stepFuelEconomyLocked(demands map[int]IslandDemand) {
	for isl, d := range demands {
		if d.Population == 0 {
			continue
		}
		woodGain := 0.8 + float64(d.FactoryCount)*0.8
		stoneGain := 0.4 + float64(d.FactoryCount)*0.5
		e.woodByIsland[isl] = math.Min(400, e.woodByIsland[isl]+woodGain)
		e.stoneByIsland[isl] = math.Min(400, e.stoneByIsland[isl]+stoneGain)
	}

	if !e.hasTechLocked("oil_drilling") && !e.hasTechLocked("combustion") {
		return
	}

	if e.tick%5 == 0 {
		for i := range e.world.Tiles {
			t := &e.world.Tiles[i]
			if t.MaxOil > 0 && t.Oil < t.MaxOil {
				t.Oil = math.Min(t.MaxOil, t.Oil+1.4)
			}
		}
	}

	for _, b := range e.buildings {
		if b.Kind != "oil_rig" || b.OnFire {
			continue
		}
		pumped := e.pumpOilFieldLocked(b, 2.4)
		if pumped <= 0 {
			continue
		}
		e.crudeByIsland[b.IslandID] = math.Min(600, e.crudeByIsland[b.IslandID]+pumped)
		e.dayGDP += pumped * 1.8
	}

	for _, b := range e.buildings {
		if b.Kind != "gas_station" || b.OnFire {
			continue
		}
		crude := e.crudeByIsland[b.IslandID]
		if crude <= 0.1 {
			continue
		}
		take := math.Min(crude, 3.2)
		e.crudeByIsland[b.IslandID] -= take
		e.fuelByIsland[b.IslandID] = math.Min(500, e.fuelByIsland[b.IslandID]+take*1.3)
		e.dayGDP += take * 2.2
	}
}

// ensureDryLandLocked guarantees no non-sailing citizen ever stands on ocean water
// or walks on foot over an unbridged river tile.
func (e *Engine) ensureDryLandLocked(c *Citizen) {
	if c.OnBoat || c.VehicleID > 0 {
		return
	}
	rx, ry := int(math.Round(c.X)), int(math.Round(c.Y))
	t := e.world.At(rx, ry)
	if t == nil {
		return
	}
	if t.Biome == world.BiomeRiver {
		c.RiverBoat = !t.HasBridge
		return
	}
	if t.Biome <= world.BiomeShallowWater {
		if lx, ly, ok := e.world.FindNearestLand(rx, ry, c.IslandID); ok {
			c.X = float64(lx)
			c.Y = float64(ly)
			c.RiverBoat = false
			if lt := e.world.At(lx, ly); lt != nil && lt.IslandID > 0 {
				c.IslandID = lt.IslandID
			}
		} else {
			c.OnBoat = true
			c.ReturningHome = true
			c.HasTarget = false
			c.SeaPath = nil
		}
		return
	}
	c.RiverBoat = false
}

func (e *Engine) updateHealthAndCheckDeathLocked(c *Citizen, season string, demand IslandDemand) bool {
	if c.Food <= 0 {
		c.Health -= 5.5
	}
	if season == "Winter" && c.HomeID == 0 && !c.OnBoat {
		c.Health -= 1.1
	}

	if c.SickDays > 0 {
		c.SickDays--
		drain := math.Max(0.4, 1.5-float64(e.era)*0.25)
		if demand.HospitalCount > 0 {
			drain *= 0.65
		}
		c.Health -= drain

		// Contagion: untreated illness can spread to nearby citizens (far worse without Hospitals).
		spreadChance := 0.014
		if demand.HospitalCount > 0 {
			spreadChance = 0.004
		}
		if e.rng.Float64() < spreadChance {
			for _, other := range e.citizens {
				if other.ID == c.ID || other.IslandID != c.IslandID || other.SickDays > 0 || other.OnBoat {
					continue
				}
				if math.Hypot(c.X-other.X, c.Y-other.Y) < 2.6 {
					other.SickDays = 10 + e.rng.Intn(12)
					other.AddLog(e.year, "Caught a contagious illness")
					break
				}
			}
		}
	} else {
		sickChance := 0.00045
		if c.Food < 35 || c.Energy < 25 {
			sickChance *= 2.5
		}
		if demand.HospitalCount > 0 {
			sickChance *= 0.72
		}
		if e.rng.Float64() < sickChance {
			c.SickDays = 10 + e.rng.Intn(14)
			c.AddLog(e.year, "Fell ill")
		}
	}

	accChance := 0.00009 * (0.4 + c.Traits.RiskTolerance)
	if c.Action == ActBuild || c.Action == ActForage || c.OnBoat || c.Action == ActFightFire {
		accChance *= 1.45
	}
	if e.rng.Float64() < accChance {
		dmg := 18 + e.rng.Float64()*28
		c.Health -= dmg
		c.AddLog(e.year, "Suffered an accident")
	}

	if c.Food > 60 && c.Energy > 45 && c.SickDays == 0 && c.Health < 100 {
		hospBonus := 0.0
		if demand.HospitalCount > 0 {
			hospBonus = 0.45
		}
		c.Health = clamp(c.Health+0.8+float64(e.era)*0.25+hospBonus, 0, 100)
	}

	age := c.AgeYears()
	minOldAge := 60 + e.era*5
	if demand.HospitalCount > 0 {
		minOldAge += 6
	}
	if age >= minOldAge {
		oldAgeHazard := math.Pow(float64(age-minOldAge+1), 2.1) * 0.000008
		if e.rng.Float64() < oldAgeHazard {
			return true
		}
	}
	return c.Health <= 0
}

func (e *Engine) createBuildingLocked(kind string, level, x, y, islandID int) *Building {
	b := &Building{
		ID:        e.nextBuildingID,
		Kind:      kind,
		Level:     level,
		X:         x,
		Y:         y,
		IslandID:  islandID,
		BuiltYear: e.year,
	}
	if kind == "hut" {
		if level == 2 {
			b.Architecture = "stone"
		} else if level == 1 && e.knowsPracticeLocked(islandID, timberFraming) {
			b.Architecture = "framed"
		}
	}
	if earlyCivicBuilding(kind) && e.knowsPracticeLocked(islandID, timberFraming) {
		b.Architecture = "framed"
	}
	if kind == "farm" && level == 3 {
		b.Architecture = "estate"
	}
	if kind == "farm" {
		b.LastFarmWork = e.tick
	}
	e.nextBuildingID++
	e.buildings = append(e.buildings, b)
	e.buildingByID[b.ID] = b
	e.disturbHabitatLocked(e.world.At(x, y), 1)
	e.buildingByTile[y*e.world.Width+x] = b
	if kind != "livestock_pen" {
		e.connectBuildingToRoadsLocked(b)
	}
	e.notifyAnomaliesLocked(WorldEvent{Kind: "building_created", IslandID: islandID, Detail: kind})
	return b
}

func (e *Engine) countBuildingsLocked(kind string, islandID int) int {
	n := 0
	for _, b := range e.buildings {
		if b.Kind == kind && b.IslandID == islandID {
			n++
		}
	}
	return n
}

func (e *Engine) assignHomeLocked(c *Citizen, hut *Building) {
	if hut.OnFire || c.HomeID == hut.ID || c.IslandID != hut.IslandID || len(hut.Occupants) >= hut.Capacity() {
		return
	}
	e.vacateHomeLocked(c)
	c.HomeID = hut.ID
	hut.Occupants = append(hut.Occupants, c.ID)
}

// islandAnchorLocked returns the persistent town-center coordinates for an island,
// choosing a flat interior hub on first settlement so buildings never scatter.
func (e *Engine) islandAnchorLocked(islandID, fallbackX, fallbackY int) (int, int) {
	if e.islandAnchors == nil {
		e.islandAnchors = make(map[int][2]int)
	}
	if anc, ok := e.islandAnchors[islandID]; ok && anc[0] > 0 && anc[1] > 0 {
		return anc[0], anc[1]
	}
	if islandID == 1 {
		e.islandAnchors[1] = [2]int{e.spawnX, e.spawnY}
		return e.spawnX, e.spawnY
	}

	// If buildings already exist on this island (e.g. legacy snapshot), anchor to their center.
	sumX, sumY, count := 0, 0, 0
	for _, b := range e.buildings {
		if b.IslandID == islandID && b.Kind != "dock" && b.Kind != "oil_rig" {
			sumX += b.X
			sumY += b.Y
			count++
		}
	}
	if count > 0 {
		ax, ay := sumX/count, sumY/count
		e.islandAnchors[islandID] = [2]int{ax, ay}
		return ax, ay
	}

	// Pick a flat buildable spot near the island's interior with open surroundings.
	bestX, bestY := fallbackX, fallbackY
	bestScore := -1e9
	for y := 2; y < e.world.Height-2; y++ {
		for x := 2; x < e.world.Width-2; x++ {
			t := e.world.At(x, y)
			if t == nil || t.IslandID != islandID || !e.world.IsBuildable(x, y) {
				continue
			}
			flat := 0.0
			for dy := -3; dy <= 3; dy++ {
				for dx := -3; dx <= 3; dx++ {
					nt := e.world.At(x+dx, y+dy)
					if nt != nil && nt.IslandID == islandID && e.world.IsBuildable(x+dx, y+dy) {
						flat++
					}
				}
			}
			distLanding := math.Hypot(float64(x-fallbackX), float64(y-fallbackY))
			score := flat*2.5 - distLanding*0.9
			if t.Biome == world.BiomePlains {
				score += 12.0
			}
			if score > bestScore {
				bestScore = score
				bestX, bestY = x, y
			}
		}
	}

	e.islandAnchors[islandID] = [2]int{bestX, bestY}
	return bestX, bestY
}

func goalDurationFor(act Action, rng *rand.Rand) int {
	switch act {
	case ActBuild:
		return 8 + rng.Intn(4)
	case ActSail:
		return 60
	case ActFarm, ActForage, ActWorkFactory, ActWorkPower, ActWorkOffice, ActWorkOil, ActWorkGas, ActTeach, ActStudy, ActPatrol, ActWorkshop:
		return 4 + rng.Intn(4)
	case ActAttendSchool:
		return 3 + rng.Intn(3)
	case ActSocialize, ActRest, ActWander, ActPreach, ActTrade, ActHeal:
		return 3 + rng.Intn(3)
	case ActFightFire:
		return 2
	default:
		return 2
	}
}

func (e *Engine) executeForageLocked(c *Citizen, rx, ry int, techBonus float64) {
	e.leaveBuildingLocked(c)
	var tx, ty int
	ok := false
	if c.GoalX >= 0 && c.GoalY >= 0 {
		t := e.world.At(int(c.GoalX), int(c.GoalY))
		if t != nil && t.IslandID == c.IslandID && t.Food >= 3 {
			tx, ty, ok = int(c.GoalX), int(c.GoalY), true
		}
	}
	if !ok {
		tx, ty, ok = e.findNearbyTile(rx, ry, 18, c.IslandID, func(t *world.Tile) bool {
			return t.Biome >= world.BiomeSand && t.Biome <= world.BiomeHills && t.Food >= 3
		})
		if ok {
			c.GoalX, c.GoalY = float64(tx), float64(ty)
		}
	}
	if ok {
		c.GoalLabel = fmt.Sprintf("Foraging near (%d,%d)", tx, ty)
		e.travelToLocked(c, float64(tx), float64(ty), 0.78, "Foraging Grounds")
		if c.VehicleID == 0 && math.Hypot(c.X-float64(tx), c.Y-float64(ty)) < 1.5 {
			t := e.world.At(tx, ty)
			take := math.Min(t.Food, (4.3+c.Traits.WorkEthic*1.8)*techBonus)
			if c.Food < 50 && c.FoodStock < 1 && take >= 1 {
				c.Food = min(100, c.Food+28)
				take--
				t.Food--
			}
			t.Food -= take
			c.FoodStock += take
			earn := take * 0.55
			c.Wealth += earn
			e.dayGDP += take + earn
			c.Energy = clamp(c.Energy-4, 0, 100)
			e.recordResearchEvidenceLocked(c, "forage", 0.007)
			if _, _, nearCoast := e.world.FindAdjacentWater(tx, ty); nearCoast {
				e.recordResearchEvidenceLocked(c, "sail_coast", 0.0030)
			}
		}
	}
}

func (e *Engine) findNearbyTile(cx, cy, radius, islandID int, pred func(*world.Tile) bool) (int, int, bool) {
	bestX, bestY := 0, 0
	bestDist := 1e9
	found := false

	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			x, y := cx+dx, cy+dy
			t := e.world.At(x, y)
			if t == nil || !t.Discovered || t.IslandID != islandID || !pred(t) {
				continue
			}
			d := math.Hypot(float64(dx), float64(dy))
			if d < bestDist {
				bestDist = d
				bestX, bestY = x, y
				found = true
			}
		}
	}
	return bestX, bestY, found
}

func (e *Engine) findNearbyWalkable(cx, cy, radius int) (int, int) {
	for tries := 0; tries < 30; tries++ {
		x := cx + e.rng.Intn(radius*2+1) - radius
		y := cy + e.rng.Intn(radius*2+1) - radius
		if e.world.IsWalkable(x, y) {
			return x, y
		}
	}
	return cx, cy
}

func (e *Engine) computeGiniLocked() float64 {
	n := len(e.citizens)
	if n < 2 {
		return 0
	}
	vals := make([]float64, n)
	sum := 0.0
	for i, c := range e.citizens {
		w := math.Max(0, c.Wealth)
		vals[i] = w
		sum += w
	}
	if sum <= 0.001 {
		return 0
	}
	sort.Float64s(vals)
	weighted := 0.0
	for i, w := range vals {
		weighted += float64(2*(i+1)-n-1) * w
	}
	g := weighted / (float64(n) * sum)
	return math.Round(clamp(g, 0, 1)*100) / 100
}

func (e *Engine) computeCrimeRateLocked() float64 {
	if len(e.citizens) == 0 {
		return 0
	}
	crimes := 0
	for _, v := range e.crimeWindow {
		crimes += v
	}
	rate := (float64(crimes) / float64(len(e.citizens))) * 100.0
	return math.Round(rate*10) / 10
}

func (e *Engine) computeAnnualGDPLocked() int {
	sum := 0.0
	for _, v := range e.gdpWindow {
		sum += v
	}
	return int(math.Round(sum))
}

func jsonMarshalTick(msg TickMessage) ([]byte, error) {
	return json.Marshal(msg)
}

func seasonForDay(day int) string {
	switch {
	case day <= 90:
		return "Spring"
	case day <= 180:
		return "Summer"
	case day <= 270:
		return "Autumn"
	default:
		return "Winter"
	}
}

func areCloseKin(a, b *Citizen) bool {
	if a.ID == b.ID {
		return true
	}
	if a.MotherID == b.ID || a.FatherID == b.ID || b.MotherID == a.ID || b.FatherID == a.ID {
		return true
	}
	if a.MotherID > 0 && a.MotherID == b.MotherID {
		return true
	}
	if a.FatherID > 0 && a.FatherID == b.FatherID {
		return true
	}
	return false
}

func (e *Engine) tickStateLocked(revealed []int) TickMessage {
	renders := make([]CitizenRender, len(e.citizens))
	for i, c := range e.citizens {
		renders[i] = e.buildCitizenRenderLocked(c)
	}

	return TickMessage{
		Type:            "tick",
		Tick:            e.tick,
		Year:            e.year,
		Day:             e.day,
		Season:          seasonForDay(e.day),
		Speed:           e.speed,
		Totals:          e.world.Totals(),
		Stats:           e.computePopStatsLocked(),
		Buildings:       e.buildings,
		Animals:         e.visibleWildlifeLocked(),
		ClearedWoodland: e.clearedWoodlandLocked(),
		Citizens:        renders,
		Vehicles:        e.vehicleRendersLocked(),
		Ships:           e.shipRendersLocked(),
		Aircraft:        e.aircraftRendersLocked(),
		Revealed:        revealed,
		Events:          append([]string(nil), e.recentEvents...),
		Anomalies:       e.anomalyStatusesLocked(),
	}
}

// pumpOilFieldLocked draws crude from the richest tile within a 4-tile radius of an Oil Pumpjack.
func (e *Engine) pumpOilFieldLocked(rig *Building, want float64) float64 {
	var best *world.Tile
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			if dx*dx+dy*dy > 16 {
				continue
			}
			t := e.world.At(rig.X+dx, rig.Y+dy)
			if t == nil || t.IslandID != rig.IslandID || t.Oil <= 0 {
				continue
			}
			if best == nil || t.Oil > best.Oil {
				best = t
			}
		}
	}
	if best == nil {
		return 0
	}
	pumped := math.Min(best.Oil, want)
	best.Oil -= pumped
	return pumped
}

func (e *Engine) executeWorkOilLocked(c *Citizen, techBonus, powerMult float64) {
	rig := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "oil_rig")
	if rig == nil {
		e.wanderStepLocked(c)
		return
	}
	e.travelToLocked(c, float64(rig.X), float64(rig.Y), 0.82, "Oil Pumpjack")
	if c.VehicleID == 0 && math.Hypot(c.X-float64(rig.X), c.Y-float64(rig.Y)) < 2.5 {
		pumped := e.pumpOilFieldLocked(rig, (4.2+c.Traits.WorkEthic*2.6)*techBonus*powerMult)
		if pumped > 0 {
			e.crudeByIsland[c.IslandID] = math.Min(600, e.crudeByIsland[c.IslandID]+pumped)
			wage := pumped * 1.4
			c.Wealth += wage
			e.dayGDP += pumped * 3.2
			c.Energy = clamp(c.Energy-6, 0, 100)
		}
	}
}

// stepAvoidingBuildingsLocked walks toward (tx, ty) while steering around other buildings
// so pedestrians never cut straight through walls or skyscrapers.
func (e *Engine) stepAvoidingBuildingsLocked(c *Citizen, tx, ty, step float64, finalX, finalY int) {
	dx := tx - c.X
	dy := ty - c.Y
	dist := math.Hypot(dx, dy)
	if dist < 0.01 {
		return
	}
	if dist < step {
		step = dist
	}

	currX, currY := int(math.Round(c.X)), int(math.Round(c.Y))
	isBlockedByBuilding := func(rx, ry int) bool {
		if rx == currX && ry == currY {
			return false
		}
		if rx == finalX && ry == finalY {
			return false
		}
		if rx < 0 || ry < 0 || rx >= e.world.Width || ry >= e.world.Height {
			return false
		}
		b, hasBld := e.buildingByTile[ry*e.world.Width+rx]
		// Parks are open plazas pedestrians can stroll through; solid buildings are avoided.
		return hasBld && b.Kind != "park"
	}

	nx := c.X + (dx/dist)*step
	ny := c.Y + (dy/dist)*step
	if !isBlockedByBuilding(int(math.Round(nx)), int(math.Round(ny))) {
		moveToward(e.world, c, tx, ty, step)
		return
	}

	baseAng := math.Atan2(dy, dx)
	for _, off := range []float64{0.55, -0.55, 1.05, -1.05, 1.5, -1.5} {
		candX := c.X + math.Cos(baseAng+off)*step
		candY := c.Y + math.Sin(baseAng+off)*step
		rx, ry := int(math.Round(candX)), int(math.Round(candY))
		if canWalkOnFoot(e.world, rx, ry) && !isBlockedByBuilding(rx, ry) {
			moveToward(e.world, c, candX, candY, step)
			return
		}
	}

	moveToward(e.world, c, tx, ty, step)
}
