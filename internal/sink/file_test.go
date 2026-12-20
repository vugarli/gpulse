package sink

import (
	"testing"

	"github.com/vugarli/gpulse/internal/sim/models"
)

type StubFile struct {
	contents []byte
}

func (s *StubFile) Write(b []byte) (int, error) {
	s.contents = append(s.contents, b...)
	return 0, nil
}
func (s *StubFile) Close() error { return nil }
func (s *StubFile) Sync() error  { return nil }

func TestFileSinkSend(t *testing.T) {
	sf := StubFile{}
	messages := []*models.Message{
		{
			ObjectID: "Id1",
		},
		{
			ObjectID: "Id1",
		},
	}

	fs := &FileSink[*models.Message]{
		fileHandler: &sf,
	}

	err := writeToFile(messages, fs)

	if err != nil {
		t.Fatal("Unexpected error")
	}
	if len(sf.contents) != 2 {
		t.Fatalf("Expected %d got %d number of entries", len(messages), len(sf.contents))
	}
}
