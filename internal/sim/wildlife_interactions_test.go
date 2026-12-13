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

func TestSettlementEnclosureClearsWildlifeAndProtectsTameAnimals(t *testing.T) {
	e := NewEngine(42)
	x, y := e.spawnX, e.spawnY
	for dy := -6; dy <= 6; dy++ {
		for dx := -6; dx <= 6; dx++ {
			tile := e.world.At(x+dx, y+dy)
			tile.Biome, tile.IslandID = world.BiomePlains, 1
		}
	}
	wall := e.createBuildingLocked("fortification", 1, x, y, 1)
	wall.Fortification = &Fortification{Condition: 100, Edges: true, Segments: e.perimeterEdgesLocked(x, y, 3)}
	c := e.citizens[0]
	tame := e.newAnimalLocked(kindForAnimal("chicken"), x-3, y, 1)
	tame.OwnerID = c.ID
	rabbit := e.newAnimalLocked(kindForAnimal("rabbit"), x, y+1, 1)
	bird := e.newAnimalLocked(kindForAnimal("junglefowl"), x-4, y, 1)
	fox := e.newAnimalLocked(kindForAnimal("fox"), x-4, y, 1)
	e.animals = []*Animal{tame, rabbit, bird, fox}
	walls := e.wildlifeBarriersLocked()
	e.clearFencedWildlifeLocked(walls)
	if walls.at(rabbit.X, rabbit.Y) != nil || rabbit.Brain.Health <= 0 ||
		walls.at(tame.X, tame.Y) == nil || tame.OwnerID != c.ID {
		t.Fatal("clearing a new fence should drive wild animals outside and keep tame animals inside")
	}
	e.moveAnimalWithBarriersLocked(bird, x-3, y, walls)
	if bird.X != x-4 {
		t.Fatal("a wild junglefowl crossed the fence")
	}
	if e.seekPreyLocked(fox, wildlifeGrid([]*Animal{tame, fox}), walls) {
		t.Fatal("the fox targeted a tame animal through the fence")
	}
	wall.Fortification.Condition = 0
	if !e.seekPreyLocked(fox, wildlifeGrid([]*Animal{tame, fox}), walls) {
		t.Fatal("an unprotected tame animal should be available as prey")
	}
	wall.Fortification.Condition = 100
	rabbit.X, rabbit.Y = x, y+1
	snapshot, err := e.ExportSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored := NewEngine(7)
	if err := restored.ImportSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	restoredWalls := restored.wildlifeBarriersLocked()
	for _, animal := range restored.animals {
		if animal.OwnerID == 0 && restoredWalls.at(animal.X, animal.Y) != nil {
			t.Fatal("restore left wild animals inside an active fence")
		}
	}
}

func TestMigratingBirdFliesAroundSettlementFence(t *testing.T) {
	e := NewEngine(42)
	x, y := e.spawnX, e.spawnY
	wall := e.createBuildingLocked("fortification", 1, x, y, 1)
	wall.Fortification = &Fortification{Condition: 100, Edges: true, Segments: e.perimeterEdgesLocked(x, y, 3)}
	bird := e.newAnimalLocked(kindForAnimal("hawk"), x-6, y, 1)
	bird.Brain.Dispersal = &AnimalDispersal{X: x + 6, Y: y, OriginIsland: 1}
	walls := e.wildlifeBarriersLocked()
	for range 30 {
		if bird.Brain.Dispersal == nil {
			break
		}
		e.stepAnimalDispersalLocked(bird, kindForAnimal(bird.Species), nil, walls)
		if walls.at(bird.X, bird.Y) != nil {
			t.Fatal("the migrating bird entered the enclosure")
		}
	}
	if bird.Brain.Dispersal != nil || bird.X != x+6 || bird.Y != y {
		t.Fatal("the migrating bird failed to reach its destination around the fence")
	}
}
