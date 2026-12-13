package sim

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type DetailRow struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type BuildingDetail struct {
	Name     string      `json:"name"`
	Kind     string      `json:"kind"`
	Level    int         `json:"level"`
	IslandID int         `json:"islandId"`
	OnFire   bool        `json:"onFire"`
	Details  []DetailRow `json:"details"`
}

func (e *Engine) assignedFacilityLocked(c *Citizen, kinds ...string) *Building {
	x, y := c.X, c.Y
	if home := e.buildingByID[c.HomeID]; home != nil {
		x, y = float64(home.X), float64(home.Y)
	}
	var facility *Building
	nearest := math.Inf(1)
	for _, b := range e.buildings {
		if b.IslandID == c.IslandID && !b.OnFire && slices.Contains(kinds, b.Kind) {
			dist := math.Hypot(x-float64(b.X), y-float64(b.Y))
			if dist < nearest {
				facility, nearest = b, dist
			}
		}
	}
	return facility
}

func (e *Engine) schoolForLocked(c *Citizen) *Building {
	if school := e.assignedFacilityLocked(c, "school"); school != nil {
		return school
	}
	return e.assignedFacilityLocked(c, "university")
}

func (e *Engine) BuildingDetail(id int) (BuildingDetail, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	b := e.buildingByID[id]
	if b == nil {
		return BuildingDetail{}, false
	}
	detail := BuildingDetail{Name: b.DisplayName(), Kind: b.Kind, Level: b.Level, IslandID: b.IslandID, OnFire: b.OnFire, Details: []DetailRow{}}
	text := func(label, value string) {
		detail.Details = append(detail.Details, DetailRow{label, value})
	}
	count := func(label string, value int) { text(label, strconv.Itoa(value)) }
	if earlyCivicBuilding(b.Kind) || b.Kind == "hut" && b.Level <= 2 || b.Kind == "farm" && b.Level == 3 {
		architecture := b.architectureName()
		if b.Kind == "farm" && b.Architecture == "" {
			architecture = "Traditional estate"
		}
		text("Architecture", architecture)
	}
	if b.BuiltYear > 0 {
		count("Built in year", b.BuiltYear)
	}
	if b.RenovatedYear > 0 {
		count("Last renovated", b.RenovatedYear)
	}
	if _, tech, name := e.renovationTechniqueLocked(b); tech != "" {
		if e.knowsPracticeLocked(b.IslandID, tech) {
			text("Next renovation", name+" available locally. Residents can choose to gather materials and renovate.")
		} else {
			text("Next renovation", "Requires local knowledge of "+name)
		}
	}
	if b.Kind == "windmill" {
		text("Purpose", "Mills food harvested on nearby farms")
	}
	if pen := b.Pen; pen != nil {
		animals := 0
		for _, a := range e.ownedWildlife[pen.OwnerID] {
			if a.PenID == b.ID && insidePen(b, a.X, a.Y) && a.IslandID == b.IslandID && !a.Traveling && a.Brain.Health > 0 {
				animals++
			}
		}
		text("Keeper", e.namesByID[pen.OwnerID])
		count("Animals inside", animals)
		text("Stored fodder", fmt.Sprintf("%.1f", pen.Fodder))
		count("Milk collected", pen.Milk)
		count("Animals butchered", pen.Culls)
	}
	var present int
	var students, teaching, assignedStudents, assignedTeachers int
	var officers, jailed int
	var followers, attending, priests int
	for _, c := range e.citizens {
		if c.IslandID != b.IslandID || c.OnBoat {
			continue
		}
		inside := c.Indoors && c.IndoorBuildingID == b.ID
		if inside {
			present++
			switch c.Action {
			case ActAttendSchool:
				students++
			case ActTeach:
				teaching++
			case ActJailed:
				jailed++
			}
		}
		switch b.Kind {
		case "school", "university":
			if c.Profession == ProfTeacher && c.JailedDays == 0 && e.assignedFacilityLocked(c, "school", "university") == b {
				assignedTeachers++
			}
			if c.Profession == ProfChild && c.AgeYears() >= 5 && e.schoolForLocked(c) == b {
				assignedStudents++
			}
		case "police":
			if c.Profession == ProfGuard && c.JailedDays == 0 && e.assignedFacilityLocked(c, "police") == b {
				officers++
			}
		case "shrine":
			if b.ReligionID > 0 && c.ReligionID == b.ReligionID {
				followers++
				atSite := inside || math.Hypot(c.X-float64(b.X), c.Y-float64(b.Y)) <= 1.6
				if atSite && c.Action == ActPreach {
					priests++
				} else if atSite && c.Action == ActLeisure {
					attending++
				}
			}
		}
	}

	switch b.Kind {
	case "hut", "arcology":
		if b.Household != nil && b.Household.EggsCollected > 0 {
			count("Eggs collected", b.Household.EggsCollected)
		}
		count("Residents", len(b.Occupants))
		fowl := 0
		for _, resident := range b.Occupants {
			for _, a := range e.ownedWildlife[resident] {
				if a.IslandID == b.IslandID && isFowl(a) && a.Brain.Health > 0 && !a.Traveling {
					fowl++
				}
			}
		}
		if fowl > 0 {
			count("Household fowl", fowl)
		}
		count("Vacant beds", max(0, b.Capacity()-len(b.Occupants)))
		if b.Household != nil {
			text("Household pantry", fmt.Sprintf("%.1f food", b.Household.Food))
			text("Household savings", fmt.Sprintf("%.2f coins", b.Household.Coins))
		}
	case "workshop":
		if shop := b.Workshop; shop != nil {
			if owner := e.citizenByID[shop.OwnerID]; owner != nil {
				text("Proprietor", owner.FullName())
			}
			count("Goods produced", shop.Produced)
			text("Stock for sale", fmt.Sprintf("%.0f goods", shop.Goods))
			text("Business funds", fmt.Sprintf("%.2f coins", shop.Coins))
		}
		count("Sales", b.Trades)
	case "shrine":
		if faith := e.religionByID[b.ReligionID]; faith != nil {
			text("Faith", faith.Name)
			text("Tradition", faith.Type)
			if len(faith.SacredFigures) > 0 {
				text("Deities or spirits", strings.Join(faith.SacredFigures, ", "))
			} else if faith.Type == RelTypePhilosophy {
				text("Tradition's focus", "Ethics and philosophy")
			}
			text("Tenet", faith.Tenet)
		}
		count("Worshippers present", attending)
		count("Officiants present", priests)
		count("Followers on island", followers)
	case "school", "university":
		count("Students assigned", assignedStudents)
		count("Teachers assigned", assignedTeachers)
		count("Students in class", students)
		count("Teachers present", teaching)
	case "police":
		count("Officers assigned", officers)
		count("People in custody here", jailed)
	case "fortification":
		if b.Fortification != nil {
			text("Condition", fmt.Sprintf("%d%%", b.Fortification.Condition))
			count("Perimeter segments", len(b.Fortification.Segments))
			text("Protection from raids", fmt.Sprintf("%.0f%%", 100*e.settlementProtectionLocked(b)))
			if b.Level < 3 {
				requires := "Stone Masonry"
				if b.Level == 2 {
					requires = "Engineering and Civic Law"
				}
				if e.fortificationLevelLocked(b.IslandID) > b.Level {
					text("Next upgrade", "Locally known. A settlement threat can make the upgrade worth building.")
				} else {
					text("Next upgrade", "Requires local knowledge of "+requires)
				}
			}
		}
	case "graveyard":
		count("Burials", b.Burials)
		count("Plots available", max(0, gravesPerYard-b.Burials))
		count("Awaiting burial on island", e.pendingBurials[b.IslandID])
	case "waste_yard":
		text("Waste processed", fmt.Sprintf("%.1f units", b.WasteProcessed))
		text("Waste waiting on island", fmt.Sprintf("%.1f units", e.wasteByIsland[b.IslandID]))
		text("Daily disposal capacity", fmt.Sprintf("%.0f units", wasteYardDailyCapacity))
	case "farm":
		if b.Fallow && b.Level < 4 {
			text("Land use", "Fallow field with returning wild plants")
		}
		if b.CropFence > 0 && b.Level < 4 {
			text("Crop fence", fmt.Sprintf("%d%% condition", b.CropFence))
		}
		if b.CropLoss > 0 {
			text("Crops eaten by wildlife", fmt.Sprintf("%.1f units", b.CropLoss))
		}
		text("Food reserve", fmt.Sprintf("%.1f units", b.FoodReserve))
		if b.PollinationGain > 0 {
			text("Crops gained from pollination", fmt.Sprintf("%.1f units", b.PollinationGain))
		}
		if b.InsectCropLoss > 0 {
			text("Crops lost to insects", fmt.Sprintf("%.1f units", b.InsectCropLoss))
		}
		count("Meals sold", b.Trades)
	case "market", "guild_hall", "mall":
		count("Completed trades", b.Trades)
		text("Value of sales", fmt.Sprintf("%.2f coins", b.TradeVolume))
	}
	if b.AnimalDamage > 0 {
		text("Wildlife damage", fmt.Sprintf("%.0f%%", b.AnimalDamage))
	}
	count("People inside now", present)
	return detail, true
}
