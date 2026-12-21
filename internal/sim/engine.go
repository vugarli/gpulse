package sim

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/vugarli/gpulse/internal/sim/models"
	"github.com/vugarli/gpulse/internal/sink"
)

type Engine struct {
	config Config
}

func NewEngine(cnfg Config) (*Engine, error) {
	cnfg.applyDefaults()
	if err := cnfg.validate(); err != nil {
		return nil, err
	}
	return &Engine{config: cnfg}, nil
}

func (e *Engine) spawn() []*Entity {
	entities := make([]*Entity, e.config.Entities)
	for i := range entities {
		entRNG := newRNG(uint64(e.config.Seed), i, "entity")
		ID := fmt.Sprintf("entity - %d", i)
		lat, lon := e.config.World.RandomPoint(entRNG)

		entities[i] = &Entity{
			ID:        ID,
			Lat:       lat,
			Lon:       lon,
			EmitEvery: e.config.TickDuration,
			Speed:     e.config.MinSpeed + entRNG.Float64()*(e.config.MaxSpeed-e.config.MinSpeed),
			Heading:   entRNG.Float64() * 360,
			Mode:      Mode(entRNG.Float64()),
			rng:       entRNG,
			mover:     e.config.Mover(entities[i], &e.config.World),
		}
	}
	return entities
}

type worker struct {
	Id        int
	entities  []*Entity
	outBuffer []*models.Message
	// will later add stuff related to fault injection, devices
	// TODO truthOutBuffer
}

func (w *worker) tick(now time.Time, dt time.Duration) {
	w.outBuffer = []*models.Message{}
	for _, e := range w.entities {
		e.Seq += 1
		e.mover.Step(e, now, dt)

		// TODO capture truth
		// TODO apply noise
		// TODO apply fault

		//if e.NextEmit.IsZero() || !e.NextEmit.Before(now) && e.Mode != Offline {
		if e.Mode != Offline {

			// TODO When the entity becomes offline need to buffer events to later burst when it becomes online.
			// NextEmit is far in the past so it would emit on every tick until caught up or emit burst
			e.NextEmit = e.NextEmit.Add(e.EmitEvery)

			w.outBuffer = append(w.outBuffer, &models.Message{
				ObjectID: e.ID,
				TS:       now,
				Lat:      e.Lat,
				Lon:      e.Lon,
				Speed:    e.Speed,
				Heading:  e.Heading,
				Seq:      e.Seq,
			})
		}
	}
}

func (engine *Engine) Run(ctx context.Context) (err error) {

	entities := engine.spawn()

	numOfWorkers := engine.config.Workers

	if numOfWorkers > len(entities) {
		numOfWorkers = len(entities)
	}

	shards := make([][]*Entity, numOfWorkers)
	for i, e := range entities {
		shards[i%engine.config.Workers] = append(shards[i%engine.config.Workers], e)
	}

	workers := make([]*worker, numOfWorkers)
	for i, s := range shards {
		workers[i] = &worker{
			Id:       i,
			entities: s,
		}
	}

	out := make(chan []*models.Message, 5)
	truth := make(chan []*models.Truth, 4)

	sinkWg := sync.WaitGroup{}
	sinkWg.Go(
		func() {
			for batch := range out {
				for _, s := range engine.config.Sinks {
					// TODO retry policy
					if err := s.Send(context.Background(), batch); err != nil {
						//report err
					}
				}
			}
		})

	truthSinkWg := sync.WaitGroup{}
	truthSinkWg.Go(
		func() {
			for batch := range truth {
				// TODO retry policy
				if err := engine.config.TruthSink.Send(context.Background(), batch); err != nil {
					//report err
				}
			}
		})

	defer func() {
		close(out)
		close(truth)
		err = errors.Join(err, closeSinks(&sinkWg, engine.config.Sinks...), closeSinks(&truthSinkWg, engine.config.TruthSink))
	}()

	wallStart := time.Now()

	for tick := 0; ; tick++ {

		if ctx.Err() != nil {
			return ctx.Err()
		}

		simOffset := time.Duration(tick) * engine.config.TickDuration
		simNow := engine.config.StartTime.Add(simOffset)
		if engine.config.SimDuration > 0 && simOffset >= engine.config.SimDuration {
			return nil
		}

		// 0 unthrotled, 1 real-time, N Nx speedup
		if speedup := engine.config.SimSpeedup; speedup > 0 {

			wallTarget := wallStart.Add(time.Duration(float64(simOffset) / speedup))

			if wait := time.Until(wallTarget); wait > 0 {
				// Now user can cancel mid tick
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(wait):
				}
			}

		}
		var wg sync.WaitGroup
		for _, w := range workers {
			wg.Add(1)
			go func(w *worker) {
				defer wg.Done()
				w.tick(simNow, engine.config.TickDuration)
			}(w)
		}
		wg.Wait()
		outBuffer := []*models.Message{}

		for _, w := range workers {
			outBuffer = append(outBuffer, w.outBuffer...)
		}

		select {
		case out <- outBuffer:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// Waits for sinks to finish and closes them
func closeSinks[P sink.Payload](sw *sync.WaitGroup, sinks ...sink.Sink[P]) error {
	sw.Wait()
	errs := make([]error, 0, len(sinks))
	for _, s := range sinks {
		if s != nil {
			errs = append(errs, s.Close())
		}
	}
	return errors.Join(errs...)
}
