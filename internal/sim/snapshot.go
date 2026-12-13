package sim

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"islandsim/internal/world"
)

const DefaultMaxCatchUpDays = 50 * DaysPerYear

type SavedAnomaly struct {
	ID        string `json:"id"`
	Active    bool   `json:"active"`
	DaysLeft  int    `json:"daysLeft"`
	TotalDays int    `json:"totalDays"`
}

type WorldSnapshot struct {
	Version int       `json:"v"`
	SavedAt time.Time `json:"savedAt"`

	World  *world.World `json:"world"`
	Tick   uint64       `json:"tick"`
	Year   int          `json:"year"`
	Day    int          `json:"day"`
	Speed  int          `json:"speed"`
	DayAcc float64      `json:"dayAcc"`

	NextCitizenID      int                       `json:"nextCitizenId"`
	NextBuildingID     int                       `json:"nextBuildingId"`
	NextExpeditionID   int                       `json:"nextExpeditionId,omitempty"`
	VoyagesPlanned     int                       `json:"voyagesPlanned,omitempty"`
	VoyageOutcome      VoyageOutcome             `json:"voyageOutcome,omitempty"`
	SettlementFounders map[int]SettlementFounder `json:"settlementFounders,omitempty"`
	VoyagesDeparted    int                       `json:"voyagesDeparted,omitempty"`
	VoyagesReturned    int                       `json:"voyagesReturned,omitempty"`
	SettlersMoved      int                       `json:"settlersMoved,omitempty"`
	RivalryDeaths      int                       `json:"rivalryDeaths,omitempty"`
	Citizens           []*Citizen                `json:"citizens"`
	NamesByID          map[int]string            `json:"namesById"`
	Buildings          []*Building               `json:"buildings"`
	Roads              []*Road                   `json:"roads"`

	CrudeByIsland      map[int]float64                   `json:"crudeByIsland"`
	FuelByIsland       map[int]float64                   `json:"fuelByIsland"`
	WoodByIsland       map[int]float64                   `json:"woodByIsland"`
	StoneByIsland      map[int]float64                   `json:"stoneByIsland"`
	CrimeByIsland      map[int]float64                   `json:"crimeByIsland"`
	WasteByIsland      map[int]float64                   `json:"wasteByIsland,omitempty"`
	PendingBurials     map[int]int                       `json:"pendingBurials,omitempty"`
	Animals            []*Animal                         `json:"animals"`
	WildGrass          map[int]grassUse                  `json:"wildGrass,omitempty"`
	WildlifeIncidents  map[int]WildlifeIncidents         `json:"wildlifeIncidents,omitempty"`
	WildCarrion        map[int]WildlifeCarrion           `json:"wildCarrion,omitempty"`
	WildlifeEvents     map[int]map[string]WildlifeEvents `json:"wildlifeEvents,omitempty"`
	WildlifeHistory    []WildlifeYear                    `json:"wildlifeHistory,omitempty"`
	HabitatDisturbance map[int]HabitatDisturbance        `json:"habitatDisturbance,omitempty"`
	InsectPatches      []InsectPatch                     `json:"insectPatches,omitempty"`
	NextAnimalID       int                               `json:"nextAnimalId,omitempty"`
	IslandAnchors      map[int][2]int                    `json:"islandAnchors"`

	TechUnlocked     map[string]TechRecord      `json:"techUnlocked"`
	IslandPractices  map[int]map[string]bool    `json:"islandPractices,omitempty"`
	TechProgress     map[string]float64         `json:"techProgress"`
	ResearchEvidence map[int]map[string]float64 `json:"researchEvidence,omitempty"`
	LastStudyTick    map[string]uint64          `json:"lastStudyTick,omitempty"`
	Religions        []*Religion                `json:"religions"`
	NextReligionID   int                        `json:"nextReligionId"`
	FounderGenome    PolicyGenome               `json:"founderGenome"`
	GenomeHistory    []GenomeSample             `json:"genomeHistory"`
	Polities         []*Polity                  `json:"polities"`
	IslandPolity     map[int]int                `json:"islandPolity"`
	NextPolityID     int                        `json:"nextPolityId"`
	Relations        []*DiplomaticRelation      `json:"relations"`
	Wars             []*WarRecord               `json:"wars"`
	NextWarID        int                        `json:"nextWarId"`
	TotalWarDead     int                        `json:"totalWarDead"`
	AtomicStrikes    int                        `json:"atomicStrikes"`

	TotalBirths int     `json:"totalBirths"`
	TotalDeaths int     `json:"totalDeaths"`
	Knowledge   float64 `json:"knowledge"`
	Era         int     `json:"era"`
	SpawnX      int     `json:"spawnX"`
	SpawnY      int     `json:"spawnY"`

	GDPWindow   [DaysPerYear]float64 `json:"gdpWindow"`
	CrimeWindow [DaysPerYear]int     `json:"crimeWindow"`
	BirthWindow [DaysPerYear]int     `json:"birthWindow"`
	DeathWindow [DaysPerYear]int     `json:"deathWindow"`
	WindowIdx   int                  `json:"windowIdx"`
	DeathAges   []float64            `json:"deathAges"`

	Chronicle         []ChronicleEntry `json:"chronicle"`
	NextChronID       int              `json:"nextChronId"`
	History           []HistorySample  `json:"history"`
	Milestones        map[string]int   `json:"milestones"`
	DiscoveredIslands map[int]bool     `json:"discoveredIslands"`
	RecentEvents      []string         `json:"recentEvents"`
	Anomalies         []SavedAnomaly   `json:"anomalies"`
}

func (e *Engine) ExportSnapshot() ([]byte, error) {
	e.mu.RLock()
	anoms := make([]SavedAnomaly, len(e.anomalies))
	for i, slot := range e.anomalies {
		anoms[i] = SavedAnomaly{
			ID:        slot.impl.ID(),
			Active:    slot.active,
			DaysLeft:  slot.daysLeft,
			TotalDays: slot.totalDays,
		}
	}

	snap := WorldSnapshot{
		Version:            13,
		SavedAt:            time.Now().UTC(),
		World:              e.world,
		Tick:               e.tick,
		Year:               e.year,
		Day:                e.day,
		Speed:              e.speed,
		DayAcc:             e.dayAcc,
		NextCitizenID:      e.nextCitizenID,
		NextBuildingID:     e.nextBuildingID,
		NextExpeditionID:   e.nextExpeditionID,
		VoyagesPlanned:     e.voyagesPlanned,
		VoyageOutcome:      e.voyageOutcome,
		SettlementFounders: e.settlementFounders,
		VoyagesDeparted:    e.voyagesDeparted,
		VoyagesReturned:    e.voyagesReturned,
		SettlersMoved:      e.settlersMoved,
		RivalryDeaths:      e.rivalryDeaths,
		Citizens:           e.citizens,
		NamesByID:          e.namesByID,
		Buildings:          e.buildings,
		Roads:              e.roads,
		CrudeByIsland:      e.crudeByIsland,
		FuelByIsland:       e.fuelByIsland,
		WoodByIsland:       e.woodByIsland,
		StoneByIsland:      e.stoneByIsland,
		CrimeByIsland:      e.crimeByIsland,
		WasteByIsland:      e.wasteByIsland,
		PendingBurials:     e.pendingBurials,
		Animals:            e.animals,
		WildGrass:          e.wildGrass,
		WildlifeIncidents:  e.wildlifeIncidents,
		WildCarrion:        e.wildCarrion,
		WildlifeEvents:     e.wildlifeEvents,
		WildlifeHistory:    e.wildlifeHistory,
		HabitatDisturbance: e.habitatDisturbance,
		InsectPatches:      e.insectPatches,
		NextAnimalID:       e.nextAnimalID,
		IslandAnchors:      e.islandAnchors,
		TechUnlocked:       e.techUnlocked,
		IslandPractices:    e.islandPractices,
		TechProgress:       e.techProgress,
		ResearchEvidence:   e.researchEvidence,
		LastStudyTick:      e.lastStudyTick,
		Religions:          e.religions,
		NextReligionID:     e.nextReligionID,
		FounderGenome:      e.founderGenome,
		GenomeHistory:      e.genomeHistory,
		Polities:           e.polities,
		IslandPolity:       e.islandPolity,
		NextPolityID:       e.nextPolityID,
		Relations:          e.relations,
		Wars:               e.wars,
		NextWarID:          e.nextWarID,
		TotalWarDead:       e.totalWarDead,
		AtomicStrikes:      e.atomicStrikes,
		TotalBirths:        e.totalBirths,
		TotalDeaths:        e.totalDeaths,
		Knowledge:          e.knowledge,
		Era:                e.era,
		SpawnX:             e.spawnX,
		SpawnY:             e.spawnY,
		GDPWindow:          e.gdpWindow,
		CrimeWindow:        e.crimeWindow,
		BirthWindow:        e.birthWindow,
		DeathWindow:        e.deathWindow,
		WindowIdx:          e.windowIdx,
		DeathAges:          e.deathAges,
		Chronicle:          e.chronicle,
		NextChronID:        e.nextChronID,
		History:            e.history,
		Milestones:         e.milestones,
		DiscoveredIslands:  e.discoveredIslands,
		RecentEvents:       e.recentEvents,
		Anomalies:          anoms,
	}

	rawJSON, err := json.Marshal(snap)
	e.mu.RUnlock()
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err != nil {
		return nil, err
	}
	if _, err := gz.Write(rawJSON); err != nil {
		_ = gz.Close()
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (e *Engine) ImportSnapshot(gzData []byte) error {
	zr, err := gzip.NewReader(bytes.NewReader(gzData))
	if err != nil {
		return fmt.Errorf("gunzip snapshot: %w", err)
	}
	defer zr.Close()

	var snap WorldSnapshot
	if err := json.NewDecoder(zr).Decode(&snap); err != nil {
		return fmt.Errorf("decode snapshot json: %w", err)
	}
	if snap.World == nil || len(snap.World.Tiles) == 0 {
		return errors.New("snapshot contains empty world")
	}

	snap.World.RestoreMaxResources()

	e.mu.Lock()
	defer e.mu.Unlock()

	e.world = snap.World
	e.shoreline = nil
	e.tick = snap.Tick
	e.year = snap.Year
	e.day = snap.Day
	e.speed = snap.Speed
	e.dayAcc = snap.DayAcc
	e.wasteByIsland = snap.WasteByIsland
	if e.wasteByIsland == nil {
		e.wasteByIsland = make(map[int]float64)
	}
	e.pendingBurials = snap.PendingBurials
	if e.pendingBurials == nil {
		e.pendingBurials = make(map[int]int)
	}
	e.animals, e.nextAnimalID = snap.Animals, max(1, snap.NextAnimalID)
	e.wildGrass = snap.WildGrass
	e.wildlifeIncidents = snap.WildlifeIncidents
	e.wildCarrion = snap.WildCarrion
	e.wildlifeEvents, e.wildlifeHistory = snap.WildlifeEvents, snap.WildlifeHistory
	e.habitatDisturbance, e.insectPatches = snap.HabitatDisturbance, snap.InsectPatches
	e.indexWildlifeCoastsLocked()
	e.indexOwnedWildlifeLocked()
	if e.wildGrass == nil {
		e.wildGrass = make(map[int]grassUse)
	}
	for _, animal := range e.animals {
		e.nextAnimalID = max(e.nextAnimalID, animal.ID+1)
		if animal.Brain.Random == 0 {
			// Give existing wildlife a sex and a brain without introducing new founders.
			e.initAnimalBrainLocked(animal)
			animal.AgeDays = kindForAnimal(animal.Species).maturity
			animal.Generation = 1
			if animal.OwnerID > 0 {
				animal.DomesticGeneration = 1
			}
		}
	}
	e.rng = rand.New(rand.NewSource(e.world.Seed + 1337 + int64(e.tick)))

	e.nextCitizenID = snap.NextCitizenID
	e.nextBuildingID = snap.NextBuildingID
	e.nextExpeditionID = max(1, snap.NextExpeditionID)
	e.voyagesPlanned, e.settlersMoved, e.rivalryDeaths = snap.VoyagesPlanned, snap.SettlersMoved, snap.RivalryDeaths
	e.voyagesDeparted, e.voyagesReturned = snap.VoyagesDeparted, snap.VoyagesReturned
	e.voyageOutcome, e.settlementFounders = snap.VoyageOutcome, snap.SettlementFounders
	e.citizens = snap.Citizens
	e.buildings = snap.Buildings
	for _, b := range e.buildings {
		if b.Kind == "hut" && b.Level == 2 && b.Architecture == "" {
			b.Architecture = "stone"
		}
	}

	e.citizenByID = make(map[int]*Citizen, len(e.citizens))
	for _, c := range e.citizens {
		e.nextCitizenID = max(e.nextCitizenID, c.ID+1)
	}
	for _, c := range e.citizens {
		// Legacy saves could assign the same ID to births within one day.
		if e.citizenByID[c.ID] != nil {
			c.ID = e.nextCitizenID
			e.nextCitizenID++
		}
		e.nextExpeditionID = max(e.nextExpeditionID, c.ExpeditionID+1)
		if c.Mind == nil || c.Mind.Random == 0 {
			c.Mind = newCitizenMind(e.world.Seed, c.ID)
			if !c.OnBoat && c.ExpeditionID > 0 {
				c.ExpeditionID, c.HasTarget = 0, false
				c.ClearGoal()
			}
		}
		if c.Generation <= 0 {
			c.Generation = 1
		}
		if c.Genome.isZero() {
			c.Genome = deriveGenomeFromTraits(c.Traits)
		}
		if snap.Version < 9 && c.Leisure == 0 {
			c.Leisure = 75
		}
		c.Indoors = false
		c.IndoorBuildingID = 0
		c.IndoorPlace = ""
		e.citizenByID[c.ID] = c
	}

	e.namesByID = snap.NamesByID
	if e.namesByID == nil {
		e.namesByID = make(map[int]string, len(e.citizens))
	}
	for _, c := range e.citizens {
		e.namesByID[c.ID] = c.FullName()
	}

	e.buildingByID = make(map[int]*Building, len(e.buildings))
	e.buildingByTile = make(map[int]*Building, len(e.buildings))
	for _, b := range e.buildings {
		b.Occupants = nil
		if b.Kind == "farm" && b.LastFarmWork == 0 && !b.Fallow {
			b.LastFarmWork = e.tick
		}
		e.buildingByID[b.ID] = b
		e.buildingByTile[b.Y*e.world.Width+b.X] = b
	}
	for _, c := range e.citizens {
		if c.HomeID > 0 {
			if b := e.buildingByID[c.HomeID]; b != nil && isResidentialKind(b.Kind) && b.IslandID == c.IslandID {
				b.Occupants = append(b.Occupants, c.ID)
			} else {
				c.HomeID = 0
			}
		}
	}

	e.roads = snap.Roads
	e.roadByTile = make(map[int]*Road, len(e.roads))
	for _, r := range e.roads {
		e.roadByTile[r.Y*e.world.Width+r.X] = r
		if r.Bridge {
			e.world.SetBridge(r.X, r.Y, true)
		}
	}
	e.vehicles = nil
	e.nextVehicleID = 1
	e.initTransitLocked()

	e.crudeByIsland = snap.CrudeByIsland
	if e.crudeByIsland == nil {
		e.crudeByIsland = make(map[int]float64)
	}
	e.fuelByIsland = snap.FuelByIsland
	if e.fuelByIsland == nil {
		e.fuelByIsland = make(map[int]float64)
	}
	e.woodByIsland = snap.WoodByIsland
	if e.woodByIsland == nil {
		e.woodByIsland = make(map[int]float64)
	}
	e.stoneByIsland = snap.StoneByIsland
	if e.stoneByIsland == nil {
		e.stoneByIsland = make(map[int]float64)
	}
	e.crimeByIsland = snap.CrimeByIsland
	if e.crimeByIsland == nil {
		e.crimeByIsland = make(map[int]float64)
	}

	e.totalBirths = snap.TotalBirths
	e.totalDeaths = snap.TotalDeaths
	e.knowledge = snap.Knowledge
	e.era = snap.Era
	e.spawnX = snap.SpawnX
	e.spawnY = snap.SpawnY

	e.techUnlocked = snap.TechUnlocked
	e.islandPractices = snap.IslandPractices
	e.techProgress = snap.TechProgress
	e.lastStudyTick = snap.LastStudyTick
	if e.lastStudyTick == nil {
		e.lastStudyTick = make(map[string]uint64)
	}
	e.researchEvidence = snap.ResearchEvidence
	if e.researchEvidence == nil {
		e.researchEvidence = make(map[int]map[string]float64)
	}
	e.dailyResearchEffort = make(map[string]float64)
	if snap.Version < 6 && len(e.techUnlocked) == 0 {
		if e.era == 2 {
			e.era = EraIndustrial
		} else if e.era == 3 {
			e.era = EraModern
		}
	}
	e.hydrateLegacyTechsLocked()

	e.religions = snap.Religions
	e.nextReligionID = snap.NextReligionID
	e.hydrateReligionsLocked()

	e.founderGenome = snap.FounderGenome
	e.genomeHistory = snap.GenomeHistory
	if e.founderGenome.isZero() && len(e.citizens) > 0 {
		e.captureFounderGenomeLocked()
	}

	e.polities = snap.Polities
	e.islandPolity = snap.IslandPolity
	e.nextPolityID = snap.NextPolityID

	e.relations = snap.Relations
	e.wars = snap.Wars
	e.nextWarID = snap.NextWarID
	e.totalWarDead = snap.TotalWarDead
	e.atomicStrikes = snap.AtomicStrikes

	e.islandAnchors = snap.IslandAnchors
	if e.islandAnchors == nil {
		e.islandAnchors = make(map[int][2]int)
	}
	if _, ok := e.islandAnchors[1]; !ok {
		e.islandAnchors[1] = [2]int{e.spawnX, e.spawnY}
	}
	e.hydrateFortificationsLocked()
	e.clearFencedWildlifeLocked(e.wildlifeBarriersLocked())

	e.gdpWindow = snap.GDPWindow
	e.crimeWindow = snap.CrimeWindow
	e.birthWindow = snap.BirthWindow
	e.deathWindow = snap.DeathWindow
	e.windowIdx = snap.WindowIdx % DaysPerYear
	e.deathAges = snap.DeathAges

	e.chronicle = snap.Chronicle
	e.nextChronID = snap.NextChronID
	e.history = snap.History
	e.milestones = snap.Milestones
	if e.milestones == nil {
		e.milestones = make(map[string]int)
	}
	e.discoveredIslands = snap.DiscoveredIslands
	if e.discoveredIslands == nil {
		e.discoveredIslands = map[int]bool{1: true}
	}
	for isl := range e.discoveredIslands {
		e.world.RevealIsland(isl)
	}
	e.hydratePolitiesLocked()
	e.hydrateDiplomacyLocked()

	e.recentEvents = snap.RecentEvents
	e.pendingRevealed = nil

	e.resetAnomaliesLocked()
	for _, saved := range snap.Anomalies {
		if slot, ok := e.anomalyByID[saved.ID]; ok {
			slot.active = saved.Active
			slot.daysLeft = saved.DaysLeft
			slot.totalDays = saved.TotalDays
		}
	}

	if len(e.roads) == 0 && len(e.buildings) > 0 {
		e.rebuildRoadsForExistingBuildingsLocked()
	} else {
		e.upgradeRoadsLocked()
		e.pruneOrphanRoadsLocked()
	}
	if len(e.insectPatches) != insectColumns(e.world.Width)*insectColumns(e.world.Height) {
		e.initInsectPatchesLocked()
	}
	e.roadsDirty = true
	e.lastSimAt = time.Now().UTC()
	e.dirty = false
	return nil
}

func (e *Engine) CatchUp(elapsed time.Duration) (int, time.Duration) {
	if elapsed <= 0 {
		return 0, 0
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if e.speed == 0 {
		e.lastSimAt = time.Now().UTC()
		return 0, 0
	}

	effSpeed := e.speed
	if effSpeed > 10 {
		effSpeed = 10
	}
	days := int(elapsed.Seconds() * 2.0 * float64(effSpeed))
	maxDays := e.maxCatchUpDays
	if maxDays <= 0 {
		maxDays = DefaultMaxCatchUpDays
	}
	if days > maxDays {
		days = maxDays
	}
	if days <= 0 {
		e.lastSimAt = time.Now().UTC()
		return 0, 0
	}

	start := time.Now()
	for i := 0; i < days; i++ {
		e.stepAcceleratedDayLocked()
	}
	e.pendingRevealed = nil
	e.lastSimAt = time.Now().UTC()
	e.dirty = true

	if days >= 90 {
		e.addChronicleLocked(
			"society",
			fmt.Sprintf("Time marched on while unobserved (%.1f years simulated).", float64(days)/float64(DaysPerYear)),
		)
	}
	return days, time.Since(start)
}
