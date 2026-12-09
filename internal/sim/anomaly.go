package sim

import (
	"errors"
	"fmt"
	"math/rand"

	"islandsim/internal/world"
)

// ActionScores maps each Action enum index to its Utility AI score.
type ActionScores [ActionCount]float64

type WorldEvent struct {
	Kind      string // "era_advance", "colony_founded", "crime", "building_created"
	CitizenID int
	IslandID  int
	Detail    string
}

type AnomalyContext struct {
	World        *world.World
	RNG          *rand.Rand
	Year         int
	Day          int
	Season       string
	Era          int
	Citizens     []*Citizen
	Buildings    []*Building
	AddEvent     func(category, text string)
	AddKnowledge func(delta float64)
}

// Anomaly is the plugin contract for all world-altering experiments.
type Anomaly interface {
	ID() string
	Name() string
	Description() string
	Category() string // "hazard", "blessing", "experiment"
	DurationDays() int
	OnActivate(ctx *AnomalyContext)
	OnTick(ctx *AnomalyContext)
	ModifyUtility(ctx *AnomalyContext, c *Citizen, scores *ActionScores)
	OnWorldEvent(ctx *AnomalyContext, ev WorldEvent)
	OnDeactivate(ctx *AnomalyContext)
}

type AnomalyStatus struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"desc"`
	Category    string `json:"cat"`
	Active      bool   `json:"active"`
	DaysLeft    int    `json:"daysLeft"`
	TotalDays   int    `json:"totalDays"`
}

type anomalySlot struct {
	impl      Anomaly
	active    bool
	daysLeft  int
	totalDays int
}

func (e *Engine) RegisterAnomaly(a Anomaly) {
	e.mu.Lock()
	defer e.mu.Unlock()
	slot := &anomalySlot{impl: a}
	e.anomalies = append(e.anomalies, slot)
	e.anomalyByID[a.ID()] = slot
}

func (e *Engine) TriggerAnomaly(id string) error {
	e.mu.Lock()
	e.dirty = true
	slot, ok := e.anomalyByID[id]
	if !ok {
		e.mu.Unlock()
		return fmt.Errorf("unknown anomaly: %s", id)
	}
	if slot.active {
		e.mu.Unlock()
		return errors.New("anomaly is already active")
	}

	slot.active = true
	slot.totalDays = slot.impl.DurationDays()
	slot.daysLeft = slot.totalDays
	slot.impl.OnActivate(e.anomalyCtxLocked())

	msg, err := jsonMarshalTick(e.tickStateLocked(nil))
	e.mu.Unlock()

	if err == nil {
		e.broadcast(msg)
	}
	return nil
}

func (e *Engine) StopAnomaly(id string) error {
	e.mu.Lock()
	e.dirty = true
	slot, ok := e.anomalyByID[id]
	if !ok {
		e.mu.Unlock()
		return fmt.Errorf("unknown anomaly: %s", id)
	}
	if !slot.active {
		e.mu.Unlock()
		return nil
	}

	slot.active = false
	slot.daysLeft = 0
	slot.impl.OnDeactivate(e.anomalyCtxLocked())

	msg, err := jsonMarshalTick(e.tickStateLocked(nil))
	e.mu.Unlock()

	if err == nil {
		e.broadcast(msg)
	}
	return nil
}

func (e *Engine) resetAnomaliesLocked() {
	for _, slot := range e.anomalies {
		slot.active = false
		slot.daysLeft = 0
		slot.totalDays = 0
	}
}

func (e *Engine) hasActiveAnomaliesLocked() bool {
	for _, slot := range e.anomalies {
		if slot.active {
			return true
		}
	}
	return false
}

func (e *Engine) anomalyCtxLocked() *AnomalyContext {
	return &AnomalyContext{
		World:     e.world,
		RNG:       e.rng,
		Year:      e.year,
		Day:       e.day,
		Season:    seasonForDay(e.day),
		Era:       e.era,
		Citizens:  e.citizens,
		Buildings: e.buildings,
		AddEvent: func(category, text string) {
			e.addChronicleLocked(category, text)
		},
		AddKnowledge: func(delta float64) {
			e.knowledge += delta
		},
	}
}

func (e *Engine) tickAnomaliesLocked() {
	if !e.hasActiveAnomaliesLocked() {
		return
	}
	ctx := e.anomalyCtxLocked()
	for _, slot := range e.anomalies {
		if !slot.active {
			continue
		}
		slot.impl.OnTick(ctx)
		if slot.totalDays > 0 {
			slot.daysLeft--
			if slot.daysLeft <= 0 {
				slot.active = false
				slot.impl.OnDeactivate(ctx)
			}
		}
	}
}

func (e *Engine) modifyCitizenUtilityLocked(ctx *AnomalyContext, c *Citizen, scores *ActionScores) {
	for _, slot := range e.anomalies {
		if slot.active {
			slot.impl.ModifyUtility(ctx, c, scores)
		}
	}
}

func (e *Engine) notifyAnomaliesLocked(ev WorldEvent) {
	if !e.hasActiveAnomaliesLocked() {
		return
	}
	ctx := e.anomalyCtxLocked()
	for _, slot := range e.anomalies {
		if slot.active {
			slot.impl.OnWorldEvent(ctx, ev)
		}
	}
}

func (e *Engine) anomalyStatusesLocked() []AnomalyStatus {
	out := make([]AnomalyStatus, len(e.anomalies))
	for i, slot := range e.anomalies {
		out[i] = AnomalyStatus{
			ID:          slot.impl.ID(),
			Name:        slot.impl.Name(),
			Description: slot.impl.Description(),
			Category:    slot.impl.Category(),
			Active:      slot.active,
			DaysLeft:    slot.daysLeft,
			TotalDays:   slot.totalDays,
		}
	}
	return out
}
