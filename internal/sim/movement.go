package sim

import (
	"math"
	"time"
)

type Mover interface {
	Step(e *Entity, now time.Time, dx time.Duration)
}

type MoverFactory func(e *Entity, w *World) Mover

const metersPerDegLat = 111_000.0

// Takes the heading, speed of the entity, and moves it to new position after reflecting
func advance(e *Entity, dt time.Duration, w World) {
	if e.Mode != Moving || e.Speed <= 0 {
		return
	}
	dist := e.Speed * dt.Seconds()
	h := e.Heading * math.Pi / 180
	dNorth := dist * math.Cos(h)
	dEast := dist * math.Sin(h)

	e.Lat += dNorth / metersPerDegLat
	e.Lon += dEast / (metersPerDegLat * math.Cos(e.Lat*math.Pi/180))

	w.Reflect(e)
}
