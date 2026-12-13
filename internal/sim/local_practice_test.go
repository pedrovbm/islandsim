package sim

import (
	"slices"
	"testing"
)

func TestStudyRequiresDirectPrerequisitesAndPreviousEraLocally(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	medicine := techByID["medicine"]

	e.techUnlocked["scholarship"] = TechRecord{IslandID: c.IslandID}
	c.ResearchTopic, c.ResearchReviewDay = medicine.ID, e.tick+20
	if topic, _ := e.selectResearchTopicLocked(c); topic.ID == medicine.ID {
		t.Fatal("a cached research topic bypassed the previous-era requirement")
	}
	for _, status := range e.techStatusesLocked() {
		if status.ID == medicine.ID && (status.Available || !slices.Contains(status.EraBlockedOn, c.IslandID) || status.RequiredEra != "Medieval") {
			t.Fatalf("analytics missed the era blocker: %+v", status)
		}
	}
	for _, id := range technologiesByEra[EraMedieval] {
		e.techUnlocked[id] = TechRecord{IslandID: 2}
	}
	if e.canStudyTechLocked(c.IslandID, medicine) || !e.canStudyTechLocked(2, medicine) {
		t.Fatal("Medieval discoveries should only qualify the island that knows them")
	}
	for _, id := range technologiesByEra[EraMedieval] {
		e.learnPracticeLocked(c.IslandID, id, techByID[id].Name, "test exchange")
	}
	if !e.canStudyTechLocked(c.IslandID, medicine) {
		t.Fatal("Medicine should be open once both conditions are met")
	}

	// A technology in the required era can also need an older discovery in
	// another branch. That direct prerequisite still applies.
	civicLaw := techByID["civic_law"]
	delete(e.techUnlocked, civicLaw.ID)
	for _, id := range technologiesByEra[EraAgrarian] {
		e.techUnlocked[id] = TechRecord{IslandID: 2}
	}
	if e.canStudyTechLocked(c.IslandID, civicLaw) {
		t.Fatal("a completed era on a different island satisfied the local requirement")
	}
}

func TestTimberFramingRenovatesWithoutReplacingHome(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	c.X, c.Y = float64(e.spawnX), float64(e.spawnY)
	home := e.createBuildingLocked("hut", 1, e.spawnX, e.spawnY, c.IslandID)
	e.assignHomeLocked(c, home)
	e.techUnlocked["stone_tools"] = TechRecord{IslandID: c.IslandID}
	e.recordResearchEvidenceLocked(c, "build", 1.2)
	if home.Architecture != "" || !e.renovationAvailableLocked(home) || e.knowsPracticeLocked(2, timberFraming) {
		t.Fatal("local practice should make a renovation available while the existing building stays in place")
	}
	c.BuildProject, c.WoodStock = ProjectRenovate, 6
	e.executeBuildLocked(c, home.X, home.Y, 1)
	if home.Architecture != "framed" || c.HomeID != home.ID || len(home.Occupants) != 1 || home.Level != 1 || c.WoodStock != 0 {
		t.Fatal("a real renovation must use timber and keep the original home and its residents")
	}
	e.learnPracticeLocked(2, timberFraming, "Timber Framing", "test contact")
	data, err := e.ExportSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := e.ImportSnapshot(data); err != nil {
		t.Fatal(err)
	}
	if !e.knowsPracticeLocked(2, timberFraming) || e.buildingByID[home.ID].Architecture != "framed" || !slices.Contains(e.buildingByID[home.ID].Occupants, c.ID) {
		t.Fatal("the save lost the learned technique, renovated home, or resident")
	}
}
