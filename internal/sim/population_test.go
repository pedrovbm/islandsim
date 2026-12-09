package sim

import "testing"

func TestPopulationBeyondThreeHundredUsesFamilyConditions(t *testing.T) {
	e := NewEngine(42)
	for range 10 {
		e.spawnFoundersLocked()
	}
	var mother, father = e.citizens[1], e.citizens[0]
	mother.SpouseID, father.SpouseID = father.ID, mother.ID
	mother.Food, father.Food = 100, 100
	mother.HomeID = e.createBuildingLocked("hut", 1, e.spawnX, e.spawnY, 1).ID
	mother.ChildrenIDs = []int{10001, 10002, 10003, 10004, 10005}
	if len(e.citizens) <= 300 || e.birthLimitReachedLocked(0) {
		t.Fatal("unexpected population limit")
	}
	for range 12000 {
		if e.tryReproduceLocked(mother, 0) != nil {
			return
		}
	}
	t.Fatal("a healthy family with no dependents could not have a child beyond 300 residents")
}
