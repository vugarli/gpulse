package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/vugarli/gpulse/internal/sim"
	"gopkg.in/yaml.v3"
)

// holds the raw CLI values that become a sim.Config.
type options struct {
	entities           uint64
	seed, workers      int
	mover              string
	speedMin, speedMax float64
	bbox, start        string
	duration, tick     time.Duration
	speedup            string
	sinks              []string
}

func (o *options) addFlags(c *cobra.Command) {
	f := c.Flags()
	f.SortFlags = false
	f.StringVar(&o.bbox, "bbox", "", "area as minLon,minLat,maxLon,maxLat (required)")
	f.StringArrayVar(&o.sinks, "sink", nil, "file://path or discard:// (required, repeatable)")
	f.Uint64VarP(&o.entities, "entities", "n", 100, "number of entities")
	f.IntVar(&o.seed, "seed", 0, "random seed (random if not set)")
	f.StringVar(&o.mover, "mover", "random", "movement model: random")
	f.Float64Var(&o.speedMin, "speed-min", 8, "minimum speed, m/s")
	f.Float64Var(&o.speedMax, "speed-max", 36, "maximum speed, m/s")
	f.StringVar(&o.start, "start", "", "simulated start, RFC 3339 (default: engine's)")
	f.DurationVar(&o.duration, "duration", time.Minute, "simulated run length, 0 = until Ctrl+C")
	f.DurationVar(&o.tick, "tick", time.Second, "simulated time per step")
	f.StringVar(&o.speedup, "speedup", "1x", "1x is real time, 10x, or max")
	f.IntVarP(&o.workers, "workers", "w", runtime.NumCPU(), "parallel workers")
	f.StringP("config", "c", "", "YAML config file (flags override it)")
}

// merges flags over the config file and returns a ready engine.
func (o *options) build(c *cobra.Command) (*sim.Engine, []*countingSink, error) {
	path, err := c.Flags().GetString("config")
	if err != nil {
		return nil, nil, err
	}
	if path != "" {
		if err := applyFile(c, path); err != nil {
			return nil, nil, fmt.Errorf("config %s: %w", path, err)
		}
	}
	if !c.Flags().Changed("seed") {
		o.seed = rand.IntN(1_000_000)
	}

	cfg, counters, err := o.simConfig()
	if err != nil {
		return nil, nil, err
	}
	engine, err := sim.NewEngine(cfg)
	if err != nil {
		return nil, nil, err
	}
	return engine, counters, nil
}

// copies file values into flags not given on the command line,
// so both sources share the same names and type checks.
func applyFile(c *cobra.Command, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var values map[string]yaml.Node
	if err := yaml.Unmarshal(data, &values); err != nil {
		return err
	}
	for key, node := range values {
		flag := c.Flags().Lookup(key)
		if flag == nil || key == "config" || key == "help" {
			return fmt.Errorf("unknown key %q", key)
		}
		if flag.Changed {
			continue
		}
		items := []*yaml.Node{&node}
		if node.Kind == yaml.SequenceNode {
			if key != "sink" {
				return fmt.Errorf("%s: expected a single value", key)
			}
			items = node.Content
		}
		for _, item := range items {
			if item.Kind != yaml.ScalarNode || item.Tag == "!!null" {
				return fmt.Errorf("%s: missing or invalid value", key)
			}
			if err := c.Flags().Set(key, item.Value); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
		}
	}
	return nil
}

// validates the values and reports every problem at once.
// It is stricter than the engine, which replaces some zero values with defaults.
func (o *options) simConfig() (sim.Config, []*countingSink, error) {
	var errs []error
	check := func(ok bool, format string, args ...any) {
		if !ok {
			errs = append(errs, fmt.Errorf(format, args...))
		}
	}
	cfg := sim.Config{
		Seed:         o.seed,
		Entities:     o.entities,
		Workers:      o.workers,
		MinSpeed:     o.speedMin,
		MaxSpeed:     o.speedMax,
		TickDuration: o.tick,
		SimDuration:  o.duration,
	}

	check(o.entities > 0 && o.entities <= 10_000_000, "--entities must be between 1 and 10000000")
	check(o.workers > 0, "--workers must be above 0")
	check(o.speedMin > 0, "--speed-min must be above 0")
	check(o.speedMax >= o.speedMin && o.speedMax <= 1000, "--speed-max must be between --speed-min and 1000")
	check(o.tick > 0, "--tick must be above 0")
	check(o.duration == 0 || o.duration >= o.tick, "--duration must be 0 or at least one --tick")

	switch o.mover {
	case "random":
		cfg.Mover = sim.WalkRandom(5 * time.Minute)
	default:
		check(false, "--mover %q is unknown (available: random)", o.mover)
	}

	if o.start != "" {
		t, err := time.Parse(time.RFC3339, o.start)
		check(err == nil, "--start %q is not RFC 3339, e.g. 2049-03-03T00:00:00Z", o.start)
		cfg.StartTime = t
	}

	// 0 = unthrottled
	if o.speedup != "max" {
		num, found := strings.CutSuffix(o.speedup, "x")
		v, err := strconv.ParseFloat(num, 64)
		check(found && err == nil && v > 0 && v <= 1e6, "--speedup %q must be like 1x, 10x or max", o.speedup)
		cfg.SimSpeedup = v
	}

	world, err := parseBBox(o.bbox)
	errs = append(errs, err)
	cfg.World = world

	sinks, err := newSinks(o.sinks)
	errs = append(errs, err)
	for _, s := range sinks {
		cfg.ConfigureMessageSinks(s)
	}

	return cfg, sinks, errors.Join(errs...)
}

func parseBBox(s string) (sim.World, error) {
	var w sim.World
	if s == "" {
		return w, errors.New("--bbox is required")
	}
	bad := fmt.Errorf("--bbox %q must be minLon,minLat,maxLon,maxLat with min below max, lon within ±180, lat within ±90", s)
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		return w, bad
	}
	var v [4]float64
	for i, p := range parts {
		n, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return w, bad
		}
		v[i] = n
	}
	if !(v[0] >= -180 && v[2] <= 180 && v[1] >= -90 && v[3] <= 90 && v[0] < v[2] && v[1] < v[3]) {
		return w, bad
	}
	if v[0] == 0 || v[1] == 0 || v[2] == 0 || v[3] == 0 {
		return w, errors.New("--bbox: the engine does not accept 0 as a coordinate yet")
	}
	return sim.World{MinLong: v[0], MinLat: v[1], MaxLong: v[2], MaxLat: v[3]}, nil
}

func (o *options) summary(c *cobra.Command) {
	start := o.start
	if start == "" {
		start = "engine default"
	}
	fmt.Fprintf(c.ErrOrStderr(), `gpulse  seed=%d  entities=%d  workers=%d  mover=%s
        area %s, speed %g-%g m/s
        start %s, duration %s, tick %s, speedup %s
`, o.seed, o.entities, o.workers, o.mover, o.bbox, o.speedMin, o.speedMax,
		start, o.duration, o.tick, o.speedup)
}
