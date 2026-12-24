package sink

import (
	"context"
	"github.com/vugarli/gpuls/internal/sim/models"
)

type Payload interface {
	*models.Message | *models.Truth
}

type Sink[T Payload] interface {
	Send(ctx context.Context, batch []T) error
	Close() error
}
