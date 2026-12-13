package sim

import (
	"math"
)

const workshopWood = 16.0

type HouseholdStock struct {
	Food          float64 `json:"food"`
	Coins         float64 `json:"coins"`
	EggsCollected int     `json:"eggsCollected,omitempty"`
}

type WorkshopStock struct {
	OwnerID  int     `json:"ownerId"`
	Goods    float64 `json:"goods"`
	Coins    float64 `json:"coins"`
	Produced int     `json:"produced"`
}

// A residence holds a common pantry and savings. The account belongs to the
// household in the building; residents keep their own money and decisions.
func (e *Engine) useHouseholdMealLocked(c *Citizen) bool {
	home := e.buildingByID[c.HomeID]
	if home == nil || home.Household == nil || home.OnFire || home.IslandID != c.IslandID ||
		home.Household.Food < 1 || c.OnBoat || c.VehicleID > 0 {
		return false
	}
	if c.Food > 45 && c.AgeYears() >= 15 {
		return false
	}
	home.Household.Food--
	return true
}

func (e *Engine) contributeToHouseholdLocked(c *Citizen) {
	home := e.buildingByID[c.HomeID]
	if home == nil || home.OnFire || home.IslandID != c.IslandID || c.OnBoat || c.AgeYears() < 15 ||
		len(home.Occupants) < 2 || c.Food < 60 || (e.tick+uint64(c.ID))%5 != 0 {
		return
	}
	if c.Genome.FamilyDrive+c.Traits.Social < 0.78 {
		return
	}
	if home.Household == nil {
		home.Household = &HouseholdStock{}
	}
	pantry := home.Household
	if c.FoodStock > 10 && pantry.Food < float64(home.Capacity()*4) {
		c.FoodStock -= 1
		pantry.Food++
	}
	if c.Wealth > 28 && pantry.Coins < 80 && c.Genome.SavingsDrive+c.Genome.FamilyDrive > 0.9 {
		c.Wealth--
		pantry.Coins++
	}
}

func (e *Engine) executeWorkshopLocked(c *Citizen, rx, ry int, techBonus float64) {
	if !e.hasTechLocked("stone_tools") {
		c.ClearGoal()
		return
	}
	m := c.Mind
	shop := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "workshop")
	if shop == nil || (shop.Workshop != nil && shop.Workshop.Goods > 22 && c.Traits.Ambition > 0.68 &&
		math.Hypot(c.X-float64(shop.X), c.Y-float64(shop.Y)) > 9) {
		if m.Plan != "Establish a workshop" {
			m.Plan = "Establish a workshop"
			m.PlanUntil = e.tick + 100
		}
		c.GoalLabel = "Gathering materials for a workshop"
		if !e.ensureWoodLocked(c, rx, ry, workshopWood, techBonus) {
			return
		}
		if !c.HasWorkshopSite {
			x, y, ok := e.findBuildSiteLocked(rx, ry, c.IslandID, "workshop")
			if !ok {
				c.ClearGoal()
				m.Plan, m.PlanUntil = "", 0
				return
			}
			c.WorkshopX, c.WorkshopY, c.HasWorkshopSite = x, y, true
		}
		x, y := c.WorkshopX, c.WorkshopY
		key := y*e.world.Width + x
		if e.buildingByTile[key] != nil || e.roadByTile[key] != nil {
			c.HasWorkshopSite = false
			return
		}
		c.GoalLabel = "Building an independent workshop"
		e.walkTowardLocked(c, float64(x), float64(y), 0.77)
		if math.Hypot(c.X-float64(x), c.Y-float64(y)) < 1.65 {
			c.WoodStock -= workshopWood
			b := e.createBuildingLocked("workshop", 1, x, y, c.IslandID)
			b.Workshop = &WorkshopStock{OwnerID: c.ID}
			c.HasWorkshopSite = false
			m.Plan, m.PlanUntil = "", 0
			e.recordResearchEvidenceLocked(c, "build", 0.36)
			c.AddLog(e.year, "Started a workshop")
			e.addChronicleLocked("economy", c.FullName()+" opened a workshop.")
		}
		return
	}

	c.HasWorkshopSite = false
	if m.Plan == "Establish a workshop" {
		m.Plan, m.PlanUntil = "", 0
	}
	c.GoalLabel = "Working at the workshop"
	if c.WoodStock < 1 {
		e.ensureWoodLocked(c, rx, ry, 1, techBonus)
		return
	}
	e.travelToLocked(c, float64(shop.X), float64(shop.Y), 0.73, shop.DisplayName())
	if c.VehicleID > 0 || math.Hypot(c.X-float64(shop.X), c.Y-float64(shop.Y)) >= 1.8 {
		return
	}
	e.enterBuildingLocked(c, shop, "Crafting goods")
	if shop.Workshop == nil {
		shop.Workshop = &WorkshopStock{OwnerID: c.ID}
	}
	w := shop.Workshop
	if owner := e.citizenByID[w.OwnerID]; owner == nil || owner.IslandID != c.IslandID {
		w.OwnerID = c.ID
	}
	if w.Goods >= 24 {
		m.Plan, m.PlanUntil = "Find customers for the workshop", e.tick+28
		c.ClearGoal()
		return
	}
	c.WoodStock--
	w.Goods = math.Min(24, w.Goods+1)
	w.Produced++
	fee := math.Min(w.Coins, 0.75+float64(m.Skills[0])*0.01)
	w.Coins -= fee
	c.Wealth += fee
	c.Energy = math.Max(0, c.Energy-4)
	m.Skills[0] = min(100, m.Skills[0]+0.45)
	e.dayGDP += 1
	e.recordResearchEvidenceLocked(c, "wood_stone", 0.018)
}

func (e *Engine) buyWorkshopGoodsLocked(c *Citizen) bool {
	if c.GoodsStock >= 3 || !canTrade(c) {
		return false
	}
	shop := e.findNearestBuildingLocked(c.X, c.Y, c.IslandID, "workshop")
	if shop == nil || shop.Workshop == nil || shop.Workshop.Goods < 1 ||
		math.Hypot(c.X-float64(shop.X), c.Y-float64(shop.Y)) > 7 {
		return false
	}
	stock := shop.Workshop
	if e.hasTechLocked("currency") {
		price := 2.5
		home := e.buildingByID[c.HomeID]
		if c.Wealth >= price+2 {
			c.Wealth -= price
		} else if home != nil && home.Household != nil && home.Household.Coins >= price && c.Genome.FamilyDrive > 0.45 {
			home.Household.Coins -= price
		} else {
			return false
		}
		stock.Coins += price
		if owner := e.citizenByID[stock.OwnerID]; owner != nil {
			owner.Wealth += price * 0.25
			stock.Coins -= price * 0.25
		}
		e.dayGDP += price
		shop.TradeVolume += price
	} else {
		owner := e.citizenByID[stock.OwnerID]
		if owner == nil || owner == c || c.FoodStock < 8 || owner.FoodStock >= 16 {
			return false
		}
		c.FoodStock -= 2
		owner.FoodStock += 2
	}
	stock.Goods--
	shop.Trades++
	c.GoodsStock++
	c.Mind.Skills[1] = min(100, c.Mind.Skills[1]+0.3)
	e.recordResearchEvidenceLocked(c, "trade", 0.02)
	return true
}
