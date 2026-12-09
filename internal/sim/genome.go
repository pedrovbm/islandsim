package sim

import (
	"math"
	"math/rand"
)

const MaxGenomeHistory = 120

// PolicyGenome holds heritable behavioral weights (0.05..0.95) that modulate
// each citizen's Utility AI decisions and evolve across generations via selection.
type PolicyGenome struct {
	InnovationDrive float64 `json:"innovation"`
	TraditionBias   float64 `json:"tradition"`
	SavingsDrive    float64 `json:"savings"`
	LeisureDrive    float64 `json:"leisure"`
	FamilyDrive     float64 `json:"family"`
	CivicDuty       float64 `json:"civic"`
	MobilityDrive   float64 `json:"mobility"`
	MutationRate    float64 `json:"mutationRate"`
}

// GenomeSample records population-wide mean genome weights at a point in time.
type GenomeSample struct {
	Year       int     `json:"y"`
	AvgGen     float64 `json:"gen"`
	Innovation float64 `json:"inn"`
	Tradition  float64 `json:"trad"`
	Savings    float64 `json:"sav"`
	Leisure    float64 `json:"leis"`
	Family     float64 `json:"fam"`
	Civic      float64 `json:"civ"`
	Mobility   float64 `json:"mob"`
}

// GenomeSummary is streamed to /api/analytics for the Evolution & Drift panel.
type GenomeSummary struct {
	MaxGen       int            `json:"maxGen"`
	AvgGen       float64        `json:"avgGen"`
	AvgFitness   float64        `json:"avgFitness"`
	Archetype    string         `json:"archetype"`
	Averages     PolicyGenome   `json:"averages"`
	Founders     PolicyGenome   `json:"founders"`
	DriftHistory []GenomeSample `json:"driftHistory"`
}

func randomGenome(rng *rand.Rand) PolicyGenome {
	r := func() float64 {
		v := (rng.Float64() + rng.Float64()) * 0.5
		return math.Round(clamp(v, 0.08, 0.92)*100) / 100
	}
	return PolicyGenome{
		InnovationDrive: r(),
		TraditionBias:   r(),
		SavingsDrive:    r(),
		LeisureDrive:    r(),
		FamilyDrive:     r(),
		CivicDuty:       r(),
		MobilityDrive:   r(),
		MutationRate:    math.Round((0.06+rng.Float64()*0.10)*100) / 100,
	}
}

// deriveGenomeFromTraits initializes a coherent genome for legacy snapshots.
func deriveGenomeFromTraits(t Traits) PolicyGenome {
	round2 := func(v float64) float64 {
		return math.Round(clamp(v, 0.08, 0.92)*100) / 100
	}
	return PolicyGenome{
		InnovationDrive: round2(t.Curiosity*0.75 + t.Ambition*0.25),
		TraditionBias:   round2(t.Faith*0.65 + (1.0-t.RiskTolerance)*0.35),
		SavingsDrive:    round2(t.WorkEthic*0.60 + (1.0-t.RiskTolerance)*0.40),
		LeisureDrive:    round2(t.Social*0.55 + (1.0-t.WorkEthic)*0.45),
		FamilyDrive:     round2(t.Social*0.60 + t.Morality*0.40),
		CivicDuty:       round2(t.Morality*0.55 + t.WorkEthic*0.45),
		MobilityDrive:   round2(t.RiskTolerance*0.55 + t.Curiosity*0.45),
		MutationRate:    0.10,
	}
}

func (g PolicyGenome) isZero() bool {
	return g.InnovationDrive == 0 && g.TraditionBias == 0 && g.SavingsDrive == 0
}

// crossoverGenome blends two parents' genomes with self-evolving mutation rates
// and a small chance of a larger leap mutation.
func crossoverGenome(rng *rand.Rand, a, b PolicyGenome) PolicyGenome {
	mutRate := clamp((a.MutationRate+b.MutationRate)*0.5+(rng.Float64()-0.5)*0.03, 0.04, 0.18)

	mix := func(x, y float64) float64 {
		// Weighted parental blend (uniform crossover bias)
		w := 0.25 + rng.Float64()*0.50
		base := x*w + y*(1.0-w)
		// Triangular noise centered at 0
		delta := (rng.Float64() - rng.Float64()) * mutRate * 1.8
		// Rare macro-mutation (3% chance)
		if rng.Float64() < 0.03 {
			delta += (rng.Float64() - 0.5) * 0.28
		}
		return math.Round(clamp(base+delta, 0.05, 0.95)*100) / 100
	}

	return PolicyGenome{
		InnovationDrive: mix(a.InnovationDrive, b.InnovationDrive),
		TraditionBias:   mix(a.TraditionBias, b.TraditionBias),
		SavingsDrive:    mix(a.SavingsDrive, b.SavingsDrive),
		LeisureDrive:    mix(a.LeisureDrive, b.LeisureDrive),
		FamilyDrive:     mix(a.FamilyDrive, b.FamilyDrive),
		CivicDuty:       mix(a.CivicDuty, b.CivicDuty),
		MobilityDrive:   mix(a.MobilityDrive, b.MobilityDrive),
		MutationRate:    math.Round(mutRate*100) / 100,
	}
}

// applyGenomeToScores lets a citizen's evolved policy weights directly steer their
// Utility AI priorities without overriding survival instincts.
func applyGenomeToScores(c *Citizen, scores *ActionScores) {
	g := c.Genome
	if g.isZero() {
		return
	}

	// Innovation vs Tradition: governs research drive vs farming/preaching stability.
	innDelta := (g.InnovationDrive - 0.5) * 24.0
	tradDelta := (g.TraditionBias - 0.5) * 20.0
	if scores[ActStudy] > 0 {
		scores[ActStudy] = math.Max(1, scores[ActStudy]+innDelta-tradDelta*0.45)
	}
	if scores[ActTeach] > 0 {
		scores[ActTeach] = math.Max(1, scores[ActTeach]+innDelta*0.6)
	}
	if scores[ActPreach] > 0 {
		scores[ActPreach] = math.Max(1, scores[ActPreach]+tradDelta)
	}
	if scores[ActFarm] > 0 {
		scores[ActFarm] = math.Max(1, scores[ActFarm]+tradDelta*0.55)
	}

	// Savings drive: favors steady food/work reserves when low.
	savDelta := (g.SavingsDrive - 0.5) * 18.0
	if c.FoodStock < 10 && scores[ActForage] > 0 {
		scores[ActForage] += math.Max(0, savDelta)
	}
	if scores[ActTrade] > 0 {
		scores[ActTrade] = math.Max(1, scores[ActTrade]+savDelta*0.7)
	}

	// Leisure & Family drives: boost socializing, courtship, and entertainment visits.
	leisDelta := (g.LeisureDrive - 0.5) * 20.0
	famDelta := (g.FamilyDrive - 0.5) * 18.0
	if scores[ActSocialize] > 0 {
		scores[ActSocialize] = math.Max(1, scores[ActSocialize]+leisDelta*0.7+famDelta*0.6)
	}
	if scores[ActWander] > 0 {
		scores[ActWander] = math.Max(1, scores[ActWander]+leisDelta*0.5)
	}

	// Civic duty: prioritizes building, healing, firefighting, and policing.
	civDelta := (g.CivicDuty - 0.5) * 22.0
	for _, act := range []Action{ActBuild, ActHeal, ActFightFire, ActPatrol} {
		if scores[act] > 0 {
			scores[act] = math.Max(1, scores[act]+civDelta)
		}
	}

	// Mobility drive: encourages ocean exploration and colonization.
	mobDelta := (g.MobilityDrive - 0.5) * 26.0
	if scores[ActSail] > 0 {
		scores[ActSail] = math.Max(1, scores[ActSail]+mobDelta)
	}
}

func computeCitizenFitness(c *Citizen) float64 {
	ageScore := math.Min(40.0, float64(c.AgeYears())*0.65)
	familyScore := float64(len(c.ChildrenIDs)) * 12.0
	wealthScore := math.Min(20.0, math.Log1p(math.Max(0, c.Wealth))*3.8)
	happyScore := c.Happiness * 0.22
	eduScore := c.Education * 0.12
	return ageScore + familyScore + wealthScore + happyScore + eduScore
}

func (e *Engine) computeAverageGenomeLocked() (PolicyGenome, int, float64, float64) {
	n := len(e.citizens)
	if n == 0 {
		return PolicyGenome{}, 0, 0, 0
	}

	var sum PolicyGenome
	maxGen := 1
	genSum := 0.0
	fitSum := 0.0

	for _, c := range e.citizens {
		if c.Genome.isZero() {
			c.Genome = deriveGenomeFromTraits(c.Traits)
		}
		if c.Generation <= 0 {
			c.Generation = 1
		}
		if c.Generation > maxGen {
			maxGen = c.Generation
		}
		genSum += float64(c.Generation)
		fitSum += computeCitizenFitness(c)

		sum.InnovationDrive += c.Genome.InnovationDrive
		sum.TraditionBias += c.Genome.TraditionBias
		sum.SavingsDrive += c.Genome.SavingsDrive
		sum.LeisureDrive += c.Genome.LeisureDrive
		sum.FamilyDrive += c.Genome.FamilyDrive
		sum.CivicDuty += c.Genome.CivicDuty
		sum.MobilityDrive += c.Genome.MobilityDrive
		sum.MutationRate += c.Genome.MutationRate
	}

	fn := float64(n)
	r2 := func(v float64) float64 { return math.Round((v/fn)*100) / 100 }
	avg := PolicyGenome{
		InnovationDrive: r2(sum.InnovationDrive),
		TraditionBias:   r2(sum.TraditionBias),
		SavingsDrive:    r2(sum.SavingsDrive),
		LeisureDrive:    r2(sum.LeisureDrive),
		FamilyDrive:     r2(sum.FamilyDrive),
		CivicDuty:       r2(sum.CivicDuty),
		MobilityDrive:   r2(sum.MobilityDrive),
		MutationRate:    r2(sum.MutationRate),
	}

	avgGen := math.Round((genSum/fn)*10) / 10
	avgFit := math.Round((fitSum/fn)*10) / 10
	return avg, maxGen, avgGen, avgFit
}

func classifySocietyArchetype(avg PolicyGenome) string {
	switch {
	case avg.InnovationDrive >= 0.58 && avg.InnovationDrive > avg.TraditionBias+0.08:
		return "Hyper-Innovative Pioneers"
	case avg.TraditionBias >= 0.58 && avg.TraditionBias > avg.InnovationDrive+0.08:
		return "Devout Traditionalists"
	case avg.CivicDuty >= 0.58 && avg.FamilyDrive >= 0.55:
		return "Communal Civic Builders"
	case avg.MobilityDrive >= 0.58:
		return "Maritime Explorers"
	case avg.LeisureDrive >= 0.58:
		return "Culture & Leisure Society"
	case avg.SavingsDrive >= 0.58:
		return "Thrifty Survivalists"
	default:
		return "Balanced Adaptive Society"
	}
}

func (e *Engine) captureFounderGenomeLocked() {
	avg, _, _, _ := e.computeAverageGenomeLocked()
	e.founderGenome = avg
	e.genomeHistory = nil
	e.recordGenomeSampleLocked()
}

func (e *Engine) recordGenomeSampleLocked() {
	if len(e.citizens) == 0 {
		return
	}
	avg, _, avgGen, _ := e.computeAverageGenomeLocked()
	e.genomeHistory = append(e.genomeHistory, GenomeSample{
		Year:       e.year,
		AvgGen:     avgGen,
		Innovation: avg.InnovationDrive,
		Tradition:  avg.TraditionBias,
		Savings:    avg.SavingsDrive,
		Leisure:    avg.LeisureDrive,
		Family:     avg.FamilyDrive,
		Civic:      avg.CivicDuty,
		Mobility:   avg.MobilityDrive,
	})
	if len(e.genomeHistory) > MaxGenomeHistory {
		e.genomeHistory = e.genomeHistory[len(e.genomeHistory)-MaxGenomeHistory:]
	}
}

func (e *Engine) genomeSummaryLocked() GenomeSummary {
	avg, maxGen, avgGen, avgFit := e.computeAverageGenomeLocked()
	founders := e.founderGenome
	if founders.isZero() {
		founders = avg
	}
	hist := make([]GenomeSample, len(e.genomeHistory))
	copy(hist, e.genomeHistory)

	return GenomeSummary{
		MaxGen:       maxGen,
		AvgGen:       avgGen,
		AvgFitness:   avgFit,
		Archetype:    classifySocietyArchetype(avg),
		Averages:     avg,
		Founders:     founders,
		DriftHistory: hist,
	}
}
