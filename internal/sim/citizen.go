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
	ActLeisure
	ActHunt
	ActTame
	ActFlee
	ActWorkshop
	ActReconcile
	ActAttack
	ActHusbandry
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
	case ActLeisure:
		return "Enjoying Leisure"
	case ActHunt:
		return "Hunting"
	case ActTame:
		return "Taming"
	case ActFlee:
		return "Fleeing wildlife"
	case ActWorkshop:
		return "Crafting"
	case ActReconcile:
		return "Seeking reconciliation"
	case ActAttack:
		return "Fighting a rival"
	case ActHusbandry:
		return "Tending animals"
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
	Pen              *LivestockPen   `json:"pen,omitempty"`
	Architecture     string          `json:"arch,omitempty"`
	BuiltYear        int             `json:"builtYear,omitempty"`
	RenovatedYear    int             `json:"renovatedYear,omitempty"`
	ID               int             `json:"id"`
	Kind             string          `json:"k"`
	Level            int             `json:"lvl"`
	X                int             `json:"x"`
	Y                int             `json:"y"`
	IslandID         int             `json:"i"`
	OnFire           bool            `json:"fire,omitempty"`
	FireProgress     int             `json:"fp,omitempty"`
	ReligionID       int             `json:"rel,omitempty"`
	AccentColor      string          `json:"col,omitempty"`
	Occupants        []int           `json:"-"`
	Burials          int             `json:"burials,omitempty"`
	WasteProcessed   float64         `json:"wasteProcessed,omitempty"`
	Trades           int             `json:"trades,omitempty"`
	TradeVolume      float64         `json:"tradeVolume,omitempty"`
	FoodReserve      float64         `json:"foodReserve,omitempty"`
	PollinationGain  float64         `json:"pollinationGain,omitempty"`
	InsectCropLoss   float64         `json:"insectCropLoss,omitempty"`
	LastFarmWork     uint64          `json:"lastFarmWork,omitempty"`
	Fallow           bool            `json:"fallow,omitempty"`
	FarmCash         float64         `json:"farmCash,omitempty"`
	Household        *HouseholdStock `json:"household,omitempty"`
	Workshop         *WorkshopStock  `json:"workshop,omitempty"`
	Fortification    *Fortification  `json:"fortification,omitempty"`
	CropFence        int             `json:"cropFence,omitempty"`
	CropLoss         float64         `json:"cropLoss,omitempty"`
	FencedAtLoss     float64         `json:"fencedAtLoss,omitempty"`
	AnimalDamage     float64         `json:"animalDamage,omitempty"`
	LastAnimalDamage uint64          `json:"lastAnimalDamage,omitempty"`
}

func (b *Building) Capacity() int {
	return buildingCapacity(b.Kind, b.Level)
}

func (b *Building) DisplayName() string {
	return b.architecturalDisplayName()
}

type Citizen struct {
	ID         int
	FirstName  string
	FamilyName string
	Sex        string
	BirthYear  int
	AgeDays    int
	Generation int `json:"gen,omitempty"`

	X        float64
	Y        float64
	IslandID int

	Traits            Traits
	Genome            PolicyGenome `json:"genome,omitempty"`
	Profession        Profession
	Action            Action
	BuildProject      BuildProject
	ResearchTopic     string `json:"researchTopic,omitempty"`
	ResearchReviewDay uint64 `json:"researchReviewDay,omitempty"`
	LastStudyDay      uint64 `json:"lastStudyDay,omitempty"`
	ReligionID        int    `json:"religionId,omitempty"`

	GoalAction   Action
	GoalDays     int
	GoalX        float64
	GoalY        float64
	GoalLabel    string
	ExpeditionID int

	VehicleID        int `json:"-"`
	CarFuel          float64
	WalkPath         [][2]int `json:"-"`
	WalkPathIdx      int      `json:"-"`
	WalkDestX        int      `json:"-"`
	WalkDestY        int      `json:"-"`
	Indoors          bool     `json:"-"`
	IndoorBuildingID int      `json:"-"`
	IndoorPlace      string   `json:"-"`

	Mind            *CitizenMind `json:"mind,omitempty"`
	HasWorkshopSite bool         `json:"hasWorkshopSite,omitempty"`
	WorkshopX       int          `json:"workshopX,omitempty"`
	WorkshopY       int          `json:"workshopY,omitempty"`

	Food      float64
	Energy    float64
	Health    float64
	Happiness float64
	Education float64
	Leisure   float64

	Wealth             float64
	FoodStock          float64
	GoodsStock         float64 `json:"goodsStock,omitempty"`
	MeatStock          float64 `json:"meatStock,omitempty"`
	WorkFarmID         int
	LastWildlifeThreat uint64
	AnimalTargetID     int `json:"-"`
	WoodStock          float64
	StoneStock         float64

	SickDays      int
	JailedDays    int
	BirthCooldown int
	OnBoat        bool
	RiverBoat     bool
	ReturningHome bool     `json:"returningHome,omitempty"`
	SeaPath       [][2]int `json:"-"`
	SeaPathIdx    int      `json:"-"`
	PendingBridge bool     `json:"-"`
	BridgeX       int      `json:"-"`
	BridgeY       int      `json:"-"`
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

func (c *Citizen) choiceNoise(fallback *rand.Rand) float64 {
	if c.Mind != nil {
		return c.Mind.roll()
	}
	return fallback.Float64()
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
	c.WalkPath = nil
	c.WalkPathIdx = 0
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
	ShipTier  uint8      `json:"st,omitempty"`
	Jailed    bool       `json:"j,omitempty"`
	InVehicle bool       `json:"v,omitempty"`
	Indoors   bool       `json:"in,omitempty"`
}

type CitizenDetail struct {
	ID            int          `json:"id"`
	Name          string       `json:"name"`
	Sex           string       `json:"sex"`
	Age           int          `json:"age"`
	Generation    int          `json:"generation,omitempty"`
	Alive         bool         `json:"alive"`
	Profession    string       `json:"profession"`
	Action        string       `json:"action"`
	Goal          string       `json:"goal,omitempty"`
	SchedulePhase string       `json:"schedulePhase,omitempty"`
	Indoors       bool         `json:"indoors,omitempty"`
	IndoorPlace   string       `json:"indoorPlace,omitempty"`
	PolityID      int          `json:"polityId,omitempty"`
	PolityName    string       `json:"polityName,omitempty"`
	PolityGov     string       `json:"polityGov,omitempty"`
	PolityColor   string       `json:"polityColor,omitempty"`
	LeaderTitle   string       `json:"leaderTitle,omitempty"`
	ReligionName  string       `json:"religionName,omitempty"`
	ReligionType  string       `json:"religionType,omitempty"`
	ReligionColor string       `json:"religionColor,omitempty"`
	Food          int          `json:"food"`
	Energy        int          `json:"energy"`
	Health        int          `json:"health"`
	Happiness     int          `json:"happiness"`
	Education     int          `json:"education"`
	Leisure       int          `json:"leisure"`
	Wealth        int          `json:"wealth"`
	MeatStock     int          `json:"meatStock"`
	FoodStock     int          `json:"foodStock"`
	WoodStock     int          `json:"woodStock"`
	StoneStock    int          `json:"stoneStock"`
	GoodsStock    int          `json:"goodsStock"`
	IslandID      int          `json:"islandId"`
	Sick          bool         `json:"sick"`
	OnBoat        bool         `json:"onBoat"`
	ShipTierName  string       `json:"shipTierName,omitempty"`
	InVehicle     bool         `json:"inVehicle,omitempty"`
	CarFuel       int          `json:"carFuel,omitempty"`
	Jailed        bool         `json:"jailed"`
	HasHome       bool         `json:"hasHome"`
	SpouseName    string       `json:"spouseName,omitempty"`
	Parents       []string     `json:"parents,omitempty"`
	Children      []string     `json:"children,omitempty"`
	Traits        Traits       `json:"traits"`
	Genome        PolicyGenome `json:"genome,omitempty"`
	History       []string     `json:"history"`
	Mind          *MindDetail  `json:"mind,omitempty"`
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
	WorkingAdults    int
	FarmerCount      int
	ForagerCount     int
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

	infraCrisis := ctx.Demand.PowerNeed > 0 || ctx.Demand.FusionNeed > 0 ||
		ctx.Demand.OilRigNeed > 0 || ctx.Demand.GasStationNeed > 0 ||
		ctx.Demand.FarmNeed > 0 || ctx.Demand.ResidentialCount == 0
	builderPull := 6.0 + c.Traits.WorkEthic*18.0 + c.Traits.Ambition*16.0 + ctx.ConstructionDemand*48.0
	if infraCrisis {
		builderPull += 42.0
	}
	if ctx.BuilderRatio > 0.25 && !infraCrisis {
		builderPull -= (ctx.BuilderRatio - 0.25) * 120.0
	}
	if ctx.ConstructionDemand <= 0.01 {
		builderPull *= 0.35
	}
	if ctx.Demand.FarmCount > 0 && ctx.Demand.HousingDeficit < 4 {
		builderPull -= scarcityBoost * 0.65
	}

	crimePull := 0.0
	if c.Traits.Morality < 0.42 && ctx.Demand.Population >= 14 {
		poverty := clamp((22-c.Wealth)/22.0, 0, 1)
		deterrence := float64(ctx.Demand.PoliceCount)*8 + math.Min(26, float64(ctx.PoliceCount)*4)
		crimePull = (0.45-c.Traits.Morality)*95 + c.Traits.Ambition*24 + c.Traits.RiskTolerance*22 + ctx.Gini*38 + poverty*28 - deterrence
	}

	policeTarget := 1 + ctx.Demand.PoliceCount*3
	guardPull := 0.0
	if ctx.Demand.PoliceCount > 0 || ctx.CrimeRate >= 4.0 {
		guardPull = 6 + c.Traits.Morality*26 + c.Traits.RiskTolerance*18 + math.Min(55, ctx.CrimeRate*2.6)
		if ctx.Demand.PoliceCount > 0 && ctx.PoliceCount < policeTarget {
			guardPull += 26
		} else if ctx.PoliceCount >= policeTarget+2 {
			guardPull *= 0.45
		}
	}

	priestPull := 0.0
	if ctx.Demand.Population >= 12 {
		if c.Traits.Faith > 0.56 {
			priestPull = (c.Traits.Faith-0.48)*95 + c.Traits.Social*24
		} else if c.ReligionID > 0 && c.Traits.Morality > 0.62 && c.Traits.Social > 0.52 {
			priestPull = c.Traits.Morality*38 + c.Traits.Social*24
		}
		if c.ReligionID > 0 {
			priestPull += 12
		}
	}

	explorerPull := 0.0
	if ctx.Era >= EraAgrarian && ctx.Demand.Population >= 18 && c.Traits.Curiosity > 0.48 {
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

	eduSites := ctx.Demand.SchoolCount + ctx.Demand.UniversityCount
	teacherPull := 0.0
	if eduSites > 0 {
		target := eduSites * 3
		need := 14.0
		if ctx.TeacherCount < target {
			need = 42.0 + float64(ctx.Demand.EducationPressure)*0.25
		} else if ctx.TeacherCount >= target+2 {
			need = 2.0
		}
		teacherPull = need + c.Traits.Social*22 + c.Traits.Curiosity*22 + eduBonus
	}

	powerSites := ctx.Demand.PowerPlantCount + ctx.Demand.FusionCount
	engineerPull := 0.0
	if ctx.Demand.FactoryCount > 0 || powerSites > 0 || ctx.Demand.OilRigCount > 0 {
		target := ctx.Demand.FactoryCount*3 + powerSites*4 + ctx.Demand.OilRigCount*3
		need := 18.0
		if ctx.EngineerCount < target {
			need = 46.0
			if ctx.Demand.Blackout {
				need += 58.0
			}
			if ctx.Demand.FuelShortage {
				need += 44.0
			}
		} else if ctx.EngineerCount >= target+3 {
			need = 4.0
		}
		engineerPull = need + c.Traits.WorkEthic*26 + c.Traits.Curiosity*18 + eduBonus*0.8
	}

	bizSites := ctx.Demand.OfficeCount + ctx.Demand.GuildHallCount
	execPull := 0.0
	if bizSites > 0 {
		target := ctx.Demand.OfficeCount*5 + ctx.Demand.GuildHallCount*3
		need := 18.0
		if ctx.ExecutiveCount < target {
			need = 40.0
		} else if ctx.ExecutiveCount >= target+3 {
			need = 6.0
		}
		execPull = need + c.Traits.Ambition*34 + c.Traits.Social*16 + eduBonus
	}

	traderPull := 16 + c.Traits.Social*28 + c.Traits.Ambition*32 + float64(ctx.Era)*5
	if ctx.Demand.MallCount > 0 || ctx.Demand.MarketCount > 0 {
		traderPull += 8
	}
	if ctx.Demand.GasStationCount > 0 && ctx.Demand.FuelShortage {
		traderPull += 26
	}

	farmerPull := 0.0
	if ctx.Demand.FarmCount > 0 {
		farmerPull = 26 + c.Traits.WorkEthic*36 + c.Traits.Morality*10 + scarcityBoost*1.3
		farmTarget := max(2, min(ctx.WorkingAdults/2, ctx.Demand.FarmCount*4))
		if ctx.FoodPerCapita < 5 {
			farmerPull += 16 + c.Traits.Morality*14
			farmTarget = max(farmTarget, min(ctx.WorkingAdults*2/3, ctx.Demand.FarmCount*5))
		}
		if ctx.FarmerCount >= farmTarget && c.Profession != ProfFarmer {
			farmerPull *= 0.30
		} else if ctx.FarmerCount > farmTarget && c.Profession == ProfFarmer {
			farmerPull *= 0.48
		}
	}

	scholarPull := 8 + c.Traits.Curiosity*48 + c.Traits.WorkEthic*10
	if ctx.Demand.CampfireCount > 0 || ctx.Demand.UniversityCount > 0 || ctx.Demand.LabCount > 0 {
		scholarPull += 8 + math.Min(12, float64(ctx.Demand.LabCount*4+ctx.Demand.UniversityCount*2))
	}

	if !c.Genome.isZero() {
		scholarPull += (c.Genome.InnovationDrive-0.5)*44 - (c.Genome.TraditionBias-0.5)*28
		priestPull += (c.Genome.TraditionBias - 0.5) * 20.0
		builderPull += (c.Genome.CivicDuty - 0.5) * 18.0
		explorerPull += (c.Genome.MobilityDrive - 0.5) * 24.0
	}

	// Existing food workers reduce the marginal demand for another forager.
	foodWorkerShare := float64(ctx.ForagerCount+ctx.FarmerCount) / float64(max(1, ctx.WorkingAdults))
	forageScarcity := scarcityBoost * (1 - 0.75*clamp((foodWorkerShare-0.45)/0.55, 0, 1))

	scores := map[Profession]float64{
		ProfForager:     24 + (1-c.Traits.Ambition)*14 + c.Traits.RiskTolerance*12 + forageScarcity,
		ProfFarmer:      farmerPull,
		ProfBuilder:     builderPull,
		ProfTrader:      traderPull,
		ProfScholar:     scholarPull,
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
	for prof := ProfForager; prof <= ProfExecutive; prof++ {
		sc := scores[prof]
		if sc <= 0 {
			continue
		}
		val := sc + c.choiceNoise(rng)*14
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
		if c.Food < 45 && c.FoodStock < 2 {
			return ActForage
		}
		if c.Energy < 36 || routineDay == 6 {
			return ActRest
		}
		if c.AgeYears() >= 5 && (ctx.Demand.SchoolCount > 0 || ctx.Demand.UniversityCount > 0) && c.Education < 94 && routineDay < 5 {
			return ActAttendSchool
		}
		if c.Leisure < 48 || routineDay == 5 {
			return ActLeisure
		}
		if c.choiceNoise(rng) < 0.7 {
			return ActSocialize
		}
		return ActWander
	}

	if c.Food < 37 && c.FoodStock < 1 && c.Energy >= 18 {
		if c.Profession == ProfFarmer && ctx.Demand.FarmCount > 0 {
			return ActFarm
		}
		return ActForage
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
	infraCrisis := ctx.Demand.PowerNeed > 0 || ctx.Demand.FusionNeed > 0 ||
		ctx.Demand.OilRigNeed > 0 || ctx.Demand.GasStationNeed > 0 || ctx.Demand.FarmNeed > 0

	switch c.Profession {
	case ProfFarmer:
		if ctx.Demand.FarmCount > 0 {
			farm := workDrive + 28*workRoutineMult + hungerUrgency*0.55
			if season == "Winter" && ctx.Era < EraModern {
				farm *= 0.78
			}
			if ctx.FoodPerCapita < 5 {
				farm += (5 - ctx.FoodPerCapita) * (3 + c.Traits.Morality*3)
			}
			scores[ActFarm] = farm
		} else {
			scores[ActForage] += workDrive*0.8 + 18*workRoutineMult
		}
	case ProfBuilder:
		if hasAnyBuildNeed {
			bld := workDrive + 30
			if hasHouseNeed {
				bld += 28
			} else if hasCivicNeed {
				bld += 26
			} else if hasUpgradeNeed {
				bld += 16
			}
			if infraCrisis {
				bld += 42
			}
			scores[ActBuild] = bld
		} else if ctx.Demand.FarmCount > 0 {
			scores[ActFarm] = workDrive*0.6 + 14*workRoutineMult
			scores[ActTrade] = workDrive*0.4 + c.Traits.Social*14*workRoutineMult
		} else {
			scores[ActForage] += 14 * workRoutineMult
			scores[ActTrade] = workDrive*0.4 + c.Traits.Social*14*workRoutineMult
		}
	case ProfTrader:
		trade := workDrive + (c.Traits.Social*18+18)*workRoutineMult
		if ctx.Demand.MallCount > 0 {
			trade += 10 * workRoutineMult
		}
		scores[ActTrade] = trade
		if ctx.Demand.GasStationCount > 0 && ctx.Demand.CrudeStock > 0 {
			gas := workDrive + 24*workRoutineMult
			if ctx.Demand.FuelShortage || ctx.Demand.FuelPressure >= 50 {
				gas += 48
			}
			scores[ActWorkGas] = gas
		}
	case ProfCriminal:
		scores[ActSteal] = 36 + (1-c.Traits.Morality)*44 + c.Traits.RiskTolerance*18 + ctx.Gini*20
	case ProfGuard:
		scores[ActPatrol] = workDrive*0.85 + c.Traits.Morality*26 + 20 + math.Min(30, ctx.CrimeRate*1.5)
	case ProfPriest:
		preach := workDrive*0.65 + c.Traits.Faith*46 + c.Traits.Social*16
		if c.ReligionID > 0 {
			preach += 10
		}
		if isRestDay {
			preach += 22
		}
		scores[ActPreach] = preach
	case ProfExplorer:
		scores[ActForage] += 12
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
		if ctx.Demand.PowerPlantCount > 0 || ctx.Demand.FusionCount > 0 {
			pwr := workDrive + 24*workRoutineMult
			if ctx.Demand.Blackout {
				pwr += 75
			}
			scores[ActWorkPower] = pwr
		}
		if ctx.Demand.OilRigCount > 0 {
			oil := workDrive + 26*workRoutineMult
			if ctx.Demand.FuelShortage || ctx.Demand.CrudeStock < 50 {
				oil += 58
			}
			scores[ActWorkOil] = oil
		}
		if ctx.Demand.GasStationCount > 0 && ctx.Demand.CrudeStock > 4 && ctx.Demand.FuelShortage {
			scores[ActWorkGas] = workDrive + 55
		}
		if ctx.Demand.FactoryCount > 0 {
			scores[ActWorkFactory] = workDrive + 24*workRoutineMult
		}
		if ctx.Demand.PowerPlantCount == 0 && ctx.Demand.FusionCount == 0 && ctx.Demand.OilRigCount == 0 && ctx.Demand.FactoryCount == 0 {
			scores[ActBuild] = workDrive + 18
		}
	case ProfExecutive:
		if ctx.Demand.OfficeCount > 0 || ctx.Demand.GuildHallCount > 0 {
			scores[ActWorkOffice] = workDrive + (c.Traits.Ambition*26+28)*workRoutineMult
		} else {
			scores[ActTrade] = workDrive + 18*workRoutineMult
		}
	}

	if hasActiveFire && ctx.Demand.FireStationCount == 0 && c.Traits.RiskTolerance > 0.55 && c.Food > 35 {
		scores[ActFightFire] = math.Max(scores[ActFightFire], 66+c.Traits.Morality*20)
	}

	if c.Profession != ProfGuard && ctx.Demand.Population >= 14 && c.Traits.Morality < 0.30 && c.Wealth < 8 && c.FoodStock < 4 {
		scores[ActSteal] = math.Max(scores[ActSteal], 48+(0.35-c.Traits.Morality)*65+ctx.Gini*25)
	}

	if c.HomeID == 0 && hasHouseNeed && c.Food > 40 {
		bld := 58 + c.Traits.Ambition*20 + c.Traits.Social*12
		if season == "Winter" || ctx.Demand.ResidentialCount == 0 {
			bld += 22
		}
		scores[ActBuild] = math.Max(scores[ActBuild], bld)
	} else if c.HomeID > 0 && hasUpgradeNeed && c.Wealth > 35 && c.Food > 50 && !isSocialDay {
		scores[ActBuild] = math.Max(scores[ActBuild], 42+c.Traits.Ambition*24)
	}

	if c.BuildProject != ProjectNone && hasAnyBuildNeed && c.Food > 32 && c.Energy > 22 {
		scores[ActBuild] += 36
	}

	leisureScore := (100.0 - c.Leisure) * 1.1
	if ctx.Demand.EntertainmentCount() > 0 {
		leisureScore += math.Min(18, float64(ctx.Demand.EntertainmentCount())*4.5)
	}
	if !c.Genome.isZero() {
		leisureScore += (c.Genome.LeisureDrive - 0.5) * 24.0
	}
	scores[ActLeisure] = math.Max(0, leisureScore)

	socialScore := c.Traits.Social*38 + 10
	if c.SpouseID == 0 && c.AgeYears() >= 18 && c.AgeYears() <= 50 {
		socialScore += 28
	}
	if isSocialDay {
		socialScore += 32
		if c.SpouseID == 0 && c.AgeYears() >= 18 && c.AgeYears() <= 50 {
			socialScore += 24
		}
	} else if isRestDay {
		socialScore += 14
	}
	scores[ActSocialize] = socialScore

	wanderScore := (1-c.Traits.WorkEthic)*16 + c.Traits.Curiosity*6
	if c.Profession == ProfIdle {
		wanderScore += 14
	}
	scores[ActWander] = wanderScore

	// Research competes with ordinary life for every adult's time.
	if c.Food >= 50 && c.Energy >= 30 {
		study := (c.Traits.Curiosity-0.42)*82 + c.Education*0.15
		if c.Profession == ProfScholar {
			study += (22 + workDrive*0.60) * workRoutineMult
		}
		if ctx.Demand.SchoolCount+ctx.Demand.UniversityCount+ctx.Demand.LabCount > 0 {
			study += 9
		}
		scores[ActStudy] = math.Max(0, study)
	}

	applyScheduleBias(c, routineDay, &scores)
	applyGenomeToScores(c, &scores)

	if modFn != nil {
		modFn(&scores)
	}

	if !hasAnyBuildNeed {
		scores[ActBuild] = 0
	}

	best, alternative := ActIdle, ActIdle
	bestScore, alternativeScore := -1e9, -1e9
	var hidden [mindHidden]float32
	if c.Mind != nil {
		hidden = c.Mind.hidden(c.mindContext())
	}
	for act := Action(1); act < ActionCount; act++ {
		if act == ActJailed || scores[act] <= 0 {
			continue
		}
		v := scores[act]
		if c.Mind == nil {
			v += rng.Float64() * 6
		} else {
			v += c.Mind.roll() * 8
			if arm := mindArm(act); arm >= 0 {
				v += clamp(float64(c.Mind.predict(arm, hidden))*14, -12, 12)
			}
		}
		if v > bestScore {
			alternative, alternativeScore = best, bestScore
			best, bestScore = act, v
		} else if v > alternativeScore {
			alternative, alternativeScore = act, v
		}
	}
	if c.Mind != nil {
		c.Mind.LastChoice = best.String()
		c.Mind.Alternative = ""
		if alternative != ActIdle {
			c.Mind.Alternative = alternative.String()
		}
		switch best {
		case ActSail:
			c.Mind.Reason = "Weighed curiosity, ties at home, and the prospect of leaving"
		case ActAttack, ActReconcile:
			c.Mind.Reason = "Responded to a personal grievance"
		case ActWorkshop:
			c.Mind.Reason = "Saw an opportunity to make or sell goods"
		case ActHusbandry:
			c.Mind.Reason = "The household animals could provide food and needed attention"
		case ActRest, ActForage, ActFarm:
			c.Mind.Reason = "Balanced energy and food supplies against other goals"
		default:
			c.Mind.Reason = "Weighed personal interests, local opportunities, and past experience"
		}
	}
	return best
}

func canWalkOnFoot(w *world.World, x, y int) bool {
	return w.IsWalkable(x, y) || w.IsBridge(x, y)
}

func syncRiverBoatState(w *world.World, c *Citizen) {
	t := w.At(int(math.Round(c.X)), int(math.Round(c.Y)))
	if t != nil && t.Biome == world.BiomeRiver && !t.HasBridge {
		c.RiverBoat = true
	} else {
		c.RiverBoat = false
	}
}

func moveToward(w *world.World, c *Citizen, tx, ty, step float64) {
	defer syncRiverBoatState(w, c)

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
	for _, offset := range []float64{0.6, -0.6, 1.15, -1.15, 1.7, -1.7} {
		candX := c.X + math.Cos(baseAng+offset)*step
		candY := c.Y + math.Sin(baseAng+offset)*step
		if canWalkOnFoot(w, int(math.Round(candX)), int(math.Round(candY))) {
			c.X = candX
			c.Y = candY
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
		if w.IsWater(rx, ry) {
			return true
		}
		if t.Biome == world.BiomeRiver {
			return false
		}
		if c.ReturningHome {
			return t.IslandID > 0 && w.IsBuildable(rx, ry)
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
