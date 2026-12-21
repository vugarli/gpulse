package sink

import "context"

func NewDiscardSink[P Payload]() *DiscardSink[P] {
	return &DiscardSink[P]{}
}

type DiscardSink[T any] struct{}

func (DiscardSink[T]) Send(ctx context.Context, batch []T) error {
	return nil
}

func (DiscardSink[T]) Close() error {
	return nil
}
