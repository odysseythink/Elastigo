package watcher

import (
	"fmt"
	"sync"
	"time"
)

// Watch represents a watcher definition.
type Watch struct {
	ID      string                 `json:"_id"`
	Trigger map[string]interface{} `json:"trigger"`
	Input   map[string]interface{} `json:"input"`
	Actions map[string]interface{} `json:"actions"`
	Active  bool                   `json:"status"`
}

// WatchStatus wraps the active/inactive state with metadata.
type WatchStatus struct {
	State struct {
		Active     bool      `json:"active"`
		Timestamp  time.Time `json:"timestamp"`
	} `json:"state"`
}

// Service manages watches with CRUD operations.
type Service struct {
	mu      sync.RWMutex
	watches map[string]*Watch
}

// NewService creates a new watcher Service.
func NewService() *Service {
	return &Service{
		watches: make(map[string]*Watch),
	}
}

// Put creates or replaces a watch.
func (s *Service) Put(id string, raw map[string]interface{}) (*Watch, error) {
	w := &Watch{
		ID:     id,
		Active: true,
	}
	if trigger, ok := raw["trigger"].(map[string]interface{}); ok {
		w.Trigger = trigger
	}
	if input, ok := raw["input"].(map[string]interface{}); ok {
		w.Input = input
	}
	if actions, ok := raw["actions"].(map[string]interface{}); ok {
		w.Actions = actions
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.watches[id] = w
	return w, nil
}

// Get retrieves a watch by id.
func (s *Service) Get(id string) (*Watch, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.watches[id]
	return w, ok
}

// Delete removes a watch by id, returning true if it existed.
func (s *Service) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.watches[id]
	if ok {
		delete(s.watches, id)
	}
	return ok
}

// Activate sets the active state of a watch.
func (s *Service) Activate(id string, active bool) (*Watch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.watches[id]
	if !ok {
		return nil, fmt.Errorf("watch [%s] not found", id)
	}
	w.Active = active
	return w, nil
}

// List returns a snapshot of all watches.
func (s *Service) List() map[string]*Watch {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]*Watch, len(s.watches))
	for k, v := range s.watches {
		result[k] = v
	}
	return result
}
