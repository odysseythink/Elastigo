package ingest

import "sync"

// Service manages named ingest pipelines.
type Service struct {
	mu        sync.RWMutex
	pipelines map[string]*Pipeline
}

// NewService creates a new, empty Service.
func NewService() *Service {
	return &Service{
		pipelines: make(map[string]*Pipeline),
	}
}

// Put parses a pipeline from the raw map and stores it under id.
// If a pipeline with that id already exists it is replaced.
func (s *Service) Put(id string, raw map[string]interface{}) error {
	p, err := ParsePipeline(id, raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pipelines[id] = p
	return nil
}

// Get returns the pipeline with the given id and a boolean indicating whether
// it was found.
func (s *Service) Get(id string) (*Pipeline, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.pipelines[id]
	return p, ok
}

// Delete removes the pipeline with the given id and returns true if it existed.
func (s *Service) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.pipelines[id]
	if ok {
		delete(s.pipelines, id)
	}
	return ok
}

// List returns a snapshot of all current pipelines keyed by id.
func (s *Service) List() map[string]*Pipeline {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]*Pipeline, len(s.pipelines))
	for k, v := range s.pipelines {
		result[k] = v
	}
	return result
}
