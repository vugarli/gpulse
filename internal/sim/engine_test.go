package sim

import (
	"testing"

	"github.com/vugarli/gpulse/internal/sim/models"
	"github.com/vugarli/gpulse/internal/sink"
)

func TestSpawnEntities(t *testing.T) {
	dir := t.TempDir()

	config := Config{Entities: 2}
	config.applyDefaults()
	config.ConfigureMessageSinks(sink.NewFileSink[*models.Message](dir))

	engine, _ := NewEngine(config)
	if engine == nil {
		t.Fatalf("Expected non nil engine")
	}
	if engine.config.Entities != 2 {
		t.Fatalf("Expected 2 entities")
	}
}
