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

	NextCitizenID  int            `json:"nextCitizenId"`
	NextBuildingID int            `json:"nextBuildingId"`
	Citizens       []*Citizen     `json:"citizens"`
	NamesByID      map[int]string `json:"namesById"`
	Buildings      []*Building    `json:"buildings"`
	Roads          []*Road        `json:"roads"`

	CrudeByIsland map[int]float64 `json:"crudeByIsland"`
	FuelByIsland  map[int]float64 `json:"fuelByIsland"`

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
		Version:           3,
		SavedAt:           time.Now().UTC(),
		World:             e.world,
		Tick:              e.tick,
		Year:              e.year,
		Day:               e.day,
		Speed:             e.speed,
		DayAcc:            e.dayAcc,
		NextCitizenID:     e.nextCitizenID,
		NextBuildingID:    e.nextBuildingID,
		Citizens:          e.citizens,
		NamesByID:         e.namesByID,
		Buildings:         e.buildings,
		Roads:             e.roads,
		CrudeByIsland:     e.crudeByIsland,
		FuelByIsland:      e.fuelByIsland,
		TotalBirths:       e.totalBirths,
		TotalDeaths:       e.totalDeaths,
		Knowledge:         e.knowledge,
		Era:               e.era,
		SpawnX:            e.spawnX,
		SpawnY:            e.spawnY,
		GDPWindow:         e.gdpWindow,
		CrimeWindow:       e.crimeWindow,
		BirthWindow:       e.birthWindow,
		DeathWindow:       e.deathWindow,
		WindowIdx:         e.windowIdx,
		DeathAges:         e.deathAges,
		Chronicle:         e.chronicle,
		NextChronID:       e.nextChronID,
		History:           e.history,
		Milestones:        e.milestones,
		DiscoveredIslands: e.discoveredIslands,
		RecentEvents:      e.recentEvents,
		Anomalies:         anoms,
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
	e.tick = snap.Tick
	e.year = snap.Year
	e.day = snap.Day
	e.speed = snap.Speed
	e.dayAcc = snap.DayAcc
	e.rng = rand.New(rand.NewSource(e.world.Seed + 1337 + int64(e.tick)))

	e.nextCitizenID = snap.NextCitizenID
	e.nextBuildingID = snap.NextBuildingID
	e.citizens = snap.Citizens
	e.buildings = snap.Buildings

	e.citizenByID = make(map[int]*Citizen, len(e.citizens))
	for _, c := range e.citizens {
		e.citizenByID[c.ID] = c
	}

	e.namesByID = snap.NamesByID
	if e.namesByID == nil {
		e.namesByID = make(map[int]string, len(e.citizens))
		for _, c := range e.citizens {
			e.namesByID[c.ID] = c.FullName()
		}
	}

	e.buildingByID = make(map[int]*Building, len(e.buildings))
	e.buildingByTile = make(map[int]*Building, len(e.buildings))
	for _, b := range e.buildings {
		b.Occupants = nil
		e.buildingByID[b.ID] = b
		e.buildingByTile[b.Y*e.world.Width+b.X] = b
	}
	for _, c := range e.citizens {
		if c.HomeID > 0 {
			if b := e.buildingByID[c.HomeID]; b != nil {
				b.Occupants = append(b.Occupants, c.ID)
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

	e.crudeByIsland = snap.CrudeByIsland
	if e.crudeByIsland == nil {
		e.crudeByIsland = make(map[int]float64)
	}
	e.fuelByIsland = snap.FuelByIsland
	if e.fuelByIsland == nil {
		e.fuelByIsland = make(map[int]float64)
	}

	e.totalBirths = snap.TotalBirths
	e.totalDeaths = snap.TotalDeaths
	e.knowledge = snap.Knowledge
	e.era = snap.Era
	e.spawnX = snap.SpawnX
	e.spawnY = snap.SpawnY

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

	if len(e.roads) == 0 {
		e.rebuildRoadsForExistingBuildingsLocked()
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
		e.stepDayLocked()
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
