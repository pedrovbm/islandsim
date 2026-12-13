package sim

import "math"

// Practical work makes observations available locally. Discoveries require a citizen to study them.
func (e *Engine) recordResearchEvidenceLocked(c *Citizen, domain string, amount float64) {
	if c == nil || c.IslandID <= 0 || amount <= 0 {
		return
	}
	evidence := e.researchEvidence[c.IslandID]
	if evidence == nil {
		evidence = make(map[string]float64)
		e.researchEvidence[c.IslandID] = evidence
	}
	evidence[domain] = math.Min(10, evidence[domain]+amount)
	if domain == "build" && evidence[domain] >= 1.1 && e.knowsPracticeLocked(c.IslandID, "stone_tools") {
		e.learnPracticeLocked(c.IslandID, timberFraming, "Timber Framing", "construction work by "+c.FullName())
	}
}

func (e *Engine) researchContextLocked(c *Citizen, def TechDef) float64 {
	evidence := e.researchEvidence[c.IslandID]
	strength := 0.0
	for _, domain := range def.Domains {
		if domain != "study" {
			strength = math.Max(strength, evidence[domain])
		}
	}
	if techMatchesDomain(def, "study") {
		// Prior learning helps citizens formulate a theory when local observations are scarce.
		strength = math.Max(strength, math.Min(4, c.Education/20+evidence["study"]*0.20))
	}
	return 1 - math.Exp(-strength/2.5)
}

func (e *Engine) selectResearchTopicLocked(c *Citizen) (TechDef, bool) {
	if e.tick < c.ResearchReviewDay && e.canStudyTechLocked(c.IslandID, techByID[c.ResearchTopic]) {
		return techByID[c.ResearchTopic], true
	}
	var choice TechDef
	best := math.Inf(-1)
	for _, def := range techCatalog {
		if !e.canStudyTechLocked(c.IslandID, def) {
			continue
		}
		relevance := e.researchContextLocked(c, def)
		inclination := c.Traits.Curiosity
		switch def.Category {
		case "survival", "food":
			inclination = c.Traits.WorkEthic
		case "civic", "culture":
			inclination = c.Traits.Social
		case "maritime":
			inclination = c.Traits.RiskTolerance
		case "industry":
			inclination = c.Traits.Ambition
		}
		// Familiar work and personal interests influence the topic. The era adds no priority.
		score := relevance*1.4 + inclination*0.6 + 0.25*e.techProgress[def.ID]/def.Cost + c.choiceNoise(e.rng)*0.8
		if def.ID == c.ResearchTopic {
			score += 0.45
		}
		if score > best {
			best, choice = score, def
		}
	}
	if choice.ID != c.ResearchTopic {
		c.LastStudyDay = 0
	}
	c.ResearchTopic = choice.ID
	c.ResearchReviewDay = e.tick + 90 + uint64(e.rng.Intn(90))
	return choice, choice.ID != ""
}

func (e *Engine) executeStudyLocked(c *Citizen, powerMult float64) {
	e.rediscoverLocalPracticeLocked(c)
	tech, ok := e.selectResearchTopicLocked(c)
	if !ok {
		c.GoalLabel = "Reading and reflecting"
		c.Education = math.Min(100, c.Education+0.08)
		c.Energy = math.Max(0, c.Energy-2)
		return
	}

	quality := 0.7
	// A nearby venue can help, but a resident can study wherever they are.
	if venue := e.nearbyResearchVenueLocked(c); venue != nil {
		e.walkTowardLocked(c, float64(venue.X), float64(venue.Y), 0.68)
		if math.Hypot(c.X-float64(venue.X), c.Y-float64(venue.Y)) < 2 {
			switch venue.Kind {
			case "campfire":
				quality = 0.85
			case "school":
				quality = 1.10
			case "university":
				quality = 1.30
			case "lab":
				quality = 0.85 + 0.65*powerMult
			}
			e.enterBuildingLocked(c, venue, "Studying "+tech.Name)
		}
	}
	c.GoalLabel = "Studying " + tech.Name
	c.Education = math.Min(100, c.Education+0.12)
	if c.Mind != nil {
		c.Mind.Skills[2] = min(100, c.Mind.Skills[2]+0.22)
	}
	c.Energy = math.Max(0, c.Energy-4)

	context := e.researchContextLocked(c, tech)
	effort := quality * (0.55 + c.Traits.Curiosity*0.9) * (0.12 + 0.88*context)
	if tech.Era >= EraIndustrial {
		effort *= clamp((c.Education+12)/72, 0.2, 1)
	}
	if !c.Genome.isZero() {
		effort *= 0.45 + c.Genome.InnovationDrive*1.1
	}

	// Parallel work helps, with overlapping experiments yielding diminishing returns.
	// This applies to researchers rather than total population.
	previous := e.dailyResearchEffort[tech.ID]
	e.dailyResearchEffort[tech.ID] = previous + effort
	gain := 0.014 * effort / math.Pow(1+previous/4, 1.3)
	if gain > 0.0001 {
		e.lastStudyTick[tech.ID] = e.tick
		c.LastStudyDay = e.tick
	}
	e.techProgress[tech.ID] += gain
	if gain > 0 && e.techProgress[tech.ID] >= tech.Cost {
		e.unlockTechLocked(tech, c)
		c.ResearchTopic = ""
		c.LastStudyDay = 0
	}
}

func (e *Engine) nearbyResearchVenueLocked(c *Citizen) *Building {
	var venue *Building
	nearest := 4.0
	for _, b := range e.buildings {
		if b.IslandID != c.IslandID || b.OnFire || !isResearchHubKind(b.Kind) {
			continue
		}
		distance := math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y))
		if distance < nearest {
			nearest, venue = distance, b
		}
	}
	return venue
}
