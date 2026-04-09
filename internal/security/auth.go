package security

import (
	"crypto/sha256"
	"fmt"
	"sync"
)

// User represents a user with credentials and roles.
type User struct {
	Username     string
	PasswordHash string
	Roles        []string
}

// UserStore is a thread-safe store of users.
type UserStore struct {
	mu    sync.RWMutex
	users map[string]*User
}

// NewUserStore returns an initialized empty UserStore.
func NewUserStore() *UserStore {
	return &UserStore{
		users: make(map[string]*User),
	}
}

// hashPassword returns the hex-encoded SHA-256 hash of the password.
func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return fmt.Sprintf("%x", sum)
}

// AddUser adds or replaces a user in the store.
func (s *UserStore) AddUser(username, password string, roles []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := make([]string, len(roles))
	copy(r, roles)
	s.users[username] = &User{
		Username:     username,
		PasswordHash: hashPassword(password),
		Roles:        r,
	}
}

// DeleteUser removes a user from the store. Returns true if the user existed.
func (s *UserStore) DeleteUser(username string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[username]; !ok {
		return false
	}
	delete(s.users, username)
	return true
}

// Authenticate returns true if the username/password combination is valid.
func (s *UserStore) Authenticate(username, password string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[username]
	if !ok {
		return false
	}
	return u.PasswordHash == hashPassword(password)
}

// GetUser returns a copy of the user, or nil if not found.
func (s *UserStore) GetUser(username string) *User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[username]
	if !ok {
		return nil
	}
	copy := *u
	return &copy
}

// GetRoles returns the roles for the given user, or nil if not found.
func (s *UserStore) GetRoles(username string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[username]
	if !ok {
		return nil
	}
	r := make([]string, len(u.Roles))
	copy(r, u.Roles)
	return r
}

// ListUsers returns a slice of all usernames.
func (s *UserStore) ListUsers() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	names := make([]string, 0, len(s.users))
	for name := range s.users {
		names = append(names, name)
	}
	return names
}
