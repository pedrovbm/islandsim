package sim

import "testing"

func TestThreatenedSettlementCanDevelopFortifications(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	island := c.IslandID
	e.createBuildingLocked("hut", 1, e.spawnX, e.spawnY, island)
	if e.computeIslandDemandsLocked()[island].FortificationNeed != 0 {
		t.Fatal("a peaceful settlement demanded defenses")
	}
	e.islandPolity[island] = 1
	e.relations = append(e.relations, &DiplomaticRelation{PolityA: 1, PolityB: 2, State: RelRivalry})
	if e.computeIslandDemandsLocked()[island].FortificationNeed != 1 || e.fortificationLocked(island) != nil {
		t.Fatal("a rivalry should offer a project without automatically building a fence")
	}
	cx, cy := e.islandAnchorLocked(island, e.spawnX, e.spawnY)
	x, y, ok := e.findBuildSiteLocked(cx, cy, island, "fortification")
	if !ok {
		t.Fatal("seed has no site for a fortification")
	}
	c.X, c.Y = float64(x), float64(y)

	build := func(level int) {
		t.Helper()
		c.BuildProject = ProjectFortification
		c.WoodStock, c.StoneStock = 100, 100
		e.executeBuildLocked(c, x, y, 1)
		b := e.fortificationLocked(island)
		if b == nil || b.Level != level || b.Fortification.Condition != 100 || len(b.Fortification.Segments) == 0 {
			t.Fatalf("expected an intact level %d defense, got %+v", level, b)
		}
		for _, s := range b.Fortification.Segments {
			i := s.Y*e.world.Width + s.X
			if e.roadByTile[i] != nil || e.buildingByTile[i] != nil {
				t.Fatal("perimeter crosses an occupied site or a street")
			}
		}
	}
	build(1)
	fence := e.fortificationLocked(island)
	initialProtection := e.settlementProtectionLocked(fence)
	e.techUnlocked["masonry"] = TechRecord{}
	build(2)
	e.techUnlocked["engineering"] = TechRecord{}
	e.techUnlocked["civic_law"] = TechRecord{}
	build(3)
	protection := e.settlementProtectionLocked(fence)
	if protection <= initialProtection || initialProtection <= 0 || e.settlementProtectionLocked(e.fortificationLocked(island+1)) != 0 {
		t.Fatal("upgraded walls should offer greater protection within their settlement")
	}
	fence.Fortification.Condition = 40
	if e.settlementProtectionLocked(fence) >= protection || e.computeIslandDemandsLocked()[island].FortificationNeed != 1 {
		t.Fatal("damage must weaken a city wall and create repair demand")
	}
	build(3)
	snap, err := e.ExportSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored := NewEngine(0)
	if err := restored.ImportSnapshot(snap); err != nil {
		t.Fatal(err)
	}
	if b := restored.fortificationLocked(island); b == nil || b.DisplayName() != "City Wall" || len(b.Fortification.Segments) == 0 {
		t.Fatal("the upgraded wall or its perimeter was lost on reload")
	}
}
