package sim

import (
	"math"
	"sort"
)

const (
	mindInputs          = 6
	mindHidden          = 4
	mindChoices         = 6
	maxRememberedPeople = 24
)

type Relationship struct {
	Affinity float32 `json:"affinity"`
	Met      uint64  `json:"met"`
}

// CitizenMind contains private model weights and experience. Each citizen starts with
// a new model. Relatives can inherit traits or learn skills without inheriting weights.
type CitizenMind struct {
	PenUntil              uint64                           `json:"penUntil,omitempty"`
	VoyageDestination     int                              `json:"voyageDestination,omitempty"`
	Random                uint64                           `json:"random"`
	Input                 [mindHidden][mindInputs]float32  `json:"input"`
	Output                [mindChoices][mindHidden]float32 `json:"output"`
	Experiences           uint32                           `json:"experiences"`
	Relationships         map[int]Relationship             `json:"relationships,omitempty"`
	Decisions             []DecisionEvent                  `json:"decisions,omitempty"`
	TameFocusID           int                              `json:"tameFocusId,omitempty"`
	TameFocusUntil        uint64                           `json:"tameFocusUntil,omitempty"`
	LastHusbandryDecision uint64                           `json:"lastHusbandryDecision,omitempty"`
	LastChoice            string                           `json:"lastChoice,omitempty"`
	Alternative           string                           `json:"alternative,omitempty"`
	Reason                string                           `json:"reason,omitempty"`
	Plan                  string                           `json:"plan,omitempty"`
	PlanUntil             uint64                           `json:"planUntil,omitempty"`
	InviteFrom            int                              `json:"inviteFrom,omitempty"`
	InviteUntil           uint64                           `json:"inviteUntil,omitempty"`
	VoyageUntil           uint64                           `json:"voyageUntil,omitempty"`
	DepartX               int                              `json:"departX,omitempty"`
	DepartY               int                              `json:"departY,omitempty"`
	ConflictUntil         uint64                           `json:"conflictUntil,omitempty"`
	MentorID              int                              `json:"mentorId,omitempty"`
	Skills                [3]float32                       `json:"skills"` // craft, trade, and study
}

func newCitizenMind(seed int64, id int) *CitizenMind {
	rnd := uint64(seed) ^ (uint64(id) * 0x9e3779b97f4a7c15)
	if rnd == 0 {
		rnd = 0x9e3779b97f4a7c15
	}
	m := &CitizenMind{Random: rnd}
	for i := range m.Input {
		for j := range m.Input[i] {
			m.Input[i][j] = float32(m.roll()-0.5) * 0.6
		}
	}
	for i := range m.Output {
		for j := range m.Output[i] {
			m.Output[i][j] = float32(m.roll()-0.5) * 0.3
		}
	}
	return m
}

func (m *CitizenMind) roll() float64 {
	x := m.Random
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	m.Random = x
	return float64((x*2685821657736338717)>>11) * (1.0 / (1 << 53))
}

func (m *CitizenMind) hidden(in [mindInputs]float32) [mindHidden]float32 {
	var hidden [mindHidden]float32
	for i, weights := range m.Input {
		var activation float32
		for j, value := range in {
			activation += weights[j] * value
		}
		hidden[i] = activation / (1 + float32(math.Abs(float64(activation))))
	}
	return hidden
}

func (m *CitizenMind) predict(arm int, hidden [mindHidden]float32) float32 {
	var value float32
	for i, signal := range hidden {
		value += signal * m.Output[arm][i]
	}
	return value
}

func (m *CitizenMind) learn(arm int, in [mindInputs]float32, reward float64) {
	hidden := m.hidden(in)
	residual := float32(clamp(reward, -1, 1)) - m.predict(arm, hidden)
	for i, signal := range hidden {
		weight := m.Output[arm][i]
		m.Output[arm][i] = float32(clamp(float64(weight+0.075*residual*signal), -1.5, 1.5))
		slope := 1 - float32(math.Abs(float64(signal)))
		for j, feature := range in {
			m.Input[i][j] = float32(clamp(float64(m.Input[i][j]+0.035*residual*weight*slope*slope*feature), -1.5, 1.5))
		}
	}
	m.Experiences++
}

func mindArm(act Action) int {
	switch act {
	case ActSail:
		return 0
	case ActStudy:
		return 1
	case ActSocialize, ActReconcile:
		return 2
	case ActWorkshop, ActTrade:
		return 3
	case ActFarm, ActForage, ActHunt:
		return 4
	case ActRest, ActLeisure:
		return 5
	default:
		return -1
	}
}

func (c *Citizen) actionSatisfaction() float64 {
	return c.Happiness*0.09 + c.Education*0.75 + c.Energy*0.045 + c.Health*0.11 + c.Food*0.13 +
		math.Log1p(max(0, c.Wealth))*2.7 + math.Log1p(max(0, c.FoodStock+c.MeatStock))*2.4
}

func (c *Citizen) mindContext() [mindInputs]float32 {
	return [mindInputs]float32{1, float32(c.Food/50 - 1), float32(c.Energy/50 - 1),
		float32(c.Happiness/50 - 1), float32(clamp((c.FoodStock-8)/12, -1, 1)), float32(c.Traits.Curiosity*2 - 1)}
}

func (m *CitizenMind) remember(id int, delta float64, tick uint64) {
	if m.Relationships == nil {
		m.Relationships = make(map[int]Relationship)
	}
	relation, exists := m.Relationships[id]
	if !exists && len(m.Relationships) >= maxRememberedPeople {
		forgotten := 0
		weakest := math.Inf(1)
		for other, memory := range m.Relationships {
			importance := math.Abs(float64(memory.Affinity)) / (1 + float64(tick-memory.Met)/360)
			if importance < weakest || (importance == weakest && other < forgotten) {
				forgotten, weakest = other, importance
			}
		}
		delete(m.Relationships, forgotten)
	}
	relation.Affinity = float32(clamp(float64(relation.Affinity)+delta, -100, 100))
	relation.Met = tick
	m.Relationships[id] = relation
}

type SocialTie struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Affinity int    `json:"affinity"`
}

type MindDetail struct {
	Decisions   []DecisionEvent `json:"decisions,omitempty"`
	Plan        string          `json:"plan,omitempty"`
	Choice      string          `json:"choice,omitempty"`
	Alternative string          `json:"alternative,omitempty"`
	Reason      string          `json:"reason,omitempty"`
	Experiences uint32          `json:"experiences"`
	Mentor      string          `json:"mentor,omitempty"`
	Friends     []SocialTie     `json:"friends,omitempty"`
	Rivals      []SocialTie     `json:"rivals,omitempty"`
	Skills      [3]int          `json:"skills"`
}

func (e *Engine) mindDetailLocked(c *Citizen) *MindDetail {
	m := c.Mind
	if m == nil {
		return nil
	}
	out := &MindDetail{Plan: m.Plan, Choice: m.LastChoice, Alternative: m.Alternative,
		Reason: m.Reason, Experiences: m.Experiences, Decisions: append([]DecisionEvent(nil), m.Decisions...)}
	if mentor := e.citizenByID[m.MentorID]; mentor != nil {
		out.Mentor = mentor.FullName()
	}
	for i, skill := range m.Skills {
		out.Skills[i] = int(math.Round(float64(skill)))
	}
	for id, relationship := range m.Relationships {
		other := e.citizenByID[id]
		if other == nil {
			continue
		}
		tie := SocialTie{ID: id, Name: other.FullName(), Affinity: int(math.Round(float64(relationship.Affinity)))}
		switch {
		case tie.Affinity >= 20:
			out.Friends = append(out.Friends, tie)
		case tie.Affinity <= -20:
			out.Rivals = append(out.Rivals, tie)
		}
	}
	sortTies := func(ties []SocialTie) {
		sort.Slice(ties, func(i, j int) bool {
			left, right := int(math.Abs(float64(ties[i].Affinity))), int(math.Abs(float64(ties[j].Affinity)))
			if left == right {
				return ties[i].ID < ties[j].ID
			}
			return left > right
		})
	}
	sortTies(out.Friends)
	sortTies(out.Rivals)
	return out
}
