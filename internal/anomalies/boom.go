package anomalies

import (
	"math"

	"islandsim/internal/sim"
	"islandsim/internal/world"
)

type ResourceBoom struct{}

func NewResourceBoom() *ResourceBoom { return &ResourceBoom{} }

func (b *ResourceBoom) ID() string        { return "boom" }
func (b *ResourceBoom) Name() string      { return "Resource Boom" }
func (b *ResourceBoom) Category() string  { return "blessing" }
func (b *ResourceBoom) DurationDays() int { return sim.DaysPerYear }
func (b *ResourceBoom) Description() string {
	return "Enriches soil, timber, and quarries for 1 year, boosting construction, trade, and scholarship."
}

func (b *ResourceBoom) OnActivate(ctx *sim.AnomalyContext) {
	ctx.AddEvent("anomaly", "A Golden Resource Boom enriched the islands' soil, timber, and quarries!")
}

func (b *ResourceBoom) OnTick(ctx *sim.AnomalyContext) {
	for i := range ctx.World.Tiles {
		t := &ctx.World.Tiles[i]
		if !t.Discovered || t.Biome < world.BiomeSand {
			continue
		}
		if t.Food < t.MaxFood {
			t.Food = math.Min(t.MaxFood, t.Food+2.2)
		}
		if t.Wood < t.MaxWood {
			t.Wood = math.Min(t.MaxWood, t.Wood+1.2)
		}
		if t.Stone < t.MaxStone {
			t.Stone = math.Min(t.MaxStone, t.Stone+1.0)
		}
	}
	for _, c := range ctx.Citizens {
		c.Happiness = math.Min(100, c.Happiness+0.35)
	}
}

func (b *ResourceBoom) ModifyUtility(_ *sim.AnomalyContext, _ *sim.Citizen, scores *sim.ActionScores) {
	scores[sim.ActBuild] += 16
	scores[sim.ActTrade] += 15
	scores[sim.ActStudy] += 12
	scores[sim.ActSteal] *= 0.5
}

func (b *ResourceBoom) OnWorldEvent(_ *sim.AnomalyContext, _ sim.WorldEvent) {}

func (b *ResourceBoom) OnDeactivate(ctx *sim.AnomalyContext) {
	ctx.AddEvent("anomaly", "The Resource Boom subsided as island yields returned to normal.")
}
