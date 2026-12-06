package sim

import (
	"fmt"
	"math"
	"sort"
)

const (
	MaxHistorySamples = 200 // 50 simulated years of seasonal snapshots
	MaxChronicleSize  = 250
	MaxDeathAgeWindow = 60
)

type ChronicleEntry struct {
	ID       int    `json:"id"`
	Year     int    `json:"year"`
	Day      int    `json:"day"`
	Category string `json:"cat"` // "era", "colony", "economy", "faith", "society"
	Text     string `json:"text"`
}

type HistorySample struct {
	Year        int     `json:"y"`
	Day         int     `json:"d"`
	Pop         int     `json:"pop"`
	GDP         int     `json:"gdp"`
	Gini        float64 `json:"gini"`
	CrimeRate   float64 `json:"crime"`
	FaithPct    int     `json:"faith"`
	Happiness   int     `json:"happy"`
	AvgLifespan float64 `json:"life"`
}

type ProfessionCount struct {
	Code  int    `json:"code"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type AnalyticsPayload struct {
	Year        int               `json:"year"`
	Day         int               `json:"day"`
	Stats       PopStats          `json:"stats"`
	Professions []ProfessionCount `json:"professions"`
	History     []HistorySample   `json:"history"`
	Chronicle   []ChronicleEntry  `json:"chronicle"`
}

func (e *Engine) addChronicleLocked(category, text string) {
	e.nextChronID++
	e.chronicle = append(e.chronicle, ChronicleEntry{
		ID:       e.nextChronID,
		Year:     e.year,
		Day:      e.day,
		Category: category,
		Text:     text,
	})
	if len(e.chronicle) > MaxChronicleSize {
		e.chronicle = e.chronicle[len(e.chronicle)-MaxChronicleSize:]
	}

	// Keep the compact bottom-right ticker synced with the latest events.
	entry := fmt.Sprintf("Y%d: %s", e.year, text)
	e.recentEvents = append(e.recentEvents, entry)
	if len(e.recentEvents) > 6 {
		e.recentEvents = e.recentEvents[len(e.recentEvents)-6:]
	}
}

func (e *Engine) computeAvgLifespanLocked() float64 {
	if len(e.deathAges) == 0 {
		return 0
	}
	sum := 0.0
	for _, a := range e.deathAges {
		sum += a
	}
	return math.Round((sum/float64(len(e.deathAges)))*10) / 10
}

func (e *Engine) computeAnnualBirthsLocked() int {
	sum := 0
	for _, v := range e.birthWindow {
		sum += v
	}
	return sum
}

func (e *Engine) computeAnnualDeathsLocked() int {
	sum := 0
	for _, v := range e.deathWindow {
		sum += v
	}
	return sum
}

func (e *Engine) computePopStatsLocked() PopStats {
	faithSum := 0.0
	happySum := 0.0
	criminals := 0
	boats := 0

	for _, c := range e.citizens {
		faithSum += c.Traits.Faith
		happySum += c.Happiness
		if c.Profession == ProfCriminal {
			criminals++
		}
		if c.OnBoat {
			boats++
		}
	}

	faithPct := 0
	happyPct := 0
	if len(e.citizens) > 0 {
		faithPct = int(math.Round((faithSum / float64(len(e.citizens))) * 100))
		happyPct = int(math.Round(happySum / float64(len(e.citizens))))
	}

	return PopStats{
		Population:  len(e.citizens),
		Buildings:   len(e.buildings),
		Births:      e.totalBirths,
		Deaths:      e.totalDeaths,
		BirthsYear:  e.computeAnnualBirthsLocked(),
		DeathsYear:  e.computeAnnualDeathsLocked(),
		AvgLifespan: e.computeAvgLifespanLocked(),
		Knowledge:   int(math.Floor(e.knowledge)),
		Era:         e.era,
		EraName:     eraName(e.era),
		GDP:         e.computeAnnualGDPLocked(),
		Gini:        e.computeGiniLocked(),
		CrimeRate:   e.computeCrimeRateLocked(),
		FaithPct:    faithPct,
		Happiness:   happyPct,
		Criminals:   criminals,
		Boats:       boats,
		Colonies:    len(e.discoveredIslands),
	}
}

func (e *Engine) recordHistorySampleLocked() {
	s := e.computePopStatsLocked()
	e.history = append(e.history, HistorySample{
		Year:        e.year,
		Day:         e.day,
		Pop:         s.Population,
		GDP:         s.GDP,
		Gini:        s.Gini,
		CrimeRate:   s.CrimeRate,
		FaithPct:    s.FaithPct,
		Happiness:   s.Happiness,
		AvgLifespan: s.AvgLifespan,
	})
	if len(e.history) > MaxHistorySamples {
		e.history = e.history[len(e.history)-MaxHistorySamples:]
	}
}

func (e *Engine) checkMilestonesLocked() {
	pop := len(e.citizens)

	if pop == 0 {
		if _, done := e.milestones["extinct"]; !done {
			e.milestones["extinct"] = e.year
			e.addChronicleLocked("society", "The last citizen perished. The archipelago fell silent.")
		}
		return
	}

	for _, tier := range []int{50, 100, 200, 300, 400} {
		key := fmt.Sprintf("pop_%d", tier)
		if pop >= tier {
			if _, done := e.milestones[key]; !done {
				e.milestones[key] = e.year
				e.addChronicleLocked("society", fmt.Sprintf("Civilization population surpassed %d citizens!", tier))
			}
		}
	}

	// Periodic macro alerts checked once per month with cooldowns to avoid spam.
	if e.tick%30 != 0 {
		return
	}

	crime := e.computeCrimeRateLocked()
	if crime >= 18.0 && e.year-e.milestones["crime_wave"] >= 15 {
		e.milestones["crime_wave"] = e.year
		e.addChronicleLocked("society", fmt.Sprintf("Crime wave grips the islands (%.1f thefts / 100 pop).", crime))
	}

	gini := e.computeGiniLocked()
	if gini >= 0.48 && e.year-e.milestones["inequality"] >= 20 {
		e.milestones["inequality"] = e.year
		e.addChronicleLocked("economy", fmt.Sprintf("Stark wealth divide emerged (Gini %.2f).", gini))
	}

	faithSum := 0.0
	for _, c := range e.citizens {
		faithSum += c.Traits.Faith
	}
	faithPct := int(math.Round((faithSum / float64(pop)) * 100))
	if faithPct >= 70 && e.year-e.milestones["revival"] >= 20 {
		e.milestones["revival"] = e.year
		e.addChronicleLocked("faith", fmt.Sprintf("A religious revival swept the islands (%d%% avg faith).", faithPct))
	}
}

// Analytics returns the full dashboard payload on demand via GET /api/analytics.
func (e *Engine) Analytics() AnalyticsPayload {
	e.mu.RLock()
	defer e.mu.RUnlock()

	counts := make(map[Profession]int)
	for _, c := range e.citizens {
		counts[c.Profession]++
	}

	profs := make([]ProfessionCount, 0, len(counts))
	for p, n := range counts {
		profs = append(profs, ProfessionCount{
			Code:  int(p),
			Name:  p.String(),
			Count: n,
		})
	}
	sort.Slice(profs, func(i, j int) bool {
		if profs[i].Count != profs[j].Count {
			return profs[i].Count > profs[j].Count
		}
		return profs[i].Code < profs[j].Code
	})

	hist := make([]HistorySample, len(e.history))
	copy(hist, e.history)

	chron := make([]ChronicleEntry, len(e.chronicle))
	copy(chron, e.chronicle)

	return AnalyticsPayload{
		Year:        e.year,
		Day:         e.day,
		Stats:       e.computePopStatsLocked(),
		Professions: profs,
		History:     hist,
		Chronicle:   chron,
	}
}
