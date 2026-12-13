package sim

import (
	"math/rand"
	"slices"

	"islandsim/internal/world"
)

const (
	dogGenerations     = 4
	catGenerations     = 4
	chickenGenerations = 3
	cattleGenerations  = 4
)

type Animal struct {
	ID                 int              `json:"id"`
	Species            string           `json:"species"`
	X                  int              `json:"x"`
	Y                  int              `json:"y"`
	IslandID           int              `json:"islandId"`
	OwnerID            int              `json:"ownerId,omitempty"`
	Traveling          bool             `json:"traveling,omitempty"`
	Sex                string           `json:"sex"`
	AgeDays            int              `json:"ageDays"`
	Generation         int              `json:"generation"`
	DomesticGeneration int              `json:"domesticGeneration,omitempty"`
	MotherID           int              `json:"motherId,omitempty"`
	FatherID           int              `json:"fatherId,omitempty"`
	Brain              AnimalBrain      `json:"brain"`
	Pregnancy          *AnimalPregnancy `json:"pregnancy,omitempty"`
	NextMateDay        uint64           `json:"nextMateDay,omitempty"`
	PenID              int              `json:"penId,omitempty"`
	MilkUntil          uint64           `json:"milkUntil,omitempty"`
	NextMilkDay        uint64           `json:"nextMilkDay,omitempty"`
	NextEggDay         uint64           `json:"nextEggDay,omitempty"`
}

type AnimalBrain struct {
	Satiety         float64          `json:"satiety"`
	Health          float64          `json:"health"`
	Boldness        float64          `json:"boldness"`
	MeatCache       float64          `json:"meatCache,omitempty"`
	Behavior        string           `json:"behavior"`
	Random          uint64           `json:"random"`
	BondID          int              `json:"bondId,omitempty"`
	Bond            float64          `json:"bond,omitempty"`
	LastBondDay     uint64           `json:"lastBondDay,omitempty"`
	HumanAvoidUntil uint64           `json:"humanAvoidUntil,omitempty"`
	CropAvoidUntil  uint64           `json:"cropAvoidUntil,omitempty"`
	NextImpact      uint64           `json:"nextImpact,omitempty"`
	Dispersal       *AnimalDispersal `json:"dispersal,omitempty"`
	AvoidPreyID     int              `json:"avoidPreyId,omitempty"`
	AvoidPreyUntil  uint64           `json:"avoidPreyUntil,omitempty"`
	LastMeatMeal    uint64           `json:"lastMeatMeal,omitempty"`
	Courtship       *AnimalCourtship `json:"courtship,omitempty"`
}

type AnimalPregnancy struct {
	Due                uint64  `json:"due"`
	FatherID           int     `json:"fatherId"`
	Generation         int     `json:"generation"`
	DomesticGeneration int     `json:"domesticGeneration"`
	Boldness           float64 `json:"boldness"`
}

type animalKind struct {
	key, class, diet                           string
	habitat                                    world.Biome
	tame                                       bool
	founderSpacing                             int
	maturity, maxAge, gestation, birthInterval int
}

var animalKinds = [...]animalKind{
	{"deer", "mammal", "herbivore", world.BiomeForest, false, 16, 440, 4400, 170, 510},
	{"goat", "mammal", "herbivore", world.BiomeHills, true, 16, 330, 4400, 135, 420},
	{"aurochs", "mammal", "herbivore", world.BiomePlains, true, 115, 600, 5700, 192, 540},
	{"cattle", "mammal", "herbivore", world.BiomePlains, true, 0, 500, 5700, 187, 490},
	{"boar", "mammal", "omnivore", world.BiomePlains, false, 16, 400, 3750, 110, 410},
	{"rabbit", "mammal", "herbivore", world.BiomePlains, false, 28, 125, 2400, 32, 105},
	{"wolf", "mammal", "carnivore", world.BiomeForest, true, 60, 580, 5700, 92, 780},
	{"dog", "mammal", "carnivore", world.BiomeForest, true, 0, 440, 5200, 78, 440},
	{"fox", "mammal", "carnivore", world.BiomePlains, false, 230, 310, 4100, 53, 480},
	{"pheasant", "bird", "omnivore", world.BiomeForest, false, 25, 190, 2800, 24, 150},
	{"hawk", "bird", "carnivore", world.BiomeForest, false, 175, 600, 5000, 35, 640},
	{"lizard", "reptile", "insectivore", world.BiomeHills, false, 22, 230, 3050, 48, 230},
	{"tortoise", "reptile", "herbivore", world.BiomeSand, false, 30, 1350, 13600, 110, 960},
	{"herring", "fish", "planktivore", world.BiomeShallowWater, false, 30, 240, 3000, 25, 155},
	{"cod", "fish", "carnivore", world.BiomeShallowWater, false, 95, 470, 5100, 34, 520},
	{"bear", "mammal", "omnivore", world.BiomeForest, false, 330, 970, 6700, 188, 940},
	{"wildcat", "mammal", "carnivore", world.BiomeForest, true, 165, 295, 4550, 69, 430},
	{"cat", "mammal", "carnivore", world.BiomeForest, true, 0, 255, 5350, 69, 380},
	{"junglefowl", "bird", "omnivore", world.BiomePlains, true, 85, 180, 3150, 24, 230},
	{"chicken", "bird", "omnivore", world.BiomePlains, true, 0, 145, 3180, 23, 200},
}

var animalKindBySpecies = func() map[string]animalKind {
	kinds := make(map[string]animalKind, len(animalKinds))
	for _, kind := range animalKinds {
		kinds[kind.key] = kind
	}
	return kinds
}()

func kindForAnimal(species string) animalKind {
	if kind, ok := animalKindBySpecies[species]; ok {
		return kind
	}
	return animalKinds[0]
}

type AnimalRender struct {
	ID                 int    `json:"id"`
	Species            string `json:"species"`
	X                  int    `json:"x"`
	Y                  int    `json:"y"`
	Sex                string `json:"sex"`
	AgeDays            int    `json:"ageDays"`
	Generation         int    `json:"generation"`
	DomesticGeneration int    `json:"domesticGeneration,omitempty"`
	OwnerID            int    `json:"ownerId,omitempty"`
	Behavior           string `json:"behavior"`
}

func (e *Engine) newAnimalLocked(kind animalKind, x, y, island int) *Animal {
	a := &Animal{ID: e.nextAnimalID, Species: kind.key, X: x, Y: y, IslandID: island, Generation: 1}
	e.nextAnimalID++
	e.initAnimalBrainLocked(a)
	return a
}

func (e *Engine) initAnimalBrainLocked(a *Animal) {
	seed := uint64(e.world.Seed) ^ uint64(a.ID)*0xd1342543de82ef95
	if seed == 0 {
		seed = 1
	}
	a.Brain = AnimalBrain{Satiety: 60, Health: 100, Behavior: "Roaming", Random: seed}
	a.Brain.Boldness = 0.15 + a.roll()*0.7
	a.Sex = "female"
	if a.roll() < 0.5 {
		a.Sex = "male"
	}
}

func (a *Animal) roll() float64 {
	x := a.Brain.Random
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	a.Brain.Random = x
	return float64((x*2685821657736338717)>>11) * (1.0 / (1 << 53))
}

// This is the only founder population generator. Loading or revisiting an island never uses it.
func (e *Engine) initWildlifeLocked() {
	e.animals, e.nextAnimalID = nil, 1
	e.wildGrass = make(map[int]grassUse)
	e.wildlifeIncidents = make(map[int]WildlifeIncidents)
	e.wildCarrion = nil
	e.ownedWildlife = nil
	e.wildlifeEvents, e.wildlifeHistory = nil, nil
	e.habitatDisturbance = nil
	e.indexWildlifeCoastsLocked()
	e.initInsectPatchesLocked()
	rng := rand.New(rand.NewSource(e.world.Seed ^ 0x5e321a))
	grazers := make(map[int][]*Animal)
	for _, kind := range animalKinds {
		if kind.founderSpacing == 0 {
			continue
		}
		spots := make(map[int][]*world.Tile)
		var islands []int
		for i := range e.world.Tiles {
			tile := &e.world.Tiles[i]
			if tile.Biome != kind.habitat {
				continue
			}
			region := tile.IslandID
			if kind.class == "fish" {
				// Coastal regions distribute schools around the map. Fish can later swim between them.
				region = tile.Y/32*((e.world.Width+31)/32) + tile.X/32
			} else if tile.IslandID <= 0 || !e.world.IsWalkable(tile.X, tile.Y) {
				continue
			}
			if spots[region] == nil {
				islands = append(islands, region)
			}
			spots[region] = append(spots[region], tile)
		}
		slices.Sort(islands)
		for _, island := range islands {
			tiles := spots[island]
			pairs := min(10, len(tiles)/kind.founderSpacing)
			if kind.class == "fish" {
				pairs = min(3, pairs)
				if kind.key == "cod" && len(tiles) >= 140 {
					pairs = max(2, pairs)
				}
			} else if (kind.key == "hawk" || kind.key == "bear") && len(tiles) >= 220 {
				pairs = max(2, pairs)
			}
			if kind.key == "wolf" {
				pairs = min(3, min(len(tiles)/42, len(grazers[island])/20))
			}
			var den *world.Tile
			for range pairs {
				tile := tiles[rng.Intn(len(tiles))]
				if kind.key == "wolf" {
					// Establish small packs where the world already has prey.
					if den == nil {
						near := grazers[island][rng.Intn(len(grazers[island]))]
						den = e.world.At(near.X, near.Y)
					}
					tile = den
				}
				for _, sex := range []string{"female", "male"} {
					a := e.newAnimalLocked(kind, tile.X, tile.Y, tile.IslandID)
					a.Sex = sex
					a.AgeDays = kind.maturity + rng.Intn(DaysPerYear)
					e.animals = append(e.animals, a)
					if kind.key == "deer" || kind.key == "goat" || kind.key == "aurochs" || kind.key == "boar" {
						grazers[island] = append(grazers[island], a)
					}
				}
			}
		}
	}
}

type animalCell struct{ island, x, y int }

func wildlifeGrid(animals []*Animal) map[animalCell][]*Animal {
	grid := make(map[animalCell][]*Animal)
	for _, a := range animals {
		if a.Brain.Health > 0 && !a.Traveling {
			cell := animalCell{a.IslandID, a.X / 8, a.Y / 8}
			grid[cell] = append(grid[cell], a)
		}
	}
	return grid
}

func nearbyAnimals(grid map[animalCell][]*Animal, a *Animal, radius int, visit func(*Animal, int)) {
	for y := max(0, a.Y-radius) / 8; y <= (a.Y+radius)/8; y++ {
		for x := max(0, a.X-radius) / 8; x <= (a.X+radius)/8; x++ {
			for _, other := range grid[animalCell{a.IslandID, x, y}] {
				dist := animalDistance(a.X, a.Y, other.X, other.Y)
				if other != a && other.IslandID == a.IslandID && other.Brain.Health > 0 && !other.Traveling && dist <= radius*radius {
					visit(other, dist)
				}
			}
		}
	}
}

func animalDistance(x, y, tx, ty int) int {
	dx, dy := tx-x, ty-y
	return dx*dx + dy*dy
}

func (e *Engine) stepWildlifeLocked() map[animalCell][]*Animal {
	if len(e.animals) == 0 {
		return nil
	}
	if e.tick%30 == 0 {
		for key, carcass := range e.wildCarrion {
			if carcass.Expires <= e.tick {
				delete(e.wildCarrion, key)
			}
		}
	}
	grid := wildlifeGrid(e.animals)
	sites := e.wildlifeSettlementsLocked()
	start := int(e.tick % uint64(len(e.animals)))
	for i := range e.animals {
		a := e.animals[(start+i)%len(e.animals)]
		if a.Brain.Health > 0 {
			e.stepAnimalLocked(a, grid, sites)
		}
	}

	grid = wildlifeGrid(e.animals)
	var newborns []*Animal
	for _, a := range e.animals {
		if a.Brain.Health <= 0 || a.Traveling || a.Brain.Dispersal != nil || a.Sex != "female" ||
			(a.OwnerID == 0 && sites.barriers.at(a.X, a.Y) != nil) {
			continue
		}
		if a.Pregnancy != nil {
			if e.tick >= a.Pregnancy.Due {
				litter := 1
				switch a.Species {
				case "herring", "wildcat", "cat", "cod":
					litter = 1 + int(a.roll()*2)
				case "wolf", "fox", "hawk":
					litter = 2
				case "chicken":
					litter = 1 + int(a.roll()*2)
					if a.OwnerID != 0 {
						litter++
					}
				case "dog", "pheasant", "junglefowl", "lizard":
					litter = 2 + int(a.roll()*2)
				case "rabbit":
					litter = 2 + int(a.roll()*3)
				case "boar":
					if a.Brain.Satiety >= 58 {
						litter = 2
					}
				}
				pregnancy := a.Pregnancy
				for range litter {
					a.Pregnancy = pregnancy
					child := e.deliverAnimalLocked(a)
					e.recordWildlifeEventLocked(child, wildlifeBirth)
					newborns = append(newborns, child)
				}
			}
		} else if (e.tick+uint64(a.ID))%7 == 0 {
			e.findAnimalMateLocked(a, grid, sites.barriers)
		}
	}
	e.animals = slices.DeleteFunc(e.animals, func(a *Animal) bool { return a.Brain.Health <= 0 })
	e.animals = append(e.animals, newborns...)
	e.indexOwnedWildlifeLocked()
	return grid
}

func (e *Engine) visibleWildlifeLocked() []AnimalRender {
	if len(e.citizens) == 0 {
		return nil
	}
	citizens := indexWildlifeCitizens(e.citizens)
	animals := make([]AnimalRender, 0, min(len(e.animals), len(e.citizens)*4))
	for _, a := range e.animals {
		if tile := e.world.At(a.X, a.Y); tile != nil && tile.Discovered && a.Brain.Health > 0 && !a.Traveling {
			near := false
			citizens.nearby(a.X, a.Y, wildlifeViewRadius, func(_ *Citizen, _ float64) bool {
				near = true
				return true
			})
			if !near {
				continue
			}
			animals = append(animals, AnimalRender{
				ID: a.ID, Species: a.Species, X: a.X, Y: a.Y, Sex: a.Sex, AgeDays: a.AgeDays,
				Generation: a.Generation, DomesticGeneration: a.DomesticGeneration,
				OwnerID: a.OwnerID, Behavior: a.Brain.Behavior,
			})
		}
	}
	for i, patch := range e.insectPatches {
		if patch.Pollinators+patch.Pests < 3 {
			continue
		}
		tile := e.world.At(patch.X, patch.Y)
		if tile == nil || !tile.Discovered {
			continue
		}
		citizens.nearby(patch.X, patch.Y, wildlifeViewRadius, func(_ *Citizen, _ float64) bool {
			species := "pollinators"
			if patch.Pests > patch.Pollinators {
				species = "pest insects"
			}
			animals = append(animals, AnimalRender{ID: -i - 1, Species: species, X: patch.X, Y: patch.Y, Behavior: "Insect activity"})
			return true
		})
	}
	return animals
}
