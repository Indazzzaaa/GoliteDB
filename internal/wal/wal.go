package wal

import (
	"bufio"
	"os"
)

type WAL struct {
	file *os.File
}

func New(path string) (*WAL, error) {

	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)

	if err != nil {
		return nil, err
	}

	return &WAL{
		file: file,
	}, nil
}

// Append writes a single record to the WAL.
func (w *WAL) Append(record string) error {
	_, err := w.file.WriteString(record + "\n")
	if err != nil {
		return err
	}

	return nil
}

// Sync flushes buffered data to disk
func (w *WAL) Sync() error {
	return w.file.Sync()
}

// Replay reads all records from WAL and calls handler for each line.
func (w *WAL) Replay(handler func(string) error) error {

	// Move file cursor to beginning
	_, err := w.file.Seek(0, 0)
	if err != nil {
		return err
	}

	scanner := bufio.NewScanner(w.file)

	for scanner.Scan() {
		line := scanner.Text()
		if err := handler(line); err != nil {
			return err
		}
	}

	return scanner.Err()

}

// Reset truncates the WAL file
func (w *WAL) Reset() error {
	path := w.file.Name()

	// Close existing file
	// Re: windows does not allow to trucate opened file handler
	if err := w.file.Close(); err != nil {
		return err
	}

	// Reopen with truncate flag
	file, err := os.OpenFile(
		path,
		os.O_CREATE|os.O_TRUNC|os.O_RDWR,
		0644,
	)

	if err != nil {
		return err
	}

	w.file = file

	return err
}
