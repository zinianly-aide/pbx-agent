package checkpoint

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type State struct {
	Filename string `json:"filename"`
	Offset   int64  `json:"offset"`
}

type Store struct {
	path  string
	mu    sync.Mutex
	state State
}

func New(path string) *Store  { return &Store{path: path} }
func (s *Store) Path() string { return s.path }
func (s *Store) Load() (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return State{}, nil
	}
	if err != nil {
		return State{}, err
	}
	var st State
	if err := json.Unmarshal(b, &st); err != nil {
		return State{}, err
	}
	s.state = st
	return st, nil
}
func (s *Store) Save(st State) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = st
	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0644)
}
func (s *Store) Current() State { s.mu.Lock(); defer s.mu.Unlock(); return s.state }
