package sim

import "time"

/*
	Steps entity in random directions


*/

type RandomMover struct {
	ChangeHeadingEvery time.Duration
}

// Changes heading every x minute
func (rw *RandomMover) Step(e *Entity, now time.Time, dx time.Duration) {
	if e.HeadingUntil.After(now) {
		e.Heading = e.rng.Float64() * 360
		e.HeadingUntil = now.Add(time.Minute * rw.ChangeHeadingEvery)
	}
}

func WalkRandom(changeHeadingEvery time.Duration) MoverFactory {

	return func(e *Entity, w *World) Mover {
		return &RandomMover{ChangeHeadingEvery: changeHeadingEvery}
	}

}
