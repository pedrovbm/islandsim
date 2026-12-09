package sim

import (
	"strings"
	"testing"
)

func TestWildlifeDoesNotRespawnAndNeedsTwoSexes(t *testing.T) {
	e := NewEngine(42)
	if len(e.animals) == 0 {
		t.Fatal("expected founders")
	}
	founder := e.animals[0]
	founder.Sex = "female"
	e.animals = []*Animal{founder}
	firstID := e.nextAnimalID
	for range 90 {
		e.tick++
		e.stepWildlifeLocked()
	}
	if e.nextAnimalID != firstID {
		t.Fatal("an isolated female produced a new animal")
	}
	e.animals = nil
	for range 90 {
		e.tick++
		e.stepWildlifeLocked()
	}
	if len(e.animals) != 0 {
		t.Fatal("an extinct population respawned")
	}
}

func TestWolfDomesticationNeedsDescendants(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	x, y := e.spawnX, e.spawnY
	wolf := e.newAnimalLocked(kindForAnimal("wolf"), x, y, 1)
	deer := e.newAnimalLocked(kindForAnimal("deer"), x, y, 1)
	c.MeatStock = 10
	for range 5 {
		e.offerAnimalFoodLocked(c, deer)
		e.offerAnimalFoodLocked(c, wolf)
	}
	if deer.OwnerID != 0 || wolf.OwnerID != c.ID || wolf.Species != "wolf" || wolf.DomesticGeneration != 1 {
		t.Fatal("taming must respect species traits and must not turn an adult wolf into a dog")
	}

	mate := e.newAnimalLocked(kindForAnimal("wolf"), x, y, 1)
	wolf.Sex, mate.Sex = "female", "male"
	wolf.AgeDays, mate.AgeDays = 800, 800
	wolf.Brain.Satiety, mate.Brain.Satiety = 95, 95
	if breedsTogether(wolf, mate) {
		t.Fatal("the tame and wild canine populations should stay separate")
	}
	mate.DomesticGeneration = 1
	e.animals = []*Animal{wolf, mate}
	for range 30 {
		e.tick++
		e.findAnimalMateLocked(wolf, wildlifeGrid(e.animals), nil)
		if wolf.Pregnancy != nil {
			break
		}
	}
	if wolf.Pregnancy == nil || wolf.Pregnancy.FatherID != mate.ID {
		t.Fatal("a compatible adult pair failed to conceive")
	}
	pup := e.deliverAnimalLocked(wolf)
	if pup.Species != "wolf" || pup.DomesticGeneration != 2 || pup.MotherID != wolf.ID || pup.FatherID != mate.ID {
		t.Fatal("second-generation domestic ancestry was incorrect")
	}
	pup.Pregnancy = &AnimalPregnancy{Generation: 4, DomesticGeneration: dogGenerations, FatherID: mate.ID}
	dog := e.deliverAnimalLocked(pup)
	if dog.Species != "dog" || dog.DomesticGeneration != dogGenerations || mate.Species != "wolf" {
		t.Fatal("only a later-generation descendant should become a dog")
	}
}

func TestWildlifeDietConsumesResources(t *testing.T) {
	e := NewEngine(42)
	for _, found := range e.animals {
		x, y := found.X, found.Y
		_, _, grass := e.grassAtLocked(x, y)
		if grass < 0.85 {
			continue
		}
		goat := e.newAnimalLocked(kindForAnimal("goat"), x, y, found.IslandID)
		goat.Brain.Satiety = 40
		wolf := e.newAnimalLocked(kindForAnimal("wolf"), x, y, found.IslandID)
		wolf.Brain.Satiety = 40
		smallGame, capacity, _ := e.animalFoodAtLocked(x, y, "small game")
		e.wildGrass[smallGame] = grassUse{Missing: capacity, At: e.tick}
		e.animals = []*Animal{wolf}
		e.stepWildlifeLocked()
		if wolf.Brain.Satiety >= 40 {
			t.Fatal("a wolf without available prey gained nutrition from grass")
		}
		e.animals = []*Animal{goat}
		e.stepWildlifeLocked()
		_, _, remaining := e.grassAtLocked(x, y)
		if goat.Brain.Satiety <= 40 || remaining >= grass || goat.Brain.Behavior != "Grazing" {
			t.Fatal("grazing should consume grass and feed a herbivore")
		}
		return
	}
	t.Fatal("no grass at the test seed's habitats")
}

func TestResearchSummaryOnlyReportsMeasuredDecay(t *testing.T) {
	e := NewEngine(42)
	if strings.Contains(e.techBottleneckLocked(), "faded") {
		t.Fatal("a fresh world has no unfinished discoveries to lose")
	}
	e.techProgress["fire_craft"] = 8
	e.stepTechResearchLocked()
	if !strings.Contains(e.techBottleneckLocked(), "faded") {
		t.Fatal("actual oral knowledge loss was missing from the summary")
	}
}

func TestLegacySaveUpgradeDoesNotAddAnimals(t *testing.T) {
	e := NewEngine(42)
	e.animals = []*Animal{{ID: 7, Species: "goat", X: e.spawnX, Y: e.spawnY, IslandID: 1}}
	snapshot, err := e.ExportSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	e = NewEngine(113)
	if err := e.ImportSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	if len(e.animals) != 1 || e.animals[0].Brain.Random == 0 || e.animals[0].Sex == "" {
		t.Fatal("legacy migration should initialize existing animals without seeding new ones")
	}
}

func TestNewWildlifeUsesItsOwnHabitatAndFood(t *testing.T) {
	e := NewEngine(42)
	for _, species := range []string{"rabbit", "fox", "pheasant", "hawk", "lizard", "tortoise", "herring", "cod"} {
		var female, male *Animal
		for _, a := range e.animals {
			if a.Species != species {
				continue
			}
			if e.world.IsWater(a.X, a.Y) != (kindForAnimal(a.Species).class == "fish") {
				t.Fatalf("%s was founded in the wrong habitat", species)
			}
			if a.Sex == "female" {
				female = a
			} else if a.Sex == "male" {
				male = a
			}
		}
		if female == nil || male == nil {
			t.Fatalf("missing founder pair for %s", species)
		}
		if species == "herring" || species == "lizard" {
			kind := kindForAnimal(species)
			_, _, available := e.animalFoodAtLocked(female.X, female.Y, kind.diet)
			female.Brain.Satiety = 40
			if !e.seekAnimalFoodLocked(female, kind, nil) {
				t.Fatalf("%s could not feed in its initial habitat", species)
			}
			_, _, remaining := e.animalFoodAtLocked(female.X, female.Y, kind.diet)
			if remaining >= available || female.Brain.Satiety <= 40 {
				t.Fatalf("%s did not consume its food resource", species)
			}
		}
	}
	if !animalCanPreyOn(&Animal{Species: "cod"}, &Animal{Species: "herring"}) ||
		animalCanPreyOn(&Animal{Species: "cod"}, &Animal{Species: "rabbit"}) {
		t.Fatal("fish should only eat aquatic prey")
	}
	grid := wildlifeGrid(e.animals)
	for range 90 {
		e.tick++
		grid = e.stepWildlifeLocked()
	}
	for cell, animals := range grid {
		for _, a := range animals {
			if kindForAnimal(a.Species).class == "fish" && !e.world.IsWater(a.X, a.Y) {
				t.Fatalf("fish left the water at %+v", cell)
			}
		}
	}
}
