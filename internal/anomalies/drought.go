package anomalies

import (
	"math"

	"islandsim/internal/sim"
	"islandsim/internal/world"
)

type Drought struct{}

func NewDrought() *Drought { return &Drought{} }

func (d *Drought) ID() string        { return "drought" }
func (d *Drought) Name() string      { return "Great Drought" }
func (d *Drought) Category() string  { return "hazard" }
func (d *Drought) DurationDays() int { return sim.DaysPerYear }
func (d *Drought) Description() string {
	return "Parches farmland for 1 year, cutting crop yields and driving foraging, prayer, and desperation."
}

func (d *Drought) OnActivate(ctx *sim.AnomalyContext) {
	ctx.AddEvent("anomaly", "A scorching Great Drought dried the archipelago's fields and streams!")
}

func (d *Drought) OnTick(ctx *sim.AnomalyContext) {
	for i := range ctx.World.Tiles {
		t := &ctx.World.Tiles[i]
		if t.Discovered && t.Biome >= world.BiomeSand && t.Biome <= world.BiomeHills && t.Food > 2 {
			t.Food = math.Max(2, t.Food-1.2)
		}
	}
	for _, c := range ctx.Citizens {
		c.Energy = math.Max(0, c.Energy-1.5)
		if c.Food < 50 {
			c.Happiness = math.Max(0, c.Happiness-0.35)
		}
	}
}

func (d *Drought) ModifyUtility(_ *sim.AnomalyContext, c *sim.Citizen, scores *sim.ActionScores) {
	scores[sim.ActFarm] *= 0.45
	scores[sim.ActForage] += 18
	if c.Traits.Faith > 0.45 {
		scores[sim.ActPreach] += 14
	}
	if c.Profession != sim.ProfGuard && c.Traits.Morality < 0.45 && c.FoodStock < 6 {
		scores[sim.ActSteal] += 14
	}
}

func (d *Drought) OnWorldEvent(_ *sim.AnomalyContext, _ sim.WorldEvent) {}

func (d *Drought) OnDeactivate(ctx *sim.AnomalyContext) {
	ctx.AddEvent("anomaly", "Rains returned at last—the Great Drought has ended.")
}
