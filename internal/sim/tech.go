package sim

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const (
	EraTribal = iota
	EraAgrarian
	EraMedieval
	EraIndustrial
	EraModern
	EraFuture
)

func eraName(era int) string {
	switch era {
	case EraAgrarian:
		return "Agrarian"
	case EraMedieval:
		return "Medieval"
	case EraIndustrial:
		return "Industrial"
	case EraModern:
		return "Modern"
	case EraFuture:
		return "Future"
	default:
		return "Tribal"
	}
}

// TechDef describes one discoverable breakthrough in the 6-Era graph.
type TechDef struct {
	ID       string
	Name     string
	Era      int
	Category string // survival, food, civic, maritime, industry, science, culture
	Cost     float64
	Prereqs  []string
	Domains  []string // citizen activity domains that inspire this tech
	Unlocks  string
}

// TechRecord stores when and by whom a technology was discovered.
type TechRecord struct {
	Year       int    `json:"year"`
	Discoverer string `json:"discoverer"`
	IslandID   int    `json:"islandId,omitempty"`
}

// TechStatus is serialized to /api/analytics for the Tech Tree & Era Timeline UI.
type TechStatus struct {
	RequiredEra  string   `json:"requiredEra,omitempty"`
	EraBlockedOn []int    `json:"eraBlockedOn,omitempty"`
	OriginIsland int      `json:"originIsland,omitempty"`
	KnownOn      []int    `json:"knownOn,omitempty"`
	ReadyOn      []int    `json:"readyOn,omitempty"`
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Era          int      `json:"era"`
	EraName      string   `json:"eraName"`
	Category     string   `json:"cat"`
	Cost         float64  `json:"cost"`
	Progress     float64  `json:"progress"`
	Pct          int      `json:"pct"`
	Unlocked     bool     `json:"unlocked"`
	Available    bool     `json:"available"`
	Researching  bool     `json:"researching"`
	Year         int      `json:"year,omitempty"`
	Discoverer   string   `json:"discoverer,omitempty"`
	Prereqs      []string `json:"prereqs,omitempty"`
	Unlocks      string   `json:"unlocks"`
}

var techCatalog = []TechDef{
	// --- Era 0: Tribal (5 techs) ---
	{
		ID: "fire_craft", Name: "Fire & Hearth", Era: EraTribal, Category: "survival",
		Cost: 14, Domains: []string{"forage", "wood_stone", "study"},
		Unlocks: "Warmth, cooking & early hearth research",
	},
	{
		ID: "stone_tools", Name: "Stone Tools", Era: EraTribal, Category: "survival",
		Cost: 18, Domains: []string{"forage", "wood_stone", "build"},
		Unlocks: "Improved timber, stone & food gathering",
	},
	{
		ID: "oral_tradition", Name: "Oral Tradition", Era: EraTribal, Category: "culture",
		Cost: 20, Prereqs: []string{"fire_craft"}, Domains: []string{"social", "study"},
		Unlocks: "Slower oral-memory decay & shared storytelling",
	},
	{
		ID: "dugout_canoes", Name: "Dugout Canoes", Era: EraTribal, Category: "maritime",
		Cost: 22, Prereqs: []string{"stone_tools"}, Domains: []string{"sail_coast", "wood_stone", "forage"},
		Unlocks: "River canoes & coastal water travel",
	},
	{
		ID: "domestication", Name: "Crop Domestication", Era: EraTribal, Category: "food",
		Cost: 26, Prereqs: []string{"stone_tools"}, Domains: []string{"forage", "farm"},
		Unlocks: "Early garden plots & cultivated crops",
	},

	// --- Era 1: Agrarian (6 techs) ---
	{
		ID: "agriculture", Name: "Plow Agriculture", Era: EraAgrarian, Category: "food",
		Cost: 34, Prereqs: []string{"domestication"}, Domains: []string{"farm", "forage"},
		Unlocks: "High-yield plowed wheat farms",
	},
	{
		ID: "masonry", Name: "Stone Masonry", Era: EraAgrarian, Category: "civic",
		Cost: 36, Prereqs: []string{"stone_tools"}, Domains: []string{"build", "wood_stone"},
		Unlocks: "Stone houses (Lvl 2), civic masonry & stone walls",
	},
	{
		ID: "currency", Name: "Trade & Currency", Era: EraAgrarian, Category: "civic",
		Cost: 38, Prereqs: []string{"domestication"}, Domains: []string{"trade", "social"},
		Unlocks: "Market squares & organized commerce",
	},
	{
		ID: "wheel", Name: "Wheel & Carts", Era: EraAgrarian, Category: "industry",
		Cost: 36, Prereqs: []string{"stone_tools", "masonry"}, Domains: []string{"build", "trade", "farm"},
		Unlocks: "Road carts & heavy cargo hauling",
	},
	{
		ID: "sailing", Name: "Timber Sailboats", Era: EraAgrarian, Category: "maritime",
		Cost: 42, Prereqs: []string{"dugout_canoes", "fire_craft"}, Domains: []string{"sail_coast", "build", "study"},
		Unlocks: "Coastal Docks & ocean colonization voyages",
	},
	{
		ID: "writing", Name: "Writing Systems", Era: EraAgrarian, Category: "science",
		Cost: 48, Prereqs: []string{"oral_tradition", "currency"}, Domains: []string{"study", "social", "trade"},
		Unlocks: "Schools & ends Tribal oral-memory loss",
	},

	// --- Era 2: Medieval (6 techs) ---
	{
		ID: "metallurgy", Name: "Iron Metallurgy", Era: EraMedieval, Category: "industry",
		Cost: 65, Prereqs: []string{"masonry", "fire_craft"}, Domains: []string{"wood_stone", "build", "industry"},
		Unlocks: "Blacksmithing, iron tools & forged steel",
	},
	{
		ID: "engineering", Name: "Windmills & Arches", Era: EraMedieval, Category: "civic",
		Cost: 72, Prereqs: []string{"wheel", "masonry"}, Domains: []string{"build", "farm"},
		Unlocks: "Windmills, stone arch bridges & estate farms",
	},
	{
		ID: "civic_law", Name: "Civic Law & Guilds", Era: EraMedieval, Category: "civic",
		Cost: 75, Prereqs: []string{"writing", "currency"}, Domains: []string{"trade", "social", "study"},
		Unlocks: "Council halls, town watchhouses, guilds & parks",
	},
	{
		ID: "caravels", Name: "Oceanic Caravels", Era: EraMedieval, Category: "maritime",
		Cost: 82, Prereqs: []string{"sailing", "metallurgy"}, Domains: []string{"sail_coast", "study"},
		Unlocks: "1500s ocean ships & stone Sailports",
	},
	{
		ID: "scholarship", Name: "Universities", Era: EraMedieval, Category: "science",
		Cost: 85, Prereqs: []string{"writing"}, Domains: []string{"study", "social"},
		Unlocks: "Higher learning, Cathedrals & advanced science",
	},
	{
		ID: "printing_press", Name: "Printing Press", Era: EraMedieval, Category: "science",
		Cost: 95, Prereqs: []string{"writing", "metallurgy"}, Domains: []string{"study", "industry", "trade"},
		Unlocks: "Permanent knowledge preservation & rapid discovery",
	},

	// --- Era 3: Industrial (6 techs) ---
	{
		ID: "sanitation_fire", Name: "Urban Services", Era: EraIndustrial, Category: "civic",
		Cost: 110, Prereqs: []string{"civic_law", "engineering"}, Domains: []string{"build", "heal"},
		Unlocks: "Fire watches & Brick Apartments (Lvl 3)",
	},
	{
		ID: "medicine", Name: "Modern Medicine", Era: EraIndustrial, Category: "survival",
		Cost: 115, Prereqs: []string{"scholarship"}, Domains: []string{"heal", "study"},
		Unlocks: "Hospitals & strong epidemic resistance",
	},
	{
		ID: "steam_power", Name: "Steam Power", Era: EraIndustrial, Category: "industry",
		Cost: 125, Prereqs: []string{"metallurgy", "engineering", "printing_press"}, Domains: []string{"industry", "build", "study"},
		Unlocks: "Factories, mechanized output & Steamships",
	},
	{
		ID: "oil_drilling", Name: "Oil Drilling", Era: EraIndustrial, Category: "industry",
		Cost: 130, Prereqs: []string{"steam_power"}, Domains: []string{"industry", "wood_stone", "study"},
		Unlocks: "Oil Pumpjacks & crude oil extraction",
	},
	{
		ID: "combustion", Name: "Combustion & Refining", Era: EraIndustrial, Category: "industry",
		Cost: 135, Prereqs: []string{"oil_drilling"}, Domains: []string{"industry", "trade", "study"},
		Unlocks: "Gas Stations, asphalt avenues & motorized cars",
	},
	{
		ID: "electricity", Name: "Electrification", Era: EraIndustrial, Category: "science",
		Cost: 145, Prereqs: []string{"steam_power", "scholarship"}, Domains: []string{"study", "industry"},
		Unlocks: "Energy Towers, city power grids & streetlights",
	},

	// --- Era 4: Modern (6 techs) ---
	{
		ID: "mass_culture", Name: "Mass Culture & Sports", Era: EraModern, Category: "culture",
		Cost: 175, Prereqs: []string{"electricity", "civic_law"}, Domains: []string{"social", "trade", "study"},
		Unlocks: "Theaters, Shopping Malls & Sports Stadiums",
	},
	{
		ID: "steel_framing", Name: "Steel Skyscrapers", Era: EraModern, Category: "civic",
		Cost: 185, Prereqs: []string{"electricity", "sanitation_fire"}, Domains: []string{"build", "industry"},
		Unlocks: "High-Rise Towers (Lvl 4) & Business Centers",
	},
	{
		ID: "hydroponics", Name: "Hydroponic Farming", Era: EraModern, Category: "food",
		Cost: 195, Prereqs: []string{"medicine", "electricity"}, Domains: []string{"farm", "study"},
		Unlocks: "Winter- & drought-proof Hydroponic Greenhouses",
	},
	{
		ID: "aviation", Name: "Powered Flight", Era: EraModern, Category: "maritime",
		Cost: 200, Prereqs: []string{"combustion", "electricity"}, Domains: []string{"sail_coast", "industry", "study"},
		Unlocks: "Airports & inter-island Airplanes",
	},
	{
		ID: "computing", Name: "Digital Computing", Era: EraModern, Category: "science",
		Cost: 220, Prereqs: []string{"electricity", "printing_press"}, Domains: []string{"study", "industry"},
		Unlocks: "Research Labs & accelerated modern science",
	},
	{
		ID: "nuclear_physics", Name: "Atomic Physics", Era: EraModern, Category: "science",
		Cost: 245, Prereqs: []string{"computing", "electricity"}, Domains: []string{"study", "industry"},
		Unlocks: "High-density energy & atomic capabilities",
	},

	// --- Era 5: Future (5 techs) ---
	{
		ID: "vtol_maglev", Name: "Maglev & VTOL Flight", Era: EraFuture, Category: "maritime",
		Cost: 300, Prereqs: []string{"aviation", "computing"}, Domains: []string{"sail_coast", "industry", "study"},
		Unlocks: "Hover/maglev vehicles & VTOL aircraft",
	},
	{
		ID: "fusion_power", Name: "Nuclear Fusion", Era: EraFuture, Category: "science",
		Cost: 310, Prereqs: []string{"nuclear_physics"}, Domains: []string{"study", "industry"},
		Unlocks: "Fusion Reactors & abundant clean power",
	},
	{
		ID: "arcology", Name: "Arcology Mega-Towers", Era: EraFuture, Category: "civic",
		Cost: 320, Prereqs: []string{"steel_framing", "hydroponics"}, Domains: []string{"build", "farm", "study"},
		Unlocks: "Arcology towers & vertical bio-farms",
	},
	{
		ID: "quantum_ai", Name: "Quantum AI", Era: EraFuture, Category: "science",
		Cost: 340, Prereqs: []string{"computing", "nuclear_physics"}, Domains: []string{"study"},
		Unlocks: "Quantum AI Hubs & peak societal coordination",
	},
	{
		ID: "orbital_launch", Name: "Orbital Spaceflight", Era: EraFuture, Category: "science",
		Cost: 390, Prereqs: []string{"fusion_power", "quantum_ai", "aviation"}, Domains: []string{"study", "industry", "sail_coast"},
		Unlocks: "Orbital Spaceport & off-world missions",
	},
}

var techByID map[string]TechDef

func init() {
	techByID = make(map[string]TechDef, len(techCatalog))
	for _, t := range techCatalog {
		techByID[t.ID] = t
	}
}

func (e *Engine) initTechStateLocked() {
	e.techUnlocked = make(map[string]TechRecord)
	e.islandPractices = make(map[int]map[string]bool)
	e.techProgress = make(map[string]float64)
	e.researchEvidence = make(map[int]map[string]float64)
	e.lastStudyTick = make(map[string]uint64)
	e.dailyResearchEffort = make(map[string]float64)
	e.era = EraTribal
	e.knowledge = 0
}

// hydrateLegacyTechsLocked upgrades pre-2.0 snapshots seamlessly based on their saved era.
func (e *Engine) hydrateLegacyTechsLocked() {
	if e.techUnlocked == nil {
		e.techUnlocked = make(map[string]TechRecord)
	}
	if e.techProgress == nil {
		e.techProgress = make(map[string]float64)
	}
	if len(e.techUnlocked) > 0 || e.era == EraTribal {
		e.syncKnowledgeMetricLocked()
		return
	}
	// Map legacy 4-era snapshots (0..3) into the 6-era numbering if saved under v<6.
	maxUnlockEra := e.era
	for _, def := range techCatalog {
		if def.Era <= maxUnlockEra {
			e.techUnlocked[def.ID] = TechRecord{Year: e.year, Discoverer: "Legacy Archive"}
		}
	}
	e.checkEraFromTechsLocked()
	e.syncKnowledgeMetricLocked()
}

func (e *Engine) hasTechLocked(id string) bool {
	if e.techUnlocked == nil {
		return false
	}
	_, ok := e.techUnlocked[id]
	return ok
}

func (e *Engine) canResearchTechLocked(id string) bool {
	if e.hasTechLocked(id) {
		return false
	}
	def, ok := techByID[id]
	if !ok {
		return false
	}
	for _, pre := range def.Prereqs {
		if !e.hasTechLocked(pre) {
			return false
		}
	}
	return true
}

// maxHomeLevelLocked ties residential density upgrades strictly to architectural discoveries.
func (e *Engine) maxHomeLevelLocked(island int) int {
	switch {
	case e.knowsPracticeLocked(island, "steel_framing") && e.knowsPracticeLocked(island, "masonry"):
		return 4
	case e.knowsPracticeLocked(island, "sanitation_fire") && e.knowsPracticeLocked(island, "masonry"):
		return 3
	case e.knowsPracticeLocked(island, "masonry"):
		return 2
	default:
		return 1
	}
}

func techMatchesDomain(def TechDef, domain string) bool {
	for _, d := range def.Domains {
		if d == domain {
			return true
		}
	}
	return false
}

func (e *Engine) unlockTechLocked(def TechDef, discoverer *Citizen) {
	if e.hasTechLocked(def.ID) {
		return
	}
	name := "Collective Effort"
	island := 0
	if discoverer != nil {
		name = discoverer.FullName()
		island = discoverer.IslandID
		discoverer.AddLog(e.year, fmt.Sprintf("Discovered %s!", def.Name))
		discoverer.Happiness = clamp(discoverer.Happiness+16, 0, 100)
		discoverer.Wealth += 15 + float64(def.Era)*10
	}

	e.techUnlocked[def.ID] = TechRecord{
		Year:       e.year,
		Discoverer: name,
		IslandID:   island,
	}
	delete(e.techProgress, def.ID)
	delete(e.lastStudyTick, def.ID)

	e.addChronicleLocked("era", fmt.Sprintf("Discovery: %s unlocked by %s (%s).", def.Name, name, def.Unlocks))
	e.checkEraFromTechsLocked()
	e.syncKnowledgeMetricLocked()
}

// Before Writing, a recent contributor's death can lose part of the oral work on their topic.
func (e *Engine) onCitizenDeathTechDecayLocked(c *Citizen) {
	if c == nil || c.LastStudyDay == 0 || c.LastStudyDay > e.tick || e.tick-c.LastStudyDay > DaysPerYear ||
		e.hasTechLocked("writing") {
		return
	}
	progress := e.techProgress[c.ResearchTopic]
	if progress <= 0.5 {
		return
	}
	loss := 0.8 + c.Traits.Curiosity*1.2
	if e.hasTechLocked("oral_tradition") {
		loss *= 0.55
	}
	lost := math.Min(progress*0.02, loss)
	e.techProgress[c.ResearchTopic] = progress - lost
	e.dailyResearchLoss += lost
}

// stepTechResearchLocked runs daily oral-memory decay (before Writing/Printing Press),
// checks era transitions, and syncs the derived knowledge metric.
func (e *Engine) stepTechResearchLocked() {
	if e.techUnlocked == nil {
		e.initTechStateLocked()
	}

	if e.tick%30 == 0 {
		for _, evidence := range e.researchEvidence {
			for domain, amount := range evidence {
				evidence[domain] = amount * 0.9
			}
		}
	}
	if !e.hasTechLocked("printing_press") {
		decay := 0.0
		if !e.hasTechLocked("writing") {
			// Pre-literate oral memory fades daily if nobody actively practices & shares it.
			decay = 0.00012
			if e.hasTechLocked("oral_tradition") {
				decay = 0.00005
			}
		} else {
			// Literate societies without Schools or Printing Press experience slow manuscript loss.
			schools := 0
			for _, b := range e.buildings {
				if b.Kind == "school" {
					schools++
				}
			}
			if schools == 0 {
				decay = 0.000025
			}
		}

		if decay > 0 {
			for id, prog := range e.techProgress {
				erosion := decay
				if last, studied := e.lastStudyTick[id]; studied && last <= e.tick && e.tick-last <= 30 {
					erosion *= 0.12
				}
				lost := prog * erosion
				e.techProgress[id] = prog - lost
				e.dailyResearchLoss += lost
			}
		}
	}

	e.checkEraFromTechsLocked()
	e.syncKnowledgeMetricLocked()
}

// checkEraFromTechsLocked advances the civilization Era only when at least 2 technologies
// belonging to the next Era have actually been discovered.
func (e *Engine) checkEraFromTechsLocked() {
	byEra := [6]int{}
	for id := range e.techUnlocked {
		if def, ok := techByID[id]; ok && def.Era >= 0 && def.Era < 6 {
			byEra[def.Era]++
		}
	}

	targetEra := EraTribal
	for era := EraAgrarian; era <= EraFuture; era++ {
		if byEra[era] >= 2 {
			targetEra = era
		}
	}

	if targetEra > e.era {
		e.era = targetEra
		e.upgradeRoadsLocked()
		switch e.era {
		case EraAgrarian:
			e.addChronicleLocked("era", "Agrarian Era reached — settled farming, stone homes, trade & early seafaring emerge!")
		case EraMedieval:
			e.addChronicleLocked("era", "Medieval Era reached — iron metallurgy, civic law, universities & ocean caravels emerge!")
		case EraIndustrial:
			e.addChronicleLocked("era", "Industrial Era reached — steam factories, oil, electricity & paved avenues emerge!")
		case EraModern:
			e.addChronicleLocked("era", "Modern Era reached — steel skyscrapers, computing, aviation & mass culture emerge!")
		case EraFuture:
			e.addChronicleLocked("era", "Future Era reached — fusion energy, quantum AI, arcologies & orbital launch emerge!")
		}
		e.notifyAnomaliesLocked(WorldEvent{Kind: "era_advance", Detail: eraName(e.era)})
	}
}

func (e *Engine) syncKnowledgeMetricLocked() {
	total := 0.0
	for id := range e.techUnlocked {
		if def, ok := techByID[id]; ok {
			total += def.Cost * 10.0
		}
	}
	for _, prog := range e.techProgress {
		total += prog * 10.0
	}
	e.knowledge = total
}

var technologiesByEra = func() [EraFuture + 1][]string {
	var eras [EraFuture + 1][]string
	for _, def := range techCatalog {
		eras[def.Era] = append(eras[def.Era], def.ID)
	}
	return eras
}()

func (e *Engine) techStatusesLocked() []TechStatus {
	out := make([]TechStatus, len(techCatalog))
	islandSet := make(map[int]bool)
	for _, c := range e.citizens {
		if c.Health > 0 && c.IslandID > 0 {
			islandSet[c.IslandID] = true
		}
	}
	islands := make([]int, 0, len(islandSet))
	for island := range islandSet {
		islands = append(islands, island)
	}
	sort.Ints(islands)
	for i, def := range techCatalog {
		rec, unlocked := e.techUnlocked[def.ID]
		prog := e.techProgress[def.ID]
		if unlocked {
			prog = def.Cost
		}
		pct := int(math.Round(clamp((prog/def.Cost)*100.0, 0, 100)))
		var known, ready, eraBlocked []int
		requiredEra := ""
		if def.Era > EraTribal {
			requiredEra = eraName(def.Era - 1)
		}
		for _, island := range islands {
			if e.knowsPracticeLocked(island, def.ID) {
				known = append(known, island)
			} else if !unlocked && e.knowsPrerequisitesLocked(island, def) {
				if e.knowsPreviousEraLocked(island, def.Era) {
					ready = append(ready, island)
				} else {
					eraBlocked = append(eraBlocked, island)
				}
			}
		}
		out[i] = TechStatus{
			OriginIsland: rec.IslandID, KnownOn: known, ReadyOn: ready, RequiredEra: requiredEra, EraBlockedOn: eraBlocked,
			ID:          def.ID,
			Name:        def.Name,
			Era:         def.Era,
			EraName:     eraName(def.Era),
			Category:    def.Category,
			Cost:        def.Cost,
			Progress:    math.Round(prog*10) / 10,
			Pct:         pct,
			Unlocked:    unlocked,
			Available:   len(ready) != 0,
			Researching: !unlocked && e.dailyResearchEffort[def.ID] > 0,
			Year:        rec.Year,
			Discoverer:  rec.Discoverer,
			Prereqs:     def.Prereqs,
			Unlocks:     def.Unlocks,
		}
	}
	return out
}

func (e *Engine) techBottleneckLocked() string {
	if len(e.citizens) == 0 {
		return "Civilization extinct"
	}
	if len(e.techUnlocked) >= len(techCatalog) {
		return "All technologies mastered — peak Future civilization"
	}

	var active []string
	for _, def := range techCatalog {
		if e.canResearchTechLocked(def.ID) && e.dailyResearchEffort[def.ID] > 0 {
			pct := int(math.Round((e.techProgress[def.ID] / def.Cost) * 100))
			active = append(active, fmt.Sprintf("%s (%d%%)", def.Name, pct))
			if len(active) >= 3 {
				break
			}
		}
	}
	var notes []string
	if len(active) > 0 {
		notes = append(notes, "Studied today: "+strings.Join(active, ", "))
	} else {
		notes = append(notes, "No completed research today")
	}
	if e.dailyResearchLoss >= 0.0001 {
		notes = append(notes, "Some unfinished ideas faded today")
	}
	return strings.Join(notes, " · ")
}
