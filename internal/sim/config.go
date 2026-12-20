package sim

import (
	"github.com/vugarli/gpulse/internal/sim/models"
	"github.com/vugarli/gpulse/internal/sink"
	"runtime"
	"time"
)

type SimConfig struct {
	Seed         int
	Entities     uint64
	World        *World
	TickDuration time.Duration
	StartTime    time.Time

	Mover   MoverFactory
	Workers int

	// belongs to entities
	MaxSpeed float64
	MinSpeed float64

	Sinks     []sink.Sink[*models.Message]
	TruthSink sink.Sink[*models.Truth]
}

/*

sc := SimConfig{}
sc.applyDefaults()

e = EngineFromConfig(sc)
e.Run()


*/

// TODO validate method

func (sc *SimConfig) applyDefaults() {
	if sc.StartTime.IsZero() {
		sc.StartTime = time.Now().UTC().Truncate(sc.TickDuration)
	}
	if sc.TickDuration == 0 {
		sc.TickDuration = time.Second
	}
	if sc.Workers == 0 {
		sc.Workers = runtime.NumCPU()
	}
	if sc.MaxSpeed == 0.0 {
		sc.MaxSpeed = 36
	}
	if sc.MinSpeed == 0.0 {
		sc.MinSpeed = 8
	}
	if sc.Mover == nil {
		sc.Mover = WalkRandom(time.Minute * 5)
	}
}
