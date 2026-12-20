package sink

import (
	"context"
	"encoding/json"
	"io"
	"os"
)

type FileSink[P Payload] struct {
	FilePath    string
	fileHandler WriterCloserSyncer
}

func NewFileSink[P Payload](path string) *FileSink[P] {
	return &FileSink[P]{FilePath: path}
}

type WriterCloserSyncer interface {
	io.WriteCloser
	Sync() error
}

func (f *FileSink[P]) Send(ctx context.Context, batch []P) error {
	var err error
	var file *os.File
	if f.fileHandler == nil {
		if file, err = os.OpenFile(f.FilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err != nil {
			return err
		}
		f.fileHandler = file
	}
	return writeToFile(batch, f)
}

func (f *FileSink[P]) Close() error {
	if f.fileHandler == nil {
		return nil
	}

	err := f.fileHandler.Close()
	f.fileHandler = nil

	return err
}

func writeToFile[P Payload](batch []P, f *FileSink[P]) error {
	for _, message := range batch {
		if err := json.NewEncoder(f.fileHandler).Encode(message); err != nil {
			return err
		}
	}
	return f.fileHandler.Sync()
}
