package sim

import (
	"math"
	"testing"

	"islandsim/internal/world"
)

func TestDomesticLineagesRequireGenerationsOfTamedParents(t *testing.T) {
	e := NewEngine(42)
	x, y := e.spawnX, e.spawnY
	for _, path := range []struct {
		wild, domestic string
		generations    int
	}{
		{"wildcat", "cat", catGenerations},
		{"junglefowl", "chicken", chickenGenerations},
	} {
		t.Run(path.wild, func(t *testing.T) {
			mother := e.newAnimalLocked(kindForAnimal(path.wild), x, y, 1)
			father := e.newAnimalLocked(kindForAnimal(path.wild), x, y, 1)
			untamed := e.newAnimalLocked(kindForAnimal(path.wild), x, y, 1)
			for generation := 1; generation < path.generations; generation++ {
				mother.DomesticGeneration, father.DomesticGeneration = generation, generation
				if breedsTogether(mother, untamed) || !breedsTogether(mother, father) {
					t.Fatal("managed and wild breeding populations were mixed")
				}
				mother.Pregnancy = &AnimalPregnancy{Generation: generation + 1, DomesticGeneration: generation + 1, FatherID: father.ID}
				child := e.deliverAnimalLocked(mother)
				want := path.wild
				if generation+1 >= path.generations {
					want = path.domestic
				}
				if child.Species != want || child.MotherID != mother.ID || child.FatherID != father.ID ||
					child.DomesticGeneration != generation+1 {
					t.Fatalf("unexpected descendant %+v for %s", child, want)
				}
				mother = child
				father = e.newAnimalLocked(kindForAnimal(path.wild), x, y, 1)
			}
		})
	}
}

func TestCodFeedsOnShallowBottomPreyBeforeStarving(t *testing.T) {
	e := NewEngine(42)
	for i := range e.world.Tiles {
		tile := &e.world.Tiles[i]
		if tile.Biome != world.BiomeShallowWater || (tile.X/3+tile.Y/3)%3 == 0 {
			continue
		}
		cod := e.newAnimalLocked(kindForAnimal("cod"), tile.X, tile.Y, tile.IslandID)
		cod.Brain.Satiety = 49
		key, _, before := e.animalFoodAtLocked(tile.X, tile.Y, "bottom prey")
		e.stepAnimalLocked(cod, nil, wildlifeSettlements{})
		_, _, after := e.animalFoodAtLocked(tile.X, tile.Y, "bottom prey")
		if cod.Brain.Satiety <= 49 || before <= after || e.wildGrass[key].Missing <= 0 {
			t.Fatal("cod did not feed on and deplete the finite seabed resource")
		}
		return
	}
	t.Fatal("expected shallow water")
}

func TestPheasantEscapesTowardWoodlandCover(t *testing.T) {
	e := NewEngine(42)
	const x, y = 9, 9
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			tile := e.world.At(x+dx, y+dy)
			tile.Biome, tile.IslandID = world.BiomePlains, 1
		}
	}
	e.world.At(x+2, y).Biome = world.BiomeForest
	bird := e.newAnimalLocked(kindForAnimal("pheasant"), x, y, 1)
	bird.Brain.Boldness = 0
	fox := e.newAnimalLocked(kindForAnimal("fox"), x, y, 1)
	fox.Brain.Satiety = 50
	e.stepAnimalLocked(bird, wildlifeGrid([]*Animal{bird, fox}), wildlifeSettlements{})
	if !e.smallPreyHasCoverLocked(bird) || bird.Brain.Behavior != "Fleeing a predator" {
		t.Fatal("pheasant did not escape a nearby fox into woodland cover")
	}
}

func TestRabbitReturnsToBurrowAndLizardForagesInRockyHabitat(t *testing.T) {
	e := NewEngine(42)
	const x, y = 9, 9
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			tile := e.world.At(x+dx, y+dy)
			tile.Biome, tile.IslandID = world.BiomePlains, 1
			if insects := e.insectPatchAtLocked(tile.X, tile.Y); insects != nil {
				insects.Pests, insects.Pollinators = 0, 0
			}
		}
	}
	rabbit := e.newAnimalLocked(kindForAnimal("rabbit"), x, y, 1)
	rabbit.Brain.Satiety = 90
	if e.smallPreyHasCoverLocked(rabbit) {
		t.Fatal("expected the rabbit to start outside cover")
	}
	e.stepAnimalLocked(rabbit, nil, wildlifeSettlements{})
	if !e.smallPreyHasCoverLocked(rabbit) || rabbit.Brain.Behavior != "Returning to shelter" {
		t.Fatal("a well-fed rabbit did not take cover")
	}
	e.world.At(x, y).Biome = world.BiomeHills
	lizard := e.newAnimalLocked(kindForAnimal("lizard"), x, y, 1)
	lizard.Brain.Satiety = 49
	key, _, before := e.animalFoodAtLocked(x, y, "ground insects")
	e.stepAnimalLocked(lizard, nil, wildlifeSettlements{})
	_, _, after := e.animalFoodAtLocked(x, y, "ground insects")
	if lizard.Brain.Satiety <= 49 || before <= after || e.wildGrass[key].Missing <= 0 {
		t.Fatal("lizard did not feed on the finite ground-insect resource")
	}
}

func TestFoxPrefersPlentifulPreyWhenBothAreWithinReach(t *testing.T) {
	e := NewEngine(42)
	const x, y = 12, 12
	for dx := -2; dx <= 4; dx++ {
		tile := e.world.At(x+dx, y)
		tile.Biome, tile.IslandID = world.BiomeHills, 1
	}
	fox := e.newAnimalLocked(kindForAnimal("fox"), x, y, 1)
	rabbit := e.newAnimalLocked(kindForAnimal("rabbit"), x-2, y, 1)
	animals := []*Animal{fox, rabbit}
	for range 8 {
		animals = append(animals, e.newAnimalLocked(kindForAnimal("chicken"), x+4, y, 1))
	}
	if !e.seekPreyLocked(fox, wildlifeGrid(animals), nil) || fox.X <= x || rabbit.Brain.Health < 100 {
		t.Fatal("fox targeted the lone rabbit over the nearby flock")
	}
}

func TestHouseholdsCanCareForTradeAndTransportBreedingFowl(t *testing.T) {
	e := NewEngine(42)
	buyer, seller := e.citizens[0], e.citizens[1]
	e.tick = 120
	x, y := e.spawnX, e.spawnY
	seller.X, seller.Y = float64(x), float64(y)
	buyer.X, buyer.Y = seller.X, seller.Y
	buyer.Genome.FamilyDrive, buyer.Traits.Curiosity, buyer.Traits.Social = 1, 1, 1
	buyer.Traits.WorkEthic, buyer.FoodStock, buyer.Food = .6, 40, 80
	seller.Traits.Social, seller.FoodStock = 1, 30
	buyer.HomeID = e.createBuildingLocked("hut", 1, x, y, 1).ID
	seller.HomeID = e.createBuildingLocked("hut", 1, x+1, y, 1).ID
	originalAnimals := len(e.animals)
	for _, sex := range []string{"female", "male", "female", "male"} {
		a := e.newAnimalLocked(kindForAnimal("chicken"), x, y, 1)
		a.Sex, a.AgeDays, a.DomesticGeneration = sex, 420, chickenGenerations
		a.Brain.Satiety = 56
		a.OwnerID = seller.ID
		e.animals = append(e.animals, a)
	}
	e.indexOwnedWildlifeLocked()
	paid := buyer.FoodStock
	for attempt := 0; attempt < 200 && len(e.ownedWildlife[buyer.ID]) == 0; attempt++ {
		e.tick = uint64((attempt+2)*67 - buyer.ID)
		e.tradeBreedingPairLocked(buyer)
	}
	if len(e.ownedWildlife[buyer.ID]) != 2 || len(e.ownedWildlife[seller.ID]) != 2 || buyer.FoodStock >= paid {
		t.Fatalf("trade did not transfer a pair for a real payment")
	}
	e.executeHusbandryLocked(buyer)
	home := e.buildingByID[buyer.HomeID]
	if home.Household == nil || home.Household.EggsCollected != 1 || home.Household.Food < 1 {
		t.Fatalf("hen's eggs did not reach the household pantry: %+v", home.Household)
	}
	buyer.Mind.Plan = "Seek a new home"
	e.loadVoyageAnimalsLocked(buyer, x+1, y)
	for _, a := range e.ownedWildlife[buyer.ID] {
		if !a.Traveling || a.X != x+1 {
			t.Fatal("breeding pair did not board the voyage")
		}
	}
	var shore *world.Tile
	for i := range e.world.Tiles {
		tile := &e.world.Tiles[i]
		if tile.IslandID > 1 && e.world.IsBuildable(tile.X, tile.Y) {
			shore = tile
			break
		}
	}
	if shore == nil {
		t.Fatal("the test world has no foreign settlement site")
	}
	buyer.X, buyer.Y, buyer.IslandID = float64(shore.X), float64(shore.Y), shore.IslandID
	for _, a := range e.ownedWildlife[buyer.ID] {
		e.stepAnimalLocked(a, nil, e.wildlifeSettlementsLocked())
		if a.Traveling || a.IslandID != shore.IslandID {
			t.Fatal("the same breeding pair did not leave the boat at its destination")
		}
	}
	if e.wildlifeEvents[shore.IslandID]["chicken"].Arrivals != 2 ||
		len(e.animals) != originalAnimals+4 || len(buyer.Mind.Decisions) < 2 {
		t.Fatal("the population or decision record did not reflect the relocation")
	}
}

func TestWoodlandAndWildlifeHistorySurviveSnapshots(t *testing.T) {
	e := NewEngine(42)
	var forest *world.Tile
	for i := range e.world.Tiles {
		tile := &e.world.Tiles[i]
		if tile.Biome == world.BiomeForest && tile.IslandID > 0 {
			forest = tile
			break
		}
	}
	if forest == nil {
		t.Fatal("test seed has no woodland")
	}
	b := e.createBuildingLocked("hut", 1, forest.X, forest.Y, forest.IslandID)
	if e.wildlifeCoverLocked(forest) != 0 {
		t.Fatal("construction left intact woodland cover")
	}
	e.destroyBuildingLocked(b, "was abandoned")
	e.tick += 100
	partial := e.wildlifeCoverLocked(forest)
	if partial <= 0 || partial >= .3 {
		t.Fatalf("abandoned woodland recovered at the wrong rate: %g", partial)
	}
	e.tick += 1800
	if math.Abs(1-e.wildlifeCoverLocked(forest)) > 1e-9 {
		t.Fatal("woodland did not recover after abandonment")
	}
	a := e.newAnimalLocked(kindForAnimal("wildcat"), forest.X, forest.Y, forest.IslandID)
	a.AgeDays = kindForAnimal("wildcat").maxAge - 1
	e.animals = []*Animal{a}
	e.stepWildlifeLocked()
	e.closeWildlifeYearLocked()
	e.year++
	snapshot, err := e.ExportSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	reloaded := NewEngine(113)
	if err := reloaded.ImportSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	report := reloaded.WildlifeReport("wildcat", forest.IslandID)
	if len(reloaded.animals) != 0 || len(reloaded.insectPatches) != len(e.insectPatches) ||
		len(report.History) != 1 || len(report.History[0].Populations) != 1 || report.History[0].Populations[0].OldAge != 1 {
		t.Fatalf("snapshot lost ecological state or death history: %+v", report.History)
	}
}

func TestInsectPatchesFeedWildlifeAndAffectHarvest(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	x, y := e.spawnX, e.spawnY
	patch := e.insectPatchAtLocked(x, y)
	if patch == nil {
		t.Fatal("no insect habitat near the settlement")
	}
	patch.Pollinators, patch.Pests = 6, 7
	plot := e.createBuildingLocked("farm", 1, x, y, c.IslandID)
	c.X, c.Y, c.Food = float64(x), float64(y), 70
	if !e.executeFarmPlotLocked(c, "Summer", 1, 1, make(map[int]int)) ||
		plot.PollinationGain <= 0 || plot.InsectCropLoss <= 0 || plot.FoodReserve <= 0 {
		t.Fatal("the harvest did not account for both pollinators and pests")
	}
	pests := patch.Pests
	e.eatInsectsLocked(x, y, 1)
	if patch.Pests >= pests || patch.Pollinators != 6 {
		t.Fatal("wildlife forage did not consume the shared insect population")
	}
}

func TestUnusedFarmRecoversAsHabitatAndCanBeWorkedAgain(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	x, y := e.spawnX, e.spawnY
	plot := e.createBuildingLocked("farm", 1, x, y, c.IslandID)
	plot.FoodReserve = 10
	e.tick = 2 * DaysPerYear
	e.stepInsectsLocked("Spring")
	if !plot.Fallow {
		t.Fatal("the farm should become fallow after a year without work")
	}
	_, _, forage := e.grassAtLocked(x, y)
	if forage == 0 {
		t.Fatal("native plants did not return to the fallow tile")
	}
	c.X, c.Y, c.Food = float64(x), float64(y), 70
	if !e.executeFarmPlotLocked(c, "Spring", 1, 1, make(map[int]int)) || plot.Fallow || plot.LastFarmWork != e.tick {
		t.Fatal("working the field did not resume cultivation")
	}
}

func TestWildlifeFollowsAMateBetweenBreedingChecks(t *testing.T) {
	e := NewEngine(42)
	kind := kindForAnimal("wolf")
	startX, startY, endX, endY := -1, -1, -1, -1
	for _, tile := range e.world.Tiles {
		end := e.world.At(tile.X+4, tile.Y)
		if tile.IslandID != 1 || end == nil || end.IslandID != tile.IslandID {
			continue
		}
		if e.world.IsWalkable(tile.X, tile.Y) && e.world.IsWalkable(end.X, end.Y) &&
			e.world.IsWalkable(tile.X+1, tile.Y) && e.world.IsWalkable(tile.X+2, tile.Y) {
			startX, startY, endX, endY = tile.X, tile.Y, end.X, end.Y
			break
		}
	}
	if startX < 0 {
		t.Fatal("no unobstructed courtship route")
	}
	female := e.newAnimalLocked(kind, startX, startY, 1)
	male := e.newAnimalLocked(kind, endX, endY, 1)
	female.Sex, male.Sex = "female", "male"
	female.AgeDays, male.AgeDays = kind.maturity, kind.maturity
	female.Brain.Satiety, male.Brain.Satiety = 92, 92
	e.findAnimalMateLocked(female, wildlifeGrid([]*Animal{female, male}), nil)
	if female.Brain.Courtship == nil || female.X != startX+1 {
		t.Fatal("the first breeding check did not start courtship")
	}
	e.tick++
	e.stepAnimalLocked(female, nil, wildlifeSettlements{})
	if female.X != startX+2 || female.Brain.Behavior != "Seeking a mate" {
		t.Fatal("courtship did not continue on an ordinary day")
	}
}
