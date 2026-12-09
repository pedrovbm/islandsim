package sim

import (
	"fmt"
	"math"
	"slices"
	"sort"
)

const (
	RelNeutral   = "Neutral"
	RelTradePact = "Trade Pact"
	RelAlliance  = "Alliance"
	RelRivalry   = "Rivalry"
	RelWar       = "At War"

	MaxWarHistory = 40
)

// DiplomaticRelation tracks bilateral standing between two polities (PolityA < PolityB).
type DiplomaticRelation struct {
	PolityA        int     `json:"a"`
	PolityB        int     `json:"b"`
	Score          float64 `json:"score"` // -100..+100
	State          string  `json:"state"`
	SinceYear      int     `json:"sinceYear"`
	TruceUntilYear int     `json:"truceUntilYear,omitempty"`
	ActiveWarID    int     `json:"activeWarId,omitempty"`
}

// WarRecord chronicles an ongoing or concluded armed conflict between two polities.
type WarRecord struct {
	ID            int    `json:"id"`
	AttackerID    int    `json:"attackerId"`
	AttackerName  string `json:"attackerName"`
	AttackerColor string `json:"attackerColor"`
	DefenderID    int    `json:"defenderId"`
	DefenderName  string `json:"defenderName"`
	DefenderColor string `json:"defenderColor"`
	Cause         string `json:"cause"`
	StartYear     int    `json:"startYear"`
	EndYear       int    `json:"endYear,omitempty"`
	Active        bool   `json:"active"`
	WarScore      int    `json:"warScore"` // -100 (defender winning) .. +100 (attacker winning)
	Battles       int    `json:"battles"`
	Casualties    int    `json:"casualties"`
	BuildingsLost int    `json:"buildingsLost"`
	IslandsTaken  int    `json:"islandsTaken"`
	AtomicUsed    bool   `json:"atomicUsed,omitempty"`
	Outcome       string `json:"outcome,omitempty"`
}

// RelationView is serialized to /api/analytics for live bilateral diplomacy rows.
type RelationView struct {
	PolityA     int    `json:"aId"`
	NameA       string `json:"aName"`
	ColorA      string `json:"aColor"`
	PolityB     int    `json:"bId"`
	NameB       string `json:"bName"`
	ColorB      string `json:"bColor"`
	Score       int    `json:"score"`
	State       string `json:"state"`
	SinceYear   int    `json:"sinceYear"`
	TruceUntil  int    `json:"truceUntil,omitempty"`
	ActiveWarID int    `json:"activeWarId,omitempty"`
}

// DiplomacySummary is streamed to /api/analytics for the Diplomacy & Wars panel.
type DiplomacySummary struct {
	WorldClimate  string         `json:"worldClimate"`
	ActiveWars    int            `json:"activeWars"`
	Alliances     int            `json:"alliances"`
	TradePacts    int            `json:"tradePacts"`
	Rivalries     int            `json:"rivalries"`
	TotalWars     int            `json:"totalWars"`
	TotalWarDead  int            `json:"totalWarDead"`
	AtomicStrikes int            `json:"atomicStrikes"`
	Relations     []RelationView `json:"relations"`
	Wars          []WarRecord    `json:"wars"`
}

func relPairKey(a, b int) int64 {
	if a > b {
		a, b = b, a
	}
	return (int64(a) << 32) | int64(uint32(b))
}

func (e *Engine) initDiplomacyLocked() {
	e.relations = nil
	e.relationByPair = make(map[int64]*DiplomaticRelation)
	e.wars = nil
	e.nextWarID = 1
	e.totalWarDead = 0
	e.atomicStrikes = 0
}

func (e *Engine) hydrateDiplomacyLocked() {
	if e.relationByPair == nil {
		e.relationByPair = make(map[int64]*DiplomaticRelation, len(e.relations))
	}
	for _, r := range e.relations {
		if r.PolityA > r.PolityB {
			r.PolityA, r.PolityB = r.PolityB, r.PolityA
		}
		e.relationByPair[relPairKey(r.PolityA, r.PolityB)] = r
	}
	maxWarID := 0
	for _, w := range e.wars {
		if w.ID > maxWarID {
			maxWarID = w.ID
		}
	}
	if e.nextWarID <= maxWarID {
		e.nextWarID = maxWarID + 1
	}
}

func (e *Engine) ensureRelationLocked(aID, bID int) *DiplomaticRelation {
	if aID > bID {
		aID, bID = bID, aID
	}
	key := relPairKey(aID, bID)
	if r, ok := e.relationByPair[key]; ok {
		return r
	}

	initScore := 12.0
	pa, pb := e.polityByID[aID], e.polityByID[bID]
	if pa != nil && pb != nil {
		// Newly independent colonies start with slight friction toward their former motherland.
		if pa.ParentID == pb.ID || pb.ParentID == pa.ID {
			initScore = -8.0
		}
		if pa.Government == GovUtopia || pb.Government == GovUtopia {
			initScore += 18.0
		}
		if pa.Government == GovAnarchy || pb.Government == GovAnarchy {
			initScore -= 22.0
		}
	}

	rel := &DiplomaticRelation{
		PolityA:   aID,
		PolityB:   bID,
		Score:     initScore,
		State:     RelNeutral,
		SinceYear: e.year,
	}
	e.relations = append(e.relations, rel)
	e.relationByPair[key] = rel
	return rel
}

func (e *Engine) findWarByIDLocked(id int) *WarRecord {
	for _, w := range e.wars {
		if w.ID == id {
			return w
		}
	}
	return nil
}

func (e *Engine) activeWarCountLocked() int {
	n := 0
	for _, w := range e.wars {
		if w.Active {
			n++
		}
	}
	return n
}

func (e *Engine) allianceCountLocked() int {
	n := 0
	for _, r := range e.relations {
		if r.State != RelAlliance {
			continue
		}
		pa, pb := e.polityByID[r.PolityA], e.polityByID[r.PolityB]
		if pa != nil && pb != nil && pa.FallenYear == 0 && pb.FallenYear == 0 {
			n++
		}
	}
	return n
}

func (e *Engine) polityMilitaryPowerLocked(p *Polity, members []*Citizen, demands map[int]IslandDemand) float64 {
	if p == nil || len(members) == 0 {
		return 0
	}
	guards := 0
	adults := 0
	riskSum := 0.0
	for _, c := range members {
		if c.AgeYears() >= 16 && c.JailedDays == 0 {
			adults++
			riskSum += c.Traits.RiskTolerance
			if c.Profession == ProfGuard || c.Profession == ProfCriminal {
				guards++
			}
		}
	}

	islands := e.polityOwnedIslandsLocked(p.ID)
	docks, airports, factories := 0, 0, 0
	for _, isl := range islands {
		d := demands[isl]
		docks += d.DockCount
		airports += d.AirportCount
		factories += d.FactoryCount
	}

	techMult := 1.0
	if e.hasTechLocked("metallurgy") {
		techMult += 0.35
	}
	if e.hasTechLocked("caravels") {
		techMult += 0.25
	}
	if e.hasTechLocked("steam_power") {
		techMult += 0.45
	}
	if e.hasTechLocked("combustion") {
		techMult += 0.45
	}
	if e.hasTechLocked("aviation") {
		techMult += 0.55
	}
	if e.hasTechLocked("vtol_maglev") {
		techMult += 0.65
	}

	base := float64(adults)*0.8 + float64(guards)*4.5 + float64(factories)*5.0 +
		float64(docks)*3.0 + float64(airports)*8.0 + math.Min(40.0, p.Treasury*0.04)
	if adults > 0 {
		base *= 0.8 + (riskSum/float64(adults))*0.45
	}
	if p.Government == GovMonarchy || p.Government == GovAnarchy {
		base *= 1.15
	}
	return base * techMult
}

func (e *Engine) eraWeaponLabelLocked() string {
	switch {
	case e.hasTechLocked("orbital_launch") || e.hasTechLocked("vtol_maglev"):
		return "autonomous VTOL drones"
	case e.hasTechLocked("aviation"):
		return "air strikes & mechanized divisions"
	case e.hasTechLocked("steam_power"):
		return "artillery & steam ironclads"
	case e.hasTechLocked("caravels") || e.hasTechLocked("metallurgy"):
		return "iron blades & caravel fleets"
	default:
		return "spears & war canoes"
	}
}

func (e *Engine) removeDeadCitizensLocked(deadIDs []int) {
	if len(deadIDs) == 0 {
		return
	}
	deadSet := make(map[int]struct{}, len(deadIDs))
	for _, id := range deadIDs {
		if _, dup := deadSet[id]; dup {
			continue
		}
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

// stepDiplomacyAndWarLocked evaluates bilateral relations, peaceful trade/research pacts,
// war declarations, era-scaled battles, island conquests, peace treaties, and atomic risk.
func (e *Engine) stepDiplomacyAndWarLocked() {
	if e.relationByPair == nil {
		e.initDiplomacyLocked()
	}

	// Collect living polities.
	var living []*Polity
	for _, p := range e.polities {
		if p.FallenYear == 0 {
			living = append(living, p)
		}
	}

	// Conclude any dangling wars if a participant already collapsed.
	for _, w := range e.wars {
		if !w.Active {
			continue
		}
		pa, pb := e.polityByID[w.AttackerID], e.polityByID[w.DefenderID]
		if pa == nil || pb == nil || pa.FallenYear > 0 || pb.FallenYear > 0 {
			w.Active = false
			w.EndYear = e.year
			if w.Outcome == "" {
				w.Outcome = "Ended after state collapse"
			}
		}
	}

	if len(living) < 2 {
		return
	}

	// Run diplomacy & war simulation every 20 ticks.
	if e.tick%20 != 0 {
		return
	}

	demands := e.computeIslandDemandsLocked()
	citizensByPolity := make(map[int][]*Citizen)
	citizensByIsland := make(map[int][]*Citizen)
	for _, c := range e.citizens {
		citizensByIsland[c.IslandID] = append(citizensByIsland[c.IslandID], c)
		if p := e.polityForIslandLocked(c.IslandID); p != nil && p.FallenYear == 0 {
			citizensByPolity[p.ID] = append(citizensByPolity[p.ID], c)
		}
	}

	// Compute per-polity mean morality, ambition, and resource status.
	type polMetrics struct {
		moral        float64
		ambition     float64
		risk         float64
		fuelShortage bool
		hasOilOrFuel bool
		canSail      bool
		power        float64
	}
	metrics := make(map[int]polMetrics, len(living))
	for _, p := range living {
		mems := citizensByPolity[p.ID]
		var pm polMetrics
		if len(mems) > 0 {
			for _, c := range mems {
				pm.moral += c.Traits.Morality
				pm.ambition += c.Traits.Ambition
				pm.risk += c.Traits.RiskTolerance
			}
			fn := float64(len(mems))
			pm.moral /= fn
			pm.ambition /= fn
			pm.risk /= fn
		}
		for _, isl := range e.polityOwnedIslandsLocked(p.ID) {
			d := demands[isl]
			if d.FuelShortage {
				pm.fuelShortage = true
			}
			if d.OilRigCount > 0 || d.FuelStock >= 35 {
				pm.hasOilOrFuel = true
			}
			if d.DockCount > 0 || d.AirportCount > 0 {
				pm.canSail = true
			}
		}
		if e.hasTechLocked("sailing") || e.hasTechLocked("aviation") {
			pm.canSail = true
		}
		pm.power = e.polityMilitaryPowerLocked(p, mems, demands)
		metrics[p.ID] = pm
	}

	// 1. Update bilateral relations for every living pair.
	for i := 0; i < len(living); i++ {
		for j := i + 1; j < len(living); j++ {
			pa, pb := living[i], living[j]
			rel := e.ensureRelationLocked(pa.ID, pb.ID)
			ma, mb := metrics[pa.ID], metrics[pb.ID]

			if rel.State == RelWar {
				continue
			}

			// Compute organic diplomatic target score from governments, leaders, beliefs & resources.
			target := 8.0
			avgMoral := (ma.moral + mb.moral) * 0.5
			avgAmb := (ma.ambition + mb.ambition) * 0.5

			// High-morality societies drift naturally toward peace & cooperation.
			target += (avgMoral - 0.48) * 95.0
			// High collective ambition creates border friction.
			target -= math.Max(0, avgAmb-0.52) * 70.0

			// Government alignment.
			if pa.Government == pb.Government && pa.Government != GovAnarchy {
				target += 16.0
			}
			if pa.Government == GovUtopia || pb.Government == GovUtopia {
				target += 28.0
			}
			if pa.Government == GovRepublic && pb.Government == GovRepublic {
				target += 18.0
			}
			if pa.Government == GovAnarchy || pb.Government == GovAnarchy {
				target -= 42.0
			}
			if (pa.Government == GovRepublic && pb.Government == GovMonarchy) ||
				(pb.Government == GovRepublic && pa.Government == GovMonarchy) {
				target -= 14.0
			}

			// Religious harmony vs. theocratic rivalry.
			if pa.StateReligionID > 0 && pb.StateReligionID > 0 {
				if pa.StateReligionID == pb.StateReligionID {
					target += 26.0
				} else if pa.Government == GovTheocracy || pb.Government == GovTheocracy {
					target -= 34.0
				} else {
					target -= 12.0
				}
			}

			// Resource envy: an oil-starved Industrial nation eyeing a neighbor's reserves.
			if (ma.fuelShortage && mb.hasOilOrFuel) || (mb.fuelShortage && ma.hasOilOrFuel) {
				target -= 22.0
			}

			// Leader personality influence.
			if la := e.citizenByID[pa.LeaderID]; la != nil {
				target += (la.Traits.Morality-0.5)*22.0 - (la.Traits.Ambition-0.5)*18.0
			}
			if lb := e.citizenByID[pb.LeaderID]; lb != nil {
				target += (lb.Traits.Morality-0.5)*22.0 - (lb.Traits.Ambition-0.5)*18.0
			}

			target = clamp(target, -100, 100)
			rel.Score = clamp(rel.Score+(target-rel.Score)*0.12+(e.rng.Float64()-0.5)*4.0, -100, 100)

			// Apply active Trade Pact / Alliance benefits.
			if rel.State == RelTradePact || rel.State == RelAlliance {
				e.applyPeacefulCooperationLocked(pa, pb, rel.State == RelAlliance, citizensByPolity)
			}

			// State transitions (Peaceful Treaties, Rivalry, or War Declarations).
			switch rel.State {
			case RelNeutral:
				if rel.Score >= 36 && e.rng.Float64() < 0.25 {
					rel.State = RelTradePact
					rel.SinceYear = e.year
					e.addChronicleLocked("economy", fmt.Sprintf("%s and %s signed a Trade Pact, sharing resources and markets.", pa.Name, pb.Name))
				} else if rel.Score <= -34 && e.rng.Float64() < 0.25 {
					rel.State = RelRivalry
					rel.SinceYear = e.year
					e.addChronicleLocked("society", fmt.Sprintf("Diplomatic tensions flared into Rivalry between %s and %s.", pa.Name, pb.Name))
				}

			case RelTradePact:
				if rel.Score >= 68 && e.rng.Float64() < 0.20 {
					rel.State = RelAlliance
					rel.SinceYear = e.year
					e.addChronicleLocked("society", fmt.Sprintf("%s and %s forged a full Peace & Research Alliance!", pa.Name, pb.Name))
				} else if rel.Score < 14 {
					rel.State = RelNeutral
					rel.SinceYear = e.year
				}

			case RelAlliance:
				if rel.Score < 32 {
					rel.State = RelTradePact
					rel.SinceYear = e.year
					e.addChronicleLocked("society", fmt.Sprintf("The Alliance between %s and %s cooled back to a Trade Pact.", pa.Name, pb.Name))
				}

			case RelRivalry:
				if rel.Score > -8 {
					rel.State = RelNeutral
					rel.SinceYear = e.year
					e.addChronicleLocked("society", fmt.Sprintf("%s and %s eased tensions and restored Neutral relations.", pa.Name, pb.Name))
					continue
				}
				// Consider declaring war only if truce expired, at least one side can project force across water, and hostility is severe.
				if e.year >= rel.TruceUntilYear && rel.Score <= -56 && (ma.canSail || mb.canSail) {
					attacker, defender := pa, pb
					aMet, dMet := ma, mb
					if mb.power > ma.power*1.15 || (pb.Government == GovMonarchy && pa.Government != GovMonarchy) {
						attacker, defender = pb, pa
						aMet, dMet = mb, ma
					}
					// Utopias never initiate wars of aggression.
					if attacker.Government == GovUtopia {
						continue
					}
					if len(citizensByPolity[attacker.ID]) < 14 || len(citizensByPolity[defender.ID]) < 10 {
						continue
					}
					warChance := 0.04 + math.Max(0, (-rel.Score-55)/100.0)*0.16 + math.Max(0, aMet.ambition-0.5)*0.14
					if attacker.Government == GovAnarchy || attacker.Government == GovMonarchy {
						warChance += 0.06
					}
					if aMet.power < dMet.power*0.6 {
						warChance *= 0.25 // Deterrence prevents suicidal wars
					}
					if e.rng.Float64() < warChance {
						cause := e.pickWarCauseLocked(attacker, defender, aMet.fuelShortage && dMet.hasOilOrFuel)
						e.declareWarLocked(rel, attacker, defender, cause)
					}
				}
			}
		}
	}

	// 2. Resolve active wars (raids, battles, conquest, atomic escalation, peace treaties).
	for _, w := range e.wars {
		if !w.Active {
			continue
		}
		e.stepActiveWarLocked(w, demands, citizensByPolity, citizensByIsland)
	}
}

func (e *Engine) applyPeacefulCooperationLocked(pa, pb *Polity, isAlliance bool, citizensByPolity map[int][]*Citizen) {
	// Balance fuel & wood surpluses across partner islands peacefully.
	islA := e.polityOwnedIslandsLocked(pa.ID)
	islB := e.polityOwnedIslandsLocked(pb.ID)
	if len(islA) > 0 && len(islB) > 0 {
		a0, b0 := islA[0], islB[0]
		if e.fuelByIsland[a0] > 40 && e.fuelByIsland[b0] < 15 {
			shift := 6.0
			e.fuelByIsland[a0] -= shift
			e.fuelByIsland[b0] += shift
		} else if e.fuelByIsland[b0] > 40 && e.fuelByIsland[a0] < 15 {
			shift := 6.0
			e.fuelByIsland[b0] -= shift
			e.fuelByIsland[a0] += shift
		}
		if e.woodByIsland[a0] > 60 && e.woodByIsland[b0] < 20 {
			e.woodByIsland[a0] -= 8
			e.woodByIsland[b0] += 8
		} else if e.woodByIsland[b0] > 60 && e.woodByIsland[a0] < 20 {
			e.woodByIsland[b0] -= 8
			e.woodByIsland[a0] += 8
		}
	}

	tradeBonus := 12.0
	if isAlliance {
		tradeBonus = 22.0
	}
	pa.Treasury = clamp(pa.Treasury+tradeBonus*0.15, 0, 50000)
	pb.Treasury = clamp(pb.Treasury+tradeBonus*0.15, 0, 50000)
	e.dayGDP += tradeBonus

	// Research alliances share scientific insights cleanly across nations.
	if isAlliance {
		if mems := citizensByPolity[pa.ID]; len(mems) > 0 {
			e.recordResearchEvidenceLocked(mems[e.rng.Intn(len(mems))], "study", 0.06)
		}
		if mems := citizensByPolity[pb.ID]; len(mems) > 0 {
			e.recordResearchEvidenceLocked(mems[e.rng.Intn(len(mems))], "study", 0.06)
		}
	}
}

func (e *Engine) pickWarCauseLocked(attacker, defender *Polity, resourceEnvy bool) string {
	switch {
	case attacker.Government == GovAnarchy:
		return "Syndicate Plunder"
	case resourceEnvy:
		return "Oil & Resource Scarcity"
	case attacker.StateReligionID > 0 && defender.StateReligionID > 0 && attacker.StateReligionID != defender.StateReligionID:
		return "Religious Crusade"
	case attacker.Government == GovMonarchy:
		return "Imperial Conquest"
	case attacker.Government != defender.Government:
		return "Ideological Clash"
	default:
		return "Territorial Rivalry"
	}
}

func (e *Engine) declareWarLocked(rel *DiplomaticRelation, attacker, defender *Polity, cause string) {
	w := &WarRecord{
		ID:            e.nextWarID,
		AttackerID:    attacker.ID,
		AttackerName:  attacker.Name,
		AttackerColor: attacker.Color,
		DefenderID:    defender.ID,
		DefenderName:  defender.Name,
		DefenderColor: defender.Color,
		Cause:         cause,
		StartYear:     e.year,
		Active:        true,
	}
	e.nextWarID++
	e.wars = append(e.wars, w)
	if len(e.wars) > MaxWarHistory {
		// Trim oldest concluded wars first so active wars are never dropped.
		trimmed := make([]*WarRecord, 0, MaxWarHistory)
		drop := len(e.wars) - MaxWarHistory
		for _, rec := range e.wars {
			if !rec.Active && drop > 0 {
				drop--
				continue
			}
			trimmed = append(trimmed, rec)
		}
		e.wars = trimmed
	}

	rel.State = RelWar
	rel.Score = -95
	rel.SinceYear = e.year
	rel.ActiveWarID = w.ID

	e.addChronicleLocked(
		"war",
		fmt.Sprintf("WAR DECLARED: %s marched against %s over %s using %s!", attacker.Name, defender.Name, cause, e.eraWeaponLabelLocked()),
	)
}

func (e *Engine) stepActiveWarLocked(
	w *WarRecord,
	demands map[int]IslandDemand,
	citizensByPolity map[int][]*Citizen,
	citizensByIsland map[int][]*Citizen,
) {
	pa := e.polityByID[w.AttackerID]
	pb := e.polityByID[w.DefenderID]
	if pa == nil || pb == nil || pa.FallenYear > 0 || pb.FallenYear > 0 {
		e.concludeWarLocked(w, "Ended by state collapse")
		return
	}

	memsA := citizensByPolity[pa.ID]
	memsB := citizensByPolity[pb.ID]
	if len(memsA) == 0 || len(memsB) == 0 {
		e.concludeWarLocked(w, "Ended with no remaining combatants")
		return
	}

	// Keep names fresh if a monarchy shifted between Kingdom and Empire.
	w.AttackerName = pa.Name
	w.DefenderName = pb.Name

	powA := e.polityMilitaryPowerLocked(pa, memsA, demands) * (0.75 + e.rng.Float64()*0.50)
	powB := e.polityMilitaryPowerLocked(pb, memsB, demands) * (0.75 + e.rng.Float64()*0.50)

	// Drain treasuries and happiness during wartime.
	pa.Treasury = math.Max(0, pa.Treasury-float64(len(memsA))*0.35)
	pb.Treasury = math.Max(0, pb.Treasury-float64(len(memsB))*0.35)
	pa.Stability = clamp(pa.Stability-1.8, 0, 100)
	pb.Stability = clamp(pb.Stability-1.8, 0, 100)

	// Engage a battle roughly every 3rd diplomacy tick (~60 days).
	if e.rng.Float64() < 0.36 {
		w.Battles++
		defendedIsland := pb.CapitalIsl
		// Resolve the raid at one defending settlement, so its walls do not protect the whole polity.
		if islands := e.polityOwnedIslandsLocked(pb.ID); len(islands) > 0 {
			defendedIsland = islands[e.rng.Intn(len(islands))]
		}
		wall := e.fortificationLocked(defendedIsland)
		protection := e.settlementProtectionLocked(wall)
		powB *= 1 + protection
		if protection > 0 {
			// Replace the state rather than mutating a perimeter already sent to readers.
			wall.Fortification = &Fortification{
				Condition: max(0, wall.Fortification.Condition-5-e.era*2),
				Segments:  wall.Fortification.Segments,
			}
		}
		winner, loser := pa, pb
		loserMems := memsB
		scoreDelta := 18
		if powB > powA {
			winner, loser = pb, pa
			loserMems = memsA
			scoreDelta = -18
		}
		w.WarScore = int(clamp(float64(w.WarScore+scoreDelta), -100, 100))

		if loser.ID == pb.ID && len(citizensByIsland[defendedIsland]) > 0 {
			loserMems = citizensByIsland[defendedIsland]
		}

		// Era-scaled casualty count.
		maxCas := 1 + e.era
		if len(loserMems) < 8 {
			maxCas = 1
		}
		casualties := 1 + e.rng.Intn(maxCas)
		if casualties > len(loserMems)/2 {
			casualties = maxInt(1, len(loserMems)/3)
		}

		// Pick adult casualties from the losing side (preferring guards/combatants).
		var deadIDs []int
		for k := 0; k < casualties && len(loserMems) > 0; k++ {
			victim := loserMems[e.rng.Intn(len(loserMems))]
			if (victim.AgeYears() < 15 && len(loserMems) > 4) || slices.Contains(deadIDs, victim.ID) ||
				(loser.ID == pb.ID && victim.IslandID == defendedIsland && protection > 0 && e.rng.Float64() < protection) {
				continue
			}
			deadIDs = append(deadIDs, victim.ID)
		}
		if len(deadIDs) > 0 {
			e.removeDeadCitizensLocked(deadIDs)
			w.Casualties += len(deadIDs)
			e.totalWarDead += len(deadIDs)
		}

		// Industrial+ battles can ignite fires in the losing nation's settlements.
		loserIslands := e.polityOwnedIslandsLocked(loser.ID)
		if e.era >= EraMedieval && len(loserIslands) > 0 && e.rng.Float64() < 0.45 {
			targetIsl := loserIslands[e.rng.Intn(len(loserIslands))]
			if loser.ID == pb.ID {
				targetIsl = defendedIsland
				if protection > 0 && e.rng.Float64() < protection {
					targetIsl = 0
				}
			}
			for _, b := range e.buildings {
				if b.IslandID == targetIsl && !b.OnFire && b.Fortification == nil {
					b.OnFire = true
					b.FireProgress = 0
					break
				}
			}
		}

		if w.Battles == 1 || w.Battles%3 == 0 {
			e.addChronicleLocked(
				"war",
				fmt.Sprintf("Battle #%d (%s vs %s): %s prevailed with %s (%d casualties).", w.Battles, pa.Name, pb.Name, winner.Name, e.eraWeaponLabelLocked(), len(deadIDs)),
			)
		}

		// Late-era Atomic / Orbital Escalation check (requires nuclear_physics & extreme war desperation).
		if e.hasTechLocked("nuclear_physics") && !w.AtomicUsed && w.Battles >= 3 {
			desperate := math.Abs(float64(w.WarScore)) >= 55
			aggressive := pa.Government == GovMonarchy || pa.Government == GovAnarchy || pb.Government == GovMonarchy || pb.Government == GovAnarchy
			if desperate && aggressive && e.rng.Float64() < 0.14 {
				e.executeAtomicEscalationLocked(w, pa, pb)
				if len(e.citizens) == 0 {
					e.concludeWarLocked(w, "Mutual atomic annihilation")
					return
				}
			}
		}
	}

	// Check decisive conquest (WarScore >= +75 or <= -75).
	if w.WarScore >= 75 || w.WarScore <= -75 {
		winner, loser := pa, pb
		if w.WarScore <= -75 {
			winner, loser = pb, pa
		}
		loserIslands := e.polityOwnedIslandsLocked(loser.ID)
		if len(loserIslands) > 0 {
			// Annex a non-capital island first, or the capital if it's their last island.
			conquered := loserIslands[len(loserIslands)-1]
			for _, isl := range loserIslands {
				if isl != loser.CapitalIsl {
					conquered = isl
					break
				}
			}
			e.islandPolity[conquered] = winner.ID
			w.IslandsTaken++

			winIslands := e.polityOwnedIslandsLocked(winner.ID)
			e.refreshPolityNameLocked(winner, len(winIslands))

			remIslands := e.polityOwnedIslandsLocked(loser.ID)
			if len(remIslands) == 0 {
				loser.FallenYear = e.year
				loser.Status = PolityStatusFallen
				loser.LeaderID = 0
				loser.LeaderName = ""
				e.addChronicleLocked("war", fmt.Sprintf("CONQUEST: %s annexed Island #%d — %s has fallen!", winner.Name, conquered, loser.Name))
				e.concludeWarLocked(w, fmt.Sprintf("Total conquest by %s", winner.Name))
				return
			}
			e.refreshPolityNameLocked(loser, len(remIslands))
			e.addChronicleLocked("war", fmt.Sprintf("%s seized Island #%d from %s in a decisive campaign!", winner.Name, conquered, loser.Name))
			e.concludeWarLocked(w, fmt.Sprintf("%s annexed Island #%d", winner.Name, conquered))
			return
		}
	}

	// Negotiate peace treaty on war exhaustion or prolonged stalemates.
	duration := e.year - w.StartYear
	exhausted := (pa.Stability < 35 && pb.Stability < 35) || duration >= 18 || w.Casualties >= 35
	peaceChance := 0.05
	if exhausted {
		peaceChance = 0.28
	}
	if pa.Government == GovRepublic || pb.Government == GovRepublic {
		peaceChance += 0.08
	}
	if duration >= 3 && e.rng.Float64() < peaceChance {
		outcome := "White Peace Treaty signed"
		if w.WarScore >= 25 {
			rep := math.Min(pb.Treasury*0.35, 250)
			pb.Treasury -= rep
			pa.Treasury += rep
			outcome = fmt.Sprintf("Peace Treaty — %s paid %.0fc reparations", pb.Name, rep)
		} else if w.WarScore <= -25 {
			rep := math.Min(pa.Treasury*0.35, 250)
			pa.Treasury -= rep
			pb.Treasury += rep
			outcome = fmt.Sprintf("Peace Treaty — %s paid %.0fc reparations", pa.Name, rep)
		}
		e.concludeWarLocked(w, outcome)
	}
}

func (e *Engine) executeAtomicEscalationLocked(w *WarRecord, pa, pb *Polity) {
	w.AtomicUsed = true
	e.atomicStrikes++

	// Determine target island (the stronger opponent's capital) and unleash an atomic strike.
	striker, target := pa, pb
	if w.WarScore > 0 {
		striker, target = pb, pa
	}

	strikeIsland := func(attackerName string, victim *Polity) {
		isl := victim.CapitalIsl
		var deadIDs []int
		for _, c := range e.citizens {
			if c.IslandID == isl && e.rng.Float64() < 0.58 {
				deadIDs = append(deadIDs, c.ID)
			}
		}
		e.removeDeadCitizensLocked(deadIDs)
		w.Casualties += len(deadIDs)
		e.totalWarDead += len(deadIDs)

		var doomed []*Building
		for _, b := range e.buildings {
			if b.IslandID == isl && e.rng.Float64() < 0.45 {
				doomed = append(doomed, b)
			}
		}
		for _, b := range doomed {
			e.destroyBuildingLocked(b, "was obliterated in an atomic strike")
			w.BuildingsLost++
		}
		victim.Stability = clamp(victim.Stability-40, 0, 100)
		e.addChronicleLocked(
			"war",
			fmt.Sprintf("ATOMIC STRIKE: %s unleashed atomic weapons on %s (Island #%d) — %d perished, %d buildings destroyed!", attackerName, victim.Name, isl, len(deadIDs), len(doomed)),
		)
	}

	strikeIsland(striker.Name, target)

	// Mutual Assured Destruction retaliation risk (55% if defender still has survivors).
	survivors := 0
	for _, c := range e.citizens {
		if e.islandPolity[c.IslandID] == target.ID {
			survivors++
		}
	}
	if survivors > 0 && e.rng.Float64() < 0.55 {
		e.atomicStrikes++
		strikeIsland(target.Name, striker)
	}
}

func (e *Engine) concludeWarLocked(w *WarRecord, outcome string) {
	w.Active = false
	w.EndYear = e.year
	w.Outcome = outcome

	rel := e.ensureRelationLocked(w.AttackerID, w.DefenderID)
	rel.State = RelNeutral
	rel.Score = -15
	rel.SinceYear = e.year
	rel.TruceUntilYear = e.year + 15
	rel.ActiveWarID = 0

	e.addChronicleLocked(
		"war",
		fmt.Sprintf("PEACE: War between %s and %s ended (%s · %d total casualties).", w.AttackerName, w.DefenderName, outcome, w.Casualties),
	)
}

func (e *Engine) diplomacySummaryLocked() DiplomacySummary {
	summary := DiplomacySummary{
		TotalWars:     len(e.wars),
		TotalWarDead:  e.totalWarDead,
		AtomicStrikes: e.atomicStrikes,
	}

	for _, r := range e.relations {
		pa, pb := e.polityByID[r.PolityA], e.polityByID[r.PolityB]
		if pa == nil || pb == nil || pa.FallenYear > 0 || pb.FallenYear > 0 {
			continue
		}
		switch r.State {
		case RelAlliance:
			summary.Alliances++
		case RelTradePact:
			summary.TradePacts++
		case RelRivalry:
			summary.Rivalries++
		case RelWar:
			summary.ActiveWars++
		}
		summary.Relations = append(summary.Relations, RelationView{
			PolityA:     pa.ID,
			NameA:       pa.Name,
			ColorA:      pa.Color,
			PolityB:     pb.ID,
			NameB:       pb.Name,
			ColorB:      pb.Color,
			Score:       int(math.Round(r.Score)),
			State:       r.State,
			SinceYear:   r.SinceYear,
			TruceUntil:  r.TruceUntilYear,
			ActiveWarID: r.ActiveWarID,
		})
	}

	sort.Slice(summary.Relations, func(i, j int) bool {
		if summary.Relations[i].State == RelWar && summary.Relations[j].State != RelWar {
			return true
		}
		if summary.Relations[j].State == RelWar && summary.Relations[i].State != RelWar {
			return false
		}
		return summary.Relations[i].Score > summary.Relations[j].Score
	})

	// Return wars newest first, active wars pinned to top.
	for i := len(e.wars) - 1; i >= 0; i-- {
		summary.Wars = append(summary.Wars, *e.wars[i])
	}
	sort.SliceStable(summary.Wars, func(i, j int) bool {
		if summary.Wars[i].Active != summary.Wars[j].Active {
			return summary.Wars[i].Active
		}
		return summary.Wars[i].ID > summary.Wars[j].ID
	})

	switch {
	case summary.AtomicStrikes > 0 && summary.ActiveWars > 0:
		summary.WorldClimate = "Atomic Crisis"
	case summary.ActiveWars > 0:
		summary.WorldClimate = "Archipelago at War"
	case summary.Rivalries > 0 && summary.Alliances == 0:
		summary.WorldClimate = "Tense Rivalry"
	case summary.Alliances > 0 || summary.TradePacts > 0:
		summary.WorldClimate = "Cooperative Peace"
	case e.livingPolityCountLocked() <= 1:
		summary.WorldClimate = "Unified Homeland"
	default:
		summary.WorldClimate = "Peaceful Coexistence"
	}

	return summary
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
