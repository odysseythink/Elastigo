package analysis

import "sync"

// AnalyzerInterface is the common interface for all analyzers in the registry.
type AnalyzerInterface interface {
	Analyze(text string) []Token
}

// BuiltinAnalyzer wraps the package-level Analyze function for a named built-in analyzer.
type BuiltinAnalyzer struct {
	Name string
}

func (b BuiltinAnalyzer) Analyze(text string) []Token {
	return Analyze(text, b.Name)
}

// Registry stores named analyzers (both built-in and custom).
type Registry struct {
	mu        sync.RWMutex
	analyzers map[string]AnalyzerInterface
}

// NewRegistry creates a Registry pre-populated with the built-in analyzers.
func NewRegistry() *Registry {
	r := &Registry{
		analyzers: make(map[string]AnalyzerInterface),
	}
	for _, name := range []string{"standard", "whitespace", "simple", "keyword"} {
		r.analyzers[name] = BuiltinAnalyzer{Name: name}
	}
	return r
}

// RegisterCustom builds a CustomAnalyzer from cfg and stores it under name.
func (r *Registry) RegisterCustom(name string, cfg CustomAnalyzerConfig) {
	ca := NewCustomAnalyzer(cfg)
	r.mu.Lock()
	r.analyzers[name] = ca
	r.mu.Unlock()
}

// Get returns the named analyzer and whether it was found.
func (r *Registry) Get(name string) (AnalyzerInterface, bool) {
	r.mu.RLock()
	a, ok := r.analyzers[name]
	r.mu.RUnlock()
	return a, ok
}
