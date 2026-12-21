package sink

import (
	"context"
	"slices"
	"sync"
)

type MemSink[T any] struct {
	mu    sync.Mutex
	items []T
}

func NewMemSink[P Payload]() *MemSink[P] {
	return &MemSink[P]{}
}

func (s *MemSink[T]) Send(_ context.Context, b []T) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = append(s.items, b...)
	return nil
}
func (s *MemSink[T]) Close() error {
	return nil
}

func (s *MemSink[T]) Items() []T {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.items)
}
