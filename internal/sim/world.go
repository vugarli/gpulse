package sim

import (
	"math"
	"math/rand/v2"
)

type World struct {
	MinLat, MaxLat, MinLong, MaxLong float64
}

func (w *World) Contains(lat, long float64) bool {
	return (w.MinLat < lat && lat < w.MaxLat) && (w.MinLong < long && long < w.MaxLong)
}

// Lat Lon
func (w *World) RandomPoint(rng *rand.Rand) (float64, float64) {
	lat := w.MinLat + rng.Float64()*(w.MaxLat-w.MinLat)
	lon := w.MinLong + rng.Float64()*(w.MaxLong-w.MinLong)
	return lat, lon
}

// Reflect from boundary of the world
func (w *World) Reflect(e *Entity) {
	if e.Lat > w.MaxLat {
		e.Lat = 2*w.MaxLat - e.Lat
		e.Heading = 180 - e.Heading
	}
	if e.Lat < w.MinLat {
		e.Lat = 2*w.MinLat - e.Lat
		e.Heading = 180 - e.Heading
	}
	if e.Lon > w.MaxLong {
		e.Lon = 2*w.MaxLong - e.Lon
		e.Heading = -e.Heading
	}
	if e.Lon < w.MinLong {
		e.Lon = 2*w.MinLong - e.Lon
		e.Heading = -e.Heading
	}
	e.Heading = wrap360(e.Heading)
}

func wrap360(h float64) float64 {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	return h
}
