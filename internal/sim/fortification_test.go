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
		if b == nil || b.Level != level || b.Fortification.Condition != 100 || !b.Fortification.Edges {
			t.Fatalf("expected an intact level %d defense, got %+v", level, b)
		}
		corners := make(map[[2]int]int)
		for _, s := range b.Fortification.Segments {
			// Twice the coordinates let integer keys represent the endpoints at half tiles.
			if s.Across {
				corners[[2]int{2*s.X - 1, 2*s.Y + 1}]++
				corners[[2]int{2*s.X + 1, 2*s.Y + 1}]++
			} else {
				corners[[2]int{2*s.X + 1, 2*s.Y - 1}]++
				corners[[2]int{2*s.X + 1, 2*s.Y + 1}]++
			}
		}
		if len(corners) == 0 {
			t.Fatal("expected a settlement perimeter")
		}
		for corner, connections := range corners {
			if connections != 2 {
				t.Fatalf("open perimeter at %v", corner)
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
	e.relations = nil
	if e.settlementProtectionLocked(fence) >= protection || e.computeIslandDemandsLocked()[island].FortificationNeed != 1 {
		t.Fatal("damage must weaken a city wall and create repair demand")
	}
	build(3)
	fence.Fortification = &Fortification{Condition: 41, Segments: []BoundarySegment{{X: cx + 6, Y: cy}}}
	snap, err := e.ExportSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored := NewEngine(0)
	if err := restored.ImportSnapshot(snap); err != nil {
		t.Fatal(err)
	}
	if b := restored.fortificationLocked(island); b == nil || b.DisplayName() != "City Wall" ||
		!b.Fortification.Edges || b.Fortification.Condition != 41 || len(b.Fortification.Segments) != 52 {
		t.Fatal("the legacy wall did not gain a closed perimeter with its original size, condition, and level")
	}
}
