package sim

import (
	"context"

	"github.com/vugarli/gpulse/internal/sim/models"
)

type Payload interface {
	*models.Message | *models.Truth
}

type Sink[T Payload] interface {
	Send(ctx context.Context, batch []T) error
	Close() error
}

type ClosableSink interface {
	Close() error
}
