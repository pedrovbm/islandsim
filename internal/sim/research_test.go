package sim

import (
	"math/rand"
	"testing"
)

func TestRoutineWorkCannotUnlockTech(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	e.dailyResearchFactor = 1
	for range 1000 {
		e.recordResearchEvidenceLocked(c, "forage", 10)
		e.stepTechResearchLocked()
	}
	if len(e.techUnlocked) != 0 || len(e.techProgress) != 0 || e.researchEvidence[c.IslandID]["forage"] == 0 {
		t.Fatal("routine work should provide observations without inventing anything")
	}

	c.ResearchTopic = "fire_craft"
	c.ResearchReviewDay = e.tick + 1
	tech := techByID[c.ResearchTopic]
	e.techProgress[tech.ID] = tech.Cost - 0.00001
	e.executeStudyLocked(c, 1)
	if !e.hasTechLocked(tech.ID) || e.techUnlocked[tech.ID].Discoverer != c.FullName() {
		t.Fatal("the citizen's deliberate study should complete and credit the discovery")
	}
}

func TestStudyIsAnOptionalActivity(t *testing.T) {
	c := Citizen{
		AgeDays: 24 * DaysPerYear, Profession: ProfIdle, Education: 30,
		Energy: 100, Food: 95, FoodStock: 16, Leisure: 95, SpouseID: 99,
		Traits: Traits{Curiosity: 0.98, Social: 0.15},
	}
	choose := func() Action {
		return c.DecideAction(rand.New(rand.NewSource(4)), "Spring", 1, false, false, false, false, false, SocietyContext{}, nil)
	}
	if act := choose(); act != ActStudy {
		t.Fatalf("a curious resident without a scholar job chose %v", act)
	}
	c.Traits.Curiosity, c.Traits.Social = 0.12, 0.85
	if act := choose(); act == ActStudy {
		t.Fatal("a resident with other interests was forced to study")
	}
}

func TestPopulationUncappedByDefaultWithOptionalOverride(t *testing.T) {
	e := NewEngine(42)
	e.citizens = make([]*Citizen, 100000)
	if e.birthLimitReachedLocked(20) {
		t.Fatal("default limit blocked a birth")
	}
	e.SetPopulationLimit(100001)
	if e.birthLimitReachedLocked(0) || !e.birthLimitReachedLocked(1) {
		t.Fatal("explicit cap should account for queued births and accept limits above 1200")
	}
	e.SetPopulationLimit(0)
	if e.birthLimitReachedLocked(20) {
		t.Fatal("zero should remove the configured limit")
	}
}

func TestActiveStudyPreservesOralWork(t *testing.T) {
	e := NewEngine(42)
	e.tick = 60
	e.techProgress["fire_craft"] = 10
	e.techProgress["stone_tools"] = 10
	e.lastStudyTick["stone_tools"] = 59
	e.stepTechResearchLocked()
	if active, dormant := e.techProgress["stone_tools"], e.techProgress["fire_craft"]; active <= dormant || active >= 10 {
		t.Fatalf("oral decay should be weaker for an active project: active=%v dormant=%v", active, dormant)
	}
}
