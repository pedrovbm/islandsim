package anomalies

import "islandsim/internal/sim"

// RegisterDefaults installs all available world anomalies onto the simulation engine.
func RegisterDefaults(e *sim.Engine) {
	e.RegisterAnomaly(NewDrought())
	e.RegisterAnomaly(NewResourceBoom())
}
