package sim

import (
	"testing"

	"islandsim/internal/world"
)

func TestHouseholdCanPenLivestockAndKeepWildGrazersOutside(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	x, y := e.spawnX, e.spawnY
	for yy := y - 13; yy <= y+13; yy++ {
		for xx := x - 13; xx <= x+13; xx++ {
			if tile := e.world.At(xx, yy); tile != nil {
				tile.Biome, tile.IslandID, tile.Discovered = world.BiomePlains, c.IslandID, true
			}
		}
	}
	home := e.createBuildingLocked("hut", 1, x, y, c.IslandID)
	e.assignHomeLocked(c, home)
	goat := e.newAnimalLocked(kindForAnimal("goat"), x, y, c.IslandID)
	e.assignWildlifeOwnerLocked(goat, c.ID)
	goat.DomesticGeneration = 1
	c.FoodStock, c.WoodStock = 16, 24
	if e.livestockScoreLocked(c) != 0 {
		t.Fatal("the citizen should need to learn framing before choosing to build a pen")
	}
	e.learnPracticeLocked(c.IslandID, timberFraming, "Timber Framing", "test construction")
	px, py, ok := e.selectPenSiteLocked(home)
	if !ok {
		t.Fatal("fixture did not provide space for a pen")
	}
	c.X, c.Y = float64(px), float64(py)
	e.tendLivestockLocked(c, home)
	pen := e.livePenLocked(c)
	if pen == nil || goat.PenID != pen.ID || c.WoodStock != 12 || pen.Pen.Fodder <= 0 || c.FoodStock >= 16 {
		t.Fatal("building the pen and feeding the herd should use real materials and supplies")
	}
	walls := e.wildlifeBarriersLocked()
	wild := e.newAnimalLocked(kindForAnimal("aurochs"), pen.X+2, pen.Y, c.IslandID)
	e.moveAnimalWithBarriersLocked(wild, pen.X+1, pen.Y, walls)
	if insidePen(pen, wild.X, wild.Y) {
		t.Fatal("a wild animal crossed the pen fence")
	}
	goat.X, goat.Y, goat.Sex = pen.X+1, pen.Y, "female"
	e.moveAnimalWithBarriersLocked(goat, pen.X+2, pen.Y, walls)
	if !insidePen(pen, goat.X, goat.Y) {
		t.Fatal("livestock escaped its intact pen")
	}
	goat.MilkUntil = e.tick + 10
	goat.Brain.Satiety = 72
	e.tendLivestockLocked(c, home)
	if pen.Pen.Milk != 1 || home.Household.Food != 1 {
		t.Fatal("milk collected from a lactating animal must enter the household pantry")
	}
}

func TestAurochsBecomeCattleThroughManagedGenerations(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	mother := e.newAnimalLocked(kindForAnimal("aurochs"), e.spawnX, e.spawnY, c.IslandID)
	mother.Sex, mother.OwnerID, mother.DomesticGeneration = "female", c.ID, cattleGenerations-1
	wild := e.newAnimalLocked(kindForAnimal("aurochs"), e.spawnX, e.spawnY, c.IslandID)
	if breedsTogether(mother, wild) {
		t.Fatal("a wild mate should not advance a managed lineage")
	}
	mother.Pregnancy = &AnimalPregnancy{Generation: cattleGenerations, DomesticGeneration: cattleGenerations}
	calf := e.deliverAnimalLocked(mother)
	if calf.Species != "cattle" || calf.OwnerID != c.ID || mother.MilkUntil <= e.tick || wild.Species != "aurochs" {
		t.Fatal("the managed lineage, wild population, or lactation was not preserved")
	}
}
