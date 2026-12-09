package sim

import (
	"fmt"
	"math"
	"sort"

	"islandsim/internal/world"
)

const (
	RelTypeAnimism    = "Animism"
	RelTypePolytheism = "Polytheism"
	RelTypeMonotheism = "Monotheism"
	RelTypePhilosophy = "Philosophy"

	MaxLivingReligions = 6
	ShrineWoodCost     = 18.0
)

// Religion represents an emergent, NPC-founded belief system or ethical way.
type Religion struct {
	ID            int      `json:"id"`
	Name          string   `json:"name"`
	Type          string   `json:"type"`
	Origin        string   `json:"origin"`
	Tenet         string   `json:"tenet"`
	SacredFigures []string `json:"sacredFigures,omitempty"`
	Color         string   `json:"color"`
	FounderID     int      `json:"founderId"`
	FounderName   string   `json:"founderName"`
	FoundedYear   int      `json:"foundedYear"`
	HomeIsland    int      `json:"homeIsland"`
	PeakFollowers int      `json:"peakFollowers"`
	ExtinctYear   int      `json:"extinctYear,omitempty"`

	// Personality profile inherited from the founder; governs organic conversion fit.
	PrefFaith     float64 `json:"prefFaith"`
	PrefMorality  float64 `json:"prefMorality"`
	PrefCuriosity float64 `json:"prefCuriosity"`
	PrefSocial    float64 `json:"prefSocial"`
}

// ReligionSummary is streamed to /api/analytics for the Religions & Faiths panel.
type ReligionSummary struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	Origin        string `json:"origin"`
	Tenet         string `json:"tenet"`
	Color         string `json:"color"`
	FounderName   string `json:"founderName"`
	FoundedYear   int    `json:"foundedYear"`
	HomeIsland    int    `json:"homeIsland"`
	Followers     int    `json:"followers"`
	PeakFollowers int    `json:"peakFollowers"`
	Sites         int    `json:"sites"`
	ExtinctYear   int    `json:"extinctYear,omitempty"`
}

var religionPalette = []string{
	"#f59e0b", // Amber gold
	"#c084fc", // Violet
	"#38bdf8", // Sky cyan
	"#f472b6", // Rose
	"#4ade80", // Emerald
	"#fb7185", // Coral
	"#facc15", // Sun yellow
	"#2dd4bf", // Teal
}

func (e *Engine) initReligionsLocked() {
	e.religions = nil
	e.religionByID = make(map[int]*Religion)
	e.nextReligionID = 1
}

func (e *Engine) hydrateReligionsLocked() {
	if e.religionByID == nil {
		e.religionByID = make(map[int]*Religion, len(e.religions))
	}
	maxID := 0
	for _, r := range e.religions {
		if r.SacredFigures == nil {
			r.SacredFigures = sacredFigures(r.Type, "")
		}
		e.religionByID[r.ID] = r
		if r.ID > maxID {
			maxID = r.ID
		}
	}
	if e.nextReligionID <= maxID {
		e.nextReligionID = maxID + 1
	}
}

func (e *Engine) religionForCitizenLocked(c *Citizen) *Religion {
	if c == nil || c.ReligionID == 0 || e.religionByID == nil {
		return nil
	}
	return e.religionByID[c.ReligionID]
}

func (e *Engine) livingReligionCountLocked() int {
	n := 0
	for _, r := range e.religions {
		if r.ExtinctYear == 0 {
			n++
		}
	}
	return n
}

// sacredSiteMaxLevelLocked ties sacred architecture evolution to discovered tech & era.
// 1: Sacred Grove -> 2: Ancient Temple -> 3: Church/Sanctuary -> 4: Grand Cathedral -> 5: Cosmic Sanctuary
func (e *Engine) sacredSiteMaxLevelLocked() int {
	switch {
	case e.hasTechLocked("arcology") || e.hasTechLocked("quantum_ai"):
		return 5
	case e.hasTechLocked("electricity") || e.hasTechLocked("steel_framing"):
		return 4
	case e.hasTechLocked("scholarship") || e.hasTechLocked("civic_law"):
		return 3
	case e.hasTechLocked("masonry") || e.hasTechLocked("writing"):
		return 2
	default:
		return 1
	}
}

// stepReligionsLocked tracks follower demographics, extinctions, organic revelations,
// and generational secularization or re-affiliation.
func (e *Engine) stepReligionsLocked(season string) {
	if e.religionByID == nil {
		e.initReligionsLocked()
	}

	// 1. Recompute follower counts & detect extinctions.
	counts := make(map[int]int, len(e.religions))
	for _, c := range e.citizens {
		if c.ReligionID > 0 {
			if r, ok := e.religionByID[c.ReligionID]; ok && r.ExtinctYear == 0 {
				counts[r.ID]++
			} else {
				c.ReligionID = 0
			}
		}
	}

	for _, r := range e.religions {
		if r.ExtinctYear > 0 {
			continue
		}
		n := counts[r.ID]
		if n > r.PeakFollowers {
			r.PeakFollowers = n
		}
		if n == 0 && e.year > r.FoundedYear {
			r.ExtinctYear = e.year
			age := e.year - r.FoundedYear
			e.addChronicleLocked(
				"faith",
				fmt.Sprintf("%s (%s) faded into history after %d years (peak %d followers).", r.Name, r.Type, age, r.PeakFollowers),
			)
		}
	}

	if len(e.citizens) < 10 {
		return
	}

	// 2. Check for organic revelations every 20 days.
	if e.tick%20 == 0 && e.livingReligionCountLocked() < MaxLivingReligions {
		e.checkForRevelationLocked(season, counts)
	}

	// 3. Periodic personal reflection: young adults & educated citizens may rethink beliefs.
	if e.tick%35 == 0 {
		e.stepPersonalBeliefShiftsLocked(counts)
	}
}

func (e *Engine) checkForRevelationLocked(season string, counts map[int]int) {
	// Detect striking world phenomena currently active.
	activeAnom := ""
	for _, slot := range e.anomalies {
		if slot.active {
			activeAnom = slot.impl.ID()
			break
		}
	}

	hasFire := false
	for _, b := range e.buildings {
		if b.OnFire {
			hasFire = true
			break
		}
	}

	// Pick a few random adult citizens to evaluate for a moment of awe/revelation.
	samples := 4
	if len(e.citizens) < samples {
		samples = len(e.citizens)
	}
	for s := 0; s < samples; s++ {
		c := e.citizens[e.rng.Intn(len(e.citizens))]
		if c.AgeYears() < 20 || c.JailedDays > 0 || c.ReligionID != 0 {
			continue
		}

		// Require strong inner drive: either spiritual devotion or deep philosophical curiosity.
		spiritualDrive := c.Traits.Faith*0.75 + c.Traits.Curiosity*0.25
		philosophicDrive := c.Traits.Morality*0.50 + c.Traits.Curiosity*0.50
		if spiritualDrive < 0.64 && !(philosophicDrive >= 0.72 && c.Education >= 25) {
			continue
		}

		// Fewer living religions on this island makes a new revelation much more likely.
		islandReligions := 0
		for _, r := range e.religions {
			if r.ExtinctYear == 0 && r.HomeIsland == c.IslandID {
				islandReligions++
			}
		}
		chance := 0.055
		if e.livingReligionCountLocked() == 0 {
			chance = 0.14
		} else if islandReligions == 0 {
			chance = 0.09
		} else if islandReligions >= 2 {
			chance = 0.015
		}
		if activeAnom != "" || hasFire || c.SickDays > 0 || c.OnBoat {
			chance *= 1.8
		}
		if e.rng.Float64() > chance {
			continue
		}

		e.foundReligionLocked(c, season, activeAnom, hasFire)
		return
	}
}

func (e *Engine) foundReligionLocked(founder *Citizen, season, activeAnom string, hasFire bool) *Religion {
	rx, ry := int(math.Round(founder.X)), int(math.Round(founder.Y))
	tile := e.world.At(rx, ry)

	// Determine the lived mystery/experience that sparked the revelation.
	origin := "contemplating the turning of the seasons"
	motif := "Sky"
	switch {
	case activeAnom == "drought":
		origin = "seeking meaning during a scorching drought"
		motif = "Sun"
	case activeAnom == "boom":
		origin = "witnessing a miraculous season of abundance"
		motif = "Harvest"
	case founder.OnBoat:
		origin = "beholding the endless horizon at sea"
		motif = "Tide"
	case hasFire:
		origin = "reflecting on the fierce power of fire"
		motif = "Flame"
	case founder.SickDays > 0:
		origin = "surviving a brush with mortal illness"
		motif = "Breath"
	case tile != nil && (tile.Biome == world.BiomeMountain || tile.Biome == world.BiomeHills):
		origin = "gazing at the stars from the high ridges"
		motif = "Star"
	case tile != nil && tile.Biome == world.BiomeForest:
		origin = "listening to the whispers of the deep forest"
		motif = "Grove"
	case tile != nil && tile.Biome == world.BiomeRiver:
		origin = "meditating beside the flowing river"
		motif = "River"
	case tile != nil && tile.Biome == world.BiomeSand:
		origin = "watching the eternal rhythm of the tides"
		motif = "Tide"
	case season == "Winter":
		origin = "enduring the stillness of deep winter"
		motif = "Dawn"
	}

	// Let the founder's own traits and era organically choose the worldview — zero hardcoded bias.
	relType := e.pickWorldviewLocked(founder)
	name, tenet := e.generateReligionIdentityLocked(relType, motif, founder)
	color := religionPalette[(e.nextReligionID-1)%len(religionPalette)]

	rel := &Religion{
		ID:            e.nextReligionID,
		Name:          name,
		Type:          relType,
		Origin:        origin,
		Tenet:         tenet,
		SacredFigures: sacredFigures(relType, motif),
		Color:         color,
		FounderID:     founder.ID,
		FounderName:   founder.FullName(),
		FoundedYear:   e.year,
		HomeIsland:    founder.IslandID,
		PeakFollowers: 1,
		PrefFaith:     founder.Traits.Faith,
		PrefMorality:  founder.Traits.Morality,
		PrefCuriosity: founder.Traits.Curiosity,
		PrefSocial:    founder.Traits.Social,
	}
	e.nextReligionID++
	e.religions = append(e.religions, rel)
	e.religionByID[rel.ID] = rel

	founder.ReligionID = rel.ID
	founder.Happiness = clamp(founder.Happiness+15, 0, 100)
	founder.AddLog(e.year, fmt.Sprintf("Founded %s (%s) while %s", rel.Name, rel.Type, rel.Origin))

	// Spouse and nearby close listeners may immediately resonate with the founder's vision.
	for _, other := range e.citizens {
		if other.ID == founder.ID || other.IslandID != founder.IslandID {
			continue
		}
		if other.ID == founder.SpouseID || math.Hypot(other.X-founder.X, other.Y-founder.Y) < 6.0 {
			e.tryConvertCitizenLocked(founder, other, 0.55)
		}
	}

	e.addChronicleLocked(
		"faith",
		fmt.Sprintf("%s founded %s (%s) on Island #%d after %s.", founder.FullName(), rel.Name, rel.Type, founder.IslandID, rel.Origin),
	)
	return rel
}

func (e *Engine) pickWorldviewLocked(c *Citizen) string {
	// Weighted stochastic choice from the founder's traits and local context.
	animism := 18.0 + c.Traits.Curiosity*30.0 + c.Traits.Faith*22.0
	if e.era <= EraAgrarian {
		animism += 22.0
	}
	polytheism := 20.0 + c.Traits.Faith*32.0 + c.Traits.Social*22.0 + c.Traits.RiskTolerance*12.0
	monotheism := 18.0 + c.Traits.Faith*36.0 + c.Traits.Morality*28.0 + c.Traits.Ambition*10.0
	philosophy := 8.0 + c.Traits.Curiosity*36.0 + c.Traits.Morality*34.0 + (1.0-c.Traits.Faith)*26.0 + c.Education*0.35
	if e.hasTechLocked("writing") {
		philosophy += 14.0
	}

	total := animism + polytheism + monotheism + philosophy
	roll := e.rng.Float64() * total
	switch {
	case roll < animism:
		return RelTypeAnimism
	case roll < animism+polytheism:
		return RelTypePolytheism
	case roll < animism+polytheism+monotheism:
		return RelTypeMonotheism
	default:
		return RelTypePhilosophy
	}
}

func sacredFigures(tradition, motif string) []string {
	switch tradition {
	case RelTypeAnimism:
		if motif == "" {
			return []string{"Spirits of land, wind, and sea"}
		}
		return []string{"Spirit of the " + motif, "Ancestral Spirits"}
	case RelTypeMonotheism:
		return []string{"The First Maker"}
	case RelTypePolytheism:
		if motif == "" {
			motif = "Sky"
		}
		return []string{"Guardian of the " + motif, "Keeper of the Hearth", "Watcher of the Tides"}
	default:
		return nil
	}
}

func (e *Engine) generateReligionIdentityLocked(relType, motif string, founder *Citizen) (string, string) {
	used := make(map[string]bool, len(e.religions))
	for _, r := range e.religions {
		used[r.Name] = true
	}

	var namePool []string
	var tenetPool []string

	switch relType {
	case RelTypeAnimism:
		namePool = []string{
			"Spirits of the " + motif,
			"Voice of the Wild " + motif,
			"Circle of the Living Earth",
			"Keepers of the " + motif,
			"Breath of Land & Sea",
			"Kin of the Sacred " + motif,
		}
		tenetPool = []string{
			"Every river, grove, and wind holds a living spirit",
			"Walk lightly with the cycles of nature and season",
			"Honor the ancestors who dwell within land and sea",
		}
	case RelTypePolytheism:
		namePool = []string{
			"Pantheon of the " + motif,
			"Rites of the Seven Winds",
			"Old Gods of " + motif + " & Sea",
			"Court of Sun & Storm",
			"Chorus of the Immortals",
			"Temples of the Eternal " + motif,
		}
		tenetPool = []string{
			"Many deities govern harvest, storm, craft, and tide",
			"Offer gratitude to the gods of fate and fortune",
			"Seek balance among the rival powers of heaven",
		}
	case RelTypeMonotheism:
		namePool = []string{
			"Covenant of the One " + motif,
			"Order of the Eternal Light",
			"Faith of the First Maker",
			"The Radiant Unity",
			"Church of the Guiding " + motif,
			"Witness of the One Sky",
		}
		tenetPool = []string{
			"One sovereign creator binds all islands in moral law",
			"Devotion, mercy, and unity transcend earthly strife",
			"Walk in truth beneath a single eternal light",
		}
	default: // Philosophy
		namePool = []string{
			"Way of " + founder.FamilyName,
			"School of the Clear " + motif,
			"The Rational Path",
			"Circle of Civic Virtue",
			"Middle Way of Inquiry",
			"Order of Quiet Reason",
		}
		tenetPool = []string{
			"Wisdom, ethics, and inquiry elevate human life",
			"Question dogma; cultivate compassion and knowledge",
			"Harmony flows from reason, balance, and duty",
		}
	}

	chosenName := namePool[e.rng.Intn(len(namePool))]
	for _, cand := range namePool {
		if !used[cand] {
			chosenName = cand
			break
		}
	}
	if used[chosenName] {
		chosenName = fmt.Sprintf("%s of %s", chosenName, founder.FirstName)
	}

	chosenTenet := tenetPool[e.rng.Intn(len(tenetPool))]
	return chosenName, chosenTenet
}

// religionAffinityLocked returns 0..1 measuring how naturally a citizen resonates with rel.
func (e *Engine) religionAffinityLocked(c *Citizen, rel *Religion) float64 {
	if c == nil || rel == nil || rel.ExtinctYear > 0 {
		return 0
	}
	diff := math.Abs(c.Traits.Morality-rel.PrefMorality)*0.30 +
		math.Abs(c.Traits.Curiosity-rel.PrefCuriosity)*0.25 +
		math.Abs(c.Traits.Social-rel.PrefSocial)*0.15

	base := 1.0 - diff
	switch rel.Type {
	case RelTypePhilosophy:
		base = base*0.55 + c.Traits.Curiosity*0.25 + c.Traits.Morality*0.20 + (c.Education/100.0)*0.12
	case RelTypeAnimism:
		base = base*0.55 + c.Traits.Faith*0.30 + c.Traits.Curiosity*0.15
	case RelTypePolytheism:
		base = base*0.55 + c.Traits.Faith*0.30 + c.Traits.Social*0.15
	case RelTypeMonotheism:
		base = base*0.55 + c.Traits.Faith*0.30 + c.Traits.Morality*0.15
	}
	return clamp(base, 0, 1)
}

// tryConvertCitizenLocked models organic peer-to-peer conversion or preaching without forcing uniformity.
func (e *Engine) tryConvertCitizenLocked(speaker, listener *Citizen, strength float64) bool {
	if speaker == nil || listener == nil || speaker.ReligionID == 0 || speaker.ReligionID == listener.ReligionID {
		return false
	}
	rel := e.religionForCitizenLocked(speaker)
	if rel == nil || rel.ExtinctYear > 0 {
		return false
	}

	aff := e.religionAffinityLocked(listener, rel)
	if rel.Type != RelTypePhilosophy && listener.Traits.Faith < 0.24 {
		return false
	}

	// Converting someone who already holds another faith requires significantly better fit.
	if listener.ReligionID > 0 {
		curr := e.religionForCitizenLocked(listener)
		if curr != nil && curr.ExtinctYear == 0 {
			currAff := e.religionAffinityLocked(listener, curr)
			if aff < currAff+0.16 {
				return false
			}
			strength *= 0.30
		}
	}

	chance := strength * aff * (0.45 + speaker.Traits.Social*0.55)
	if e.rng.Float64() < chance {
		prev := e.religionForCitizenLocked(listener)
		listener.ReligionID = rel.ID
		listener.Happiness = clamp(listener.Happiness+4, 0, 100)
		if prev != nil {
			listener.AddLog(e.year, fmt.Sprintf("Left %s to join %s", prev.Name, rel.Name))
		} else {
			listener.AddLog(e.year, fmt.Sprintf("Embraced %s (%s)", rel.Name, rel.Type))
		}
		return true
	}
	return false
}

func (e *Engine) stepPersonalBeliefShiftsLocked(counts map[int]int) {
	for _, c := range e.citizens {
		if c.AgeYears() < 16 || c.JailedDays > 0 {
			continue
		}
		// Some low-faith, highly educated modern citizens choose a secular life.
		if c.ReligionID > 0 {
			rel := e.religionForCitizenLocked(c)
			if rel != nil && rel.Type != RelTypePhilosophy && c.Traits.Faith < 0.28 && c.Education > 50 {
				if e.rng.Float64() < 0.04 {
					c.ReligionID = 0
					c.AddLog(e.year, fmt.Sprintf("Stepped away from %s for a secular path", rel.Name))
				}
			}
			continue
		}

		// Unaffiliated spiritual adults may organically join a thriving faith on their island.
		if c.Traits.Faith > 0.62 && e.rng.Float64() < 0.03 {
			var best *Religion
			bestScore := 0.55
			for _, r := range e.religions {
				if r.ExtinctYear > 0 || counts[r.ID] == 0 {
					continue
				}
				sc := e.religionAffinityLocked(c, r)
				if r.HomeIsland == c.IslandID {
					sc += 0.12
				}
				if sc > bestScore {
					bestScore = sc
					best = r
				}
			}
			if best != nil {
				c.ReligionID = best.ID
				c.AddLog(e.year, fmt.Sprintf("Joined %s", best.Name))
			}
		}
	}
}

func (e *Engine) inheritChildReligionLocked(mother, father, baby *Citizen) {
	if mother == nil || father == nil || baby == nil {
		return
	}
	if mother.ReligionID > 0 && mother.ReligionID == father.ReligionID {
		baby.ReligionID = mother.ReligionID
	} else if mother.ReligionID > 0 && e.rng.Float64() < 0.45 {
		baby.ReligionID = mother.ReligionID
	} else if father.ReligionID > 0 && e.rng.Float64() < 0.45 {
		baby.ReligionID = father.ReligionID
	}
}

func (e *Engine) findReligionSiteLocked(x, y float64, islandID, relID int) *Building {
	var best *Building
	bestDist := 1e9
	for _, b := range e.buildings {
		if b.Kind != "shrine" || b.IslandID != islandID {
			continue
		}
		if relID > 0 && b.ReligionID != relID {
			continue
		}
		d := math.Hypot(float64(b.X)-x, float64(b.Y)-y)
		if d < bestDist {
			bestDist = d
			best = b
		}
	}
	return best
}

// executeReligionPreachLocked drives Priests/Philosophers to found faiths, erect or
// upgrade era-appropriate sacred sites for their specific faith, and share their tenets.
func (e *Engine) executeReligionPreachLocked(
	c *Citizen,
	rx, ry int,
	demand IslandDemand,
	resCount func(int, BuildProject) int,
	incRes func(int, BuildProject),
) {
	rel := e.religionForCitizenLocked(c)

	// Unaffiliated spiritual citizen acting as Priest: adopt local faith or receive a revelation.
	if rel == nil {
		var best *Religion
		bestAff := 0.56
		for _, r := range e.religions {
			if r.ExtinctYear > 0 {
				continue
			}
			if a := e.religionAffinityLocked(c, r); a > bestAff {
				bestAff = a
				best = r
			}
		}
		if best != nil && e.rng.Float64() < 0.7 {
			c.ReligionID = best.ID
			rel = best
			c.AddLog(e.year, fmt.Sprintf("Became a devoted voice of %s", rel.Name))
		} else if e.livingReligionCountLocked() < MaxLivingReligions && c.AgeYears() >= 20 {
			rel = e.foundReligionLocked(c, seasonForDay(e.day), "", false)
		}
	}

	if rel == nil {
		e.wanderStepLocked(c)
		return
	}

	c.GoalLabel = "Preaching " + rel.Name

	// Count sacred sites and followers for THIS religion on THIS island.
	siteCount := 0
	var upgradeTarget *Building
	maxSiteLvl := e.sacredSiteMaxLevelLocked()
	for _, b := range e.buildings {
		if b.Kind == "shrine" && b.IslandID == c.IslandID && b.ReligionID == rel.ID {
			siteCount++
			if b.Level < maxSiteLvl && upgradeTarget == nil {
				upgradeTarget = b
			}
		}
	}
	islandFollowers := 0
	for _, other := range e.citizens {
		if other.IslandID == c.IslandID && other.ReligionID == rel.ID {
			islandFollowers++
		}
	}

	// 1. Upgrade an existing sacred site of this faith to the current Era's architecture.
	if upgradeTarget != nil && islandFollowers >= 10 && c.BuildProject == ProjectNone {
		stoneNeed := float64(upgradeTarget.Level) * 8.0
		if c.StoneStock < stoneNeed {
			e.gatherStoneLocked(c, rx, ry, 1.0)
			c.GoalLabel = "Gathering stone for " + rel.Name
			return
		}
		e.walkTowardLocked(c, float64(upgradeTarget.X), float64(upgradeTarget.Y), 0.72)
		if math.Hypot(c.X-float64(upgradeTarget.X), c.Y-float64(upgradeTarget.Y)) < 1.6 {
			c.StoneStock -= stoneNeed
			upgradeTarget.Level++
			upgradeTarget.AccentColor = rel.Color
			e.dayGDP += 35 * float64(upgradeTarget.Level)
			c.AddLog(e.year, fmt.Sprintf("Expanded %s's %s", rel.Name, upgradeTarget.DisplayName()))
			e.addChronicleLocked("faith", fmt.Sprintf("%s dedicated a %s for %s on Island #%d.", c.FullName(), upgradeTarget.DisplayName(), rel.Name, c.IslandID))
		}
		return
	}

	// 2. Build a new sacred site for this faith once it has enough local believers.
	wantSites := 0
	if islandFollowers >= 6 {
		wantSites = 1 + islandFollowers/55
	}
	needSite := c.BuildProject == ProjectShrine || (siteCount < wantSites && demand.ResidentialCount > 0 && resCount(c.IslandID, ProjectShrine) < 1)
	if needSite {
		if c.BuildProject != ProjectShrine {
			c.BuildProject = ProjectShrine
			incRes(c.IslandID, ProjectShrine)
		}
		if !e.ensureWoodLocked(c, rx, ry, ShrineWoodCost, 1.0) {
			c.GoalLabel = "Gathering timber for " + rel.Name + " site"
			return
		}
		bx, by, ok := e.findBuildSiteLocked(rx, ry, c.IslandID, "shrine")
		if !ok {
			c.BuildProject = ProjectNone
			return
		}
		e.walkTowardLocked(c, float64(bx), float64(by), 0.75)
		if math.Hypot(c.X-float64(bx), c.Y-float64(by)) < 1.5 {
			c.WoodStock -= ShrineWoodCost
			startLvl := 1
			if maxSiteLvl >= 2 && e.hasTechLocked("masonry") {
				startLvl = 2
			}
			b := e.createBuildingLocked("shrine", startLvl, bx, by, c.IslandID)
			b.ReligionID = rel.ID
			b.AccentColor = rel.Color
			c.BuildProject = ProjectNone
			e.dayGDP += 42
			c.AddLog(e.year, fmt.Sprintf("Built a %s for %s", b.DisplayName(), rel.Name))
			e.addChronicleLocked("faith", fmt.Sprintf("%s raised a %s for %s on Island #%d.", c.FullName(), b.DisplayName(), rel.Name, c.IslandID))
		}
		return
	}

	// 3. Gather at the faith's local sacred site (or town square) and preach to nearby listeners.
	if site := e.findReligionSiteLocked(c.X, c.Y, c.IslandID, rel.ID); site != nil {
		if math.Hypot(c.X-float64(site.X), c.Y-float64(site.Y)) > 2.2 {
			e.travelToLocked(c, float64(site.X), float64(site.Y), 0.68, site.DisplayName())
		}
	} else {
		e.wanderStepLocked(c)
	}

	c.Wealth += 1.6
	e.dayGDP += 2.0
	if rel.Type == RelTypePhilosophy {
		e.recordResearchEvidenceLocked(c, "study", 0.0045)
	}

	for _, other := range e.citizens {
		if other.ID == c.ID || other.IslandID != c.IslandID || other.OnBoat || other.VehicleID > 0 {
			continue
		}
		if math.Hypot(c.X-other.X, c.Y-other.Y) < 6.5 {
			other.Happiness = clamp(other.Happiness+0.7, 0, 100)
			if rel.Type == RelTypeMonotheism || rel.Type == RelTypePhilosophy {
				other.Traits.Morality = clamp(other.Traits.Morality+0.002, 0.03, 0.97)
			}
			if other.ReligionID != rel.ID {
				e.tryConvertCitizenLocked(c, other, 0.08)
			}
		}
	}
}

func (e *Engine) religionSummariesLocked() ([]ReligionSummary, int) {
	counts := make(map[int]int, len(e.religions))
	secular := 0
	for _, c := range e.citizens {
		if c.ReligionID > 0 {
			if r, ok := e.religionByID[c.ReligionID]; ok && r.ExtinctYear == 0 {
				counts[r.ID]++
				continue
			}
		}
		secular++
	}

	sites := make(map[int]int, len(e.religions))
	for _, b := range e.buildings {
		if b.Kind == "shrine" && b.ReligionID > 0 {
			sites[b.ReligionID]++
		}
	}

	out := make([]ReligionSummary, 0, len(e.religions))
	for _, r := range e.religions {
		out = append(out, ReligionSummary{
			ID:            r.ID,
			Name:          r.Name,
			Type:          r.Type,
			Origin:        r.Origin,
			Tenet:         r.Tenet,
			Color:         r.Color,
			FounderName:   r.FounderName,
			FoundedYear:   r.FoundedYear,
			HomeIsland:    r.HomeIsland,
			Followers:     counts[r.ID],
			PeakFollowers: r.PeakFollowers,
			Sites:         sites[r.ID],
			ExtinctYear:   r.ExtinctYear,
		})
	}

	// Living religions first (by followers descending), then extinct religions (by peak descending).
	sort.Slice(out, func(i, j int) bool {
		iLive := out[i].ExtinctYear == 0
		jLive := out[j].ExtinctYear == 0
		if iLive != jLive {
			return iLive
		}
		if out[i].Followers != out[j].Followers {
			return out[i].Followers > out[j].Followers
		}
		if out[i].PeakFollowers != out[j].PeakFollowers {
			return out[i].PeakFollowers > out[j].PeakFollowers
		}
		return out[i].ID < out[j].ID
	})

	return out, secular
}
