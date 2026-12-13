package sim

import (
	"testing"

	"islandsim/internal/world"
)

func TestWildlifeStreamsOnlyNearLivingCitizens(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	e.citizens = []*Citizen{c}
	c.X, c.Y = 30, 30
	near := e.newAnimalLocked(kindForAnimal("fox"), 35, 32, 1)
	far := e.newAnimalLocked(kindForAnimal("hawk"), 65, 65, 1)
	e.world.At(near.X, near.Y).Discovered = true
	e.world.At(far.X, far.Y).Discovered = true
	e.animals = []*Animal{near, far}
	e.insectPatches = nil

	visible := e.visibleWildlifeLocked()
	if len(visible) != 1 || visible[0].ID != near.ID {
		t.Fatalf("expected only the nearby animal to stream, got %+v", visible)
	}
	total := 0
	for _, count := range e.wildlifeCountsLocked() {
		total += count.Wild
	}
	if total != 2 {
		t.Fatalf("census should include wildlife beyond render range, got %d", total)
	}
	c.X, c.Y = 65, 65
	if visible := e.visibleWildlifeLocked(); len(visible) != 1 || visible[0].ID != far.ID {
		t.Fatal("stream did not update when the citizen moved")
	}
	c.Health = 0
	if len(e.visibleWildlifeLocked()) != 0 {
		t.Fatal("dead citizens should not keep rendering animals")
	}
}

func TestCropFenceStopsGrazingAndDamageUsesBuildingCleanup(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	x, y := e.spawnX, e.spawnY
	plot := e.createBuildingLocked("farm", 1, x, y, c.IslandID)
	plot.FoodReserve = 60
	deer := e.newAnimalLocked(kindForAnimal("deer"), x, y, c.IslandID)
	deer.Brain.Satiety = 30
	if !e.seekCropsLocked(deer, e.wildlifeSettlementsLocked()) || plot.FoodReserve >= 60 || plot.CropLoss == 0 {
		t.Fatal("deer did not eat exposed crops")
	}

	plot.CropLoss = 8
	c.X, c.Y, c.WoodStock = float64(x), float64(y), 50
	c.BuildProject = ProjectWildlifeProtection
	e.executeWildlifeProtectionLocked(c, x, y, 1)
	if plot.CropFence != 100 || c.WoodStock >= 50 || c.BuildProject != ProjectNone {
		t.Fatal("the NPC did not complete the crop fence")
	}
	deer.Brain.Satiety = 30
	reserve := plot.FoodReserve
	if !e.seekCropsLocked(deer, e.wildlifeSettlementsLocked()) || plot.FoodReserve != reserve {
		t.Fatal("an intact fence did not protect crops")
	}

	plot.AnimalDamage = 96
	e.damageFromWildlifeLocked(deer, plot, 5)
	if e.buildingByID[plot.ID] != nil || e.buildingByTile[y*e.world.Width+x] != nil ||
		e.wildlifeIncidents[plot.IslandID].Structures != 1 {
		t.Fatal("destroyed plot was not removed from the normal building indexes")
	}
}

func TestWolfAttackCreatesFenceDemandAndAvoidsShelteredCitizens(t *testing.T) {
	e := NewEngine(42)
	e.tick = 15
	c := e.citizens[0]
	e.citizens = []*Citizen{c}
	x, y := e.spawnX, e.spawnY
	c.X, c.Y = float64(x), float64(y)
	c.Indoors = true
	e.createBuildingLocked("hut", 1, x, y, c.IslandID)
	wolf := e.newAnimalLocked(kindForAnimal("wolf"), x, y, c.IslandID)
	wolf.AgeDays, wolf.Brain.Satiety = 800, 15
	if e.seekHumanPreyLocked(wolf, e.wildlifeSettlementsLocked()) {
		t.Fatal("wildlife should not target an indoor resident")
	}
	c.Indoors = false
	if !e.seekHumanPreyLocked(wolf, e.wildlifeSettlementsLocked()) || c.Health >= 92 {
		t.Fatal("hungry wild wolf did not attack the exposed resident")
	}
	if e.wildlifeIncidents[c.IslandID].Attacks != 1 || e.computeIslandDemandsLocked()[c.IslandID].FortificationNeed != 1 {
		t.Fatal("the attack did not create an optional fence project")
	}
	if e.seekHumanPreyLocked(wolf, e.wildlifeSettlementsLocked()) {
		t.Fatal("the injured resident was attacked again during the wolf's retreat")
	}
}

func TestSettlementFenceBlocksWildGroundAnimals(t *testing.T) {
	e := NewEngine(42)
	x, y := e.spawnX, e.spawnY
	a := e.newAnimalLocked(kindForAnimal("wolf"), x, y, 1)
	nx := x + 1
	if !e.world.IsWalkable(nx, y) {
		t.Fatal("test requires walkable ground on both sides of the fence")
	}
	barrier := &Building{Kind: "fortification", Level: 1, IslandID: 1,
		Fortification: &Fortification{Condition: 100, Edges: true, Segments: []BoundarySegment{{X: x, Y: y}}}}
	e.buildings = append(e.buildings, barrier)
	for _, rx := range []int{x, nx} {
		e.roadByTile[y*e.world.Width+rx] = &Road{X: rx, Y: y, IslandID: 1}
	}
	e.moveAnimalWithBarriersLocked(a, nx, y, e.wildlifeSettlementsLocked().barriers)
	if a.X != x {
		t.Fatal("the wolf crossed an intact gate along the road")
	}
	tile := e.world.At(nx, y+1)
	tile.Biome, tile.IslandID = world.BiomePlains, 1
	e.moveAnimalWithBarriersLocked(a, nx, y+1, e.wildlifeSettlementsLocked().barriers)
	if a.X == nx {
		t.Fatal("the wolf crossed a fence post diagonally")
	}
	a.X, a.Y = x, y
	a.AgeDays, a.Brain.Satiety = 800, 15
	c := e.citizens[0]
	c.X, c.Y = float64(nx), float64(y)
	e.citizens = []*Citizen{c}
	if e.seekHumanPreyLocked(a, e.wildlifeSettlementsLocked()) {
		t.Fatal("the wolf attacked a citizen through the gate")
	}
	e.tick = 100
	for range 30 {
		boar := e.newAnimalLocked(kindForAnimal("boar"), x, y, 1)
		boar.AgeDays, boar.Brain.Satiety = 500, 25
		e.moveAnimalWithBarriersLocked(boar, nx, y, e.wildlifeSettlementsLocked().barriers)
		if boar.X != x {
			t.Fatal("a boar crossed the timber gate")
		}
	}
	if barrier.Fortification.Condition != 98 {
		t.Fatal("the same day's boar collisions caused repeated structural damage")
	}
	barrier.Fortification.Condition = 0
	e.moveAnimalWithBarriersLocked(a, nx, y, e.wildlifeSettlementsLocked().barriers)
	if a.X != nx {
		t.Fatal("a destroyed fence kept blocking wildlife")
	}
}
