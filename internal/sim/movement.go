package sim

import (
	"time"
)

type Mover interface {
	Step(e *Entity, now time.Time, dx time.Duration)
}

type MoverFactory func(e *Entity, w *World) Mover
