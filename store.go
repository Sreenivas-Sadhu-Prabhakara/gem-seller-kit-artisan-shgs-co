package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/sreenivas-sadhu-prabhakara/gem-seller-kit-artisan-shgs-co/internal/gem"
)

// Store keeps the seller kit in memory and on disk in one plain JSON file.
//
// There is no database and no server. The file sits wherever the owner points
// -data at, so it can live in a folder that is already being backed up or on a
// pen drive that goes home at night. Writes go to a temporary file in the same
// directory and are then renamed over the old one, so a crash, a full disk or a
// closed laptop leaves the previous good file intact rather than half of a new
// one.
type Store struct {
	mu   sync.RWMutex
	path string
	data *gem.Data
}

// OpenStore loads the data file, or starts an empty kit if there is not
// one yet. It does not create the file until something is saved, so running
// the tool to look at it leaves nothing behind.
func OpenStore(path string) (*Store, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("data file %s: %w", path, err)
	}
	s := &Store{path: absolute, data: gem.New()}

	raw, err := os.ReadFile(absolute)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("could not read the data file %s: %w", absolute, err)
	}
	if len(raw) == 0 {
		// An empty file is a cut-off one, not a new kit. Opening it as new would hide the loss.
		return nil, fmt.Errorf("the data file %s is empty: put your backup copy in its place, or delete the file to start a new kit", absolute)
	}
	loaded := gem.New()
	if err := json.Unmarshal(raw, loaded); err != nil {
		return nil, fmt.Errorf("the data file %s is not valid JSON: %w", absolute, err)
	}
	if loaded.Version > 1 {
		return nil, fmt.Errorf("the data file %s was written by a newer version of this tool (format %d): use that version", absolute, loaded.Version)
	}
	if err := loaded.Params.Validate(); err != nil {
		return nil, fmt.Errorf("the figures in the data file %s do not hold together (%v): fix them in the file or restore your backup", absolute, err)
	}
	if err := loaded.Check(); err != nil {
		return nil, fmt.Errorf("the data file %s does not hold together (%v): fix it in the file or restore your backup", absolute, err)
	}
	loaded.Normalise()
	s.data = loaded
	return s, nil
}

// Path is where the data file lives, printed at startup and shown in the
// interface so the owner always knows which file they are editing.
func (s *Store) Path() string { return s.path }

// Read runs fn against the kit under a read lock. fn must not keep the
// pointer or change anything behind it.
func (s *Store) Read(fn func(d *gem.Data)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fn(s.data)
}

// Write runs fn against a copy of the kit under a write lock, saves the
// copy, and only then makes it the kit. If fn or the save fails, memory
// and disk both still hold what they held before.
func (s *Store) Write(fn func(d *gem.Data) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := json.Marshal(s.data)
	if err != nil {
		return fmt.Errorf("could not copy the kit: %w", err)
	}
	next := gem.New()
	if err := json.Unmarshal(raw, next); err != nil {
		return fmt.Errorf("could not copy the kit: %w", err)
	}
	next.Normalise()
	if err := fn(next); err != nil {
		return err
	}
	if err := s.save(next); err != nil {
		return err
	}
	s.data = next
	return nil
}

// save writes the data file atomically: a temporary file in the same
// directory, flushed to disk, then renamed over the target.
func (s *Store) save(data *gem.Data) error {
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("could not encode the kit: %w", err)
	}
	raw = append(raw, '\n')

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("could not create %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(s.path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("could not write beside %s: %w", s.path, err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // harmless once the rename has happened

	// The kit holds a group's turnover, caste and ownership answers and its
	// bids. It is readable by its owner and nobody else.
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("could not set permissions on %s: %w", tmpName, err)
	}
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return fmt.Errorf("could not write %s: %w", tmpName, err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("could not flush %s: %w", tmpName, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("could not close %s: %w", tmpName, err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("could not replace %s: %w", s.path, err)
	}
	return nil
}
