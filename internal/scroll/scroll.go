package scroll

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/odysseythink/Elastigo/internal/search"
)

// ScrollContext holds all hits for a scroll session and tracks the current position.
type ScrollContext struct {
	hits      []search.Hit
	pos       int
	size      int
	expiresAt time.Time
}

// NextBatch returns the next batch of hits and advances the position cursor.
func (sc *ScrollContext) NextBatch() []search.Hit {
	if sc.pos >= len(sc.hits) {
		return []search.Hit{}
	}
	end := sc.pos + sc.size
	if end > len(sc.hits) {
		end = len(sc.hits)
	}
	batch := sc.hits[sc.pos:end]
	sc.pos = end
	return batch
}

// Store is a thread-safe map of scroll ID to ScrollContext with background TTL cleanup.
type Store struct {
	mu       sync.Mutex
	contexts map[string]*ScrollContext
	stopCh   chan struct{}
}

// NewStore creates a new Store and starts the background cleanup goroutine.
func NewStore() *Store {
	s := &Store{
		contexts: make(map[string]*ScrollContext),
		stopCh:   make(chan struct{}),
	}
	go s.backgroundCleanup()
	return s
}

func (s *Store) backgroundCleanup() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.Cleanup()
		case <-s.stopCh:
			return
		}
	}
}

// Create stores a new scroll context and returns a random hex scroll ID.
func (s *Store) Create(hits []search.Hit, size int, ttl time.Duration) string {
	id := randomHexID()
	ctx := &ScrollContext{
		hits:      hits,
		pos:       0,
		size:      size,
		expiresAt: time.Now().Add(ttl),
	}
	s.mu.Lock()
	s.contexts[id] = ctx
	s.mu.Unlock()
	return id
}

// Get returns the scroll context for the given ID if it exists and has not expired.
func (s *Store) Get(id string) (*ScrollContext, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ctx, ok := s.contexts[id]
	if !ok {
		return nil, false
	}
	if time.Now().After(ctx.expiresAt) {
		delete(s.contexts, id)
		return nil, false
	}
	return ctx, true
}

// Delete removes a scroll context from the store.
func (s *Store) Delete(id string) {
	s.mu.Lock()
	delete(s.contexts, id)
	s.mu.Unlock()
}

// ExtendTTL resets the expiry time for the given scroll ID.
func (s *Store) ExtendTTL(id string, ttl time.Duration) {
	s.mu.Lock()
	if ctx, ok := s.contexts[id]; ok {
		ctx.expiresAt = time.Now().Add(ttl)
	}
	s.mu.Unlock()
}

// Cleanup removes all expired scroll contexts.
func (s *Store) Cleanup() {
	now := time.Now()
	s.mu.Lock()
	for id, ctx := range s.contexts {
		if now.After(ctx.expiresAt) {
			delete(s.contexts, id)
		}
	}
	s.mu.Unlock()
}

// Close stops the background cleanup goroutine.
func (s *Store) Close() {
	close(s.stopCh)
}

func randomHexID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
