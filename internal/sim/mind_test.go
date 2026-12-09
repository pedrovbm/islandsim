package sim

import (
	"math/rand"
	"testing"

	"islandsim/internal/world"
)

func TestPrivateLearningSurvivesSnapshot(t *testing.T) {
	e := NewEngine(42)
	a, b := e.citizens[0], e.citizens[1]
	if a.Mind == b.Mind || a.Mind.Input == b.Mind.Input {
		t.Fatal("citizens share a model")
	}
	otherWeights := b.Mind.Output
	a.Mind.learn(mindArm(ActStudy), a.mindContext(), 1)
	a.Mind.remember(b.ID, -55, 1)
	if b.Mind.Output != otherWeights || len(b.Mind.Relationships) != 0 {
		t.Fatal("one citizen's experience changed the other's mind")
	}
	save, err := e.ExportSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := e.ImportSnapshot(save); err != nil {
		t.Fatal(err)
	}
	savedA, savedB := e.citizenByID[a.ID], e.citizenByID[b.ID]
	if savedA.Mind.Output != a.Mind.Output || savedA.Mind.Relationships[b.ID].Affinity != -55 ||
		savedA.Mind.Random != a.Mind.Random || savedB.Mind == savedA.Mind {
		t.Fatal("private memories or weights changed during save and load")
	}
}

func TestInvitationDoesNotCommitACompanion(t *testing.T) {
	e := NewEngine(42)
	e.techUnlocked["dugout_canoes"] = TechRecord{}
	leader, guest := e.citizens[0], e.citizens[1]
	leader.ExpeditionID = 1
	leader.HasTarget = true
	leader.TargetX, leader.TargetY = 8, 11
	leader.Mind.DepartX, leader.Mind.DepartY = e.spawnX, e.spawnY
	guest.Traits = Traits{Social: 0.3, WorkEthic: 0.8}
	guest.Genome = PolicyGenome{TraditionBias: 0.95}
	guest.Profession = ProfForager
	guest.Food, guest.Health, guest.Energy, guest.Happiness, guest.FoodStock = 90, 95, 95, 99, 14
	guest.Mind.remember(leader.ID, 35, e.tick)
	e.inviteOnVoyageLocked(leader, guest.ID)
	if guest.Mind.InviteFrom != leader.ID || guest.ExpeditionID != 0 {
		t.Fatal("invitation must neither board nor commit the guest")
	}
	ctx := SocietyContext{}
	choose := func() Action {
		return guest.DecideAction(rand.New(rand.NewSource(3)), "Spring", 2, false, false, false, false, false, ctx,
			func(scores *ActionScores) { e.evaluatePersonalChoicesLocked(guest, ctx.Demand, scores) })
	}
	if action := choose(); action == ActSail {
		t.Fatal("a guest content at home should be able to decline")
	}
	guest.Traits = Traits{Curiosity: 1, RiskTolerance: 1}
	guest.Genome = PolicyGenome{MobilityDrive: 1}
	guest.Profession, guest.Happiness, guest.Leisure = ProfExplorer, 28, 90
	if action := choose(); action != ActSail {
		t.Fatalf("motivated guest chose %v instead of the voyage", action)
	}
	if !e.planVoyageLocked(guest, 0, 0) || guest.ExpeditionID != leader.ExpeditionID ||
		guest.TargetX != leader.TargetX || guest.TargetY != leader.TargetY {
		t.Fatal("consenting guest did not join the leader's route")
	}
}

func TestForeignArrivalCanSettleOrReturn(t *testing.T) {
	for _, settle := range []bool{true, false} {
		e := NewEngine(42)
		e.techUnlocked["dugout_canoes"] = TechRecord{}
		c := e.citizens[0]
		var coast *world.Tile
		var waterX, waterY int
		for i := range e.world.Tiles {
			tile := &e.world.Tiles[i]
			if tile.IslandID <= 1 || !e.world.IsBuildable(tile.X, tile.Y) {
				continue
			}
			if x, y, ok := e.world.FindAdjacentWater(tile.X, tile.Y); ok {
				coast, waterX, waterY = tile, x, y
				break
			}
		}
		if coast == nil {
			t.Fatal("test seed has no reachable foreign shore")
		}
		c.Traits, c.Genome = Traits{}, PolicyGenome{}
		c.Happiness, c.Food, c.FoodStock = 100, 90, 20
		if settle {
			c.Traits = Traits{Curiosity: 1, RiskTolerance: 1}
			c.Genome = PolicyGenome{MobilityDrive: 1}
			c.Happiness = 15
		}
		c.OnBoat, c.HasTarget, c.ExpeditionID = true, true, 5
		c.X, c.Y = float64(waterX), float64(waterY)
		c.TargetX, c.TargetY = float64(coast.X), float64(coast.Y)
		c.SeaPath, c.SeaPathIdx = [][2]int{{waterX, waterY}, {coast.X, coast.Y}}, 1
		e.executeSailLocked(c, waterX, waterY)
		if settle && (c.OnBoat || c.IslandID != coast.IslandID || e.settlersMoved != 1) {
			t.Fatal("willing traveler failed to settle")
		}
		if !settle && (!c.ReturningHome || c.IslandID != 1 || e.settlersMoved != 0) {
			t.Fatal("an explorer was forced to settle")
		}
	}
}

func TestHouseholdMealUsesStoredFood(t *testing.T) {
	e := NewEngine(42)
	c := e.citizens[0]
	b := e.createBuildingLocked("hut", 1, e.spawnX, e.spawnY, 1)
	e.assignHomeLocked(c, b)
	b.Household = &HouseholdStock{Food: 1}
	c.Food = 30
	if !e.useHouseholdMealLocked(c) || b.Household.Food != 0 || e.useHouseholdMealLocked(c) {
		t.Fatal("household meals must use existing stock")
	}
}
