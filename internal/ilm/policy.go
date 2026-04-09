package ilm

import (
	"encoding/json"
	"fmt"
	"sync"
)

// Phase represents a single lifecycle phase (hot, warm, cold, delete, etc.).
type Phase struct {
	MinAge  string                 `json:"min_age,omitempty"`
	Actions map[string]interface{} `json:"actions"`
}

// Policy represents an ILM policy definition.
type Policy struct {
	ID     string             `json:"id"`
	Phases map[string]*Phase  `json:"phases"`
}

// Service manages ILM policies.
type Service struct {
	mu       sync.RWMutex
	policies map[string]*Policy
}

// NewService creates a new ILM Service.
func NewService() *Service {
	return &Service{
		policies: make(map[string]*Policy),
	}
}

// Put parses and stores a policy. The raw bytes must be a JSON object of the form:
//
//	{"policy": {"phases": {"hot": {"actions": {...}}, "delete": {"min_age": "30d", "actions": {"delete": {}}}}}}
func (s *Service) Put(id string, raw []byte) error {
	var wrapper struct {
		Policy struct {
			Phases map[string]json.RawMessage `json:"phases"`
		} `json:"policy"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return fmt.Errorf("parse ILM policy: %w", err)
	}

	phases := make(map[string]*Phase, len(wrapper.Policy.Phases))
	for phaseName, phaseRaw := range wrapper.Policy.Phases {
		var phaseData struct {
			MinAge  string                 `json:"min_age"`
			Actions map[string]interface{} `json:"actions"`
		}
		if err := json.Unmarshal(phaseRaw, &phaseData); err != nil {
			return fmt.Errorf("parse phase [%s]: %w", phaseName, err)
		}
		phases[phaseName] = &Phase{
			MinAge:  phaseData.MinAge,
			Actions: phaseData.Actions,
		}
	}

	policy := &Policy{
		ID:     id,
		Phases: phases,
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.policies[id] = policy
	return nil
}

// Get retrieves a policy by ID.
func (s *Service) Get(id string) (*Policy, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.policies[id]
	return p, ok
}

// Delete removes a policy by ID. Returns true if the policy existed.
func (s *Service) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policies[id]; !ok {
		return false
	}
	delete(s.policies, id)
	return true
}

// List returns a copy of all policies keyed by ID.
func (s *Service) List() map[string]*Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]*Policy, len(s.policies))
	for k, v := range s.policies {
		result[k] = v
	}
	return result
}
