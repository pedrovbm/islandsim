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
	DefaultWidth   = 64
	DefaultHeight  = 64
	DaysPerYear    = 360
	FounderCount   = 30
	HutWoodCost    = 18.0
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
	Population  int     `json:"pop"`
	Buildings   int     `json:"buildings"`
	Births      int     `json:"births"`
	Deaths      int     `json:"deaths"`
	BirthsYear  int     `json:"birthsYear"`
	DeathsYear  int     `json:"deathsYear"`
	AvgLifespan float64 `json:"avgLifespan"`
	Knowledge   int     `json:"knowledge"`
	Era         int     `json:"era"`
	EraName     string  `json:"eraName"`
	GDP         int     `json:"gdp"`
	Gini        float64 `json:"gini"`
	CrimeRate   float64 `json:"crimeRate"`
	FaithPct    int     `json:"faithPct"`
	Happiness   int     `json:"happiness"`
	Criminals   int     `json:"criminals"`
	Boats       int     `json:"boats"`
	Colonies    int     `json:"colonies"`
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
	Citizens  []CitizenRender `json:"citizens"`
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

	nextCitizenID  int
	nextBuildingID int
	citizens       []*Citizen
	citizenByID    map[int]*Citizen
	namesByID      map[int]string
	buildings      []*Building
	buildingByID   map[int]*Building
	buildingByTile map[int]*Building

	totalBirths int
	totalDeaths int
	knowledge   float64
	era         int
	spawnX      int
	spawnY      int

	// Rolling 1-year economic & crime windows
	gdpWindow   [DaysPerYear]float64
	crimeWindow [DaysPerYear]int
	windowIdx   int
	dayGDP      float64
	dayCrimes   int

	birthWindow [DaysPerYear]int
	deathWindow [DaysPerYear]int
	dayBirths   int
	dayDeaths   int
	deathAges   []float64

	chronicle      []ChronicleEntry
	nextChronID    int
	history        []HistorySample
	milestones     map[string]int
	anomalies      []*anomalySlot
	anomalyByID    map[string]*anomalySlot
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
	e.citizens = nil
	e.citizenByID = make(map[int]*Citizen)
	e.namesByID = make(map[int]string)
	e.buildings = nil
	e.buildingByID = make(map[int]*Building)
	e.buildingByTile = make(map[int]*Building)

	e.totalBirths = 0
	e.totalDeaths = 0
	e.knowledge = 0
	e.era = EraTribal

	e.gdpWindow = [DaysPerYear]float64{}
	e.crimeWindow = [DaysPerYear]int{}
	e.windowIdx = 0
	e.dayGDP = 0
	e.dayCrimes = 0

	e.birthWindow = [DaysPerYear]int{}
	e.deathWindow = [DaysPerYear]int{}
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
	e.resetAnomaliesLocked()
	e.spawnFoundersLocked()
	e.addChronicleLocked("society", "30 founding settlers landed on the Main Island.")
	e.recordHistorySampleLocked()
}

func (e *Engine) addEventLocked(text string) {
	e.addChronicleLocked("society", text)
}

func (e *Engine) spawnFoundersLocked() {
	initCtx := SocietyContext{
		HomelessRatio: 1.0,
		FoodPerCapita: 20.0,
		Era:           EraTribal,
		Year:          1,
	}
	for i := 0; i < FounderCount; i++ {
		sex := "M"
		if i%2 == 1 {
			sex = "F"
		}
		ageYears := 18 + e.rng.Intn(14)
		x, y := e.findNearbyWalkable(e.spawnX, e.spawnY, 4)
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
			Wealth:     12 + e.rng.Float64()*14,
			FoodStock:  18 + e.rng.Float64()*10,
			WoodStock:  6 + e.rng.Float64()*6,
		}
		c.AddLog(1, "Arrived as a founding settler")
		c.ChooseProfession(e.rng, initCtx)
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

// Wake resumes an idle-sleeping simulation when a viewer arrives and catches up missed time.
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
	return json.Marshal(InitMessage{
		Type:  "init",
		World: e.world,
		State: e.tickStateLocked(nil),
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
		Food:       int(math.Round(c.Food)),
		Energy:     int(math.Round(c.Energy)),
		Health:     int(math.Round(c.Health)),
		Happiness:  int(math.Round(c.Happiness)),
		Wealth:     int(math.Round(c.Wealth)),
		FoodStock:  int(math.Round(c.FoodStock)),
		WoodStock:  int(math.Round(c.WoodStock)),
		StoneStock: int(math.Round(c.StoneStock)),
		IslandID:   c.IslandID,
		Sick:       c.SickDays > 0,
		OnBoat:     c.OnBoat,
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
	e.dirty = true
	e.speed = speed
	msg, err := json.Marshal(e.tickStateLocked(nil))
	e.mu.Unlock()

	if err == nil {
		e.broadcast(msg)
	}
}

func (e *Engine) ResetWorld(seed int64) {
	e.mu.Lock()
	e.dirty = true
	e.initWorldLocked(seed)
	msg, err := json.Marshal(InitMessage{
		Type:  "init",
		World: e.world,
		State: e.tickStateLocked(nil),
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
	e.mu.Lock()
	if e.speed == 0 {
		e.mu.Unlock()
		return
	}

	e.dayAcc += float64(e.speed) * 0.2
	daysToRun := int(e.dayAcc)
	if daysToRun <= 0 {
		e.mu.Unlock()
		return
	}
	e.dayAcc -= float64(daysToRun)

	for i := 0; i < daysToRun; i++ {
		e.stepDayLocked()
	}

	revealed := e.pendingRevealed
	e.pendingRevealed = nil

	msg, err := json.Marshal(e.tickStateLocked(revealed))
	e.mu.Unlock()

	if err == nil {
		e.broadcast(msg)
	}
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
		return
	}

	e.checkEraAdvanceLocked()

	homelessCount := 0
	totalFoodStock := 0.0
	var anomCtx *AnomalyContext
	if e.hasActiveAnomaliesLocked() {
		anomCtx = e.anomalyCtxLocked()
	}
	for _, c := range e.citizens {
		if c.HomeID == 0 {
			homelessCount++
		}
		totalFoodStock += c.FoodStock
	}
	ctx := SocietyContext{
		HomelessRatio: float64(homelessCount) / float64(len(e.citizens)),
		FoodPerCapita: totalFoodStock / float64(len(e.citizens)),
		Gini:          e.computeGiniLocked(),
		CrimeRate:     e.computeCrimeRateLocked(),
		Era:           e.era,
		Year:          e.year,
	}
	hasVillageHutNeed := homelessCount >= 2

	var newborns []*Citizen
	var deadIDs []int

	for _, c := range e.citizens {
		c.AgeDays++
		if c.BirthCooldown > 0 {
			c.BirthCooldown--
		}

		// Serve jail time if arrested.
		if c.JailedDays > 0 {
			c.JailedDays--
			c.Action = ActJailed
			c.Food = math.Max(c.Food, 55)
			c.Energy = math.Max(c.Energy, 65)
			c.Happiness = clamp(c.Happiness-0.8, 0, 100)
			if c.JailedDays == 0 {
				c.AddLog(e.year, "Released from jail")
			}
			continue
		}

		if (c.AgeDays == 15*DaysPerYear) || (c.AgeYears() >= 15 && (e.tick+uint64(c.ID))%120 == 0) {
			c.ChooseProfession(e.rng, ctx)
		}

		// Daily metabolism & eating (buying food with coins if empty).
		hungerDrain := 11.0
		if season == "Winter" {
			hungerDrain = 13.0
		}
		c.Food = clamp(c.Food-hungerDrain, 0, 100)
		c.Energy = clamp(c.Energy-7.0, 0, 100)

		if c.Food < 75 {
			if c.FoodStock >= 1.0 {
				c.FoodStock -= 1.0
				c.Food = clamp(c.Food+22, 0, 100)
			} else if c.Wealth >= 2.0 {
				c.Wealth -= 2.0
				c.Food = clamp(c.Food+20, 0, 100)
				e.dayGDP += 2.0
			}
		}

		e.shareFamilyFoodLocked(c)

		// Update happiness from shelter, food, wealth, and health.
		happyTarget := 45.0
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
		if c.SickDays > 0 {
			happyTarget -= 18
		}
		c.Happiness = clamp(c.Happiness+(happyTarget-c.Happiness)*0.08, 0, 100)

		canUpgrade := false
		if b := e.buildingByID[c.HomeID]; b != nil && b.Kind == "hut" && b.Level < e.era+1 {
			canUpgrade = true
		}

		var modFn func(*ActionScores)
		if anomCtx != nil {
			modFn = func(scores *ActionScores) {
				e.modifyCitizenUtilityLocked(anomCtx, c, scores)
			}
		}
		c.Action = c.DecideAction(e.rng, season, hasVillageHutNeed, canUpgrade, ctx, modFn)
		e.executeActionLocked(c, season)

		if e.updateHealthAndCheckDeathLocked(c, season) {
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
	case e.knowledge >= 7500:
		nextEra = EraModern
	case e.knowledge >= 2200:
		nextEra = EraIndustrial
	case e.knowledge >= 350:
		nextEra = EraAgrarian
	}
	if nextEra > e.era {
		e.era = nextEra
		switch e.era {
		case EraAgrarian:
			e.addEventLocked("Agrarian Era reached — Stone houses, markets, shrines & sailing unlocked!")
		case EraIndustrial:
			e.addEventLocked("Industrial Era reached — Brick townhouses & faster vessels unlocked!")
		case EraModern:
			e.addEventLocked("Modern Era reached — High-rise towers & metropolitan growth unlocked!")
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

func (e *Engine) executeActionLocked(c *Citizen, season string) {
	techBonus := 1.0 + float64(e.era)*0.35 + math.Min(0.6, e.knowledge/3500.0)
	rx, ry := int(math.Round(c.X)), int(math.Round(c.Y))

	switch c.Action {
	case ActRest:
		if b := e.buildingByID[c.HomeID]; b != nil && b.IslandID == c.IslandID {
			moveToward(e.world, c, float64(b.X), float64(b.Y), 0.75)
			if math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y)) < 1.3 {
				c.Energy = clamp(c.Energy+42+float64(b.Level)*3, 0, 100)
				if c.Food > 40 {
					c.Health = clamp(c.Health+2.5+float64(b.Level)*0.5, 0, 100)
				}
				return
			}
		}
		c.Energy = clamp(c.Energy+22, 0, 100)

	case ActForage:
		tx, ty, ok := e.findNearbyTile(rx, ry, 11, c.IslandID, func(t *world.Tile) bool {
			return t.Biome >= world.BiomeSand && t.Biome <= world.BiomeHills && t.Food >= 4
		})
		if ok {
			moveToward(e.world, c, float64(tx), float64(ty), 0.75)
			if math.Hypot(c.X-float64(tx), c.Y-float64(ty)) < 1.3 {
				t := e.world.At(tx, ty)
				take := math.Min(t.Food, (3.2+c.Traits.WorkEthic*1.4)*techBonus)
				t.Food -= take
				c.FoodStock += take
				earn := take * 0.55
				c.Wealth += earn
				e.dayGDP += take + earn
				c.Energy = clamp(c.Energy-4, 0, 100)
			}
		}

	case ActFarm:
		tx, ty, ok := e.findNearbyTile(rx, ry, 10, c.IslandID, func(t *world.Tile) bool {
			return t.Biome == world.BiomePlains && t.Food >= 5
		})
		if ok {
			moveToward(e.world, c, float64(tx), float64(ty), 0.7)
			if math.Hypot(c.X-float64(tx), c.Y-float64(ty)) < 1.3 {
				t := e.world.At(tx, ty)
				seasonMult := 1.0
				if season == "Winter" {
					seasonMult = 0.38
				}
				yield := (4.8 + c.Traits.WorkEthic*2.2) * techBonus * seasonMult
				t.Food = math.Max(2, t.Food-0.9)
				c.FoodStock += yield
				earn := yield * 0.75
				c.Wealth += earn
				e.dayGDP += yield*1.2 + earn
				c.Energy = clamp(c.Energy-5, 0, 100)
			}
		} else {
			c.Action = ActForage
		}

	case ActBuild:
		e.executeBuildLocked(c, rx, ry, techBonus)

	case ActTrade:
		e.executeTradeLocked(c, techBonus)

	case ActStudy:
		gain := (0.35 + c.Traits.Curiosity*0.65) * (1.0 + float64(e.era)*0.25)
		e.knowledge += gain
		stipend := 2.4 + float64(e.era)*1.2
		c.Wealth += stipend
		e.dayGDP += stipend * 1.6
		if c.FoodStock < 4 && e.rng.Float64() < 0.25 {
			c.FoodStock += 1.5
		}
		e.wanderStepLocked(c)

	case ActSteal:
		e.executeStealLocked(c)

	case ActPatrol:
		e.executePatrolLocked(c)

	case ActPreach:
		e.executePreachLocked(c, rx, ry)

	case ActSail:
		e.executeSailLocked(c, rx, ry)

	case ActSocialize:
		e.socializeAndCourtLocked(c)

	default:
		e.wanderStepLocked(c)
	}
}

func (e *Engine) executeBuildLocked(c *Citizen, rx, ry int, techBonus float64) {
	// 1. Check if the citizen can upgrade an existing hut on their island to match current Era.
	maxLvl := e.era + 1
	var upgradeTarget *Building
	if b := e.buildingByID[c.HomeID]; b != nil && b.Kind == "hut" && b.IslandID == c.IslandID && b.Level < maxLvl {
		upgradeTarget = b
	} else if c.Profession == ProfBuilder {
		for _, b := range e.buildings {
			if b.Kind == "hut" && b.IslandID == c.IslandID && b.Level < maxLvl {
				upgradeTarget = b
				break
			}
		}
	}

	if upgradeTarget != nil {
		stoneNeeded := float64(upgradeTarget.Level) * 8.0
		wealthNeeded := float64(upgradeTarget.Level) * 18.0
		if c.StoneStock < stoneNeeded {
			if !e.gatherStoneLocked(c, rx, ry, techBonus) {
				// Fallback: convert coins into imported/quarried stone if hills are scarce.
				if c.Wealth >= 12 {
					c.Wealth -= 12
					c.StoneStock += stoneNeeded
				}
			}
			return
		}
		moveToward(e.world, c, float64(upgradeTarget.X), float64(upgradeTarget.Y), 0.75)
		if math.Hypot(c.X-float64(upgradeTarget.X), c.Y-float64(upgradeTarget.Y)) < 1.4 {
			c.StoneStock -= stoneNeeded
			if c.Wealth >= wealthNeeded*0.5 {
				c.Wealth -= wealthNeeded * 0.5
			}
			upgradeTarget.Level++
			if upgradeTarget.Level == 4 {
				if _, done := e.milestones["first_tower"]; !done {
					e.milestones["first_tower"] = e.year
					e.addChronicleLocked("economy", fmt.Sprintf("%s raised the first Modern High-Rise Tower!", c.FullName()))
				}
			}
			e.dayGDP += 40 * float64(upgradeTarget.Level)
			c.Wealth += 10 * float64(upgradeTarget.Level)
			tierName := []string{"", "Hut", "Stone House", "Brick Block", "High-Rise Tower"}[upgradeTarget.Level]
			c.AddLog(e.year, fmt.Sprintf("Upgraded building to %s", tierName))
			return
		}
		return
	}

	// 2. Gather wood for new construction.
	if c.WoodStock < HutWoodCost {
		tx, ty, ok := e.findNearbyTile(rx, ry, 14, c.IslandID, func(t *world.Tile) bool {
			return t.Biome >= world.BiomePlains && t.Biome <= world.BiomeHills && t.Wood >= 4
		})
		if ok {
			moveToward(e.world, c, float64(tx), float64(ty), 0.72)
			if math.Hypot(c.X-float64(tx), c.Y-float64(ty)) < 1.3 {
				t := e.world.At(tx, ty)
				chop := math.Min(t.Wood, (3.6+c.Traits.WorkEthic*2.0)*techBonus)
				t.Wood -= chop
				c.WoodStock += chop
				e.dayGDP += chop * 1.1
				c.Energy = clamp(c.Energy-5, 0, 100)
			}
		}
		return
	}

	// 3. Build a Market in Agrarian+ if town needs trade hubs; otherwise build a house.
	bx, by, ok := e.findBuildSiteLocked(rx, ry, c.IslandID)
	if !ok {
		return
	}
	moveToward(e.world, c, float64(bx), float64(by), 0.72)
	if math.Hypot(c.X-float64(bx), c.Y-float64(by)) < 1.3 {
		if e.era >= EraAgrarian && c.HomeID > 0 && e.countBuildingsLocked("market", c.IslandID) < 1+len(e.citizens)/55 {
			c.WoodStock -= HutWoodCost
			e.createBuildingLocked("market", 1, bx, by, c.IslandID)
			c.Wealth += 18
			e.dayGDP += 55
			c.AddLog(e.year, "Constructed a town market")
			e.addEventLocked(fmt.Sprintf("%s built a Market on Island #%d.", c.FullName(), c.IslandID))
			return
		}

		c.WoodStock -= HutWoodCost
		startLvl := 1
		if e.era >= EraIndustrial {
			startLvl = 2
		}
		hut := e.createBuildingLocked("hut", startLvl, bx, by, c.IslandID)
		if _, done := e.milestones["first_hut"]; !done {
			e.milestones["first_hut"] = e.year
			e.addChronicleLocked("society", fmt.Sprintf("%s built the first shelter on the island.", c.FullName()))
		}
		c.Wealth += 12
		e.dayGDP += 35
		c.AddLog(e.year, fmt.Sprintf("Built a residence at (%d,%d)", bx, by))
		if c.HomeID == 0 {
			e.assignHomeLocked(c, hut)
			if c.SpouseID > 0 {
				if sp := e.citizenByID[c.SpouseID]; sp != nil && sp.IslandID == c.IslandID && sp.HomeID == 0 {
					e.assignHomeLocked(sp, hut)
				}
			}
		} else {
			for _, other := range e.citizens {
				if other.HomeID == 0 && other.IslandID == c.IslandID && len(hut.Occupants) < hut.Capacity() {
					e.assignHomeLocked(other, hut)
					break
				}
			}
		}
	}
}

func (e *Engine) gatherStoneLocked(c *Citizen, rx, ry int, techBonus float64) bool {
	tx, ty, ok := e.findNearbyTile(rx, ry, 18, c.IslandID, func(t *world.Tile) bool {
		return (t.Biome == world.BiomeHills || t.Biome == world.BiomeMountain) && t.Stone >= 3
	})
	if !ok {
		return false
	}
	moveToward(e.world, c, float64(tx), float64(ty), 0.72)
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

func (e *Engine) executeTradeLocked(c *Citizen, techBonus float64) {
	markets := e.countBuildingsLocked("market", c.IslandID)
	marketMult := 1.0 + math.Min(1.2, float64(markets)*0.35)

	var rich, needy *Citizen
	for _, other := range e.citizens {
		if other.ID == c.ID || other.IslandID != c.IslandID {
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
		moveToward(e.world, c, needy.X, needy.Y, 0.85)
		if math.Hypot(c.X-needy.X, c.Y-needy.Y) < 2.2 {
			rich.FoodStock -= 4.0
			rich.Wealth += 3.5 * marketMult
			needy.FoodStock += 3.2
			needy.Wealth = math.Max(0, needy.Wealth-2.5)
			profit := (2.6 + c.Traits.Ambition*2.4) * techBonus * marketMult
			c.Wealth += profit
			c.FoodStock += 0.8
			e.dayGDP += (8.0 + profit) * marketMult
			return
		}
	}

	// Commercial trade at a market even when food is balanced.
	for _, b := range e.buildings {
		if b.Kind == "market" && b.IslandID == c.IslandID {
			moveToward(e.world, c, float64(b.X), float64(b.Y), 0.75)
			if math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y)) < 2.0 {
				profit := (3.5 + c.Traits.Ambition*3.0) * techBonus * marketMult
				c.Wealth += profit
				e.dayGDP += profit * 2.2
				return
			}
			return
		}
	}
	e.wanderStepLocked(c)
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

func (e *Engine) executePatrolLocked(c *Citizen) {
	// Guards earn a steady civic wage.
	c.Wealth += 2.2 + float64(e.era)*0.6
	e.dayGDP += 2.5

	var suspect *Citizen
	bestDist := 18.0
	for _, other := range e.citizens {
		if other.ID == c.ID || other.IslandID != c.IslandID || other.JailedDays > 0 {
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
		e.wanderStepLocked(c)
		return
	}

	moveToward(e.world, c, suspect.X, suspect.Y, 0.92)
	if math.Hypot(c.X-suspect.X, c.Y-suspect.Y) < 1.8 {
		suspect.JailedDays = 40 + e.rng.Intn(50)
		suspect.Action = ActJailed
		fine := suspect.Wealth * 0.45
		suspect.Wealth -= fine
		c.Wealth += 4 + fine*0.35
		c.AddLog(e.year, fmt.Sprintf("Arrested %s", suspect.FullName()))
		suspect.AddLog(e.year, fmt.Sprintf("Arrested by Guard %s", c.FirstName))
	}
}

func (e *Engine) executePreachLocked(c *Citizen, rx, ry int) {
	// Build a Shrine if none exists on this island (or 1 per ~60 citizens).
	if e.countBuildingsLocked("shrine", c.IslandID) < 1+len(e.citizens)/65 {
		if c.WoodStock < 14 {
			tx, ty, ok := e.findNearbyTile(rx, ry, 12, c.IslandID, func(t *world.Tile) bool {
				return t.Wood >= 4
			})
			if ok {
				moveToward(e.world, c, float64(tx), float64(ty), 0.7)
				if math.Hypot(c.X-float64(tx), c.Y-float64(ty)) < 1.3 {
					t := e.world.At(tx, ty)
					take := math.Min(t.Wood, 4.0)
					t.Wood -= take
					c.WoodStock += take
				}
			}
			return
		}
		bx, by, ok := e.findBuildSiteLocked(rx, ry, c.IslandID)
		if ok {
			moveToward(e.world, c, float64(bx), float64(by), 0.7)
			if math.Hypot(c.X-float64(bx), c.Y-float64(by)) < 1.3 {
				c.WoodStock -= 14
				e.createBuildingLocked("shrine", 1, bx, by, c.IslandID)
				e.dayGDP += 40
				c.AddLog(e.year, "Founded a Shrine")
				e.addEventLocked(fmt.Sprintf("%s erected a Shrine on Island #%d.", c.FullName(), c.IslandID))
				return
			}
			return
		}
	}

	// Preach near a shrine or town center, lifting faith & morale of nearby listeners.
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
	// Step 1: Embark from the coast.
	if !c.OnBoat {
		if c.WoodStock < BoatWoodCost && c.Wealth < 18 {
			tx, ty, ok := e.findNearbyTile(rx, ry, 14, c.IslandID, func(t *world.Tile) bool {
				return t.Wood >= 4
			})
			if ok {
				moveToward(e.world, c, float64(tx), float64(ty), 0.72)
				if math.Hypot(c.X-float64(tx), c.Y-float64(ty)) < 1.3 {
					t := e.world.At(tx, ty)
					chop := math.Min(t.Wood, 4.0)
					t.Wood -= chop
					c.WoodStock += chop
				}
			}
			return
		}

		cx, cy, ok := e.world.FindCoastNear(rx, ry, c.IslandID)
		if !ok {
			return
		}
		moveToward(e.world, c, float64(cx), float64(cy), 0.8)
		if math.Hypot(c.X-float64(cx), c.Y-float64(cy)) < 1.4 {
			tx, ty, hasTarget := e.world.FindExploreTarget(e.rng, c.IslandID)
			if !hasTarget {
				return
			}
			if c.WoodStock >= BoatWoodCost {
				c.WoodStock -= BoatWoodCost
			} else {
				c.Wealth -= 18
			}
			c.OnBoat = true
			c.HasTarget = true
			c.TargetX = float64(tx)
			c.TargetY = float64(ty)
			e.dayGDP += 25
			c.AddLog(e.year, "Set sail into uncharted waters")
		}
		return
	}

	// Step 2: Sail across water, clearing Fog of War along the path.
	if !c.HasTarget {
		tx, ty, ok := e.world.FindExploreTarget(e.rng, c.IslandID)
		if !ok {
			c.OnBoat = false
			return
		}
		c.HasTarget = true
		c.TargetX = float64(tx)
		c.TargetY = float64(ty)
	}

	speed := 1.05 + float64(e.era)*0.22
	moveBoatToward(e.world, c, c.TargetX, c.TargetY, speed)

	nx, ny := int(math.Round(c.X)), int(math.Round(c.Y))
	if newly := e.world.RevealAround(nx, ny, 4); len(newly) > 0 {
		e.pendingRevealed = append(e.pendingRevealed, newly...)
		e.knowledge += float64(len(newly)) * 0.45
	}

	// Spot any land belonging to a different island within sight and steer right to its shore.
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			t := e.world.At(nx+dx, ny+dy)
			if t != nil && t.IslandID > 0 && t.IslandID != c.IslandID && e.world.IsWalkable(t.X, t.Y) {
				c.TargetX = float64(t.X)
				c.TargetY = float64(t.Y)
				break
			}
		}
	}

	// Check disembarkation onto a new island.
	if curr := e.world.At(nx, ny); curr != nil && curr.IslandID > 0 && curr.IslandID != c.IslandID && e.world.IsWalkable(nx, ny) {
		c.OnBoat = false
		c.HasTarget = false
		c.IslandID = curr.IslandID
		c.HomeID = 0
		c.WoodStock += 20 // Unload expedition timber to establish a beachhead hut.
		c.FoodStock += 14
		c.Wealth += 20
		e.dayGDP += 50
		c.AddLog(e.year, fmt.Sprintf("Landed on Outer Island #%d", curr.IslandID))
		if !e.discoveredIslands[curr.IslandID] {
			e.discoveredIslands[curr.IslandID] = true
			e.addEventLocked(fmt.Sprintf("%s discovered & colonized Outer Island #%d!", c.FullName(), curr.IslandID))
			e.notifyAnomaliesLocked(WorldEvent{Kind: "colony_founded", CitizenID: c.ID, IslandID: curr.IslandID})
		}
		return
	}

	// Reached open-sea waypoint without spotting land -> chart a new heading.
	if math.Hypot(c.X-c.TargetX, c.Y-c.TargetY) < 1.5 {
		c.HasTarget = false
	}
}

func (e *Engine) socializeAndCourtLocked(c *Citizen) {
	var target *Citizen
	bestDist := 12.0

	for _, other := range e.citizens {
		if other.ID == c.ID || other.IslandID != c.IslandID || other.OnBoat || other.JailedDays > 0 {
			continue
		}
		d := math.Hypot(c.X-other.X, c.Y-other.Y)
		if d > bestDist {
			continue
		}
		isMatch := c.SpouseID == 0 && other.SpouseID == 0 &&
			c.Sex != other.Sex &&
			c.AgeYears() >= 18 && c.AgeYears() <= 48 &&
			other.AgeYears() >= 18 && other.AgeYears() <= 48 &&
			c.FamilyName != other.FamilyName

		if isMatch {
			target = other
			bestDist = d * 0.5
		} else if target == nil {
			target = other
			bestDist = d
		}
	}

	if target == nil {
		e.wanderStepLocked(c)
		return
	}

	moveToward(e.world, c, target.X, target.Y, 0.65)
	if math.Hypot(c.X-target.X, c.Y-target.Y) < 1.6 {
		if c.SpouseID == 0 && target.SpouseID == 0 &&
			c.Sex != target.Sex &&
			c.AgeYears() >= 18 && c.AgeYears() <= 48 &&
			target.AgeYears() >= 18 && target.AgeYears() <= 48 &&
			c.FamilyName != target.FamilyName {

			compat := 1.0 - math.Abs(c.Traits.Morality-target.Traits.Morality)*0.5 -
				math.Abs(c.Traits.Faith-target.Traits.Faith)*0.3
			chance := 0.08 * compat * (0.5 + (c.Traits.Social+target.Traits.Social)*0.5)
			if e.rng.Float64() < chance {
				c.SpouseID = target.ID
				target.SpouseID = c.ID
				c.AddLog(e.year, fmt.Sprintf("Married %s", target.FullName()))
				target.AddLog(e.year, fmt.Sprintf("Married %s", c.FullName()))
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
	if age < 18 || age > 42 || len(mother.ChildrenIDs) >= 4 || len(e.citizens) >= MaxSoftPopHint {
		return nil
	}
	if mother.HomeID == 0 || mother.Food < 55 || mother.Health < 60 {
		return nil
	}
	father := e.citizenByID[mother.SpouseID]
	if father == nil || father.IslandID != mother.IslandID {
		return nil
	}

	chance := 0.0022 * (0.6 + mother.Traits.Social*0.8)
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
		Wealth:     4,
		FoodStock:  6,
		MotherID:   mother.ID,
		FatherID:   father.ID,
	}
	baby.AddLog(e.year, fmt.Sprintf("Born to %s & %s", mother.FirstName, father.FirstName))

	if hut := e.buildingByID[mother.HomeID]; hut != nil && len(hut.Occupants) < hut.Capacity() {
		e.assignHomeLocked(baby, hut)
	}

	mother.ChildrenIDs = append(mother.ChildrenIDs, baby.ID)
	father.ChildrenIDs = append(father.ChildrenIDs, baby.ID)
	mother.BirthCooldown = 620
	mother.AddLog(e.year, fmt.Sprintf("Gave birth to %s", baby.FirstName))
	father.AddLog(e.year, fmt.Sprintf("Welcomed child %s", baby.FirstName))
	return baby
}

func (e *Engine) updateHealthAndCheckDeathLocked(c *Citizen, season string) bool {
	if c.Food <= 0 {
		c.Health -= 5.5
	}
	if season == "Winter" && c.HomeID == 0 && !c.OnBoat {
		c.Health -= 1.1
	}

	if c.SickDays > 0 {
		c.SickDays--
		// Higher tech eras improve medical recovery.
		c.Health -= math.Max(0.4, 1.4-float64(e.era)*0.3)
	} else {
		sickChance := 0.00045
		if c.Food < 35 || c.Energy < 25 {
			sickChance *= 2.5
		}
		if e.rng.Float64() < sickChance {
			c.SickDays = 10 + e.rng.Intn(14)
			c.AddLog(e.year, "Fell ill")
		}
	}

	accChance := 0.00009 * (0.4 + c.Traits.RiskTolerance)
	if c.Action == ActBuild || c.Action == ActForage || c.OnBoat {
		accChance *= 1.5
	}
	if e.rng.Float64() < accChance {
		dmg := 18 + e.rng.Float64()*30
		c.Health -= dmg
		c.AddLog(e.year, "Suffered an accident")
	}

	if c.Food > 60 && c.Energy > 45 && c.SickDays == 0 && c.Health < 100 {
		c.Health = clamp(c.Health+0.8+float64(e.era)*0.25, 0, 100)
	}

	age := c.AgeYears()
	minOldAge := 60 + e.era*5
	if age >= minOldAge {
		oldAgeHazard := math.Pow(float64(age-minOldAge+1), 2.1) * 0.000008
		if e.rng.Float64() < oldAgeHazard {
			return true
		}
	}
	return c.Health <= 0
}

func (e *Engine) handleDeathCleanupLocked(id int) {
	c := e.citizenByID[id]
	if c == nil {
		return
	}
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

	// Pass inheritance to spouse or first surviving child.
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
	if c.HomeID > 0 {
		if hut := e.buildingByID[c.HomeID]; hut != nil {
			kept := hut.Occupants[:0]
			for _, occ := range hut.Occupants {
				if occ != id {
					kept = append(kept, occ)
				}
			}
			hut.Occupants = kept
		}
	}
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

func (e *Engine) findBuildSiteLocked(cx, cy, islandID int) (int, int, bool) {
	bestX, bestY := 0, 0
	bestScore := -1e9
	found := false

	anchorX, anchorY := cx, cy
	if islandID == 1 {
		anchorX, anchorY = e.spawnX, e.spawnY
	}

	for dy := -11; dy <= 11; dy++ {
		for dx := -11; dx <= 11; dx++ {
			x, y := cx+dx, cy+dy
			t := e.world.At(x, y)
			if t == nil || t.IslandID != islandID {
				continue
			}
			if t.Biome != world.BiomePlains && t.Biome != world.BiomeSand && t.Biome != world.BiomeForest {
				continue
			}
			if _, taken := e.buildingByTile[y*e.world.Width+x]; taken {
				continue
			}
			distAnchor := math.Hypot(float64(x-anchorX), float64(y-anchorY))
			score := 40 - distAnchor*1.9 - math.Hypot(float64(dx), float64(dy))*0.7
			if t.Biome == world.BiomePlains {
				score += 6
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

func (e *Engine) wanderStepLocked(c *Citizen) {
	angle := e.rng.Float64() * 2 * math.Pi
	tx := c.X + math.Cos(angle)*1.2
	ty := c.Y + math.Sin(angle)*1.2
	moveToward(e.world, c, tx, ty, 0.55)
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

func (e *Engine) tickStateLocked(revealed []int) TickMessage {
	renders := make([]CitizenRender, len(e.citizens))
	for i, c := range e.citizens {
		renders[i] = CitizenRender{
			ID:     c.ID,
			X:      math.Round(c.X*100) / 100,
			Y:      math.Round(c.Y*100) / 100,
			Prof:   c.Profession,
			Action: c.Action,
			Child:  c.AgeYears() < 15,
			Sick:   c.SickDays > 0,
			Boat:   c.OnBoat,
			Jailed: c.JailedDays > 0,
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
		Revealed:  revealed,
		Events:    append([]string(nil), e.recentEvents...),
		Anomalies: e.anomalyStatusesLocked(),
	}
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

func jsonMarshalTick(msg TickMessage) ([]byte, error) {
	return json.Marshal(msg)
}
