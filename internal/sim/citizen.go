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
	ProfDoctor
	ProfFirefighter
	ProfTeacher
	ProfEngineer
	ProfExecutive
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
		return "Police"
	case ProfPriest:
		return "Priest"
	case ProfExplorer:
		return "Explorer"
	case ProfDoctor:
		return "Doctor"
	case ProfFirefighter:
		return "Firefighter"
	case ProfTeacher:
		return "Teacher"
	case ProfEngineer:
		return "Engineer"
	case ProfExecutive:
		return "Office Worker"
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
	ActHeal
	ActFightFire
	ActTeach
	ActAttendSchool
	ActWorkFactory
	ActWorkPower
	ActWorkOffice
	ActWorkOil
	ActWorkGas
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
		return "Visiting Town"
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
	case ActHeal:
		return "Treating Patients"
	case ActFightFire:
		return "Fighting Fire"
	case ActTeach:
		return "Teaching"
	case ActAttendSchool:
		return "Attending School"
	case ActWorkFactory:
		return "Factory Shift"
	case ActWorkPower:
		return "Running Power Grid"
	case ActWorkOffice:
		return "Office Work"
	case ActWorkOil:
		return "Extracting Oil"
	case ActWorkGas:
		return "Operating Gas Station"
	default:
		return "Resting"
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
	ID           int    `json:"id"`
	Kind         string `json:"k"`
	Level        int    `json:"lvl"`
	X            int    `json:"x"`
	Y            int    `json:"y"`
	IslandID     int    `json:"i"`
	OnFire       bool   `json:"fire,omitempty"`
	FireProgress int    `json:"fp,omitempty"`
	Occupants    []int  `json:"-"`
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

func (b *Building) DisplayName() string {
	switch b.Kind {
	case "hut":
		names := []string{"", "Wooden Hut", "Stone House", "Brick Apartment", "High-Rise Tower"}
		if b.Level >= 1 && b.Level < len(names) {
			return names[b.Level]
		}
		return "Residence"
	case "city_hall":
		return "City Hall"
	case "school":
		return "School"
	case "hospital":
		return "Hospital"
	case "police":
		return "Police Station"
	case "fire_station":
		return "Fire Station"
	case "factory":
		return "Factory"
	case "power":
		return "Energy Tower"
	case "office":
		return "Business Center"
	case "park":
		return "City Park"
	case "market":
		return "Market"
	case "shrine":
		return "Shrine"
	case "dock":
		return "Coastal Dock"
	case "oil_rig":
		return "Oil Pumpjack"
	case "gas_station":
		return "Gas Station"
	default:
		return b.Kind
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

	Traits       Traits
	Profession   Profession
	Action       Action
	BuildProject BuildProject

	GoalAction   Action
	GoalDays     int
	GoalX        float64
	GoalY        float64
	GoalLabel    string
	ExpeditionID int

	VehicleID int     `json:"-"`
	CarFuel   float64 // Personal vehicle fuel tank (0..100)

	Food      float64
	Energy    float64
	Health    float64
	Happiness float64
	Education float64

	Wealth     float64
	FoodStock  float64
	WoodStock  float64
	StoneStock float64

	SickDays      int
	JailedDays    int
	BirthCooldown int
	OnBoat        bool
	RiverBoat     bool
	PendingBridge bool `json:"-"`
	BridgeX       int  `json:"-"`
	BridgeY       int  `json:"-"`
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

func (c *Citizen) ClearGoal() {
	c.GoalAction = ActIdle
	c.GoalDays = 0
	c.GoalX = -1
	c.GoalY = -1
	c.GoalLabel = ""
}

type CitizenRender struct {
	ID        int        `json:"id"`
	X         float64    `json:"x"`
	Y         float64    `json:"y"`
	Prof      Profession `json:"p"`
	Action    Action     `json:"a"`
	Child     bool       `json:"c,omitempty"`
	Sick      bool       `json:"s,omitempty"`
	Boat      uint8      `json:"b,omitempty"`
	Jailed    bool       `json:"j,omitempty"`
	InVehicle bool       `json:"v,omitempty"`
}

type CitizenDetail struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Sex        string   `json:"sex"`
	Age        int      `json:"age"`
	Alive      bool     `json:"alive"`
	Profession string   `json:"profession"`
	Action     string   `json:"action"`
	Goal       string   `json:"goal,omitempty"`
	Food       int      `json:"food"`
	Energy     int      `json:"energy"`
	Health     int      `json:"health"`
	Happiness  int      `json:"happiness"`
	Education  int      `json:"education"`
	Wealth     int      `json:"wealth"`
	FoodStock  int      `json:"foodStock"`
	WoodStock  int      `json:"woodStock"`
	StoneStock int      `json:"stoneStock"`
	IslandID   int      `json:"islandId"`
	Sick       bool     `json:"sick"`
	OnBoat     bool     `json:"onBoat"`
	InVehicle  bool     `json:"inVehicle,omitempty"`
	CarFuel    int      `json:"carFuel,omitempty"`
	Jailed     bool     `json:"jailed"`
	HasHome    bool     `json:"hasHome"`
	SpouseName string   `json:"spouseName,omitempty"`
	Parents    []string `json:"parents,omitempty"`
	Children   []string `json:"children,omitempty"`
	Traits     Traits   `json:"traits"`
	History    []string `json:"history"`
}

type SocietyContext struct {
	ConstructionDemand float64
	BuilderRatio       float64
	FoodPerCapita      float64
	Gini               float64
	CrimeRate          float64
	Era                int
	Year               int

	Demand           IslandDemand
	DoctorCount      int
	FirefighterCount int
	TeacherCount     int
	EngineerCount    int
	ExecutiveCount   int
	PoliceCount      int
}

func (c *Citizen) ChooseProfession(rng *rand.Rand, ctx SocietyContext) {
	if c.AgeYears() < 15 {
		c.Profession = ProfChild
		return
	}

	scarcityBoost := 0.0
	if ctx.FoodPerCapita < 12 {
		scarcityBoost = (12 - ctx.FoodPerCapita) * 3.8
	}

	builderPull := 6.0 + c.Traits.WorkEthic*18.0 + c.Traits.Ambition*16.0 + ctx.ConstructionDemand*48.0
	if ctx.BuilderRatio > 0.22 {
		builderPull -= (ctx.BuilderRatio - 0.22) * 120.0
	}
	if ctx.ConstructionDemand <= 0.01 {
		builderPull *= 0.35
	}

	crimePull := 0.0
	if c.Traits.Morality < 0.42 {
		poverty := clamp((22-c.Wealth)/22.0, 0, 1)
		deterrence := float64(ctx.Demand.PoliceCount) * 8.0
		crimePull = (0.45-c.Traits.Morality)*95 + c.Traits.Ambition*24 + c.Traits.RiskTolerance*22 + ctx.Gini*38 + poverty*28 - deterrence
	}

	policeTarget := 1 + ctx.Demand.PoliceCount*3
	guardPull := 6 + c.Traits.Morality*26 + c.Traits.RiskTolerance*18 + math.Min(55, ctx.CrimeRate*2.4)
	if ctx.Demand.PoliceCount > 0 && ctx.PoliceCount < policeTarget {
		guardPull += 26
	} else if ctx.PoliceCount >= policeTarget+2 {
		guardPull *= 0.45
	}

	priestPull := 0.0
	if c.Traits.Faith > 0.58 {
		priestPull = (c.Traits.Faith-0.5)*95 + c.Traits.Social*24
	}

	explorerPull := 0.0
	if ctx.Era >= EraAgrarian && c.Traits.Curiosity > 0.48 {
		explorerPull = (c.Traits.Curiosity-0.42)*85 + c.Traits.RiskTolerance*36
		if ctx.Demand.DockCount > 0 {
			explorerPull += 18
		}
	}

	eduBonus := c.Education * 0.35

	doctorPull := 0.0
	if ctx.Demand.HospitalCount > 0 {
		target := ctx.Demand.HospitalCount * 3
		need := 16.0
		if ctx.DoctorCount < target {
			need = 44.0 + float64(ctx.Demand.HealthPressure)*0.35
		} else if ctx.DoctorCount >= target+2 {
			need = 2.0
		}
		doctorPull = need + c.Traits.Morality*22 + c.Traits.Curiosity*16 + eduBonus
	}

	firePull := 0.0
	if ctx.Demand.FireStationCount > 0 {
		target := ctx.Demand.FireStationCount * 3
		need := 14.0
		if ctx.FirefighterCount < target {
			need = 44.0 + float64(ctx.Demand.ActiveFires)*20.0
		} else if ctx.FirefighterCount >= target+2 {
			need = 2.0
		}
		firePull = need + c.Traits.RiskTolerance*26 + c.Traits.WorkEthic*20 + c.Traits.Morality*12
	}

	teacherPull := 0.0
	if ctx.Demand.SchoolCount > 0 {
		target := ctx.Demand.SchoolCount * 3
		need := 14.0
		if ctx.TeacherCount < target {
			need = 42.0 + float64(ctx.Demand.EducationPressure)*0.25
		} else if ctx.TeacherCount >= target+2 {
			need = 2.0
		}
		teacherPull = need + c.Traits.Social*22 + c.Traits.Curiosity*22 + eduBonus
	}

	engineerPull := 0.0
	if ctx.Demand.FactoryCount > 0 || ctx.Demand.PowerPlantCount > 0 || ctx.Demand.OilRigCount > 0 {
		target := ctx.Demand.FactoryCount*3 + ctx.Demand.PowerPlantCount*3 + ctx.Demand.OilRigCount*3
		need := 16.0
		if ctx.EngineerCount < target {
			need = 42.0
			if ctx.Demand.Blackout || ctx.Demand.FuelShortage {
				need += 24.0
			}
		} else if ctx.EngineerCount >= target+3 {
			need = 4.0
		}
		engineerPull = need + c.Traits.WorkEthic*26 + c.Traits.Curiosity*18 + eduBonus*0.8
	}

	execPull := 0.0
	if ctx.Demand.OfficeCount > 0 {
		target := ctx.Demand.OfficeCount * 5
		need := 18.0
		if ctx.ExecutiveCount < target {
			need = 40.0
		} else if ctx.ExecutiveCount >= target+3 {
			need = 6.0
		}
		execPull = need + c.Traits.Ambition*34 + c.Traits.Social*16 + eduBonus
	}

	traderPull := 16 + c.Traits.Social*28 + c.Traits.Ambition*32 + float64(ctx.Era)*5
	if ctx.Demand.GasStationCount > 0 && ctx.Demand.FuelShortage {
		traderPull += 16
	}

	scores := map[Profession]float64{
		ProfForager:     24 + (1-c.Traits.Ambition)*14 + c.Traits.RiskTolerance*12 + scarcityBoost,
		ProfFarmer:      28 + c.Traits.WorkEthic*36 + c.Traits.Morality*10 + scarcityBoost*1.2,
		ProfBuilder:     builderPull,
		ProfTrader:      traderPull,
		ProfScholar:     14 + c.Traits.Curiosity*48 + c.Traits.WorkEthic*10,
		ProfIdle:        (1-c.Traits.WorkEthic)*48 + (1-c.Traits.Ambition)*12 - scarcityBoost*0.6,
		ProfCriminal:    crimePull,
		ProfGuard:       guardPull,
		ProfPriest:      priestPull,
		ProfExplorer:    explorerPull,
		ProfDoctor:      doctorPull,
		ProfFirefighter: firePull,
		ProfTeacher:     teacherPull,
		ProfEngineer:    engineerPull,
		ProfExecutive:   execPull,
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
		c.BuildProject = ProjectNone
		c.ClearGoal()
		c.AddLog(ctx.Year, fmt.Sprintf("Became a %s", bestProf.String()))
	}
}

func (c *Citizen) DecideAction(
	rng *rand.Rand,
	season string,
	routineDay int,
	hasHouseNeed, hasCivicNeed, hasUpgradeNeed bool,
	hasActiveFire, hasSickOnIsland bool,
	ctx SocietyContext,
	modFn func(*ActionScores),
) Action {
	if c.JailedDays > 0 {
		return ActJailed
	}
	if c.OnBoat || c.ExpeditionID > 0 {
		return ActSail
	}

	if c.AgeYears() < 15 {
		if c.Energy < 36 || routineDay == 6 {
			return ActRest
		}
		if c.Food < 36 && c.FoodStock < 2 {
			return ActForage
		}
		if c.AgeYears() >= 5 && ctx.Demand.SchoolCount > 0 && c.Education < 94 && routineDay < 5 {
			return ActAttendSchool
		}
		if routineDay == 5 || rng.Float64() < 0.6 {
			return ActSocialize
		}
		return ActWander
	}

	var scores ActionScores

	isSocialDay := routineDay == 5
	isRestDay := routineDay == 6
	workRoutineMult := 1.0
	if isSocialDay {
		workRoutineMult = 0.52
	} else if isRestDay {
		workRoutineMult = 0.45
	}

	restScore := (100 - c.Energy) * 1.15
	if isRestDay && c.HomeID > 0 {
		restScore += 34
	}
	if c.SickDays > 0 {
		restScore += 32
	}
	if c.Health < 55 {
		restScore += 22
	}
	scores[ActRest] = restScore

	hungerUrgency := 0.0
	if c.Food < 58 {
		hungerUrgency += (58 - c.Food) * 1.45
	}
	if c.FoodStock < 6 {
		hungerUrgency += (6 - c.FoodStock) * 5.2
	}
	forageScore := hungerUrgency + (1-c.Traits.Ambition)*5
	if c.Profession == ProfForager {
		forageScore += (22 + c.Traits.WorkEthic*20) * workRoutineMult
	}
	scores[ActForage] = forageScore

	workDrive := (c.Traits.WorkEthic*56 + c.Traits.Ambition*20) * workRoutineMult
	hasAnyBuildNeed := hasHouseNeed || hasCivicNeed || hasUpgradeNeed

	switch c.Profession {
	case ProfFarmer:
		farm := workDrive + 24*workRoutineMult + hungerUrgency*0.45
		if season == "Winter" {
			farm *= 0.48
		}
		scores[ActFarm] = farm
	case ProfBuilder:
		if hasAnyBuildNeed {
			bld := workDrive + 28
			if hasHouseNeed {
				bld += 28
			} else if hasCivicNeed {
				bld += 24
			} else if hasUpgradeNeed {
				bld += 16
			}
			scores[ActBuild] = bld
		} else {
			scores[ActFarm] = workDrive*0.6 + 14*workRoutineMult
			scores[ActForage] += 10 * workRoutineMult
			scores[ActTrade] = workDrive*0.4 + c.Traits.Social*14*workRoutineMult
		}
	case ProfTrader:
		scores[ActTrade] = workDrive + (c.Traits.Social*18+18)*workRoutineMult
		if ctx.Demand.GasStationCount > 0 && ctx.Demand.CrudeStock > 0 {
			gas := workDrive + 22*workRoutineMult
			if ctx.Demand.FuelShortage || ctx.Demand.FuelPressure >= 50 {
				gas += 34
			}
			scores[ActWorkGas] = gas
		}
	case ProfScholar:
		scores[ActStudy] = workDrive*0.75 + (c.Traits.Curiosity*38+18)*workRoutineMult
	case ProfCriminal:
		scores[ActSteal] = 36 + (1-c.Traits.Morality)*44 + c.Traits.RiskTolerance*18 + ctx.Gini*20
	case ProfGuard:
		scores[ActPatrol] = workDrive*0.85 + c.Traits.Morality*26 + 20 + math.Min(30, ctx.CrimeRate*1.5)
	case ProfPriest:
		preach := workDrive*0.65 + c.Traits.Faith*46 + c.Traits.Social*16
		if isRestDay {
			preach += 22
		}
		scores[ActPreach] = preach
	case ProfExplorer:
		if ctx.Era >= EraAgrarian && c.Food > 45 && c.Health > 60 {
			scores[ActSail] = 44 + c.Traits.Curiosity*38 + c.Traits.RiskTolerance*26
		} else {
			scores[ActForage] += 16
		}
	case ProfDoctor:
		heal := workDrive*0.85 + c.Traits.Morality*22 + 22
		if hasSickOnIsland {
			heal += 42
		}
		scores[ActHeal] = heal
	case ProfFirefighter:
		fire := workDrive*0.8 + c.Traits.RiskTolerance*22 + 18
		if hasActiveFire {
			fire += 110
		}
		scores[ActFightFire] = fire
	case ProfTeacher:
		scores[ActTeach] = workDrive*0.8 + (c.Traits.Social*20+c.Traits.Curiosity*20+24)*workRoutineMult
	case ProfEngineer:
		if ctx.Demand.PowerPlantCount > 0 {
			pwr := workDrive + 24*workRoutineMult
			if ctx.Demand.Blackout {
				pwr += 55
			}
			scores[ActWorkPower] = pwr
		}
		if ctx.Demand.OilRigCount > 0 {
			oil := workDrive + 26*workRoutineMult
			if ctx.Demand.FuelShortage || ctx.Demand.CrudeStock < 40 {
				oil += 42
			}
			scores[ActWorkOil] = oil
		}
		if ctx.Demand.GasStationCount > 0 && ctx.Demand.CrudeStock > 6 && ctx.Demand.FuelShortage {
			scores[ActWorkGas] = workDrive + 40
		}
		if ctx.Demand.FactoryCount > 0 {
			scores[ActWorkFactory] = workDrive + 24*workRoutineMult
		}
		if ctx.Demand.PowerPlantCount == 0 && ctx.Demand.OilRigCount == 0 && ctx.Demand.FactoryCount == 0 {
			scores[ActBuild] = workDrive + 14
		}
	case ProfExecutive:
		if ctx.Demand.OfficeCount > 0 {
			scores[ActWorkOffice] = workDrive + (c.Traits.Ambition*26+28)*workRoutineMult
		} else {
			scores[ActTrade] = workDrive + 18*workRoutineMult
		}
	}

	if hasActiveFire && ctx.Demand.FireStationCount == 0 && c.Traits.RiskTolerance > 0.55 && c.Food > 35 {
		scores[ActFightFire] = math.Max(scores[ActFightFire], 66+c.Traits.Morality*20)
	}

	if c.Profession != ProfGuard && c.Traits.Morality < 0.30 && c.Wealth < 8 && c.FoodStock < 4 {
		scores[ActSteal] = math.Max(scores[ActSteal], 48+(0.35-c.Traits.Morality)*65+ctx.Gini*25)
	}

	if c.HomeID == 0 && hasHouseNeed && c.Food > 40 {
		bld := 56 + c.Traits.Ambition*20 + c.Traits.Social*12
		if season == "Winter" {
			bld += 18
		}
		scores[ActBuild] = math.Max(scores[ActBuild], bld)
	} else if c.HomeID > 0 && hasUpgradeNeed && c.Wealth > 35 && c.Food > 50 && !isSocialDay {
		scores[ActBuild] = math.Max(scores[ActBuild], 42+c.Traits.Ambition*24)
	}

	if c.BuildProject != ProjectNone && hasAnyBuildNeed && c.Food > 32 && c.Energy > 22 {
		scores[ActBuild] += 36
	}

	socialScore := c.Traits.Social*42 + 12
	if c.SpouseID == 0 && c.AgeYears() >= 18 && c.AgeYears() <= 50 {
		socialScore += 26
	}
	if isSocialDay {
		socialScore += 42
		if c.SpouseID == 0 && c.AgeYears() >= 18 && c.AgeYears() <= 50 {
			socialScore += 28
		}
	} else if isRestDay {
		socialScore += 18
	}
	scores[ActSocialize] = socialScore

	wanderScore := (1-c.Traits.WorkEthic)*32 + c.Traits.Curiosity*14
	if isRestDay || isSocialDay {
		wanderScore += 16
	}
	if c.Profession == ProfIdle {
		wanderScore += 20
	}
	scores[ActWander] = wanderScore

	if modFn != nil {
		modFn(&scores)
	}

	if !hasAnyBuildNeed {
		scores[ActBuild] = 0
	}

	best := ActIdle
	bestScore := -1e9
	for act := Action(1); act < ActionCount; act++ {
		if act == ActJailed || scores[act] <= 0 {
			continue
		}
		v := scores[act] + rng.Float64()*6
		if v > bestScore {
			bestScore = v
			best = act
		}
	}
	return best
}

func canWalkOnFoot(w *world.World, x, y int) bool {
	return w.IsWalkable(x, y) || w.IsBridge(x, y)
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

	currX, currY := int(math.Round(c.X)), int(math.Round(c.Y))
	currTile := w.At(currX, currY)

	if currTile != nil && currTile.Biome == world.BiomeRiver && !currTile.HasBridge {
		c.RiverBoat = true
	}

	nx := c.X + (dx/dist)*step
	ny := c.Y + (dy/dist)*step
	rx, ry := int(math.Round(nx)), int(math.Round(ny))
	nextTile := w.At(rx, ry)
	if nextTile == nil {
		return
	}

	if canWalkOnFoot(w, rx, ry) {
		c.X = nx
		c.Y = ny
		c.RiverBoat = false
		return
	}

	if currTile != nil && currTile.HasBridge {
		bestX, bestY := 0, 0
		bestD := 1e9
		found := false
		for _, d := range [8][2]int{
			{1, 0}, {-1, 0}, {0, 1}, {0, -1},
			{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
		} {
			ax, ay := currX+d[0], currY+d[1]
			if !canWalkOnFoot(w, ax, ay) {
				continue
			}
			td := math.Hypot(tx-float64(ax), ty-float64(ay))
			if td < bestD {
				bestD = td
				bestX, bestY = ax, ay
				found = true
			}
		}
		if found {
			adx, ady := float64(bestX)-c.X, float64(bestY)-c.Y
			ad := math.Hypot(adx, ady)
			if ad > 0.01 {
				s := math.Min(step, ad)
				c.X += (adx / ad) * s
				c.Y += (ady / ad) * s
				c.RiverBoat = false
				return
			}
		}
	}

	if nextTile.Biome == world.BiomeRiver {
		if c.RiverBoat {
			c.X = c.X + (dx/dist)*(step*0.78)
			c.Y = c.Y + (dy/dist)*(step*0.78)
			return
		}

		if bx, by, ok := w.FindNearestBridge(currX, currY, 10); ok {
			bdx, bdy := float64(bx)-c.X, float64(by)-c.Y
			bd := math.Hypot(bdx, bdy)
			if bd > 0.1 {
				baseAng := math.Atan2(bdy, bdx)
				for _, offset := range []float64{0, 0.55, -0.55, 1.05, -1.05} {
					candX := c.X + math.Cos(baseAng+offset)*step
					candY := c.Y + math.Sin(baseAng+offset)*step
					if canWalkOnFoot(w, int(math.Round(candX)), int(math.Round(candY))) {
						c.X = candX
						c.Y = candY
						c.RiverBoat = false
						return
					}
				}
			}
		}

		if c.AgeYears() >= 15 && (c.Profession == ProfBuilder || c.WoodStock >= 4 || c.Wealth >= 8) {
			c.PendingBridge = true
			c.BridgeX = rx
			c.BridgeY = ry
			return
		}

		c.RiverBoat = true
		c.X = c.X + (dx/dist)*(step*0.72)
		c.Y = c.Y + (dy/dist)*(step*0.72)
		return
	}

	baseAng := math.Atan2(dy, dx)
	for _, offset := range []float64{0.6, -0.6, 1.15, -1.15} {
		candX := c.X + math.Cos(baseAng+offset)*step
		candY := c.Y + math.Sin(baseAng+offset)*step
		if canWalkOnFoot(w, int(math.Round(candX)), int(math.Round(candY))) {
			c.X = candX
			c.Y = candY
			c.RiverBoat = false
			return
		}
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

	canSail := func(nx, ny float64) bool {
		rx, ry := int(math.Round(nx)), int(math.Round(ny))
		t := w.At(rx, ry)
		if t == nil {
			return false
		}
		if t.Biome <= world.BiomeShallowWater || t.Biome == world.BiomeRiver {
			return true
		}
		return t.IslandID > 0 && t.IslandID != c.IslandID && w.IsBuildable(rx, ry)
	}

	baseAng := math.Atan2(dy, dx)
	for _, offset := range []float64{0, 0.45, -0.45, 0.9, -0.9, 1.4, -1.4, 2.0, -2.0} {
		nx := c.X + math.Cos(baseAng+offset)*step
		ny := c.Y + math.Sin(baseAng+offset)*step
		if canSail(nx, ny) {
			c.X = nx
			c.Y = ny
			return
		}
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
