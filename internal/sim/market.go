package sim

import (
	"math"

	"islandsim/internal/world"
)

type product struct {
	stock                  func(*Citizen) *float64
	reserve, target, price float64
}

var products = [4]product{
	{func(c *Citizen) *float64 { return &c.FoodStock }, 6, 5, 2},
	{func(c *Citizen) *float64 { return &c.WoodStock }, 24, 18, 1.5},
	{func(c *Citizen) *float64 { return &c.StoneStock }, 16, 8, 2.5},
	{func(c *Citizen) *float64 { return &c.GoodsStock }, 3, 2, 4},
}

func canTrade(c *Citizen) bool {
	return !c.OnBoat && c.VehicleID == 0 && c.JailedDays == 0
}

func (e *Engine) tradeHubLocked(c *Citizen) *Building {
	var hub *Building
	distance := math.Inf(1)
	for _, b := range e.buildings {
		if b.IslandID != c.IslandID || b.OnFire {
			continue
		}
		switch b.Kind {
		case "mall", "market", "guild_hall":
			d := math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y))
			if d < distance {
				hub, distance = b, d
			}
		}
	}
	return hub
}

func (e *Engine) buyMealLocked(buyer *Citizen) bool {
	if !canTrade(buyer) {
		return false
	}
	if e.drawFromFarmLocked(buyer) {
		return true
	}
	food := products[0]
	for _, seller := range e.citizens {
		if seller == buyer || seller.IslandID != buyer.IslandID || !canTrade(seller) ||
			seller.FoodStock < food.reserve+1 || math.Hypot(seller.X-buyer.X, seller.Y-buyer.Y) > 6 {
			continue
		}
		if e.transferProductLocked(nil, seller, buyer, food) {
			buyer.FoodStock--
			return true
		}
		if buyer.Food < 48 && seller.FoodStock > 10 && seller.Food > 48 && seller.Health > 0 &&
			(buyer.AgeYears() < 15 || seller.Mind.Relationships[buyer.ID].Affinity > 18) &&
			seller.choiceNoise(e.rng) < seller.Traits.Morality*seller.Traits.Social {
			seller.FoodStock--
			return true
		}
	}
	return false
}

// Farms reserve part of every harvest for island households.
func (e *Engine) drawFromFarmLocked(buyer *Citizen) bool {
	for _, farm := range e.buildings {
		if farm.IslandID != buyer.IslandID || farm.Kind != "farm" || farm.OnFire || farm.FoodReserve < 1 {
			continue
		}
		if e.hasTechLocked("currency") {
			price := clamp(2-farm.FoodReserve/160, 1.25, 2)
			if buyer.Wealth >= price {
				buyer.Wealth -= price
				farm.TradeVolume += price
				farm.FarmCash += price
				farm.Trades++
				e.dayGDP += price
			} else if buyer.Food >= 44 {
				continue
			}
		}
		farm.FoodReserve--
		return true
	}
	return false
}

// Emergency foraging consumes real nearby plant food while household or market supplies recover.
func (e *Engine) gleanMealLocked(c *Citizen) bool {
	if !canTrade(c) {
		return false
	}
	x, y, ok := e.findNearbyTile(int(math.Round(c.X)), int(math.Round(c.Y)), 3, c.IslandID, func(t *world.Tile) bool {
		return t.Biome >= world.BiomePlains && t.Biome <= world.BiomeHills && t.Food >= 1
	})
	if !ok {
		return false
	}
	e.world.At(x, y).Food--
	return true
}

func (e *Engine) transferProductLocked(hub *Building, seller, buyer *Citizen, goods product) bool {
	inventory, demand := goods.stock(seller), goods.stock(buyer)
	if *inventory < goods.reserve+1 || *demand >= goods.target {
		return false
	}
	if e.hasTechLocked("currency") {
		price := goods.price * clamp(1.25-(*inventory-goods.reserve)/30, 0.75, 1.25)
		if buyer.Wealth < price {
			return false
		}
		buyer.Wealth -= price
		seller.Wealth += price
		e.dayGDP += price
		if hub != nil {
			hub.TradeVolume += price
		}
	} else {
		// Before currency, exchange another useful surplus unit for the purchase.
		var exchanged bool
		for _, barter := range products[:3] {
			payment, received := barter.stock(buyer), barter.stock(seller)
			if payment != demand && *payment >= barter.reserve+1 && *received < barter.target {
				*payment--
				*received++
				exchanged = true
				break
			}
		}
		if !exchanged {
			return false
		}
	}
	*inventory--
	*demand++
	if hub != nil {
		hub.Trades++
	}
	return true
}

func (e *Engine) executeTradeLocked(c *Citizen) {
	hub := e.tradeHubLocked(c)
	if hub != nil {
		e.travelToLocked(c, float64(hub.X), float64(hub.Y), 0.78, hub.DisplayName())
		if !canTrade(c) || math.Hypot(c.X-float64(hub.X), c.Y-float64(hub.Y)) > 2.2 {
			return
		}
		if hub.Kind != "market" {
			e.enterBuildingLocked(c, hub, "Trading at "+hub.DisplayName())
		}
	}
	if e.tradeBreedingPairLocked(c) || e.buyWorkshopGoodsLocked(c) {
		return
	}
	for _, partner := range e.citizens {
		if partner == c || partner.IslandID != c.IslandID || !canTrade(partner) ||
			math.Hypot(partner.X-c.X, partner.Y-c.Y) > 6 {
			continue
		}
		for _, goods := range products {
			if e.transferProductLocked(hub, partner, c, goods) || e.transferProductLocked(hub, c, partner, goods) {
				c.Energy = clamp(c.Energy-3, 0, 100)
				c.Mind.Skills[1] = min(100, c.Mind.Skills[1]+0.3)
				c.Mind.remember(partner.ID, 1.8, e.tick)
				partner.Mind.remember(c.ID, 1.0, e.tick)
				e.recordResearchEvidenceLocked(c, "trade", 0.018)
				return
			}
		}
	}
	if hub == nil {
		e.townStrollLocked(c)
	}
	// Comparing stock and visiting a market can inform accounting even on a slow day.
	e.recordResearchEvidenceLocked(c, "trade", 0.003)
}
