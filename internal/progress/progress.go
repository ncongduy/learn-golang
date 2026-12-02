// Package progress keeps the player's stars and defeated bosses in a local
// JSON file.
package progress

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
)

// Progress is everything the game remembers about a player.
type Progress struct {
	Version int             `json:"version"` // 1
	Levels  map[string]int  `json:"levels"`  // level key → best stars 1..3
	Bosses  map[string]bool `json:"bosses"`  // chapter ID → defeated
}

// New returns progress for a player who has not played yet.
func New() Progress {
	return Progress{Version: 1, Levels: map[string]int{}, Bosses: map[string]bool{}}
}

// SetStars records stars for a level, clamped to 1..3. A replay never lowers
// the best result.
func (p *Progress) SetStars(levelKey string, stars int) {
	stars = min(max(stars, 1), 3)
	if stars > p.Levels[levelKey] {
		p.Levels[levelKey] = stars
	}
}

// Defeat records that a chapter's boss is beaten.
func (p *Progress) Defeat(chapterID string) {
	p.Bosses[chapterID] = true
}

// Store reads and writes progress at one file path.
type Store struct {
	path string
	mu   sync.Mutex
}

// NewStore returns a store for the file at path. The file need not exist.
func NewStore(path string) *Store {
	return &Store{path: path}
}

// Load returns the saved progress. A missing file gives fresh progress. A
// file that isn't valid JSON is moved to <path>.bak and fresh progress is
// returned, so a hand-edited file never stops the game.
func (s *Store) Load() (Progress, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

// Update loads the progress, applies fn and saves the result atomically.
func (s *Store) Update(fn func(*Progress)) (Progress, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.load()
	if err != nil {
		return Progress{}, err
	}
	fn(&p)
	return p, s.save(p)
}

func (s *Store) load() (Progress, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return New(), nil
	}
	if err != nil {
		return Progress{}, err
	}
	p := New()
	if err := json.Unmarshal(data, &p); err != nil {
		log.Printf("progress file %s is not valid JSON (%v); moving it to %s.bak and starting fresh", s.path, err, s.path)
		if err := os.Rename(s.path, s.path+".bak"); err != nil {
			return Progress{}, err
		}
		return New(), nil
	}
	if p.Levels == nil {
		p.Levels = map[string]int{}
	}
	if p.Bosses == nil {
		p.Bosses = map[string]bool{}
	}
	return p, nil
}

func (s *Store) save(p Progress) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), filepath.Base(s.path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path)
}
