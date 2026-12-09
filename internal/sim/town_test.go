package sim

import (
	"math"
	"strconv"
	"testing"
	"time"
)

func TestHousingReusesVacancy(t *testing.T) {
	e := NewEngine(42)
	home := e.createBuildingLocked("arcology", 1, e.spawnX, e.spawnY, 1)
	if e.needsNewHomeLocked(1) {
		t.Fatal("existing beds can house all founders")
	}
	builder := e.citizens[0]
	builder.BuildProject = ProjectHouse
	builder.WoodStock = HutWoodCost
	e.executeBuildLocked(builder, e.spawnX, e.spawnY, 1)
	if len(e.buildings) != 1 || builder.WoodStock != HutWoodCost || builder.BuildProject != ProjectNone {
		t.Fatal("pending construction was not cancelled when housing was available")
	}
	e.assignHomelessCitizensLocked()
	if len(home.Occupants) != FounderCount {
		t.Fatalf("occupancy = %d, want %d", len(home.Occupants), FounderCount)
	}
}

func TestMarketConservesInventoryAndCoins(t *testing.T) {
	e := NewEngine(42)
	e.techUnlocked["currency"] = TechRecord{}
	buyer := &Citizen{Wealth: 10}
	seller := &Citizen{Wealth: 10, FoodStock: 10}
	market := &Building{}
	if !e.transferProductLocked(market, seller, buyer, products[0]) {
		t.Fatal("did not trade an in-stock good")
	}
	if buyer.FoodStock != 1 || seller.FoodStock != 9 || math.Abs(buyer.Wealth+seller.Wealth-20) > 1e-9 || market.Trades != 1 {
		t.Fatalf("invalid transfer: seller %.2f coins %.2f food, buyer %.2f coins %.2f food", seller.Wealth, seller.FoodStock, buyer.Wealth, buyer.FoodStock)
	}
	buyer.Wealth = 0
	if e.transferProductLocked(market, seller, buyer, products[0]) || market.Trades != 1 || seller.FoodStock != 9 {
		t.Fatal("an unfunded trade changed the ledger")
	}
}

func TestTownServicesAndWildlifeSurviveSnapshot(t *testing.T) {
	e := NewEngine(42)
	yard := e.createBuildingLocked("waste_yard", 1, e.spawnX, e.spawnY, 1)
	graveyard := e.createBuildingLocked("graveyard", 1, e.spawnX+1, e.spawnY, 1)
	e.pendingBurials[1], e.wasteByIsland[1] = 2, 10
	e.stepServicesLocked(map[int]IslandDemand{1: {Population: 10}})
	if yard.WasteProcessed != 11.2 || graveyard.Burials != 2 || e.pendingBurials[1] != 0 {
		t.Fatal("town services did not dispose of the expected backlog")
	}
	if len(e.animals) == 0 {
		t.Fatal("seeded world has no animals")
	}
	e.animals[0].OwnerID = e.citizens[0].ID
	payload, err := e.ExportSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored := NewEngine(1)
	if err := restored.ImportSnapshot(payload); err != nil {
		t.Fatal(err)
	}
	if restored.buildingByID[yard.ID].WasteProcessed != yard.WasteProcessed || restored.buildingByID[graveyard.ID].Burials != 2 ||
		len(restored.animals) != len(e.animals) || restored.animals[0].OwnerID != e.animals[0].OwnerID {
		t.Fatal("restored services or wildlife differ")
	}
}

func TestSchoolDetailDistinguishesAssignmentAndPresence(t *testing.T) {
	e := NewEngine(42)
	school := e.createBuildingLocked("school", 1, e.spawnX, e.spawnY, 1)
	teacher, student := e.citizens[0], e.citizens[1]
	teacher.Profession, teacher.Action = ProfTeacher, ActTeach
	student.Profession, student.AgeDays = ProfChild, 8*DaysPerYear
	e.enterBuildingLocked(teacher, school, "Teaching")
	detail, ok := e.BuildingDetail(school.ID)
	if !ok {
		t.Fatal("school is missing")
	}
	rows := make(map[string]string)
	for _, row := range detail.Details {
		rows[row.Label] = row.Value
	}
	for label, count := range map[string]int{"Students assigned": 1, "Teachers assigned": 1, "Students in class": 0, "Teachers present": 1} {
		if rows[label] != strconv.Itoa(count) {
			t.Fatalf("%s = %q, want %d", label, rows[label], count)
		}
	}
}

func TestCatchUpAdvancesVehicleTrips(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	x, y := e.spawnX, e.spawnY
	c.X, c.Y, c.VehicleID = float64(x), float64(y), 1
	e.vehicles = []*Vehicle{{
		ID: 1, DriverID: c.ID, Kind: VehicleCart,
		X: float64(x), Y: float64(y), Speed: 2,
		Path: [][2]int{{x, y}, {x + 1, y}}, PathIdx: 1,
		DestX: float64(x + 1), DestY: float64(y),
	}}
	days, _ := e.CatchUp(time.Second)
	if days == 0 || c.VehicleID != 0 || len(e.vehicles) != 0 {
		t.Fatalf("catch-up left a trip pending after %d days", days)
	}
}
