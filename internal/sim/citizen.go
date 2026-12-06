package sim

import (
	"fmt"
	"math"
	"math/rand"

	"islandsim/internal/world"
)

type Profession uint8

const (
	ProfChild Profession = iota
	ProfForager
	ProfFarmer
	ProfBuilder
	ProfTrader
	ProfScholar
	ProfIdle
	ProfCriminal
	ProfGuard
	ProfPriest
	ProfExplorer
)

func (p Profession) String() string {
	switch p {
	case ProfChild:
		return "Child"
	case ProfForager:
		return "Forager"
	case ProfFarmer:
		return "Farmer"
	case ProfBuilder:
		return "Builder"
	case ProfTrader:
		return "Trader"
	case ProfScholar:
		return "Scholar"
	case ProfCriminal:
		return "Criminal"
	case ProfGuard:
		return "Guard"
	case ProfPriest:
		return "Priest"
	case ProfExplorer:
		return "Explorer"
	default:
		return "Idle"
	}
}

type Action uint8

const (
	ActIdle Action = iota
	ActForage
	ActFarm
	ActBuild
	ActTrade
	ActStudy
	ActRest
	ActSocialize
	ActWander
	ActSteal
	ActPatrol
	ActPreach
	ActSail
	ActJailed
	ActionCount
)

func (a Action) String() string {
	switch a {
	case ActForage:
		return "Foraging"
	case ActFarm:
		return "Farming"
	case ActBuild:
		return "Building"
	case ActTrade:
		return "Trading"
	case ActStudy:
		return "Studying"
	case ActRest:
		return "Resting"
	case ActSocialize:
		return "Socializing"
	case ActWander:
		return "Wandering"
	case ActSteal:
		return "Stealing"
	case ActPatrol:
		return "Patrolling"
	case ActPreach:
		return "Preaching"
	case ActSail:
		return "Sailing"
	case ActJailed:
		return "Jailed"
	default:
		return "Loafing"
	}
}

type Traits struct {
	Ambition      float64 `json:"ambition"`
	Morality      float64 `json:"morality"`
	Faith         float64 `json:"faith"`
	Curiosity     float64 `json:"curiosity"`
	Social        float64 `json:"social"`
	WorkEthic     float64 `json:"workEthic"`
	RiskTolerance float64 `json:"riskTolerance"`
}

func randomTraits(rng *rand.Rand) Traits {
	r := func() float64 {
		v := (rng.Float64() + rng.Float64()) * 0.5
		return math.Round(clamp(v, 0.05, 0.95)*100) / 100
	}
	return Traits{
		Ambition:      r(),
		Morality:      r(),
		Faith:         r(),
		Curiosity:     r(),
		Social:        r(),
		WorkEthic:     r(),
		RiskTolerance: r(),
	}
}

func inheritTraits(rng *rand.Rand, a, b Traits) Traits {
	mix := func(x, y float64) float64 {
		mut := (rng.Float64() - 0.5) * 0.24
		return math.Round(clamp((x+y)*0.5+mut, 0.03, 0.97)*100) / 100
	}
	return Traits{
		Ambition:      mix(a.Ambition, b.Ambition),
		Morality:      mix(a.Morality, b.Morality),
		Faith:         mix(a.Faith, b.Faith),
		Curiosity:     mix(a.Curiosity, b.Curiosity),
		Social:        mix(a.Social, b.Social),
		WorkEthic:     mix(a.WorkEthic, b.WorkEthic),
		RiskTolerance: mix(a.RiskTolerance, b.RiskTolerance),
	}
}

type Building struct {
	ID        int    `json:"id"`
	Kind      string `json:"k"`   // "hut", "shrine", "market"
	Level     int    `json:"lvl"` // 1=Wood Hut, 2=Stone House, 3=Brick Block, 4=Tower
	X         int    `json:"x"`
	Y         int    `json:"y"`
	IslandID  int    `json:"i"`
	Occupants []int  `json:"-"`
}

func (b *Building) Capacity() int {
	if b.Kind != "hut" {
		return 0
	}
	switch b.Level {
	case 1:
		return 6
	case 2:
		return 10
	case 3:
		return 16
	default:
		return 26
	}
}

type Citizen struct {
	ID         int
	FirstName  string
	FamilyName string
	Sex        string
	BirthYear  int
	AgeDays    int

	X        float64
	Y        float64
	IslandID int

	Traits     Traits
	Profession Profession
	Action     Action

	// Needs & well-being: 0 to 100
	Food      float64
	Energy    float64
	Health    float64
	Happiness float64

	// Personal economy & inventory
	Wealth     float64
	FoodStock  float64
	WoodStock  float64
	StoneStock float64

	// Condition, sailing & family
	SickDays      int
	JailedDays    int
	BirthCooldown int
	OnBoat        bool
	HasTarget     bool
	TargetX       float64
	TargetY       float64

	HomeID      int
	SpouseID    int
	MotherID    int
	FatherID    int
	ChildrenIDs []int
	History     []string
}

func (c *Citizen) FullName() string {
	return c.FirstName + " " + c.FamilyName
}

func (c *Citizen) AgeYears() int {
	return c.AgeDays / DaysPerYear
}

func (c *Citizen) AddLog(year int, text string) {
	entry := fmt.Sprintf("Y%d: %s", year, text)
	c.History = append(c.History, entry)
	if len(c.History) > 14 {
		c.History = c.History[len(c.History)-14:]
	}
}

type CitizenRender struct {
	ID     int        `json:"id"`
	X      float64    `json:"x"`
	Y      float64    `json:"y"`
	Prof   Profession `json:"p"`
	Action Action     `json:"a"`
	Child  bool       `json:"c,omitempty"`
	Sick   bool       `json:"s,omitempty"`
	Boat   bool       `json:"b,omitempty"`
	Jailed bool       `json:"j,omitempty"`
}

type CitizenDetail struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Sex        string   `json:"sex"`
	Age        int      `json:"age"`
	Alive      bool     `json:"alive"`
	Profession string   `json:"profession"`
	Action     string   `json:"action"`
	Food       int      `json:"food"`
	Energy     int      `json:"energy"`
	Health     int      `json:"health"`
	Happiness  int      `json:"happiness"`
	Wealth     int      `json:"wealth"`
	FoodStock  int      `json:"foodStock"`
	WoodStock  int      `json:"woodStock"`
	StoneStock int      `json:"stoneStock"`
	IslandID   int      `json:"islandId"`
	Sick       bool     `json:"sick"`
	OnBoat     bool     `json:"onBoat"`
	Jailed     bool     `json:"jailed"`
	HasHome    bool     `json:"hasHome"`
	SpouseName string   `json:"spouseName,omitempty"`
	Parents    []string `json:"parents,omitempty"`
	Children   []string `json:"children,omitempty"`
	Traits     Traits   `json:"traits"`
	History    []string `json:"history"`
}

// SocietyContext passes emergent macro conditions to individual career scoring.
type SocietyContext struct {
	HomelessRatio float64
	FoodPerCapita float64
	Gini          float64
	CrimeRate     float64
	Era           int
	Year          int
}

func (c *Citizen) ChooseProfession(rng *rand.Rand, ctx SocietyContext) {
	if c.AgeYears() < 15 {
		c.Profession = ProfChild
		return
	}

	scarcityBoost := 0.0
	if ctx.FoodPerCapita < 12 {
		scarcityBoost = (12 - ctx.FoodPerCapita) * 3.5
	}

	// Inequality + poverty + low morality naturally fuels crime without scripting.
	crimePull := 0.0
	if c.Traits.Morality < 0.42 {
		poverty := clamp((22-c.Wealth)/22.0, 0, 1)
		crimePull = (0.45-c.Traits.Morality)*95 + c.Traits.Ambition*24 + c.Traits.RiskTolerance*22 + ctx.Gini*38 + poverty*28
	}

	// Rising crime inspires moral, brave citizens to become town guards.
	guardPull := 6 + c.Traits.Morality*26 + c.Traits.RiskTolerance*18 + math.Min(55, ctx.CrimeRate*2.4)

	// Devout citizens become preachers/priests.
	priestPull := 0.0
	if c.Traits.Faith > 0.58 {
		priestPull = (c.Traits.Faith-0.5)*95 + c.Traits.Social*24
	}

	// Curious risk-takers become sailors/explorers once Agrarian sailing unlocks.
	explorerPull := 0.0
	if ctx.Era >= EraAgrarian && c.Traits.Curiosity > 0.52 {
		explorerPull = (c.Traits.Curiosity-0.45)*80 + c.Traits.RiskTolerance*34
	}

	scores := map[Profession]float64{
		ProfForager:  26 + (1-c.Traits.Ambition)*14 + c.Traits.RiskTolerance*12 + scarcityBoost,
		ProfFarmer:   28 + c.Traits.WorkEthic*36 + c.Traits.Morality*10 + scarcityBoost*1.2,
		ProfBuilder:  20 + c.Traits.WorkEthic*30 + c.Traits.Ambition*26 + ctx.HomelessRatio*55,
		ProfTrader:   16 + c.Traits.Social*30 + c.Traits.Ambition*36 + float64(ctx.Era)*6,
		ProfScholar:  14 + c.Traits.Curiosity*52 + c.Traits.WorkEthic*12,
		ProfIdle:     (1-c.Traits.WorkEthic)*62 + (1-c.Traits.Ambition)*14 - scarcityBoost*0.6,
		ProfCriminal: crimePull,
		ProfGuard:    guardPull,
		ProfPriest:   priestPull,
		ProfExplorer: explorerPull,
	}

	bestProf := c.Profession
	bestScore := -1e9
	for prof, sc := range scores {
		if sc <= 0 {
			continue
		}
		val := sc + rng.Float64()*14
		if val > bestScore {
			bestScore = val
			bestProf = prof
		}
	}

	if bestProf != c.Profession {
		c.Profession = bestProf
		c.AddLog(ctx.Year, fmt.Sprintf("Became a %s", bestProf.String()))
	}
}

func (c *Citizen) DecideAction(
	rng *rand.Rand,
	season string,
	hasVillageHutNeed, canUpgradeHome bool,
	ctx SocietyContext,
	modFn func(*ActionScores),
) Action {
	if c.JailedDays > 0 {
		return ActJailed
	}
	if c.OnBoat {
		return ActSail
	}
	if c.AgeYears() < 15 {
		if c.Energy < 40 {
			return ActRest
		}
		if c.Food < 40 && c.FoodStock < 2 {
			return ActForage
		}
		if rng.Float64() < 0.45 {
			return ActSocialize
		}
		return ActWander
	}

	var scores ActionScores

	restScore := (100 - c.Energy) * 1.15
	if c.SickDays > 0 {
		restScore += 32
	}
	if c.Health < 55 {
		restScore += 22
	}
	scores[ActRest] = restScore

	hungerUrgency := 0.0
	if c.Food < 65 {
		hungerUrgency += (65 - c.Food) * 1.35
	}
	if c.FoodStock < 7 {
		hungerUrgency += (7 - c.FoodStock) * 5.0
	}
	forageScore := hungerUrgency + (1-c.Traits.Ambition)*6
	if c.Profession == ProfForager {
		forageScore += 20 + c.Traits.WorkEthic*20
	}
	scores[ActForage] = forageScore

	workDrive := c.Traits.WorkEthic*56 + c.Traits.Ambition*20
	switch c.Profession {
	case ProfFarmer:
		farm := workDrive + 24 + hungerUrgency*0.45
		if season == "Winter" {
			farm *= 0.45
		}
		scores[ActFarm] = farm
	case ProfBuilder:
		bld := workDrive + 24
		if hasVillageHutNeed {
			bld += 22
		}
		if canUpgradeHome {
			bld += 18
		}
		scores[ActBuild] = bld
	case ProfTrader:
		scores[ActTrade] = workDrive + c.Traits.Social*18 + 18
	case ProfScholar:
		scores[ActStudy] = workDrive*0.7 + c.Traits.Curiosity*38 + 18
	case ProfCriminal:
		scores[ActSteal] = 36 + (1-c.Traits.Morality)*44 + c.Traits.RiskTolerance*18 + ctx.Gini*20
	case ProfGuard:
		scores[ActPatrol] = workDrive*0.8 + c.Traits.Morality*26 + 18 + math.Min(30, ctx.CrimeRate*1.5)
	case ProfPriest:
		scores[ActPreach] = workDrive*0.65 + c.Traits.Faith*46 + c.Traits.Social*16
	case ProfExplorer:
		if ctx.Era >= EraAgrarian && c.Food > 45 && c.Health > 60 {
			scores[ActSail] = 38 + c.Traits.Curiosity*36 + c.Traits.RiskTolerance*24
		} else {
			scores[ActForage] += 16
		}
	}

	if c.Profession != ProfGuard && c.Traits.Morality < 0.30 && c.Wealth < 8 && c.FoodStock < 4 {
		scores[ActSteal] = math.Max(scores[ActSteal], 48+(0.35-c.Traits.Morality)*65+ctx.Gini*25)
	}

	if c.HomeID == 0 && c.Food > 40 {
		bld := 52 + c.Traits.Ambition*20 + c.Traits.Social*12
		if season == "Winter" {
			bld += 18
		}
		scores[ActBuild] = math.Max(scores[ActBuild], bld)
	} else if canUpgradeHome && c.Wealth > 35 && c.Food > 50 {
		scores[ActBuild] = math.Max(scores[ActBuild], 42+c.Traits.Ambition*26)
	}

	socialScore := c.Traits.Social*44 + 8
	if c.SpouseID == 0 && c.AgeYears() >= 18 && c.AgeYears() <= 48 {
		socialScore += 16
	}
	scores[ActSocialize] = socialScore

	wanderScore := (1-c.Traits.WorkEthic)*44 + c.Traits.Curiosity*18
	if c.Profession == ProfIdle {
		wanderScore += 24
	}
	scores[ActWander] = wanderScore

	// Let active anomaly plugins reshape individual utility scores.
	if modFn != nil {
		modFn(&scores)
	}

	best := ActIdle
	bestScore := -1e9
	for act := Action(1); act < ActionCount; act++ {
		if act == ActJailed || scores[act] <= 0 {
			continue
		}
		v := scores[act] + rng.Float64()*9
		if v > bestScore {
			bestScore = v
			best = act
		}
	}
	return best
}

func moveToward(w *world.World, c *Citizen, tx, ty, step float64) {
	dx := tx - c.X
	dy := ty - c.Y
	dist := math.Hypot(dx, dy)
	if dist < 0.01 {
		return
	}
	if dist < step {
		step = dist
	}
	nx := c.X + (dx/dist)*step
	ny := c.Y + (dy/dist)*step
	if w.IsWalkable(int(math.Round(nx)), int(math.Round(ny))) {
		c.X = nx
		c.Y = ny
	}
}

func moveBoatToward(w *world.World, c *Citizen, tx, ty, step float64) {
	dx := tx - c.X
	dy := ty - c.Y
	dist := math.Hypot(dx, dy)
	if dist < 0.01 {
		return
	}
	if dist < step {
		step = dist
	}
	nx := c.X + (dx/dist)*step
	ny := c.Y + (dy/dist)*step
	rx, ry := int(math.Round(nx)), int(math.Round(ny))
	t := w.At(rx, ry)
	if t != nil && t.Biome <= world.BiomeForest {
		c.X = nx
		c.Y = ny
	}
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
