package sim

import (
	"fmt"
	"math"
	"sort"
)

const (
	GovTribal    = "Tribal Band"
	GovCouncil   = "Civic Council"
	GovRepublic  = "Republic"
	GovMonarchy  = "Monarchy"
	GovTheocracy = "Theocracy"
	GovAnarchy   = "Crime Syndicate"
	GovUtopia    = "Cooperative Utopia"

	PolityStatusThriving = "Thriving"
	PolityStatusStable   = "Stable"
	PolityStatusUnrest   = "Unrest"
	PolityStatusLawless  = "Lawless"
	PolityStatusUtopia   = "Utopia"
	PolityStatusFallen   = "Fallen"

	MaxPolities = 12
)

// Polity represents an emergent settlement, city-state, kingdom, republic, or nation
// governing one or more islands in the archipelago.
type Polity struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Government  string `json:"gov"`
	Color       string `json:"color"`
	CapitalIsl  int    `json:"capitalIsland"`
	FoundedYear int    `json:"foundedYear"`
	FallenYear  int    `json:"fallenYear,omitempty"`
	ParentID    int    `json:"parentId,omitempty"`

	LeaderID         int    `json:"leaderId,omitempty"`
	LeaderName       string `json:"leaderName,omitempty"`
	LeaderTitle      string `json:"leaderTitle,omitempty"`
	LeaderSinceYear  int    `json:"leaderSinceYear,omitempty"`
	NextElectionYear int    `json:"nextElectionYear,omitempty"`

	StateReligionID int     `json:"stateReligionId,omitempty"`
	Treasury        float64 `json:"treasury"`
	Stability       float64 `json:"stability"`
	Status          string  `json:"status"`
}

// PolitySummary is serialized to /api/analytics for the Nations & Governance panel.
type PolitySummary struct {
	ID                int     `json:"id"`
	Name              string  `json:"name"`
	Government        string  `json:"gov"`
	DisplayGov        string  `json:"displayGov"`
	Color             string  `json:"color"`
	CapitalIsland     int     `json:"capitalIsland"`
	Islands           []int   `json:"islands"`
	FoundedYear       int     `json:"foundedYear"`
	FallenYear        int     `json:"fallenYear,omitempty"`
	Population        int     `json:"pop"`
	Buildings         int     `json:"buildings"`
	LeaderID          int     `json:"leaderId,omitempty"`
	LeaderName        string  `json:"leaderName,omitempty"`
	LeaderTitle       string  `json:"leaderTitle,omitempty"`
	StateReligionName string  `json:"stateReligionName,omitempty"`
	Treasury          int     `json:"treasury"`
	Stability         int     `json:"stability"`
	AvgHappiness      int     `json:"avgHappiness"`
	CrimeRate         float64 `json:"crimeRate"`
	Status            string  `json:"status"`
}

var polityPalette = []string{
	"#38bdf8", // Azure
	"#f59e0b", // Amber
	"#4ade80", // Emerald
	"#f43f5e", // Crimson
	"#c084fc", // Royal Violet
	"#2dd4bf", // Teal
	"#fb923c", // Terracotta
	"#a3e635", // Lime
	"#ec4899", // Magenta
	"#eab308", // Gold
}

var polityRoots = []string{
	"Valen", "Aurelia", "Solis", "Maris", "Kaelen", "Oakhaven",
	"Veridia", "Caledor", "Thalassa", "Drakmor", "Noria", "Elara",
	"Corinth", "Vespera", "Alder", "Siren", "Tidewatch", "Highcrest",
}

func (e *Engine) initPolitiesLocked() {
	e.polities = nil
	e.polityByID = make(map[int]*Polity)
	e.islandPolity = make(map[int]int)
	e.nextPolityID = 1

	root := polityRoots[e.rng.Intn(len(polityRoots))]
	p := &Polity{
		ID:          e.nextPolityID,
		Name:        root + " Band",
		Government:  GovTribal,
		Color:       polityPalette[0],
		CapitalIsl:  1,
		FoundedYear: 1,
		Stability:   75,
		Status:      PolityStatusStable,
	}
	e.nextPolityID++
	e.polities = append(e.polities, p)
	e.polityByID[p.ID] = p
	e.islandPolity[1] = p.ID
}

func (e *Engine) hydratePolitiesLocked() {
	if e.polityByID == nil {
		e.polityByID = make(map[int]*Polity, len(e.polities))
	}
	if e.islandPolity == nil {
		e.islandPolity = make(map[int]int)
	}
	if len(e.polities) == 0 {
		e.initPolitiesLocked()
		for isl := range e.discoveredIslands {
			if _, ok := e.islandPolity[isl]; !ok {
				e.islandPolity[isl] = e.polities[0].ID
			}
		}
		return
	}

	maxID := 0
	for _, p := range e.polities {
		e.polityByID[p.ID] = p
		if p.ID > maxID {
			maxID = p.ID
		}
	}
	if e.nextPolityID <= maxID {
		e.nextPolityID = maxID + 1
	}

	// Ensure every discovered island maps to a valid polity.
	fallbackID := e.polities[0].ID
	for isl := range e.discoveredIslands {
		pid := e.islandPolity[isl]
		if pid == 0 || e.polityByID[pid] == nil {
			e.islandPolity[isl] = fallbackID
		}
	}
}

func (e *Engine) polityForIslandLocked(islandID int) *Polity {
	if islandID <= 0 {
		islandID = 1
	}
	if e.islandPolity == nil || e.polityByID == nil {
		return nil
	}
	pid := e.islandPolity[islandID]
	if pid == 0 {
		return nil
	}
	return e.polityByID[pid]
}

func (e *Engine) polityForCitizenLocked(c *Citizen) *Polity {
	if c == nil {
		return nil
	}
	return e.polityForIslandLocked(c.IslandID)
}

func (e *Engine) polityOwnedIslandsLocked(polityID int) []int {
	var out []int
	for isl, pid := range e.islandPolity {
		if pid == polityID {
			out = append(out, isl)
		}
	}
	sort.Ints(out)
	return out
}

func (e *Engine) livingPolityCountLocked() int {
	n := 0
	for _, p := range e.polities {
		if p.FallenYear == 0 {
			n++
		}
	}
	return n
}

func (e *Engine) assignColonizedIslandPolityLocked(newIslandID, originIslandID int) {
	if e.polityByID == nil || len(e.polities) == 0 {
		e.initPolitiesLocked()
	}
	if existing, ok := e.islandPolity[newIslandID]; ok && existing > 0 {
		if p := e.polityByID[existing]; p != nil && p.FallenYear == 0 {
			return
		}
	}
	mother := e.polityForIslandLocked(originIslandID)
	if mother == nil || mother.FallenYear > 0 {
		mother = e.polities[0]
	}
	e.islandPolity[newIslandID] = mother.ID
}

func polityDisplayGov(p *Polity, islandCount int) string {
	if p.Government == GovMonarchy {
		if islandCount >= 2 {
			return "Empire"
		}
		return "Kingdom"
	}
	return p.Government
}

func leaderTitleFor(gov, sex string, islandCount int) string {
	switch gov {
	case GovTribal:
		return "Chief"
	case GovCouncil:
		return "First Councilor"
	case GovRepublic:
		return "President"
	case GovMonarchy:
		if islandCount >= 2 {
			if sex == "F" {
				return "Empress"
			}
			return "Emperor"
		}
		if sex == "F" {
			return "Queen"
		}
		return "King"
	case GovTheocracy:
		return "High Steward"
	case GovAnarchy:
		return "Syndicate Boss"
	case GovUtopia:
		return "Arch-Steward"
	default:
		return "Leader"
	}
}

func (e *Engine) polityRootName(p *Polity) string {
	suffixes := []string{
		" Band", " Council", " Republic", " Kingdom", " Empire",
		" Theocracy", " Syndicate", " Commonwealth", " Union",
	}
	name := p.Name
	for _, s := range suffixes {
		if len(name) > len(s) && name[len(name)-len(s):] == s {
			return name[:len(name)-len(s)]
		}
	}
	return name
}

func (e *Engine) refreshPolityNameLocked(p *Polity, islandCount int) {
	root := e.polityRootName(p)
	switch p.Government {
	case GovTribal:
		p.Name = root + " Band"
	case GovCouncil:
		p.Name = root + " Council"
	case GovRepublic:
		p.Name = root + " Republic"
	case GovMonarchy:
		if islandCount >= 2 {
			p.Name = root + " Empire"
		} else {
			p.Name = root + " Kingdom"
		}
	case GovTheocracy:
		p.Name = root + " Theocracy"
	case GovAnarchy:
		p.Name = root + " Syndicate"
	case GovUtopia:
		p.Name = root + " Commonwealth"
	}
}

// stepPolitiesLocked updates leadership, succession, civic treasuries, colony independence,
// and NPC-driven government transitions.
func (e *Engine) stepPolitiesLocked() {
	if e.polityByID == nil || len(e.polities) == 0 {
		e.initPolitiesLocked()
	}

	// Ensure every island that has citizens belongs to an active polity.
	for _, c := range e.citizens {
		if c.IslandID > 0 {
			if p := e.polityForIslandLocked(c.IslandID); p == nil || p.FallenYear > 0 {
				e.assignColonizedIslandPolityLocked(c.IslandID, 1)
			}
		}
	}

	// Run full political evaluation every 15 ticks (fast, low CPU).
	if e.tick%15 != 0 {
		return
	}

	demands := e.computeIslandDemandsLocked()

	// Group living citizens by polity and by island.
	citizensByPolity := make(map[int][]*Citizen)
	citizensByIsland := make(map[int][]*Citizen)
	for _, c := range e.citizens {
		citizensByIsland[c.IslandID] = append(citizensByIsland[c.IslandID], c)
		if p := e.polityForIslandLocked(c.IslandID); p != nil && p.FallenYear == 0 {
			citizensByPolity[p.ID] = append(citizensByPolity[p.ID], c)
		}
	}

	// 1. Update each living polity: check collapse, succession, treasury, stability, and regime shifts.
	for _, p := range e.polities {
		if p.FallenYear > 0 {
			continue
		}

		members := citizensByPolity[p.ID]
		islands := e.polityOwnedIslandsLocked(p.ID)

		if len(members) == 0 {
			if e.year > p.FoundedYear {
				p.FallenYear = e.year
				p.Status = PolityStatusFallen
				p.LeaderID = 0
				p.LeaderName = ""
				e.addChronicleLocked("society", fmt.Sprintf("%s collapsed with no surviving citizens.", p.Name))
			}
			continue
		}

		// Relocate capital if original capital island emptied out.
		if len(citizensByIsland[p.CapitalIsl]) == 0 && len(islands) > 0 {
			for _, isl := range islands {
				if len(citizensByIsland[isl]) > 0 {
					p.CapitalIsl = isl
					break
				}
			}
		}

		// Compute aggregate metrics for this polity.
		happySum, eduSum, moralSum, faithSum, ambSum, civicSum := 0.0, 0.0, 0.0, 0.0, 0.0, 0.0
		relCounts := make(map[int]int)
		crimeWeighted := 0.0
		blackout := false
		hasCityHall := false
		hasSchool := false

		for _, c := range members {
			happySum += c.Happiness
			eduSum += c.Education
			moralSum += c.Traits.Morality
			faithSum += c.Traits.Faith
			ambSum += c.Traits.Ambition
			if !c.Genome.isZero() {
				civicSum += c.Genome.CivicDuty
			} else {
				civicSum += 0.5
			}
			if c.ReligionID > 0 {
				if rel := e.religionByID[c.ReligionID]; rel != nil && rel.ExtinctYear == 0 {
					relCounts[c.ReligionID]++
				}
			}
		}

		fn := float64(len(members))
		avgHappy := happySum / fn
		avgEdu := eduSum / fn
		avgMoral := moralSum / fn
		avgFaith := faithSum / fn
		avgAmb := ambSum / fn
		avgCivic := civicSum / fn

		for _, isl := range islands {
			d := demands[isl]
			crimeWeighted += d.CrimeRate * float64(d.Population)
			if d.Blackout {
				blackout = true
			}
			if d.CityHallCount > 0 {
				hasCityHall = true
			}
			if d.SchoolCount > 0 || d.UniversityCount > 0 {
				hasSchool = true
			}
		}
		polCrime := crimeWeighted / math.Max(1.0, fn)

		// Dominant living religion inside this polity.
		topRelID, topRelCount := 0, 0
		for rid, cnt := range relCounts {
			if cnt > topRelCount {
				topRelID = rid
				topRelCount = cnt
			}
		}
		topRelShare := float64(topRelCount) / fn

		// Modest civic tax / tribute into treasury (scaled by pop and era).
		taxRate := 0.08 + float64(e.era)*0.03
		if p.Government == GovAnarchy {
			taxRate = 0.03
		}
		p.Treasury = clamp(p.Treasury+fn*taxRate, 0, 50000)

		// Update stability and status label.
		stabTarget := avgHappy*0.55 + avgMoral*32.0 + avgCivic*18.0 - polCrime*1.8
		if blackout {
			stabTarget -= 16
		}
		if hasCityHall {
			stabTarget += 8
		}
		if p.Government == GovUtopia {
			stabTarget += 10
		} else if p.Government == GovAnarchy {
			stabTarget -= 20
		}
		p.Stability = clamp(p.Stability+(stabTarget-p.Stability)*0.15, 0, 100)

		switch {
		case p.Government == GovUtopia:
			p.Status = PolityStatusUtopia
		case p.Government == GovAnarchy || polCrime >= 18.0:
			p.Status = PolityStatusLawless
		case p.Stability < 42:
			p.Status = PolityStatusUnrest
		case p.Stability >= 74 && avgHappy >= 70:
			p.Status = PolityStatusThriving
		default:
			p.Status = PolityStatusStable
		}

		// Ensure valid living leader & handle elections / succession.
		leader := e.citizenByID[p.LeaderID]
		leaderValid := leader != nil && e.islandPolity[leader.IslandID] == p.ID && leader.JailedDays == 0
		if !leaderValid {
			e.selectNewLeaderLocked(p, members, len(islands), leader)
		} else if p.Government == GovRepublic && p.NextElectionYear > 0 && e.year >= p.NextElectionYear {
			e.holdElectionLocked(p, members, len(islands))
		}

		// Apply subtle governance effects to citizens.
		switch p.Government {
		case GovRepublic, GovUtopia:
			if e.tick%45 == 0 && len(members) > 0 {
				e.recordResearchEvidenceLocked(members[e.rng.Intn(len(members))], "study", 0.08)
			}
		case GovAnarchy:
			for _, isl := range islands {
				e.crimeByIsland[isl] += 0.35
			}
		}

		// Evaluate organic NPC-driven government transition every 60 ticks.
		if e.tick%60 == 0 && len(members) >= 14 {
			e.evaluateGovernmentShiftLocked(p, members, len(islands), avgHappy, avgEdu, avgMoral, avgFaith, avgAmb, avgCivic, polCrime, topRelID, topRelShare, hasCityHall, hasSchool, blackout)
		}
	}

	// 2. Check if any mature outer-island colony chooses to declare independence.
	if e.tick%90 == 0 && e.livingPolityCountLocked() < MaxPolities {
		e.checkColonyIndependenceLocked(demands, citizensByIsland)
	}
}

func (e *Engine) selectNewLeaderLocked(p *Polity, members []*Citizen, islandCount int, prevLeader *Citizen) {
	// Hereditary succession for Monarchies if the late ruler has an adult child in this polity.
	if p.Government == GovMonarchy && prevLeader != nil {
		for _, cid := range prevLeader.ChildrenIDs {
			heir := e.citizenByID[cid]
			if heir != nil && heir.AgeYears() >= 18 && heir.JailedDays == 0 && e.islandPolity[heir.IslandID] == p.ID {
				e.installLeaderLocked(p, heir, islandCount, "inherited the throne of")
				return
			}
		}
	}

	var best *Citizen
	bestScore := -1e9
	for _, c := range members {
		if c.AgeYears() < 18 || c.JailedDays > 0 || c.OnBoat {
			continue
		}
		sc := c.Traits.Ambition*25.0 + c.Traits.Social*20.0 + math.Min(30.0, float64(c.AgeYears())*0.5)
		switch p.Government {
		case GovMonarchy:
			sc += c.Traits.Ambition*35.0 + c.Traits.RiskTolerance*22.0 + math.Min(30, c.Wealth*0.2)
		case GovRepublic, GovUtopia, GovCouncil:
			sc += c.Traits.Morality*34.0 + c.Education*0.45 + c.Traits.Social*18.0
			if !c.Genome.isZero() {
				sc += c.Genome.CivicDuty * 24.0
			}
		case GovTheocracy:
			sc += c.Traits.Faith*48.0 + c.Traits.Morality*18.0
			if c.ReligionID == p.StateReligionID {
				sc += 35.0
			}
			if c.Profession == ProfPriest {
				sc += 24.0
			}
		case GovAnarchy:
			sc += (1.0-c.Traits.Morality)*42.0 + c.Traits.RiskTolerance*32.0 + math.Min(25, c.Wealth*0.25)
			if c.Profession == ProfCriminal {
				sc += 30.0
			}
		default: // Tribal Band
			sc += float64(c.AgeYears())*0.6 + c.Traits.Morality*18.0
		}
		sc += e.rng.Float64() * 8.0
		if sc > bestScore {
			bestScore = sc
			best = c
		}
	}

	if best == nil {
		return
	}
	verb := "assumed leadership of"
	if p.Government == GovRepublic {
		verb = "was elected President of"
		p.NextElectionYear = e.year + 12
	} else if p.Government == GovMonarchy {
		verb = "was crowned ruler of"
	} else if p.Government == GovAnarchy {
		verb = "seized underworld control of"
	}
	e.installLeaderLocked(p, best, islandCount, verb)
}

func (e *Engine) holdElectionLocked(p *Polity, members []*Citizen, islandCount int) {
	p.NextElectionYear = e.year + 12
	prevID := p.LeaderID
	e.selectNewLeaderLocked(p, members, islandCount, nil)
	if p.LeaderID > 0 && p.LeaderID == prevID {
		if l := e.citizenByID[p.LeaderID]; l != nil {
			l.AddLog(e.year, fmt.Sprintf("Re-elected as %s of %s", p.LeaderTitle, p.Name))
		}
	}
}

func (e *Engine) installLeaderLocked(p *Polity, c *Citizen, islandCount int, verb string) {
	if c == nil {
		return
	}
	title := leaderTitleFor(p.Government, c.Sex, islandCount)
	changed := p.LeaderID != c.ID
	p.LeaderID = c.ID
	p.LeaderName = c.FullName()
	p.LeaderTitle = title
	p.LeaderSinceYear = e.year
	c.Happiness = clamp(c.Happiness+12, 0, 100)
	if changed {
		c.AddLog(e.year, fmt.Sprintf("Became %s of %s", title, p.Name))
		if e.year > 1 {
			e.addChronicleLocked("society", fmt.Sprintf("%s %s %s as %s.", c.FullName(), verb, p.Name, title))
		}
	}
}

func (e *Engine) evaluateGovernmentShiftLocked(
	p *Polity,
	members []*Citizen,
	islandCount int,
	avgHappy, avgEdu, avgMoral, avgFaith, avgAmb, avgCivic, polCrime float64,
	topRelID int,
	topRelShare float64,
	hasCityHall, hasSchool, blackout bool,
) {
	// Keep transitions rare and meaningful — societies don't flip every year.
	if e.rng.Float64() > 0.16 {
		return
	}

	// 1. Crime Syndicate / Anarchy collapse if lawlessness spirals out of control.
	if p.Government != GovAnarchy && polCrime >= 18.0 && avgMoral < 0.48 && p.Stability < 48 {
		p.Government = GovAnarchy
		p.StateReligionID = 0
		e.refreshPolityNameLocked(p, islandCount)
		e.selectNewLeaderLocked(p, members, islandCount, nil)
		e.addChronicleLocked("society", fmt.Sprintf("Law and order collapsed — %s fell under Syndicate rule!", p.Name))
		return
	}

	// Recovery from Anarchy once crime drops or morality/stability returns.
	if p.Government == GovAnarchy && polCrime < 10.0 && avgMoral >= 0.48 {
		p.Government = GovCouncil
		e.refreshPolityNameLocked(p, islandCount)
		e.selectNewLeaderLocked(p, members, islandCount, nil)
		e.addChronicleLocked("society", fmt.Sprintf("Citizens restored civic order, reforming %s.", p.Name))
		return
	}

	// 2. Cooperative Utopia in Modern / Future eras under peak harmony.
	if e.era >= EraModern && p.Government != GovUtopia && !blackout &&
		avgHappy >= 76 && polCrime < 3.0 && avgEdu >= 60 && avgMoral >= 0.56 && avgCivic >= 0.54 {
		p.Government = GovUtopia
		e.refreshPolityNameLocked(p, islandCount)
		e.selectNewLeaderLocked(p, members, islandCount, nil)
		e.addChronicleLocked("era", fmt.Sprintf("%s blossomed into a peaceful Cooperative Utopia!", p.Name))
		return
	}
	if p.Government == GovUtopia && (avgHappy < 58 || polCrime >= 8.0 || blackout) {
		p.Government = GovRepublic
		p.NextElectionYear = e.year + 12
		e.refreshPolityNameLocked(p, islandCount)
		e.addChronicleLocked("society", fmt.Sprintf("Strains ended utopian harmony in %s, reverting to a Republic.", p.Name))
		return
	}

	// 3. Tribal Band matures into Council, Kingdom, or Theocracy once society develops.
	if p.Government == GovTribal && (e.hasTechLocked("currency") || e.hasTechLocked("civic_law") || len(members) >= 35) {
		// Check if a dominant ambitious citizen seizes kingship.
		var strongman *Citizen
		for _, c := range members {
			if c.AgeYears() >= 22 && c.JailedDays == 0 && c.Traits.Ambition > 0.74 && c.Traits.RiskTolerance > 0.62 && c.Wealth > 45 {
				if strongman == nil || c.Wealth+c.Traits.Ambition*40 > strongman.Wealth+strongman.Traits.Ambition*40 {
					strongman = c
				}
			}
		}
		if strongman != nil && e.rng.Float64() < 0.45 {
			p.Government = GovMonarchy
			e.refreshPolityNameLocked(p, islandCount)
			e.installLeaderLocked(p, strongman, islandCount, "founded a royal dynasty over")
			return
		}
		if topRelID > 0 && topRelShare >= 0.65 && avgFaith >= 0.58 {
			p.Government = GovTheocracy
			p.StateReligionID = topRelID
			e.refreshPolityNameLocked(p, islandCount)
			e.selectNewLeaderLocked(p, members, islandCount, nil)
			return
		}
		p.Government = GovCouncil
		e.refreshPolityNameLocked(p, islandCount)
		e.selectNewLeaderLocked(p, members, islandCount, nil)
		return
	}

	// 4. Organic shifts among mature regimes (Council, Republic, Monarchy, Theocracy).
	if p.Government != GovRepublic && hasCityHall && hasSchool && avgEdu >= 42 && avgMoral >= 0.52 && avgCivic >= 0.50 {
		if e.rng.Float64() < 0.35 {
			p.Government = GovRepublic
			p.StateReligionID = 0
			p.NextElectionYear = e.year + 12
			e.refreshPolityNameLocked(p, islandCount)
			e.selectNewLeaderLocked(p, members, islandCount, nil)
			e.addChronicleLocked("society", fmt.Sprintf("Citizens established democratic elections in %s!", p.Name))
			return
		}
	}

	if p.Government != GovTheocracy && topRelID > 0 && topRelShare >= 0.68 && avgFaith >= 0.60 {
		if rel := e.religionByID[topRelID]; rel != nil && rel.Type != RelTypePhilosophy && e.rng.Float64() < 0.30 {
			p.Government = GovTheocracy
			p.StateReligionID = topRelID
			e.refreshPolityNameLocked(p, islandCount)
			e.selectNewLeaderLocked(p, members, islandCount, nil)
			e.addChronicleLocked("faith", fmt.Sprintf("Devotees of %s united temple and state in %s.", rel.Name, p.Name))
			return
		}
	}

	if p.Government != GovMonarchy && avgAmb >= 0.54 && p.Stability < 62 {
		var usurper *Citizen
		for _, c := range members {
			if c.AgeYears() >= 22 && c.JailedDays == 0 && c.Traits.Ambition > 0.78 && c.Traits.RiskTolerance > 0.66 && c.Wealth > 60 {
				if usurper == nil || c.Wealth > usurper.Wealth {
					usurper = c
				}
			}
		}
		if usurper != nil && e.rng.Float64() < 0.28 {
			p.Government = GovMonarchy
			p.StateReligionID = 0
			e.refreshPolityNameLocked(p, islandCount)
			e.installLeaderLocked(p, usurper, islandCount, "seized power and crowned themselves ruler of")
			return
		}
	}

	// Keep Monarchy name synchronized between Kingdom (1 island) and Empire (2+ islands).
	if p.Government == GovMonarchy {
		e.refreshPolityNameLocked(p, islandCount)
		if l := e.citizenByID[p.LeaderID]; l != nil {
			p.LeaderTitle = leaderTitleFor(p.Government, l.Sex, islandCount)
		}
	}
}

func (e *Engine) checkColonyIndependenceLocked(demands map[int]IslandDemand, citizensByIsland map[int][]*Citizen) {
	for isl, members := range citizensByIsland {
		if isl <= 1 || len(members) < 16 {
			continue
		}
		d := demands[isl]
		if d.ResidentialCount < 2 {
			continue
		}

		parent := e.polityForIslandLocked(isl)
		if parent == nil || parent.FallenYear > 0 || parent.CapitalIsl == isl {
			continue
		}

		// Compute local identity divergence from the motherland.
		happySum, ambSum, mobSum, moralSum, faithSum, eduSum := 0.0, 0.0, 0.0, 0.0, 0.0, 0.0
		relCounts := make(map[int]int)
		for _, c := range members {
			happySum += c.Happiness
			ambSum += c.Traits.Ambition
			moralSum += c.Traits.Morality
			faithSum += c.Traits.Faith
			eduSum += c.Education
			if !c.Genome.isZero() {
				mobSum += c.Genome.MobilityDrive
			} else {
				mobSum += 0.5
			}
			if c.ReligionID > 0 {
				relCounts[c.ReligionID]++
			}
		}
		fn := float64(len(members))
		avgHappy := happySum / fn
		avgAmb := ambSum / fn
		avgMob := mobSum / fn
		avgMoral := moralSum / fn
		avgFaith := faithSum / fn
		avgEdu := eduSum / fn

		topRelID, topRelCnt := 0, 0
		for rid, cnt := range relCounts {
			if cnt > topRelCnt {
				topRelID = rid
				topRelCnt = cnt
			}
		}
		diffReligion := topRelID > 0 && parent.StateReligionID > 0 && topRelID != parent.StateReligionID

		// Organic independence probability: low if content & united, higher if ambitious, distinct, or unhappy.
		chance := 0.02 + math.Max(0, (avgAmb-0.5)*0.12) + math.Max(0, (avgMob-0.5)*0.10)
		if len(members) >= 30 {
			chance += 0.03
		}
		if avgHappy < 55 || parent.Stability < 52 {
			chance += 0.07
		}
		if diffReligion {
			chance += 0.08
		}
		if parent.Government == GovUtopia {
			chance *= 0.25
		}

		if e.rng.Float64() > chance {
			continue
		}

		// Pick a distinct root name and color for the new nation.
		usedRoots := make(map[string]bool, len(e.polities))
		for _, ex := range e.polities {
			usedRoots[e.polityRootName(ex)] = true
		}
		root := fmt.Sprintf("Isle-%d", isl)
		for _, cand := range polityRoots {
			if !usedRoots[cand] {
				root = cand
				break
			}
		}

		// Choose initial government organically from the colony's own citizens.
		gov := GovCouncil
		stateRel := 0
		switch {
		case d.CrimeRate >= 16.0 && avgMoral < 0.45:
			gov = GovAnarchy
		case topRelID > 0 && float64(topRelCnt)/fn >= 0.62 && avgFaith >= 0.58:
			gov = GovTheocracy
			stateRel = topRelID
		case avgEdu >= 40 && avgMoral >= 0.52 && e.hasTechLocked("civic_law"):
			gov = GovRepublic
		case avgAmb >= 0.54:
			gov = GovMonarchy
		case e.era == EraTribal:
			gov = GovTribal
		}

		newP := &Polity{
			ID:              e.nextPolityID,
			Name:            root,
			Government:      gov,
			Color:           polityPalette[(e.nextPolityID-1)%len(polityPalette)],
			CapitalIsl:      isl,
			FoundedYear:     e.year,
			ParentID:        parent.ID,
			StateReligionID: stateRel,
			Treasury:        math.Round(fn * 4.0),
			Stability:       68,
			Status:          PolityStatusStable,
		}
		if gov == GovRepublic {
			newP.NextElectionYear = e.year + 12
		}
		e.nextPolityID++
		e.refreshPolityNameLocked(newP, 1)

		e.polities = append(e.polities, newP)
		e.polityByID[newP.ID] = newP
		e.islandPolity[isl] = newP.ID

		// Refresh parent name if it dropped from 2 islands to 1 (Empire -> Kingdom).
		parentIslands := e.polityOwnedIslandsLocked(parent.ID)
		e.refreshPolityNameLocked(parent, len(parentIslands))

		e.selectNewLeaderLocked(newP, members, 1, nil)
		e.addChronicleLocked(
			"colony",
			fmt.Sprintf("Outer Island #%d declared independence from %s, founding %s (%s)!", isl, parent.Name, newP.Name, polityDisplayGov(newP, 1)),
		)
		return
	}
}

func (e *Engine) politySummariesLocked() []PolitySummary {
	demands := e.computeIslandDemandsLocked()
	popByPol := make(map[int]int)
	happyByPol := make(map[int]float64)
	bldByPol := make(map[int]int)

	for _, c := range e.citizens {
		if p := e.polityForIslandLocked(c.IslandID); p != nil {
			popByPol[p.ID]++
			happyByPol[p.ID] += c.Happiness
		}
	}
	for _, b := range e.buildings {
		if p := e.polityForIslandLocked(b.IslandID); p != nil {
			bldByPol[p.ID]++
		}
	}

	out := make([]PolitySummary, 0, len(e.polities))
	for _, p := range e.polities {
		islands := e.polityOwnedIslandsLocked(p.ID)
		pop := popByPol[p.ID]
		avgHappy := 0
		if pop > 0 {
			avgHappy = int(math.Round(happyByPol[p.ID] / float64(pop)))
		}
		crimeWeighted := 0.0
		for _, isl := range islands {
			d := demands[isl]
			crimeWeighted += d.CrimeRate * float64(d.Population)
		}
		crimeRate := 0.0
		if pop > 0 {
			crimeRate = math.Round((crimeWeighted/float64(pop))*10) / 10
		}

		relName := ""
		if p.StateReligionID > 0 {
			if r := e.religionByID[p.StateReligionID]; r != nil && r.ExtinctYear == 0 {
				relName = r.Name
			}
		}

		out = append(out, PolitySummary{
			ID:                p.ID,
			Name:              p.Name,
			Government:        p.Government,
			DisplayGov:        polityDisplayGov(p, len(islands)),
			Color:             p.Color,
			CapitalIsland:     p.CapitalIsl,
			Islands:           islands,
			FoundedYear:       p.FoundedYear,
			FallenYear:        p.FallenYear,
			Population:        pop,
			Buildings:         bldByPol[p.ID],
			LeaderID:          p.LeaderID,
			LeaderName:        p.LeaderName,
			LeaderTitle:       p.LeaderTitle,
			StateReligionName: relName,
			Treasury:          int(math.Round(p.Treasury)),
			Stability:         int(math.Round(p.Stability)),
			AvgHappiness:      avgHappy,
			CrimeRate:         crimeRate,
			Status:            p.Status,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		iLive := out[i].FallenYear == 0
		jLive := out[j].FallenYear == 0
		if iLive != jLive {
			return iLive
		}
		if out[i].Population != out[j].Population {
			return out[i].Population > out[j].Population
		}
		return out[i].ID < out[j].ID
	})
	return out
}
