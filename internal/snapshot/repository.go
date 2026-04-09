package snapshot

import (
	"fmt"
	"os"
	"sync"
)

// Repository holds metadata for a snapshot repository.
type Repository struct {
	Name     string
	Type     string
	Location string
}

// RepositoryService manages snapshot repositories.
type RepositoryService struct {
	mu    sync.RWMutex
	repos map[string]*Repository
}

// NewRepositoryService creates a new RepositoryService.
func NewRepositoryService() *RepositoryService {
	return &RepositoryService{
		repos: make(map[string]*Repository),
	}
}

// Register creates a repository. For "fs" type repositories the location
// directory is created on disk.
func (s *RepositoryService) Register(name, repoType string, settings map[string]interface{}) error {
	location := ""
	if loc, ok := settings["location"]; ok {
		if l, ok := loc.(string); ok {
			location = l
		}
	}

	if repoType == "fs" {
		if location == "" {
			return fmt.Errorf("repository [%s]: settings.location is required for fs type", name)
		}
		if err := os.MkdirAll(location, 0o755); err != nil {
			return fmt.Errorf("create repository directory [%s]: %w", location, err)
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.repos[name] = &Repository{
		Name:     name,
		Type:     repoType,
		Location: location,
	}
	return nil
}

// Get returns the repository with the given name. Returns nil, false if not found.
func (s *RepositoryService) Get(name string) (*Repository, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.repos[name]
	return r, ok
}

// Delete removes a repository by name. Returns false if it did not exist.
func (s *RepositoryService) Delete(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.repos[name]; !ok {
		return false
	}
	delete(s.repos, name)
	return true
}

// List returns a copy of all repositories.
func (s *RepositoryService) List() map[string]*Repository {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]*Repository, len(s.repos))
	for k, v := range s.repos {
		result[k] = v
	}
	return result
}
