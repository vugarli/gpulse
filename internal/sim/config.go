package sim

import (
	"errors"
	"fmt"
	"runtime"
	"time"

	"github.com/vugarli/gpulse/internal/sim/models"
	"github.com/vugarli/gpulse/internal/sink"
)

type Config struct {
	Seed         int
	Entities     uint64
	World        World
	TickDuration time.Duration
	StartTime    time.Time
	SimSpeedup   float64
	SimDuration  time.Duration // 0 means not set

	Mover   MoverFactory
	Workers int

	// belongs to entities
	MaxSpeed float64
	MinSpeed float64

	Sinks     []sink.Sink[*models.Message]
	TruthSink sink.Sink[*models.Truth]
}

func (sc *Config) ConfigureMessageSinks(ms ...sink.Sink[*models.Message]) {
	for _, s := range ms {
		if s != nil {
			sc.Sinks = append(sc.Sinks, s)
		}
	}
}

func (sc *Config) ConfigureTruthSink(ts sink.Sink[*models.Truth]) {
	sc.TruthSink = ts
}

func validateWorkers(w int) error {
	if w <= 0 {
		return fmt.Errorf("Number of Workers need to be positive integer")
	}
	return nil
}
func validateSpeed(s float64) error {
	if s < 0 {
		return fmt.Errorf("Speed can't set to negative integer")
	}
	return nil
}
func validateSimSpeedup(s float64) error {
	if s < 0 {
		return fmt.Errorf("SimSpeed can't set to negative integer")
	}
	return nil
}
func validateWorld(w World) error {
	if w.MaxLat == 0 || w.MinLat == 0 || w.MaxLong == 0 || w.MinLong == 0 {
		return fmt.Errorf("Invalid World")
	}
	return nil
}

func (sc Config) validate() error {
	var errs = []error{}

	errs = append(errs, validateWorkers(sc.Workers))
	errs = append(errs, validateWorld(sc.World))
	errs = append(errs, validateSpeed(sc.MaxSpeed))
	errs = append(errs, validateSpeed(sc.MinSpeed))
	errs = append(errs, validateSimSpeedup(sc.MinSpeed))

	if len(sc.Sinks) == 0 && sc.TruthSink == nil {
		errs = append(errs, fmt.Errorf("Need to configure at least one sink!"))
	}
	return errors.Join(errs...)
}

func (sc *Config) applyDefaults() {
	if sc.StartTime.IsZero() {
		sc.StartTime = time.Date(2049, time.June, 30, 13, 30, 0, 0, time.Local).Truncate(sc.TickDuration)
	}
	if sc.TickDuration == 0 {
		sc.TickDuration = time.Second
	}
	if sc.SimSpeedup < 0 {
		sc.SimSpeedup = 0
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
