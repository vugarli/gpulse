package sim

import (
	"context"
	"reflect"

	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/vugarli/gpulse/internal/sim/models"
	"github.com/vugarli/gpulse/internal/sink"
)

func TestSpawnEntities(t *testing.T) {
	config := Config{Entities: 2, World: sampleWorld()}
	config.applyDefaults()
	config.ConfigureMessageSinks(sink.NewDiscardSink[*models.Message]())
	config.Seed = 42

	engine, err := NewEngine(config)
	if engine == nil {
		t.Fatalf("Expected non nil engine %v", err)
	}
	if engine.config.Entities != 2 {
		t.Fatalf("Expected 2 entities")
	}

}

func TestEngineDeterminism(t *testing.T) {

	t.Run("Determinism check for spawned entity properties", func(t *testing.T) {
		config := Config{Entities: 2, World: sampleWorld()}
		config.applyDefaults()
		config.ConfigureMessageSinks(sink.NewDiscardSink[*models.Message]())
		config.Seed = 42

		var engine1 *Engine
		var engine2 *Engine
		var err error

		if engine1, err = NewEngine(config); err != nil {
			t.Errorf("%v", err)
		}
		if engine2, err = NewEngine(config); err != nil {
			t.Errorf("%v", err)
		}

		entities1 := engine1.spawn()
		entities2 := engine2.spawn()

		if len(entities1) != len(entities2) {
			t.Fatal("Expected same number of entities")
		}

		for i := range len(entities1) {
			if entities1[i].Heading != entities2[i].Heading {
				t.Errorf("Expected %f, but got %f ", entities1[i].Heading, entities2[i].Heading)
			}

			if entities1[i].Lat != entities2[i].Lat {
				t.Errorf("Expected %f, but got %f ", entities1[i].Lat, entities2[i].Lat)
			}

			if entities1[i].Lon != entities2[i].Lon {
				t.Errorf("Expected %f, but got %f ", entities1[i].Lon, entities2[i].Lon)
			}

			if entities1[i].Speed != entities2[i].Speed {
				t.Errorf("Expected %f, but got %f ", entities1[i].Speed, entities2[i].Speed)
			}

			if entities1[i].Mode != entities2[i].Mode {
				t.Errorf("Expected %d, but got %d ", entities1[i].Mode, entities2[i].Mode)
			}

			if entities1[i].EmitEvery != entities2[i].EmitEvery {
				t.Errorf("Expected %v, but got %v ", entities1[i].EmitEvery, entities2[i].EmitEvery)
			}

		}
	})

	t.Run("Check Sink against dupe Entities after start", func(t *testing.T) {

		var err error
		world := sampleWorld()

		duration := time.Second * 4

		sink1 := sink.NewMemSink[*models.Message]()

		config1 := Config{Entities: 2, SimSpeedup: 0, SimDuration: duration, TickDuration: time.Second, World: world}
		config1.applyDefaults()
		config1.ConfigureMessageSinks(sink1)

		engine1, err := NewEngine(config1)
		if err != nil {
			t.Errorf("%v", err)
		}

		wg := sync.WaitGroup{}

		wg.Go(func() {
			if err := engine1.Run(context.Background()); err != nil {
				t.Errorf("engine1: %v", err)
			}
		})

		wg.Wait()

		items1 := sink1.Items()

		groups := lo.GroupBy(items1, func(m *models.Message) string {
			return m.ObjectID
		})

		for id, messages := range groups {
			unique := lo.UniqBy(messages, func(m *models.Message) uint64 {
				return m.Seq
			})

			if len(unique) != len(messages) {
				t.Errorf("Object %q has duplicate sequence numbers", id)
			}
		}
	})

	t.Run("Compare Sinks of 2 engines after start", func(t *testing.T) {

		var err error
		world := sampleWorld()

		duration := time.Second * 4

		sink1 := sink.NewMemSink[*models.Message]()
		sink2 := sink.NewMemSink[*models.Message]()

		config1 := Config{Entities: 2, SimSpeedup: 0, SimDuration: duration, TickDuration: time.Second, World: world}
		config1.applyDefaults()
		config1.ConfigureMessageSinks(sink1)

		config2 := Config{Entities: 2, SimSpeedup: 0, SimDuration: duration, TickDuration: time.Second, World: world}
		config2.applyDefaults()
		config2.ConfigureMessageSinks(sink2)

		engine1, err := NewEngine(config1)
		if err != nil {
			t.Errorf("%v", err)
		}
		engine2, err := NewEngine(config2)
		if err != nil {
			t.Errorf("%v", err)
		}

		wg := sync.WaitGroup{}

		wg.Go(func() {
			if err := engine1.Run(context.Background()); err != nil {
				t.Errorf("engine1: %v", err)
			}
		})

		wg.Go(func() {
			if err := engine2.Run(context.Background()); err != nil {
				t.Errorf("engine2: %v", err)
			}
		})

		wg.Wait()

		items1 := sink1.Items()
		items2 := sink2.Items()

		if !reflect.DeepEqual(items1, items2) {
			t.Errorf("Expected equal states!")
		}

	})

}

func sampleWorld() World {
	world := World{
		MinLat:  40.35,
		MaxLat:  40.45,
		MinLong: 49.75,
		MaxLong: 49.90,
	}
	return world
}
