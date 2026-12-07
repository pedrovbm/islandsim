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
	DefaultWidth   = 160
	DefaultHeight  = 160
	DaysPerYear    = 360
	FounderCount   = 30
	HutWoodCost    = 18.0
	CivicWoodCost  = 22.0
	BoatWoodCost   = 10.0
	MaxSoftPopHint = 480
)

const (
	EraTribal = iota
	EraAgrarian
	EraIndustrial
	EraModern
)

func eraName(era int) string {
	switch era {
	case EraTribal:
		return "Tribal"
	case EraAgrarian:
		return "Agrarian"
	case EraIndustrial:
		return "Industrial"
	default:
		return "Modern"
	}
}

type PopStats struct {
	Population   int     `json:"pop"`
	Buildings    int     `json:"buildings"`
	Roads        int     `json:"roads"`
	Vehicles     int     `json:"vehicles"`
	HousingCap   int     `json:"housingCap"`
	Homeless     int     `json:"homeless"`
	Sick         int     `json:"sick"`
	ActiveFires  int     `json:"activeFires"`
	PowerSupply  int     `json:"powerSupply"`
	PowerDemand  int     `json:"powerDemand"`
	Blackout     bool    `json:"blackout"`
	CrudeStock   int     `json:"crudeStock"`
	FuelStock    int     `json:"fuelStock"`
	FuelShortage bool    `json:"fuelShortage"`
	EducationPct int     `json:"educationPct"`
	Births       int     `json:"births"`
	Deaths       int     `json:"deaths"`
	BirthsYear   int     `json:"birthsYear"`
	DeathsYear   int     `json:"deathsYear"`
	AvgLifespan  float64 `json:"avgLifespan"`
	Knowledge    int     `json:"knowledge"`
	Era          int     `json:"era"`
	EraName      string  `json:"eraName"`
	GDP          int     `json:"gdp"`
	Gini         float64 `json:"gini"`
	CrimeRate    float64 `json:"crimeRate"`
	FaithPct     int     `json:"faithPct"`
	Happiness    int     `json:"happiness"`
	Criminals    int     `json:"criminals"`
	Boats        int     `json:"boats"`
	Colonies     int     `json:"colonies"`
}

type InitMessage struct {
	Type  string       `json:"type"`
	World *world.World `json:"world"`
	State TickMessage  `json:"state"`
}

type TickMessage struct {
	Type      string          `json:"type"`
	Tick      uint64          `json:"tick"`
	Year      int             `json:"year"`
	Day       int             `json:"day"`
	Season    string          `json:"season"`
	Speed     int             `json:"speed"`
	Totals    world.Totals    `json:"totals"`
	Stats     PopStats        `json:"stats"`
	Buildings []*Building     `json:"buildings"`
	Roads     []*Road         `json:"roads,omitempty"`
	Citizens  []CitizenRender `json:"citizens"`
	Vehicles  []VehicleRender `json:"vehicles,omitempty"`
	Revealed  []int           `json:"revealed,omitempty"`
	Events    []string        `json:"events,omitempty"`
	Anomalies []AnomalyStatus `json:"anomalies"`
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

	nextCitizenID    int
	nextBuildingID   int
	nextExpeditionID int
	citizens         []*Citizen
	citizenByID      map[int]*Citizen
	namesByID        map[int]string
	buildings        []*Building
	buildingByID     map[int]*Building
	buildingByTile   map[int]*Building

	roads         []*Road
	roadByTile    map[int]*Road
	roadsDirty    bool
	vehicles      []*Vehicle
	nextVehicleID int

	crudeByIsland map[int]float64
	fuelByIsland  map[int]float64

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

	idleSleepAfter time.Duration
	maxCatchUpDays int
	lastViewerAt   time.Time
	lastSimAt      time.Time
	sleeping       bool
	dirty          bool

	discoveredIslands map[int]bool
	recentEvents      []string
	pendingRevealed   []int

	subMu sync.Mutex
	subs  map[chan []byte]struct{}
}

func NewEngine(seed int64) *Engine {
	now := time.Now().UTC()
	e := &Engine{
		speed:          1,
		anomalyByID:    make(map[string]*anomalySlot),
		maxCatchUpDays: DefaultMaxCatchUpDays,
		lastViewerAt:   now,
		lastSimAt:      now,
		subs:           make(map[chan []byte]struct{}),
		dirty:          true,
	}
	e.initWorldLocked(seed)
	return e
}

func (e *Engine) initWorldLocked(seed int64) {
	e.rng = rand.New(rand.NewSource(seed + 1337))
	e.world = world.Generate(seed, DefaultWidth, DefaultHeight)
	e.tick = 0
	e.year = 1
	e.day = 1
	e.dayAcc = 0

	e.nextCitizenID = 1
	e.nextBuildingID = 1
	e.nextExpeditionID = 1
	e.citizens = nil
	e.citizenByID = make(map[int]*Citizen)
	e.namesByID = make(map[int]string)
	e.buildings = nil
	e.buildingByID = make(map[int]*Building)
	e.buildingByTile = make(map[int]*Building)

	e.roads = nil
	e.roadByTile = make(map[int]*Road)
	e.roadsDirty = true
	e.vehicles = nil
	e.nextVehicleID = 1

	e.crudeByIsland = make(map[int]float64)
	e.fuelByIsland = make(map[int]float64)

	e.totalBirths = 0
	e.totalDeaths = 0
	e.knowledge = 0
	e.era = EraTribal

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
	e.seedStarterRoadsLocked(e.spawnX, e.spawnY, 1)
	e.resetAnomaliesLocked()
	e.spawnFoundersLocked()
	e.addChronicleLocked("society", "30 founding settlers landed in the river valley.")
	e.recordHistorySampleLocked()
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

func (e *Engine) spawnFoundersLocked() {
	builders := 0
	for i := 0; i < FounderCount; i++ {
		sex := "M"
		if i%2 == 1 {
			sex = "F"
		}
		ageYears := 18 + e.rng.Intn(14)
		x, y := e.findNearbyWalkable(e.spawnX, e.spawnY, 5)
		c := &Citizen{
			ID:         e.nextCitizenID,
			FirstName:  randomFirstName(e.rng, sex),
			FamilyName: randomFamilyName(e.rng),
			Sex:        sex,
			BirthYear:  1 - ageYears,
			AgeDays:    ageYears*DaysPerYear + e.rng.Intn(DaysPerYear),
			X:          float64(x),
			Y:          float64(y),
			IslandID:   1,
			Traits:     randomTraits(e.rng),
			Profession: ProfForager,
			Action:     ActIdle,
			Food:       85 + e.rng.Float64()*15,
			Energy:     85 + e.rng.Float64()*15,
			Health:     92 + e.rng.Float64()*8,
			Happiness:  72 + e.rng.Float64()*16,
			Education:  18 + e.rng.Float64()*18,
			Wealth:     12 + e.rng.Float64()*14,
			FoodStock:  18 + e.rng.Float64()*10,
			WoodStock:  6 + e.rng.Float64()*6,
		}
		c.AddLog(1, "Arrived as a founding settler")
		initCtx := SocietyContext{
			ConstructionDemand: 1.0,
			BuilderRatio:       float64(builders) / float64(FounderCount),
			FoodPerCapita:      20.0,
			Era:                EraTribal,
			Year:               1,
		}
		c.ChooseProfession(e.rng, initCtx)
		if c.Profession == ProfBuilder {
			builders++
		}
		e.registerCitizenLocked(c)
	}
}

func (e *Engine) registerCitizenLocked(c *Citizen) {
	e.nextCitizenID++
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

	detail := CitizenDetail{
		ID:         c.ID,
		Name:       c.FullName(),
		Sex:        c.Sex,
		Age:        c.AgeYears(),
		Alive:      true,
		Profession: c.Profession.String(),
		Action:     c.Action.String(),
		Goal:       c.GoalLabel,
		Food:       int(math.Round(c.Food)),
		Energy:     int(math.Round(c.Energy)),
		Health:     int(math.Round(c.Health)),
		Happiness:  int(math.Round(c.Happiness)),
		Education:  int(math.Round(c.Education)),
		Wealth:     int(math.Round(c.Wealth)),
		FoodStock:  int(math.Round(c.FoodStock)),
		WoodStock:  int(math.Round(c.WoodStock)),
		StoneStock: int(math.Round(c.StoneStock)),
		IslandID:   c.IslandID,
		Sick:       c.SickDays > 0,
		OnBoat:     c.OnBoat || c.RiverBoat,
		InVehicle:  c.VehicleID > 0,
		CarFuel:    int(math.Round(c.CarFuel)),
		Jailed:     c.JailedDays > 0,
		HasHome:    c.HomeID > 0,
		Traits:     c.Traits,
		History:    append([]string(nil), c.History...),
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
		for i := 0; i < daysToRun; i++ {
			e.stepDayLocked()
		}
		e.lastSimAt = now
		e.dirty = true
	}

	// Advance citizen-driven A->B vehicles every 100ms frame while unpaused.
	e.stepTrafficLocked(daysToRun)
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
	doctors      int
	firefighters int
	teachers     int
	engineers    int
	executives   int
	police       int
	sick         int
}

func (e *Engine) stepDayLocked() {
	e.tick++
	e.day++
	if e.day > DaysPerYear {
		e.day = 1
		e.year++
	}
	season := seasonForDay(e.day)

	if e.tick%5 == 0 {
		e.world.RegenerateResources(season)
	}
	e.tickAnomaliesLocked()

	e.dayGDP = 0
	e.dayCrimes = 0
	e.dayBirths = 0
	e.dayDeaths = 0

	if len(e.citizens) == 0 {
		e.commitWindowsLocked()
		e.checkMilestonesLocked()
		return
	}

	e.checkEraAdvanceLocked()
	e.stepFiresLocked(season)
	e.assignHomelessCitizensLocked()

	demands := e.computeIslandDemandsLocked()
	e.stepFuelEconomyLocked(demands)
	if e.tick%45 == 0 {
		e.dispatchExpeditionsLocked(demands)
	}

	totalFoodStock := 0.0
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
		totalFoodStock += c.FoodStock
		st := getStaff(c.IslandID)
		if c.SickDays > 0 {
			st.sick++
		}
		switch c.Profession {
		case ProfBuilder:
			st.builders++
		case ProfDoctor:
			st.doctors++
		case ProfFirefighter:
			st.firefighters++
		case ProfTeacher:
			st.teachers++
		case ProfEngineer:
			st.engineers++
		case ProfExecutive:
			st.executives++
		case ProfGuard:
			st.police++
		}
	}

	foodPerCapita := totalFoodStock / float64(len(e.citizens))
	gini := e.computeGiniLocked()
	crimeRate := e.computeCrimeRateLocked()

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

	newHomeBeds := 6
	if e.era >= EraIndustrial {
		newHomeBeds = 10
	}

	projectNeed := func(d IslandDemand, p BuildProject) int {
		switch p {
		case ProjectCityHall:
			return d.CityHallNeed
		case ProjectPower:
			return d.PowerNeed
		case ProjectOilRig:
			return d.OilRigNeed
		case ProjectGasStation:
			return d.GasStationNeed
		case ProjectFireStation:
			return d.FireStationNeed
		case ProjectHospital:
			return d.HospitalNeed
		case ProjectSchool:
			return d.SchoolNeed
		case ProjectPolice:
			return d.PoliceNeed
		case ProjectDock:
			return d.DockNeed
		case ProjectFactory:
			return d.FactoryNeed
		case ProjectOffice:
			return d.OfficeNeed
		case ProjectMarket:
			return d.MarketNeed
		case ProjectPark:
			return d.ParkNeed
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
				reservedBeds[c.IslandID] += newHomeBeds
			} else {
				c.BuildProject = ProjectNone
			}
		case ProjectUpgrade:
			if d.UpgradeableHomes == 0 {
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
		ProjectPower,
		ProjectOilRig,
		ProjectGasStation,
		ProjectCityHall,
		ProjectFireStation,
		ProjectHospital,
		ProjectSchool,
		ProjectPolice,
		ProjectDock,
		ProjectFactory,
		ProjectOffice,
		ProjectMarket,
		ProjectPark,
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

	for _, c := range e.citizens {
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
			if c.JailedDays == 0 {
				c.ClearGoal()
				c.AddLog(e.year, "Released from jail")
			}
			continue
		}

		d := demands[c.IslandID]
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
			CrimeRate:          crimeRate,
			Era:                e.era,
			Year:               e.year,
			Demand:             d,
			DoctorCount:        st.doctors,
			FirefighterCount:   st.firefighters,
			TeacherCount:       st.teachers,
			EngineerCount:      st.engineers,
			ExecutiveCount:     st.executives,
			PoliceCount:        st.police,
		}

		if (c.AgeDays == 15*DaysPerYear) || (c.AgeYears() >= 15 && c.VehicleID == 0 && (e.tick+uint64(c.ID))%90 == 0) {
			prev := c.Profession
			c.ChooseProfession(e.rng, ctx)
			if prev != c.Profession {
				adjustStaffCount(st, prev, -1)
				adjustStaffCount(st, c.Profession, 1)
			}
		}

		hungerDrain := 9.5
		if season == "Winter" {
			hungerDrain = 11.0
		}
		c.Food = clamp(c.Food-hungerDrain, 0, 100)
		c.Energy = clamp(c.Energy-6.5, 0, 100)

		if c.Food < 75 {
			if c.FoodStock >= 1.0 {
				c.FoodStock -= 1.0
				c.Food = clamp(c.Food+24, 0, 100)
			} else if c.Wealth >= 2.0 {
				c.Wealth -= 2.0
				c.Food = clamp(c.Food+22, 0, 100)
				e.dayGDP += 2.0
			} else if c.Food < 26 && foodPerCapita > 11.0 && (d.CityHallCount > 0 || d.MarketCount > 0 || c.AgeYears() < 15) {
				c.Food = clamp(c.Food+18, 0, 100)
			}
		}

		e.shareFamilyFoodLocked(c)

		happyTarget := 46.0
		if c.HomeID > 0 {
			happyTarget += 18
			if b := e.buildingByID[c.HomeID]; b != nil {
				happyTarget += float64(b.Level-1) * 5
			}
		}
		if c.Food > 60 {
			happyTarget += 12
		} else if c.Food < 25 {
			happyTarget -= 22
		}
		if c.Wealth > 30 {
			happyTarget += 10
		}
		if c.SpouseID > 0 {
			happyTarget += 8
		}
		if d.ParkCount > 0 {
			happyTarget += math.Min(12, float64(d.ParkCount)*4.5)
		}
		if d.CityHallCount > 0 {
			happyTarget += 4
		}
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

		// Citizens currently driving a vehicle finish their road trip before switching actions.
		if c.VehicleID > 0 {
			if e.findVehicleByIDLocked(c.VehicleID) != nil {
				if e.updateHealthAndCheckDeathLocked(c, season, d) {
					deadIDs = append(deadIDs, c.ID)
				}
				continue
			}
			c.VehicleID = 0
		}

		canUpgradeOwn := false
		if b := e.buildingByID[c.HomeID]; b != nil && b.Kind == "hut" && b.IslandID == c.IslandID && b.Level < e.era+1 {
			canUpgradeOwn = true
		}
		hasHouseNeed := c.BuildProject == ProjectHouse || (d.HousingDeficit-reservedBeds[c.IslandID]) > 0
		nextCivic := nextUnreservedCivic(c.IslandID, d)
		hasCivicNeed := (c.BuildProject >= ProjectMarket && c.BuildProject != ProjectShrine) || nextCivic != ProjectNone
		hasUpgradeNeed := c.BuildProject == ProjectUpgrade || (d.UpgradeableHomes > 0 && (c.Profession == ProfBuilder || canUpgradeOwn))
		hasAnyBuildNeed := hasHouseNeed || hasCivicNeed || hasUpgradeNeed

		keepGoal := c.GoalDays > 0 && c.GoalAction != ActIdle
		if keepGoal {
			if c.OnBoat || c.ExpeditionID > 0 {
				c.GoalAction = ActSail
			} else if c.Food < 22 && c.GoalAction != ActForage && c.GoalAction != ActFarm {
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
			}
		}

		if keepGoal {
			c.Action = c.GoalAction
			c.GoalDays--
		} else {
			var modFn func(*ActionScores)
			if anomCtx != nil {
				modFn = func(scores *ActionScores) {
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
				c.GoalLabel = nextAct.String()
			}
			c.Action = nextAct
		}

		if c.Action == ActBuild {
			if c.BuildProject == ProjectNone {
				urgentHousing := d.HousingCap == 0 || (d.Homeless-reservedBeds[c.IslandID]) >= 6
				if urgentHousing && hasHouseNeed {
					c.BuildProject = ProjectHouse
					reservedBeds[c.IslandID] += newHomeBeds
				} else if nextCivic != ProjectNone {
					c.BuildProject = nextCivic
					incRes(c.IslandID, nextCivic)
				} else if hasHouseNeed && hasUpgradeNeed && d.ResidentialCount >= 8 && e.rng.Float64() < 0.55 {
					c.BuildProject = ProjectUpgrade
					reservedBeds[c.IslandID] += 4
				} else if hasHouseNeed {
					c.BuildProject = ProjectHouse
					reservedBeds[c.IslandID] += newHomeBeds
				} else if hasUpgradeNeed {
					c.BuildProject = ProjectUpgrade
				}
			}
		} else if c.Action != ActPreach && c.Action != ActRest {
			c.BuildProject = ProjectNone
		}

		e.executeActionLocked(c, season, d, resCount, incRes)
		if c.PendingBridge {
			e.handlePendingBridgeLocked(c)
		}

		if e.updateHealthAndCheckDeathLocked(c, season, d) {
			deadIDs = append(deadIDs, c.ID)
			continue
		}

		if baby := e.tryReproduceLocked(c); baby != nil {
			newborns = append(newborns, baby)
		}
	}

	if len(deadIDs) > 0 {
		deadSet := make(map[int]struct{}, len(deadIDs))
		for _, id := range deadIDs {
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

func (e *Engine) destroyBuildingLocked(b *Building, reason string) {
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
		if c.HomeID == b.ID {
			c.HomeID = 0
			c.Happiness = clamp(c.Happiness-20, 0, 100)
			c.AddLog(e.year, fmt.Sprintf("Lost home when %s %s", b.DisplayName(), reason))
		}
	}
	e.addChronicleLocked("society", fmt.Sprintf("A %s on Island #%d %s!", b.DisplayName(), b.IslandID, reason))
}

func (e *Engine) assignHomelessCitizensLocked() {
	for _, c := range e.citizens {
		if c.HomeID > 0 || c.OnBoat {
			continue
		}

		if c.SpouseID > 0 {
			if sp := e.citizenByID[c.SpouseID]; sp != nil && sp.HomeID > 0 && sp.IslandID == c.IslandID {
				if b := e.buildingByID[sp.HomeID]; b != nil && len(b.Occupants) < b.Capacity() {
					e.assignHomeLocked(c, b)
					continue
				}
			}
		}

		if c.MotherID > 0 {
			if m := e.citizenByID[c.MotherID]; m != nil && m.HomeID > 0 && m.IslandID == c.IslandID {
				if b := e.buildingByID[m.HomeID]; b != nil && len(b.Occupants) < b.Capacity() {
					e.assignHomeLocked(c, b)
					continue
				}
			}
		}
		if c.FatherID > 0 {
			if f := e.citizenByID[c.FatherID]; f != nil && f.HomeID > 0 && f.IslandID == c.IslandID {
				if b := e.buildingByID[f.HomeID]; b != nil && len(b.Occupants) < b.Capacity() {
					e.assignHomeLocked(c, b)
					continue
				}
			}
		}

		var best *Building
		bestFree := 0
		for _, b := range e.buildings {
			if b.Kind != "hut" || b.IslandID != c.IslandID {
				continue
			}
			free := b.Capacity() - len(b.Occupants)
			if free > bestFree {
				bestFree = free
				best = b
			}
		}
		if best != nil {
			e.assignHomeLocked(c, best)
		}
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

func (e *Engine) checkEraAdvanceLocked() {
	nextEra := e.era
	switch {
	case e.knowledge >= 5500:
		nextEra = EraModern
	case e.knowledge >= 1600:
		nextEra = EraIndustrial
	case e.knowledge >= 240:
		nextEra = EraAgrarian
	}
	if nextEra > e.era {
		e.era = nextEra
		e.upgradeRoadsLocked()
		switch e.era {
		case EraAgrarian:
			e.addChronicleLocked("era", "Agrarian Era reached — Coastal Docks, expeditions, paved streets, stone houses & markets unlocked!")
		case EraIndustrial:
			e.addChronicleLocked("era", "Industrial Era reached — Oil Pumpjacks, Gas Stations, Asphalt Avenues, Energy Towers & Business Centers unlocked!")
		case EraModern:
			e.addChronicleLocked("era", "Modern Era reached — Glass High-Rises & metropolitan growth unlocked!")
		}
		e.notifyAnomaliesLocked(WorldEvent{Kind: "era_advance", Detail: eraName(e.era)})
	}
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
		if kid := e.citizenByID[cid]; kid != nil && kid.IslandID == c.IslandID && kid.FoodStock < 4 {
			c.FoodStock -= 2
			kid.FoodStock += 2
		}
	}
}

func (e *Engine) findNearestBuildingLocked(x, y float64, islandID int, kind string) *Building {
	var best *Building
	bestDist := 1e9
	for _, b := range e.buildings {
		if b.IslandID != islandID || b.Kind != kind {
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

func (e *Engine) executeActionLocked(
	c *Citizen,
	season string,
	demand IslandDemand,
	resCount func(int, BuildProject) int,
	incRes func(int, BuildProject),
) {
	eduMult := 1.0 + (c.Education/100.0)*0.45
	powerMult := 0.35 + 0.65*demand.PowerRatio
	techBonus := (1.0 + float64(e.era)*0.35 + math.Min(0.6, e.knowledge/3500.0)) * eduMult
	rx, ry := int(math.Round(c.X)), int(math.Round(c.Y))

	switch c.Action {
	case ActRest:
		if b := e.buildingByID[c.HomeID]; b != nil && b.IslandID == c.IslandID {
			c.GoalLabel = "Resting at home"
			e.travelToLocked(c, float64(b.X), float64(b.Y), 0.78, "Home")
			if c.VehicleID == 0 && math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y)) < 1.5 {
				c.Energy = clamp(c.Energy+42+float64(b.Level)*3, 0, 100)
				if c.Food > 40 {
					c.Health = clamp(c.Health+2.5+float64(b.Level)*0.5, 0, 100)
				}
				return
			}
		} else {
			c.GoalLabel = "Catching breath"
		}
		c.Energy = clamp(c.Energy+22, 0, 100)

	case ActForage:
		var tx, ty int
		ok := false
		if c.GoalX >= 0 && c.GoalY >= 0 {
			t := e.world.At(int(c.GoalX), int(c.GoalY))
			if t != nil && t.IslandID == c.IslandID && t.Food >= 4 {
				tx, ty, ok = int(c.GoalX), int(c.GoalY), true
			}
		}
		if !ok {
			tx, ty, ok = e.findNearbyTile(rx, ry, 18, c.IslandID, func(t *world.Tile) bool {
				return t.Biome >= world.BiomeSand && t.Biome <= world.BiomeHills && t.Food >= 4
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
				take := math.Min(t.Food, (3.4+c.Traits.WorkEthic*1.5)*techBonus)
				t.Food -= take
				c.FoodStock += take
				earn := take * 0.55
				c.Wealth += earn
				e.dayGDP += take + earn
				c.Energy = clamp(c.Energy-4, 0, 100)
			}
		}

	case ActFarm:
		var tx, ty int
		ok := false
		if c.GoalX >= 0 && c.GoalY >= 0 {
			t := e.world.At(int(c.GoalX), int(c.GoalY))
			if t != nil && t.IslandID == c.IslandID && t.Biome == world.BiomePlains && t.Food >= 5 {
				tx, ty, ok = int(c.GoalX), int(c.GoalY), true
			}
		}
		if !ok {
			tx, ty, ok = e.findNearbyTile(rx, ry, 18, c.IslandID, func(t *world.Tile) bool {
				return t.Biome == world.BiomePlains && t.Food >= 5
			})
			if ok {
				c.GoalX, c.GoalY = float64(tx), float64(ty)
			}
		}
		if ok {
			c.GoalLabel = fmt.Sprintf("Farming plains (%d,%d)", tx, ty)
			e.travelToLocked(c, float64(tx), float64(ty), 0.74, "Farmland")
			if c.VehicleID == 0 && math.Hypot(c.X-float64(tx), c.Y-float64(ty)) < 1.5 {
				t := e.world.At(tx, ty)
				seasonMult := 1.0
				if season == "Winter" {
					seasonMult = 0.42
				}
				yield := (5.0 + c.Traits.WorkEthic*2.2) * techBonus * seasonMult
				t.Food = math.Max(2, t.Food-0.9)
				c.FoodStock += yield
				earn := yield * 0.75
				c.Wealth += earn
				e.dayGDP += yield*1.2 + earn
				c.Energy = clamp(c.Energy-5, 0, 100)
			}
		} else {
			c.ClearGoal()
			c.Action = ActForage
		}

	case ActBuild:
		e.executeBuildLocked(c, rx, ry, techBonus)

	case ActTrade:
		c.GoalLabel = "Trading goods"
		e.executeTradeLocked(c, techBonus)

	case ActStudy:
		gain := (0.42 + c.Traits.Curiosity*0.72) * (1.0 + float64(e.era)*0.25) * eduMult
		e.knowledge += gain
		c.Education = clamp(c.Education+0.25, 0, 100)
		stipend := 2.6 + float64(e.era)*1.2
		c.Wealth += stipend
		e.dayGDP += stipend * 1.6
		if c.FoodStock < 4 && e.rng.Float64() < 0.3 {
			c.FoodStock += 1.5
		}
		if hub := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "school"); hub != nil {
			c.GoalLabel = "Researching at School"
			e.travelToLocked(c, float64(hub.X), float64(hub.Y), 0.65, "School")
		} else if hall := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "city_hall"); hall != nil {
			c.GoalLabel = "Studying at City Hall"
			e.travelToLocked(c, float64(hall.X), float64(hall.Y), 0.65, "City Hall")
		} else {
			c.GoalLabel = "Conducting field research"
			e.wanderStepLocked(c)
		}

	case ActSteal:
		c.GoalLabel = "Looking for a mark"
		e.executeStealLocked(c)

	case ActPatrol:
		c.GoalLabel = "Patrolling the city"
		e.executePatrolLocked(c, demand)

	case ActPreach:
		c.GoalLabel = "Preaching at Shrine"
		e.executePreachLocked(c, rx, ry, demand, resCount, incRes)

	case ActSail:
		e.executeSailLocked(c, rx, ry)

	case ActHeal:
		c.GoalLabel = "On medical rounds"
		e.executeHealLocked(c, powerMult)

	case ActFightFire:
		c.GoalLabel = "Fire brigade duty"
		e.executeFightFireLocked(c)

	case ActTeach:
		c.GoalLabel = "Teaching at School"
		e.executeTeachLocked(c, eduMult)

	case ActAttendSchool:
		c.GoalLabel = "Attending School"
		e.executeAttendSchoolLocked(c)

	case ActWorkFactory:
		c.GoalLabel = "Working Factory shift"
		e.executeWorkFactoryLocked(c, techBonus, powerMult)

	case ActWorkPower:
		c.GoalLabel = "Operating Energy Tower"
		e.executeWorkPowerLocked(c, techBonus)

	case ActWorkOffice:
		c.GoalLabel = "Working at Business Center"
		e.executeWorkOfficeLocked(c, techBonus, powerMult)

	case ActWorkOil:
		c.GoalLabel = "Operating Oil Pumpjack"
		e.executeWorkOilLocked(c, techBonus, powerMult)

	case ActWorkGas:
		c.GoalLabel = "Running Gas Station"
		e.executeWorkGasLocked(c, techBonus, powerMult)

	case ActSocialize:
		e.socializeAndCourtLocked(c)

	default:
		e.wanderStepLocked(c)
	}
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

func (e *Engine) executeTeachLocked(c *Citizen, eduMult float64) {
	school := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "school")
	if school != nil {
		e.travelToLocked(c, float64(school.X), float64(school.Y), 0.72, "School")
		if c.VehicleID > 0 {
			return
		}
	}
	wage := 3.0 + float64(e.era)*0.9
	c.Wealth += wage
	e.dayGDP += wage * 1.4
	e.knowledge += (0.5 + c.Traits.Curiosity*0.5) * eduMult

	taught := 0
	for _, other := range e.citizens {
		if other.ID == c.ID || other.IslandID != c.IslandID || other.Education >= 98 {
			continue
		}
		if math.Hypot(c.X-other.X, c.Y-other.Y) < 7.0 {
			rate := 1.4
			if other.AgeYears() < 18 {
				rate = 2.6
			}
			other.Education = clamp(other.Education+rate, 0, 100)
			taught++
			if taught >= 8 {
				break
			}
		}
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
	}
}

func (e *Engine) executeWorkPowerLocked(c *Citizen, techBonus float64) {
	plant := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "power")
	if plant == nil {
		e.wanderStepLocked(c)
		return
	}
	e.travelToLocked(c, float64(plant.X), float64(plant.Y), 0.82, "Energy Tower")
	if c.VehicleID == 0 && math.Hypot(c.X-float64(plant.X), c.Y-float64(plant.Y)) < 2.5 {
		wage := (4.8 + c.Traits.WorkEthic*2.4) * techBonus
		c.Wealth += wage
		e.dayGDP += wage * 2.0
		e.knowledge += 0.12
		c.Energy = clamp(c.Energy-5, 0, 100)
	}
}

func (e *Engine) executeWorkOfficeLocked(c *Citizen, techBonus, powerMult float64) {
	off := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "office")
	if off == nil {
		e.wanderStepLocked(c)
		return
	}
	e.travelToLocked(c, float64(off.X), float64(off.Y), 0.8, "Business Center")
	if c.VehicleID == 0 && math.Hypot(c.X-float64(off.X), c.Y-float64(off.Y)) < 2.5 {
		output := (6.4 + c.Traits.Ambition*3.8) * techBonus * powerMult
		c.Wealth += output * 0.95
		e.dayGDP += output * 3.4
		c.Energy = clamp(c.Energy-4, 0, 100)
	}
}

func (e *Engine) executeTradeLocked(c *Citizen, techBonus float64) {
	markets := e.countBuildingsLocked("market", c.IslandID)
	marketMult := 1.0 + math.Min(1.2, float64(markets)*0.35)

	var rich, needy *Citizen
	for _, other := range e.citizens {
		if other.ID == c.ID || other.IslandID != c.IslandID || other.VehicleID > 0 {
			continue
		}
		if other.FoodStock > 20 && (rich == nil || other.FoodStock > rich.FoodStock) {
			rich = other
		}
		if other.FoodStock < 6 && (needy == nil || other.FoodStock < needy.FoodStock) {
			needy = other
		}
	}

	if rich != nil && needy != nil {
		e.travelToLocked(c, needy.X, needy.Y, 0.85, "Delivery to "+needy.FirstName)
		if c.VehicleID == 0 && math.Hypot(c.X-needy.X, c.Y-needy.Y) < 2.4 {
			rich.FoodStock -= 4.0
			rich.Wealth += 3.5 * marketMult
			needy.FoodStock += 3.2
			needy.Wealth = math.Max(0, needy.Wealth-2.5)
			profit := (2.6 + c.Traits.Ambition*2.4) * techBonus * marketMult
			c.Wealth += profit
			c.FoodStock += 0.8
			e.dayGDP += (8.0 + profit) * marketMult
		}
		return
	}

	if mkt := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "market"); mkt != nil {
		e.travelToLocked(c, float64(mkt.X), float64(mkt.Y), 0.75, "Market")
		if c.VehicleID == 0 && math.Hypot(c.X-float64(mkt.X), c.Y-float64(mkt.Y)) < 2.2 {
			profit := (3.5 + c.Traits.Ambition*3.0) * techBonus * marketMult
			c.Wealth += profit
			e.dayGDP += profit * 2.2
		}
		return
	}
	e.wanderStepLocked(c)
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
		if other.ID == c.ID || other.IslandID != c.IslandID || other.JailedDays > 0 || other.VehicleID > 0 {
			continue
		}
		if other.Profession != ProfCriminal && other.Action != ActSteal {
			continue
		}
		d := math.Hypot(c.X-other.X, c.Y-other.Y)
		if d < bestDist {
			bestDist = d
			suspect = other
		}
	}

	if suspect == nil {
		if st := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "police"); st != nil && math.Hypot(c.X-float64(st.X), c.Y-float64(st.Y)) > 9 {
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

func (e *Engine) executeAttendSchoolLocked(c *Citizen) {
	school := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "school")
	if school == nil {
		e.wanderStepLocked(c)
		return
	}
	moveToward(e.world, c, float64(school.X), float64(school.Y), 0.7)
	if math.Hypot(c.X-float64(school.X), c.Y-float64(school.Y)) < 2.5 {
		c.Education = clamp(c.Education+1.6, 0, 100)
		e.knowledge += 0.08
		c.Energy = clamp(c.Energy-2, 0, 100)
	}
}

func (e *Engine) executeBuildLocked(c *Citizen, rx, ry int, techBonus float64) {
	switch c.BuildProject {
	case ProjectUpgrade:
		maxLvl := e.era + 1
		var target *Building
		if b := e.buildingByID[c.HomeID]; b != nil && b.Kind == "hut" && b.IslandID == c.IslandID && b.Level < maxLvl {
			target = b
		} else {
			for _, b := range e.buildings {
				if b.Kind == "hut" && b.IslandID == c.IslandID && b.Level < maxLvl {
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

		moveToward(e.world, c, float64(target.X), float64(target.Y), 0.78)
		if math.Hypot(c.X-float64(target.X), c.Y-float64(target.Y)) < 1.4 {
			c.StoneStock -= stoneNeeded
			if c.Wealth >= wealthNeeded*0.5 {
				c.Wealth -= wealthNeeded * 0.5
			}
			target.Level++
			c.BuildProject = ProjectNone
			c.ClearGoal()
			e.dayGDP += 40 * float64(target.Level)
			c.Wealth += 10 * float64(target.Level)
			c.AddLog(e.year, fmt.Sprintf("Upgraded building to %s", target.DisplayName()))
			if target.Level == 4 {
				if _, done := e.milestones["first_tower"]; !done {
					e.milestones["first_tower"] = e.year
					e.addChronicleLocked("economy", fmt.Sprintf("%s raised the first Modern High-Rise Tower!", c.FullName()))
				}
			}
			e.fillNewHomeLocked(target, nil)
		}

	case ProjectHouse:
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
		moveToward(e.world, c, float64(bx), float64(by), 0.78)
		if math.Hypot(c.X-float64(bx), c.Y-float64(by)) < 1.3 {
			c.WoodStock -= HutWoodCost
			startLvl := 1
			if e.era >= EraIndustrial {
				startLvl = 2
			}
			hut := e.createBuildingLocked("hut", startLvl, bx, by, c.IslandID)
			c.BuildProject = ProjectNone
			c.ClearGoal()
			c.Wealth += 12
			e.dayGDP += 35
			c.AddLog(e.year, fmt.Sprintf("Built a residence at (%d,%d)", bx, by))
			if _, done := e.milestones["first_hut"]; !done {
				e.milestones["first_hut"] = e.year
				e.addChronicleLocked("society", fmt.Sprintf("%s built the first shelter on the island.", c.FullName()))
			}
			e.fillNewHomeLocked(hut, c)
		}

	case ProjectCityHall, ProjectSchool, ProjectHospital, ProjectPolice, ProjectFireStation,
		ProjectFactory, ProjectPower, ProjectOffice, ProjectPark, ProjectMarket, ProjectDock,
		ProjectOilRig, ProjectGasStation:
		kind, cat, woodCost, gdpVal := civicProjectSpec(c.BuildProject)
		c.GoalLabel = "Constructing " + (&Building{Kind: kind}).DisplayName()
		if !e.ensureWoodLocked(c, rx, ry, woodCost, techBonus) {
			c.GoalLabel = "Gathering timber for " + (&Building{Kind: kind}).DisplayName()
			return
		}
		bx, by, ok := e.findBuildSiteLocked(rx, ry, c.IslandID, kind)
		if !ok {
			c.BuildProject = ProjectNone
			c.ClearGoal()
			return
		}
		moveToward(e.world, c, float64(bx), float64(by), 0.8)
		if math.Hypot(c.X-float64(bx), c.Y-float64(by)) < 1.4 {
			c.WoodStock -= woodCost
			b := e.createBuildingLocked(kind, 1, bx, by, c.IslandID)
			c.BuildProject = ProjectNone
			c.ClearGoal()
			c.Wealth += 24
			e.dayGDP += gdpVal
			c.AddLog(e.year, fmt.Sprintf("Constructed a %s", b.DisplayName()))
			e.addChronicleLocked(cat, fmt.Sprintf("%s built a %s on Island #%d.", c.FullName(), b.DisplayName(), c.IslandID))
		}

	default:
		e.wanderStepLocked(c)
	}
}

func civicProjectSpec(p BuildProject) (kind, chronCat string, woodCost, gdpVal float64) {
	switch p {
	case ProjectCityHall:
		return "city_hall", "society", 24, 90
	case ProjectSchool:
		return "school", "society", 20, 75
	case ProjectHospital:
		return "hospital", "society", 22, 85
	case ProjectPolice:
		return "police", "society", 20, 70
	case ProjectFireStation:
		return "fire_station", "society", 20, 70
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
	case ProjectOffice:
		return "office", "economy", 26, 140
	case ProjectPark:
		return "park", "society", 12, 45
	default:
		return "market", "economy", 18, 60
	}
}

func (e *Engine) ensureWoodLocked(c *Citizen, rx, ry int, needed, techBonus float64) bool {
	if c.WoodStock >= needed {
		return true
	}
	tx, ty, ok := e.findNearbyTile(rx, ry, 24, c.IslandID, func(t *world.Tile) bool {
		return t.Biome >= world.BiomePlains && t.Biome <= world.BiomeHills && t.Wood >= 4
	})
	if ok {
		moveToward(e.world, c, float64(tx), float64(ty), 0.78)
		if math.Hypot(c.X-float64(tx), c.Y-float64(ty)) < 1.3 {
			t := e.world.At(tx, ty)
			chop := math.Min(t.Wood, (3.8+c.Traits.WorkEthic*2.0)*techBonus)
			t.Wood -= chop
			c.WoodStock += chop
			e.dayGDP += chop * 1.1
			c.Energy = clamp(c.Energy-5, 0, 100)
		}
	}
	return false
}

func (e *Engine) gatherStoneLocked(c *Citizen, rx, ry int, techBonus float64) bool {
	tx, ty, ok := e.findNearbyTile(rx, ry, 55, c.IslandID, func(t *world.Tile) bool {
		return (t.Biome == world.BiomeHills || t.Biome == world.BiomeMountain) && t.Stone >= 3
	})
	if !ok {
		return false
	}
	moveToward(e.world, c, float64(tx), float64(ty), 0.78)
	if math.Hypot(c.X-float64(tx), c.Y-float64(ty)) < 1.4 {
		t := e.world.At(tx, ty)
		mine := math.Min(t.Stone, (3.0+c.Traits.WorkEthic*2.0)*techBonus)
		t.Stone -= mine
		c.StoneStock += mine
		e.dayGDP += mine * 1.4
		c.Energy = clamp(c.Energy-6, 0, 100)
	}
	return true
}

func (e *Engine) executeStealLocked(c *Citizen) {
	var target *Citizen
	bestScore := -1e9
	for _, other := range e.citizens {
		if other.ID == c.ID || other.IslandID != c.IslandID || other.Profession == ProfGuard || other.JailedDays > 0 {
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

	moveToward(e.world, c, target.X, target.Y, 0.85)
	if math.Hypot(c.X-target.X, c.Y-target.Y) < 1.5 {
		loot := math.Min(target.Wealth, 6+e.rng.Float64()*10)
		foodLoot := math.Min(target.FoodStock, 3)
		target.Wealth -= loot
		target.FoodStock -= foodLoot
		target.Happiness = clamp(target.Happiness-16, 0, 100)
		c.Wealth += loot
		c.FoodStock += foodLoot
		e.dayCrimes++
		e.notifyAnomaliesLocked(WorldEvent{Kind: "crime", CitizenID: c.ID, IslandID: c.IslandID})
		c.Traits.Morality = clamp(c.Traits.Morality-0.015, 0.02, 0.98)
		c.AddLog(e.year, fmt.Sprintf("Stole %.0f coins from %s", loot, target.FirstName))
		target.AddLog(e.year, fmt.Sprintf("Robbed by %s", c.FirstName))
	}
}

func (e *Engine) executePreachLocked(
	c *Citizen,
	rx, ry int,
	demand IslandDemand,
	resCount func(int, BuildProject) int,
	incRes func(int, BuildProject),
) {
	wantsShrine := c.BuildProject == ProjectShrine || (demand.ShrineNeed-resCount(c.IslandID, ProjectShrine)) > 0
	if wantsShrine {
		if c.BuildProject != ProjectShrine {
			c.BuildProject = ProjectShrine
			incRes(c.IslandID, ProjectShrine)
		}
		if !e.ensureWoodLocked(c, rx, ry, 14, 1.0) {
			return
		}
		bx, by, ok := e.findBuildSiteLocked(rx, ry, c.IslandID, "shrine")
		if ok {
			moveToward(e.world, c, float64(bx), float64(by), 0.72)
			if math.Hypot(c.X-float64(bx), c.Y-float64(by)) < 1.3 {
				c.WoodStock -= 14
				e.createBuildingLocked("shrine", 1, bx, by, c.IslandID)
				c.BuildProject = ProjectNone
				e.dayGDP += 40
				c.AddLog(e.year, "Founded a Shrine")
				e.addChronicleLocked("faith", fmt.Sprintf("%s erected a Shrine on Island #%d.", c.FullName(), c.IslandID))
				return
			}
			return
		}
	}

	for _, b := range e.buildings {
		if b.Kind == "shrine" && b.IslandID == c.IslandID {
			moveToward(e.world, c, float64(b.X), float64(b.Y), 0.65)
			break
		}
	}

	converted := 0
	for _, other := range e.citizens {
		if other.ID == c.ID || other.IslandID != c.IslandID {
			continue
		}
		if math.Hypot(c.X-other.X, c.Y-other.Y) < 6.0 {
			other.Traits.Faith = clamp(other.Traits.Faith+0.006, 0.03, 0.98)
			other.Happiness = clamp(other.Happiness+2.5, 0, 100)
			if other.Wealth > 4 && e.rng.Float64() < 0.15 {
				other.Wealth -= 1.0
				c.Wealth += 1.0
				e.dayGDP += 1.0
			}
			converted++
			if converted >= 6 {
				break
			}
		}
	}
}

func (e *Engine) executeSailLocked(c *Citizen, rx, ry int) {
	if !c.OnBoat {
		// Dock-organized expeditions are already outfitted; solo explorers gather wood first.
		if c.ExpeditionID == 0 && c.WoodStock < BoatWoodCost && c.Wealth < 18 {
			c.GoalLabel = "Gathering timber for boat"
			e.ensureWoodLocked(c, rx, ry, BoatWoodCost, 1.0)
			return
		}

		// Embark from the island's Coastal Dock when available, otherwise nearest coastline.
		var cx, cy int
		ok := false
		if dock := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "dock"); dock != nil {
			cx, cy, ok = dock.X, dock.Y, true
			c.GoalLabel = "Boarding vessel at Coastal Dock"
		} else {
			cx, cy, ok = e.world.FindCoastNear(rx, ry, c.IslandID)
			c.GoalLabel = "Heading to shore to set sail"
		}
		if !ok {
			c.ExpeditionID = 0
			c.ClearGoal()
			return
		}

		moveToward(e.world, c, float64(cx), float64(cy), 0.9)
		if math.Hypot(c.X-float64(cx), c.Y-float64(cy)) < 1.8 {
			if !c.HasTarget {
				tx, ty, hasTarget := e.world.FindExploreTarget(e.rng, c.IslandID)
				if !hasTarget {
					c.ExpeditionID = 0
					c.ClearGoal()
					return
				}
				c.HasTarget = true
				c.TargetX = float64(tx)
				c.TargetY = float64(ty)
			}
			if c.ExpeditionID == 0 {
				if c.WoodStock >= BoatWoodCost {
					c.WoodStock -= BoatWoodCost
				} else {
					c.Wealth -= 18
				}
			}
			if wx, wy, waterOK := e.world.FindAdjacentWater(cx, cy); waterOK {
				c.X = float64(wx)
				c.Y = float64(wy)
			}
			c.OnBoat = true
			c.RiverBoat = false
			if c.FoodStock < 20 {
				c.FoodStock = 20
			}
			e.dayGDP += 25
			c.GoalLabel = "Sailing across open sea"
			c.AddLog(e.year, "Set sail into uncharted waters")
		}
		return
	}

	if !c.HasTarget {
		tx, ty, ok := e.world.FindExploreTarget(e.rng, c.IslandID)
		if !ok {
			c.OnBoat = false
			c.ExpeditionID = 0
			c.ClearGoal()
			return
		}
		c.HasTarget = true
		c.TargetX = float64(tx)
		c.TargetY = float64(ty)
	}

	c.GoalLabel = fmt.Sprintf("Sailing toward (%d,%d)", int(c.TargetX), int(c.TargetY))
	speed := 1.55 + float64(e.era)*0.3
	moveBoatToward(e.world, c, c.TargetX, c.TargetY, speed)

	nx, ny := int(math.Round(c.X)), int(math.Round(c.Y))
	if newly := e.world.RevealAround(nx, ny, 7); len(newly) > 0 {
		e.pendingRevealed = append(e.pendingRevealed, newly...)
		e.knowledge += float64(len(newly)) * 0.45
	}

	// If any sailor spots a foreign island, steer straight to its shore—and signal expedition mates!
	for dy := -6; dy <= 6; dy++ {
		for dx := -6; dx <= 6; dx++ {
			t := e.world.At(nx+dx, ny+dy)
			if t != nil && t.IslandID > 0 && t.IslandID != c.IslandID && e.world.IsBuildable(t.X, t.Y) {
				c.TargetX = float64(t.X)
				c.TargetY = float64(t.Y)
				if c.ExpeditionID > 0 {
					for _, mate := range e.citizens {
						if mate.ExpeditionID == c.ExpeditionID && mate.IslandID == c.IslandID {
							mate.TargetX = float64(t.X)
							mate.TargetY = float64(t.Y)
							mate.HasTarget = true
						}
					}
				}
				break
			}
		}
	}

	if curr := e.world.At(nx, ny); curr != nil && curr.IslandID > 0 && curr.IslandID != c.IslandID && e.world.IsBuildable(nx, ny) {
		e.vacateHomeLocked(c)
		c.OnBoat = false
		c.RiverBoat = false
		c.HasTarget = false
		c.ExpeditionID = 0
		c.ClearGoal()
		c.IslandID = curr.IslandID
		c.WoodStock += 24
		c.FoodStock += 20
		c.Wealth += 24
		e.dayGDP += 55
		c.AddLog(e.year, fmt.Sprintf("Settled on Outer Island #%d", curr.IslandID))
		if !e.discoveredIslands[curr.IslandID] {
			e.discoveredIslands[curr.IslandID] = true
			e.seedStarterRoadsLocked(nx, ny, curr.IslandID)
			e.addChronicleLocked("colony", fmt.Sprintf("%s's expedition discovered & colonized Outer Island #%d!", c.FullName(), curr.IslandID))
			e.notifyAnomaliesLocked(WorldEvent{Kind: "colony_founded", CitizenID: c.ID, IslandID: curr.IslandID})
		}
		return
	}

	if math.Hypot(c.X-c.TargetX, c.Y-c.TargetY) < 1.8 {
		c.HasTarget = false
	}
}

func (e *Engine) socializeAndCourtLocked(c *Citizen) {
	wantPartner := c.SpouseID == 0 && c.AgeYears() >= 18 && c.AgeYears() <= 50
	var target *Citizen
	bestDist := 26.0

	for _, other := range e.citizens {
		if other.ID == c.ID || other.IslandID != c.IslandID || other.OnBoat || other.JailedDays > 0 {
			continue
		}
		d := math.Hypot(c.X-other.X, c.Y-other.Y)
		if d > bestDist {
			continue
		}
		isMatch := wantPartner && other.SpouseID == 0 &&
			c.Sex != other.Sex &&
			other.AgeYears() >= 18 && other.AgeYears() <= 50 &&
			!areCloseKin(c, other)

		if isMatch {
			target = other
			bestDist = d * 0.35
		} else if target == nil && d < 14.0 {
			target = other
			bestDist = d
		}
	}

	if target == nil {
		// Head to a town social hub (Park, Market, or City Hall) so citizens mingle purposefully.
		for _, kind := range []string{"park", "market", "city_hall"} {
			if hub := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, kind); hub != nil {
				c.GoalLabel = "Socializing at " + hub.DisplayName()
				moveToward(e.world, c, float64(hub.X), float64(hub.Y), 0.7)
				if math.Hypot(c.X-float64(hub.X), c.Y-float64(hub.Y)) < 2.2 {
					c.Happiness = clamp(c.Happiness+1.5, 0, 100)
				}
				return
			}
		}
		e.wanderStepLocked(c)
		return
	}

	if wantPartner && target.SpouseID == 0 && c.Sex != target.Sex && !areCloseKin(c, target) {
		c.GoalLabel = "Courting " + target.FirstName
	} else {
		c.GoalLabel = "Chatting with " + target.FirstName
	}

	moveToward(e.world, c, target.X, target.Y, 0.72)
	if math.Hypot(c.X-target.X, c.Y-target.Y) < 2.0 {
		c.Happiness = clamp(c.Happiness+1.2, 0, 100)
		if wantPartner && target.SpouseID == 0 &&
			c.Sex != target.Sex &&
			target.AgeYears() >= 18 && target.AgeYears() <= 50 &&
			!areCloseKin(c, target) {

			compat := 1.0 - math.Abs(c.Traits.Morality-target.Traits.Morality)*0.4 -
				math.Abs(c.Traits.Faith-target.Traits.Faith)*0.25
			chance := 0.24 * compat * (0.55 + (c.Traits.Social+target.Traits.Social)*0.45)
			if e.rng.Float64() < chance {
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

func (e *Engine) tryReproduceLocked(mother *Citizen) *Citizen {
	if mother.Sex != "F" || mother.SpouseID == 0 || mother.BirthCooldown > 0 || mother.OnBoat {
		return nil
	}
	age := mother.AgeYears()
	if age < 18 || age > 44 || len(mother.ChildrenIDs) >= 5 || len(e.citizens) >= MaxSoftPopHint {
		return nil
	}
	if mother.HomeID == 0 || mother.Food < 50 || mother.Health < 55 {
		return nil
	}
	father := e.citizenByID[mother.SpouseID]
	if father == nil || father.IslandID != mother.IslandID {
		return nil
	}

	chance := 0.0038 * (0.65 + mother.Traits.Social*0.7)
	// Slight boost for small pioneer colonies so newly settled outer islands take root.
	if mother.IslandID > 1 {
		chance *= 1.45
	}
	if e.rng.Float64() > chance {
		return nil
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
		X:          mother.X,
		Y:          mother.Y,
		IslandID:   mother.IslandID,
		Traits:     inheritTraits(e.rng, mother.Traits, father.Traits),
		Profession: ProfChild,
		Action:     ActRest,
		Food:       90,
		Energy:     95,
		Health:     95,
		Happiness:  80,
		Education:  5,
		Wealth:     4,
		FoodStock:  8,
		MotherID:   mother.ID,
		FatherID:   father.ID,
	}
	baby.AddLog(e.year, fmt.Sprintf("Born to %s & %s", mother.FirstName, father.FirstName))

	if hut := e.buildingByID[mother.HomeID]; hut != nil && len(hut.Occupants) < hut.Capacity() {
		e.assignHomeLocked(baby, hut)
	}

	mother.ChildrenIDs = append(mother.ChildrenIDs, baby.ID)
	father.ChildrenIDs = append(father.ChildrenIDs, baby.ID)
	mother.BirthCooldown = 480
	mother.AddLog(e.year, fmt.Sprintf("Gave birth to %s", baby.FirstName))
	father.AddLog(e.year, fmt.Sprintf("Welcomed child %s", baby.FirstName))
	return baby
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
		ID:       e.nextBuildingID,
		Kind:     kind,
		Level:    level,
		X:        x,
		Y:        y,
		IslandID: islandID,
	}
	e.nextBuildingID++
	e.buildings = append(e.buildings, b)
	e.buildingByID[b.ID] = b
	e.buildingByTile[y*e.world.Width+x] = b
	e.connectBuildingToRoadsLocked(b)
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
	c.HomeID = hut.ID
	hut.Occupants = append(hut.Occupants, c.ID)
}

func (e *Engine) findBuildSiteLocked(cx, cy, islandID int, kind string) (int, int, bool) {
	bestX, bestY := 0, 0
	bestScore := -1e9
	found := false

	anchorX, anchorY := cx, cy
	if islandID == 1 {
		anchorX, anchorY = e.spawnX, e.spawnY
	}

	// Oil Pumpjacks must be erected directly on rich subterranean oil deposits.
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
				if _, taken := e.buildingByTile[idx]; taken {
					continue
				}
				if _, hasRoad := e.roadByTile[idx]; hasRoad {
					continue
				}
				// Space out rigs across different wells.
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
				score := t.Oil*0.3 - distAnchor*1.2
				if score > bestScore {
					bestScore = score
					bestX, bestY = x, y
					found = true
				}
			}
		}
		return bestX, bestY, found
	}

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
				if _, taken := e.buildingByTile[idx]; taken {
					continue
				}
				if _, hasRoad := e.roadByTile[idx]; hasRoad {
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
				score := 100.0 - distAnchor*1.5
				if e.hasAdjacentRoadLocked(x, y) {
					score += 14.0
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

	idealRadius := 6.0
	switch kind {
	case "city_hall", "park", "market":
		idealRadius = 3.0
	case "office":
		idealRadius = 5.0
	case "school", "hospital", "police", "fire_station", "shrine", "gas_station":
		idealRadius = 8.0
	case "factory", "power":
		idealRadius = 17.0
	}

	for dy := -26; dy <= 26; dy++ {
		for dx := -26; dx <= 26; dx++ {
			x, y := anchorX+dx, anchorY+dy
			if isRoadCorridor(x, y) {
				continue
			}
			t := e.world.At(x, y)
			if t == nil || t.IslandID != islandID || !e.world.IsBuildable(x, y) {
				continue
			}
			idx := y*e.world.Width + x
			if _, taken := e.buildingByTile[idx]; taken {
				continue
			}
			if _, hasRoad := e.roadByTile[idx]; hasRoad {
				continue
			}

			adjRoad := e.hasAdjacentRoadLocked(x, y)
			// Gas Stations should sit right on an existing avenue for passing traffic.
			if kind == "gas_station" && !adjRoad {
				continue
			}

			adjCount := 0
			industrialPenalty := 0.0
			for _, off := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+off[0], y+off[1]
				if nx >= 0 && ny >= 0 && nx < e.world.Width && ny < e.world.Height {
					if nb, occ := e.buildingByTile[ny*e.world.Width+nx]; occ {
						adjCount++
						if kind == "hut" && (nb.Kind == "factory" || nb.Kind == "power" || nb.Kind == "oil_rig") {
							industrialPenalty += 24.0
						}
					}
				}
			}

			distAnchor := math.Hypot(float64(x-anchorX), float64(y-anchorY))
			distPref := math.Abs(distAnchor - idealRadius)
			distCitizen := math.Hypot(float64(x-cx), float64(y-cy))

			score := 72.0 - distPref*2.1 - distCitizen*0.2 - float64(adjCount)*5.5 - industrialPenalty
			if adjRoad {
				score += 18.0
			}
			if (kind == "factory" || kind == "power") && y < anchorY-4 {
				score += 10.0
			}
			if t.Biome == world.BiomePlains {
				score += 7.0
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

func goalDurationFor(act Action, rng *rand.Rand) int {
	switch act {
	case ActBuild:
		return 8 + rng.Intn(4)
	case ActSail:
		return 60
	case ActFarm, ActForage, ActWorkFactory, ActWorkPower, ActWorkOffice, ActWorkOil, ActWorkGas, ActTeach, ActStudy, ActPatrol:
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

// dispatchExpeditionsLocked organizes multi-settler colonization crews from Coastal Docks
// so outer islands receive couples/teams who can build thriving colonies instead of dying alone.
func (e *Engine) dispatchExpeditionsLocked(demands map[int]IslandDemand) {
	if e.era < EraAgrarian {
		return
	}
	if e.nextExpeditionID == 0 {
		e.nextExpeditionID = 1
	}

	for isl, d := range demands {
		if d.DockCount == 0 || d.Population < 26 {
			continue
		}

		// Only one active expedition crew launching per island at a time.
		activeCrew := 0
		for _, c := range e.citizens {
			if c.IslandID == isl && (c.ExpeditionID > 0 || c.OnBoat) {
				activeCrew++
			}
		}
		if activeCrew > 0 {
			continue
		}

		// Target an uncharted tile or an underpopulated outer island (< 12 pop).
		tx, ty, ok := e.world.FindExploreTarget(e.rng, isl)
		if !ok {
			continue
		}
		if t := e.world.At(tx, ty); t != nil && t.Discovered && t.IslandID > 0 && demands[t.IslandID].Population >= 16 {
			continue
		}

		// Recruit a balanced crew of 2 to 4 healthy adult pioneers.
		var crew []*Citizen
		isEligible := func(c *Citizen) bool {
			if c.IslandID != isl || c.AgeYears() < 18 || c.AgeYears() > 40 {
				return false
			}
			if c.JailedDays > 0 || c.SickDays > 0 || c.OnBoat || c.ExpeditionID > 0 {
				return false
			}
			if c.Profession == ProfDoctor || c.Profession == ProfFirefighter {
				return false
			}
			return true
		}

		// 1. Prefer recruiting a willing young married couple first (instant colony family).
		for _, c := range e.citizens {
			if !isEligible(c) || c.SpouseID == 0 || len(c.ChildrenIDs) > 0 {
				continue
			}
			sp := e.citizenByID[c.SpouseID]
			if sp != nil && isEligible(sp) && (c.Traits.Curiosity+sp.Traits.Curiosity) >= 0.85 {
				crew = append(crew, c, sp)
				break
			}
		}

		// 2. Otherwise recruit 1 male + 1 female curious single.
		if len(crew) == 0 {
			var mCand, fCand *Citizen
			for _, c := range e.citizens {
				if !isEligible(c) || c.SpouseID != 0 {
					continue
				}
				if c.Sex == "M" && (mCand == nil || c.Traits.Curiosity+c.Traits.RiskTolerance > mCand.Traits.Curiosity+mCand.Traits.RiskTolerance) {
					mCand = c
				}
				if c.Sex == "F" && (fCand == nil || c.Traits.Curiosity+c.Traits.RiskTolerance > fCand.Traits.Curiosity+fCand.Traits.RiskTolerance) {
					fCand = c
				}
			}
			if mCand != nil && fCand != nil {
				crew = append(crew, mCand, fCand)
			}
		}

		if len(crew) < 2 {
			continue
		}

		// 3. Add up to 2 extra volunteers (explorers/builders) if island population >= 42.
		if d.Population >= 42 {
			inCrew := map[int]bool{crew[0].ID: true, crew[1].ID: true}
			for _, c := range e.citizens {
				if len(crew) >= 4 {
					break
				}
				if inCrew[c.ID] || !isEligible(c) || c.SpouseID != 0 {
					continue
				}
				if c.Profession == ProfExplorer || c.Profession == ProfBuilder || c.Traits.Curiosity > 0.62 {
					crew = append(crew, c)
					inCrew[c.ID] = true
				}
			}
		}

		expID := e.nextExpeditionID
		e.nextExpeditionID++

		for _, member := range crew {
			member.ExpeditionID = expID
			member.HasTarget = true
			member.TargetX = float64(tx)
			member.TargetY = float64(ty)
			member.BuildProject = ProjectNone
			member.GoalAction = ActSail
			member.GoalDays = 140
			member.GoalLabel = "Joining expedition at Coastal Dock"
			member.FoodStock += 14
			member.WoodStock += 10
			member.AddLog(e.year, "Volunteered for a colonization expedition")
		}

		e.addChronicleLocked("colony", fmt.Sprintf("An expedition of %d settlers launched from Island #%d's Coastal Dock!", len(crew), isl))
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

func (e *Engine) handleDeathCleanupLocked(id int) {
	c := e.citizenByID[id]
	if c == nil {
		return
	}
	e.detachVehicleLocked(c)
	e.totalDeaths++
	e.dayDeaths++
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

func (e *Engine) wanderStepLocked(c *Citizen) {
	if c.GoalX < 0 || c.GoalY < 0 {
		var spots []*Building
		for _, b := range e.buildings {
			if b.IslandID != c.IslandID {
				continue
			}
			if b.Kind == "park" || b.Kind == "market" || b.Kind == "city_hall" || b.Kind == "shrine" || b.Kind == "dock" {
				spots = append(spots, b)
			}
		}
		if len(spots) > 0 {
			pick := spots[e.rng.Intn(len(spots))]
			c.GoalX = float64(pick.X)
			c.GoalY = float64(pick.Y)
			c.GoalLabel = pick.DisplayName()
		} else if home := e.buildingByID[c.HomeID]; home != nil && home.IslandID == c.IslandID {
			c.GoalX = float64(home.X)
			c.GoalY = float64(home.Y)
			c.GoalLabel = "Home"
		} else {
			c.GoalX = float64(e.spawnX)
			c.GoalY = float64(e.spawnY)
			c.GoalLabel = "Valley Center"
		}
	}

	if math.Hypot(c.X-c.GoalX, c.Y-c.GoalY) > 1.6 {
		e.travelToLocked(c, c.GoalX, c.GoalY, 0.62, c.GoalLabel)
	} else {
		c.Energy = clamp(c.Energy+4, 0, 100)
		c.Happiness = clamp(c.Happiness+0.6, 0, 100)
	}
}

func (e *Engine) tickStateLocked(revealed []int) TickMessage {
	renders := make([]CitizenRender, len(e.citizens))
	for i, c := range e.citizens {
		var boatKind uint8
		if c.OnBoat {
			boatKind = 1
		} else if c.RiverBoat {
			boatKind = 2
		}
		renders[i] = CitizenRender{
			ID:        c.ID,
			X:         math.Round(c.X*100) / 100,
			Y:         math.Round(c.Y*100) / 100,
			Prof:      c.Profession,
			Action:    c.Action,
			Child:     c.AgeYears() < 15,
			Sick:      c.SickDays > 0,
			Boat:      boatKind,
			Jailed:    c.JailedDays > 0,
			InVehicle: c.VehicleID > 0,
		}
	}

	return TickMessage{
		Type:      "tick",
		Tick:      e.tick,
		Year:      e.year,
		Day:       e.day,
		Season:    seasonForDay(e.day),
		Speed:     e.speed,
		Totals:    e.world.Totals(),
		Stats:     e.computePopStatsLocked(),
		Buildings: e.buildings,
		Citizens:  renders,
		Vehicles:  e.vehicleRendersLocked(),
		Revealed:  revealed,
		Events:    append([]string(nil), e.recentEvents...),
		Anomalies: e.anomalyStatusesLocked(),
	}
}

func (e *Engine) stepFuelEconomyLocked(demands map[int]IslandDemand) {
	if e.era < EraIndustrial {
		return
	}

	for _, b := range e.buildings {
		if b.Kind != "oil_rig" || b.OnFire {
			continue
		}
		t := e.world.At(b.X, b.Y)
		if t == nil || t.Oil <= 0 {
			continue
		}
		pumped := math.Min(t.Oil, 1.4)
		t.Oil -= pumped
		e.crudeByIsland[b.IslandID] = math.Min(500, e.crudeByIsland[b.IslandID]+pumped)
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
		take := math.Min(crude, 1.8)
		e.crudeByIsland[b.IslandID] -= take
		e.fuelByIsland[b.IslandID] = math.Min(400, e.fuelByIsland[b.IslandID]+take*1.15)
		e.dayGDP += take * 2.2
	}
}

func (e *Engine) executeWorkOilLocked(c *Citizen, techBonus, powerMult float64) {
	rig := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "oil_rig")
	if rig == nil {
		e.wanderStepLocked(c)
		return
	}
	e.travelToLocked(c, float64(rig.X), float64(rig.Y), 0.82, "Oil Pumpjack")
	if c.VehicleID == 0 && math.Hypot(c.X-float64(rig.X), c.Y-float64(rig.Y)) < 2.5 {
		t := e.world.At(rig.X, rig.Y)
		if t != nil && t.Oil > 0 {
			pumped := math.Min(t.Oil, (3.2+c.Traits.WorkEthic*2.4)*techBonus*powerMult)
			t.Oil -= pumped
			e.crudeByIsland[c.IslandID] = math.Min(500, e.crudeByIsland[c.IslandID]+pumped)
			wage := pumped * 1.4
			c.Wealth += wage
			e.dayGDP += pumped * 3.2
			c.Energy = clamp(c.Energy-6, 0, 100)
		}
	}
}

func (e *Engine) executeWorkGasLocked(c *Citizen, techBonus, powerMult float64) {
	st := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "gas_station")
	if st == nil {
		e.wanderStepLocked(c)
		return
	}
	e.travelToLocked(c, float64(st.X), float64(st.Y), 0.8, "Gas Station")
	if c.VehicleID == 0 && math.Hypot(c.X-float64(st.X), c.Y-float64(st.Y)) < 2.5 {
		crude := e.crudeByIsland[c.IslandID]
		if crude > 0.2 {
			refined := math.Min(crude, (4.0+c.Traits.WorkEthic*2.5)*techBonus*powerMult)
			e.crudeByIsland[c.IslandID] -= refined
			e.fuelByIsland[c.IslandID] = math.Min(400, e.fuelByIsland[c.IslandID]+refined*1.25)
			wage := refined * 1.3
			c.Wealth += wage
			e.dayGDP += refined * 3.0
		} else {
			c.Wealth += 2.0
		}
		c.Energy = clamp(c.Energy-4, 0, 100)
	}
}

// travelToLocked commutes a citizen via road vehicle when distance >= 5.5 tiles and a road
// route + fuel exist; otherwise walks safely on foot across dry land and bridges.
func (e *Engine) travelToLocked(c *Citizen, tx, ty, walkStep float64, destLabel string) {
	if c.VehicleID > 0 {
		return
	}
	if math.Hypot(tx-c.X, ty-c.Y) >= 5.5 && e.era >= EraAgrarian {
		if e.dispatchVehicleTripLocked(c, tx, ty, destLabel) {
			return
		}
	}
	moveToward(e.world, c, tx, ty, walkStep)
}
