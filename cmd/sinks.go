package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/vugarli/gpulse/internal/sim/models"
	"github.com/vugarli/gpulse/internal/sink"
)

// records delivery results, since the engine ignores Send errors.
// The engine calls Send from one goroutine, and the counts are read after Run.
type countingSink struct {
	sink.Sink[*models.Message]
	name         string
	sent, failed uint64
	firstErr     error
}

func (s *countingSink) Send(ctx context.Context, batch []*models.Message) error {
	err := s.Sink.Send(ctx, batch)
	if err != nil {
		s.failed += uint64(len(batch))
		if s.firstErr == nil {
			s.firstErr = err
		}
		return err
	}
	s.sent += uint64(len(batch))
	return nil
}

func newSinks(specs []string) ([]*countingSink, error) {
	if len(specs) == 0 {
		return nil, errors.New("at least one --sink is required")
	}
	var out []*countingSink
	var errs []error
	seen := map[string]bool{}
	for _, spec := range specs {
		var s sink.Sink[*models.Message]
		path, isFile := strings.CutPrefix(spec, "file://")
		switch {
		case seen[spec]:
			errs = append(errs, fmt.Errorf("--sink %q is listed twice", spec))
		case isFile && path != "":
			s = sink.NewFileSink[*models.Message](path)
		case spec == "discard://":
			s = sink.NewDiscardSink[*models.Message]()
		case strings.HasPrefix(spec, "http://"), strings.HasPrefix(spec, "https://"), strings.HasPrefix(spec, "tile38://"):
			errs = append(errs, fmt.Errorf("--sink %q: this sink is not implemented in internal/sink yet", spec))
		default:
			errs = append(errs, fmt.Errorf("--sink %q: use file://path or discard://", spec))
		}
		seen[spec] = true
		if s != nil {
			out = append(out, &countingSink{Sink: s, name: spec})
		}
	}
	return out, errors.Join(errs...)
}
