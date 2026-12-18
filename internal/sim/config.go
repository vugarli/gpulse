package sim

import (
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

	//Sinks     []Sink
	//TruthSink Sink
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

}
