package sim

import (
	"sort"

	"islandsim/internal/world"
)

const wildlifeHistoryYears = 200

type WildlifeEvents struct {
	Births     int `json:"births"`
	OldAge     int `json:"oldAge"`
	Starvation int `json:"starvation"`
	Predation  int `json:"predation"`
	Hunting    int `json:"hunting"`
	Travel     int `json:"travel"`
	Arrivals   int `json:"arrivals"`
	Departures int `json:"departures"`
}

type WildlifePopulation struct {
	Species        string `json:"species"`
	Island         int    `json:"island"`
	Count          int    `json:"count"`
	FertileMales   int    `json:"fertileMales"`
	FertileFemales int    `json:"fertileFemales"`
	Hungry         int    `json:"hungry"`
	WildlifeEvents
}

type WildlifeYear struct {
	Year        int                  `json:"year"`
	Populations []WildlifePopulation `json:"populations"`
}

type WildlifeReport struct {
	Current  WildlifeYear            `json:"current"`
	History  []WildlifeYear          `json:"history"`
	Habitats []WildlifeHabitatReport `json:"habitats"`
}

const (
	wildlifeBirth = iota
	wildlifeOldAge
	wildlifeStarvation
	wildlifePredation
	wildlifeHunting
	wildlifeTravel
	wildlifeArrival
	wildlifeDeparture
)

func (e *Engine) recordWildlifeEventLocked(a *Animal, event int) {
	e.recordWildlifeEventAtLocked(a.Species, e.wildlifeIslandLocked(a), event)
}

func (e *Engine) recordWildlifeEventAtLocked(species string, island, event int) {
	if e.wildlifeEvents == nil {
		e.wildlifeEvents = make(map[int]map[string]WildlifeEvents)
	}
	bySpecies := e.wildlifeEvents[island]
	if bySpecies == nil {
		bySpecies = make(map[string]WildlifeEvents)
		e.wildlifeEvents[island] = bySpecies
	}
	row := bySpecies[species]
	switch event {
	case wildlifeBirth:
		row.Births++
	case wildlifeOldAge:
		row.OldAge++
	case wildlifeStarvation:
		row.Starvation++
	case wildlifePredation:
		row.Predation++
	case wildlifeHunting:
		row.Hunting++
	case wildlifeTravel:
		row.Travel++
	case wildlifeArrival:
		row.Arrivals++
	case wildlifeDeparture:
		row.Departures++
	}
	bySpecies[species] = row
}

func (e *Engine) recordWildlifeMoveLocked(a *Animal, from, to int) {
	if from != to {
		e.recordWildlifeEventAtLocked(a.Species, from, wildlifeDeparture)
		e.recordWildlifeEventAtLocked(a.Species, to, wildlifeArrival)
	}
}

func (e *Engine) wildlifeIslandLocked(a *Animal) int {
	if a.Brain.Dispersal != nil && a.Brain.Dispersal.OriginIsland > 0 && kindForAnimal(a.Species).class == "bird" {
		return a.Brain.Dispersal.OriginIsland
	}
	if a.IslandID > 0 {
		return a.IslandID
	}
	i := a.Y*e.world.Width + a.X
	if e.world.At(a.X, a.Y) != nil && i < len(e.wildlifeCoasts) {
		return e.wildlifeCoasts[i]
	}
	return 0
}

// Associate coastal water with its nearest island while retaining an open-sea category.
func (e *Engine) indexWildlifeCoastsLocked() {
	size := len(e.world.Tiles)
	e.wildlifeCoasts = make([]int, size)
	distances := make([]uint8, size)
	queue := make([]int, 0, size)
	for i, tile := range e.world.Tiles {
		if tile.IslandID > 0 && tile.Biome > world.BiomeShallowWater {
			e.wildlifeCoasts[i] = tile.IslandID
			queue = append(queue, i)
		}
	}
	for next := 0; next < len(queue); next++ {
		i := queue[next]
		if distances[i] >= 9 {
			continue
		}
		tile := &e.world.Tiles[i]
		for _, step := range [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
			t := e.world.At(tile.X+step[0], tile.Y+step[1])
			if t == nil || t.Biome > world.BiomeShallowWater {
				continue
			}
			key := t.Y*e.world.Width + t.X
			if e.wildlifeCoasts[key] == 0 {
				e.wildlifeCoasts[key] = e.wildlifeCoasts[i]
				distances[key] = distances[i] + 1
				queue = append(queue, key)
			}
		}
	}
}

func (e *Engine) wildlifePopulationLocked() []WildlifePopulation {
	type key struct {
		island  int
		species string
	}
	rows := make(map[key]*WildlifePopulation)
	for island, bySpecies := range e.wildlifeEvents {
		for species, events := range bySpecies {
			rows[key{island, species}] = &WildlifePopulation{Species: species, Island: island, WildlifeEvents: events}
		}
	}
	for _, a := range e.animals {
		if a.Brain.Health <= 0 {
			continue
		}
		index := key{e.wildlifeIslandLocked(a), a.Species}
		row := rows[index]
		if row == nil {
			row = &WildlifePopulation{Species: index.species, Island: index.island}
			rows[index] = row
		}
		row.Count++
		if a.Brain.Satiety < 30 {
			row.Hungry++
		}
		if a.AgeDays >= kindForAnimal(a.Species).maturity && a.Brain.Health >= 55 && a.Brain.Satiety >= 42 && !a.Traveling && a.Brain.Dispersal == nil {
			if a.Sex == "female" {
				row.FertileFemales++
			} else if a.Sex == "male" {
				row.FertileMales++
			}
		}
	}
	out := make([]WildlifePopulation, 0, len(rows))
	for _, row := range rows {
		out = append(out, *row)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Island == out[j].Island {
			return out[i].Species < out[j].Species
		}
		return out[i].Island < out[j].Island
	})
	return out
}

func (e *Engine) closeWildlifeYearLocked() {
	e.wildlifeHistory = append(e.wildlifeHistory, WildlifeYear{Year: e.year, Populations: e.wildlifePopulationLocked()})
	if len(e.wildlifeHistory) > wildlifeHistoryYears {
		e.wildlifeHistory = e.wildlifeHistory[len(e.wildlifeHistory)-wildlifeHistoryYears:]
	}
	e.wildlifeEvents = nil
}

func (e *Engine) WildlifeReport(species string, island int) WildlifeReport {
	e.mu.RLock()
	defer e.mu.RUnlock()
	filter := func(rows []WildlifePopulation) []WildlifePopulation {
		out := make([]WildlifePopulation, 0, len(rows))
		for _, row := range rows {
			if (species == "" || row.Species == species) && (island < 0 || row.Island == island) {
				out = append(out, row)
			}
		}
		return out
	}
	report := WildlifeReport{Current: WildlifeYear{Year: e.year, Populations: filter(e.wildlifePopulationLocked())}}
	report.Habitats = e.wildlifeHabitatReportLocked()
	for _, record := range e.wildlifeHistory {
		report.History = append(report.History, WildlifeYear{Year: record.Year, Populations: filter(record.Populations)})
	}
	return report
}
