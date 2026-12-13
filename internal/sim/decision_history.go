package sim

const decisionHistoryLimit = 12

type DecisionEvent struct {
	Year   int    `json:"year"`
	Day    int    `json:"day"`
	Topic  string `json:"topic"`
	Choice string `json:"choice"`
	Reason string `json:"reason"`
}

func (e *Engine) recordDecisionLocked(c *Citizen, topic, choice, reason string) {
	if c.Mind == nil {
		return
	}
	history := c.Mind.Decisions
	history = append(history, DecisionEvent{Year: e.year, Day: e.day, Topic: topic, Choice: choice, Reason: reason})
	if len(history) > decisionHistoryLimit {
		copy(history, history[len(history)-decisionHistoryLimit:])
		history = history[:decisionHistoryLimit]
	}
	c.Mind.Decisions = history
}

func careerDecisionReason(c *Citizen, ctx SocietyContext) string {
	switch c.Profession {
	case ProfFarmer, ProfForager:
		if ctx.FoodPerCapita < 6 {
			return "Food was scarce and collecting or growing it scored higher"
		}
		return "Available fields and food work matched personal skills and preferences"
	case ProfBuilder:
		if ctx.ConstructionDemand > .18 {
			return "Local housing or infrastructure work raised the value of building"
		}
		return "Work ethic and ambition made building appealing"
	case ProfScholar, ProfTeacher:
		return "Curiosity, education and available places to study or teach favored this role"
	case ProfGuard, ProfFirefighter, ProfDoctor:
		return "Local demand for public services and personal traits favored this role"
	default:
		return "The new role scored higher given local work, preferences and household needs"
	}
}
