package sim

import "math/rand/v2"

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

// Reflect from boundary of the world.
func (w *World) Reflect(e *Entity) {

}
