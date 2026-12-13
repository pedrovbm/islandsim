package sim

import "fmt"

const timberFraming = "timber_framing"
const stockkeeping = "stockkeeping"

func (e *Engine) knowsPracticeLocked(island int, id string) bool {
	if rec, ok := e.techUnlocked[id]; ok && (rec.IslandID == 0 || rec.IslandID == island) {
		return true
	}
	return e.islandPractices[island][id]
}

func (e *Engine) learnPracticeLocked(island int, id, name, source string) {
	if e.knowsPracticeLocked(island, id) {
		return
	}
	if e.islandPractices == nil {
		e.islandPractices = make(map[int]map[string]bool)
	}
	if e.islandPractices[island] == nil {
		e.islandPractices[island] = make(map[string]bool)
	}
	e.islandPractices[island][id] = true
	e.addChronicleLocked("era", fmt.Sprintf("Island #%d learned %s through %s.", island, name, source))
}

func (e *Engine) adoptFromContactLocked(from, to int, source string, traveler *Citizen) {
	if from == to || from <= 0 || to <= 0 {
		return
	}
	// Each successful visit demonstrates one method. A new colony inherits
	// practical skills from the work its settlers have personally done.
	for _, def := range techCatalog {
		if !e.knowsPracticeLocked(from, def.ID) || e.knowsPracticeLocked(to, def.ID) {
			continue
		}
		if traveler != nil {
			switch traveler.Profession {
			case ProfBuilder, ProfEngineer:
				if !techMatchesDomain(def, "build") && !techMatchesDomain(def, "wood_stone") {
					continue
				}
			case ProfFarmer, ProfForager:
				if !techMatchesDomain(def, "farm") && !techMatchesDomain(def, "forage") {
					continue
				}
			case ProfScholar, ProfTeacher:
				if !techMatchesDomain(def, "study") {
					continue
				}
			default:
				if def.Category != "maritime" && def.Category != "survival" {
					continue
				}
			}
		}
		if e.knowsPrerequisitesLocked(to, def) && e.knowsPreviousEraLocked(to, def.Era) {
			e.learnPracticeLocked(to, def.ID, def.Name, source)
			return
		}
	}
	if e.knowsPracticeLocked(from, timberFraming) && e.knowsPracticeLocked(to, "stone_tools") &&
		(traveler == nil || traveler.Profession == ProfBuilder || traveler.Profession == ProfEngineer) {
		e.learnPracticeLocked(to, timberFraming, "Timber Framing", source)
	}
}

func (e *Engine) knowsPrerequisitesLocked(island int, def TechDef) bool {
	for _, prereq := range def.Prereqs {
		if !e.knowsPracticeLocked(island, prereq) {
			return false
		}
	}
	return true
}

func (e *Engine) knowsPreviousEraLocked(island, era int) bool {
	if era <= EraTribal {
		return true
	}
	for _, id := range technologiesByEra[era-1] {
		if !e.knowsPracticeLocked(island, id) {
			return false
		}
	}
	return true
}

func (e *Engine) canStudyTechLocked(island int, def TechDef) bool {
	return def.ID != "" && !e.hasTechLocked(def.ID) &&
		e.knowsPrerequisitesLocked(island, def) && e.knowsPreviousEraLocked(island, def.Era)
}

func (e *Engine) rediscoverLocalPracticeLocked(c *Citizen) {
	// An island can arrive at an existing method independently through local
	// observations and actual study, even when no ships reach it.
	for _, def := range techCatalog {
		if !e.hasTechLocked(def.ID) || e.knowsPracticeLocked(c.IslandID, def.ID) ||
			!e.knowsPrerequisitesLocked(c.IslandID, def) || !e.knowsPreviousEraLocked(c.IslandID, def.Era) || e.researchContextLocked(c, def) < .36 {
			continue
		}
		if c.choiceNoise(e.rng) < .016*(.4+c.Traits.Curiosity) {
			e.learnPracticeLocked(c.IslandID, def.ID, def.Name, "local study by "+c.FullName())
		}
		return
	}
}
