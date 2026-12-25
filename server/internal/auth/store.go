package auth

import (
	"context"
	"sync"
)

// UserStore persists staff/admin accounts. Sessions and MFA challenges remain
// in the Service memory and are intentionally not persisted.
type UserStore interface {
	CreateUser(ctx context.Context, user User) error
	UpdateUser(ctx context.Context, user User) error
	GetUserByEmail(ctx context.Context, email string) (User, bool, error)
	GetUserByID(ctx context.Context, id string) (User, bool, error)
	ListUsers(ctx context.Context) ([]User, error)
}

// MemoryUserStore is the in-memory UserStore used when no database is set.
type MemoryUserStore struct {
	mu    sync.RWMutex
	byID  map[string]User
	email map[string]string // normalized email -> id
}

func NewMemoryUserStore() *MemoryUserStore {
	return &MemoryUserStore{byID: make(map[string]User), email: make(map[string]string)}
}

func (s *MemoryUserStore) CreateUser(_ context.Context, user User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.byID[user.ID]; exists {
		return ErrEmailTaken
	}
	if _, exists := s.email[user.Email]; exists {
		return ErrEmailTaken
	}
	s.byID[user.ID] = user
	s.email[user.Email] = user.ID
	return nil
}

func (s *MemoryUserStore) UpdateUser(_ context.Context, user User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.byID[user.ID]
	if !exists {
		return ErrUserNotFound
	}
	if current.Email != user.Email {
		if _, taken := s.email[user.Email]; taken {
			return ErrEmailTaken
		}
		delete(s.email, current.Email)
		s.email[user.Email] = user.ID
	}
	s.byID[user.ID] = user
	return nil
}

func (s *MemoryUserStore) GetUserByEmail(_ context.Context, email string) (User, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, exists := s.email[normalizeEmail(email)]
	if !exists {
		return User{}, false, nil
	}
	user, ok := s.byID[id]
	return user, ok, nil
}

func (s *MemoryUserStore) GetUserByID(_ context.Context, id string) (User, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, exists := s.byID[id]
	return user, exists, nil
}

func (s *MemoryUserStore) ListUsers(_ context.Context) ([]User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]User, 0, len(s.byID))
	for _, user := range s.byID {
		result = append(result, user)
	}
	return result, nil
}
