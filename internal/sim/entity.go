package sim

import (
	"math/rand/v2"
	"time"
)

type Mode int

const (
	Moving = iota
	Stopped
	Offline
)

type Entity struct {
	ID           string
	Lat, Lon     float64
	Speed        float64
	Heading      float64
	Mode         Mode
	ModeUntil    time.Time
	HeadingUntil time.Time
	EmitEvery    time.Duration
	NextEmit     time.Time
	Seq          uint64
	rng          *rand.Rand
	mover        Mover
}
