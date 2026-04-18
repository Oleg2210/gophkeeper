package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/Oleg2210/gophkeeper/internal/models"
	"github.com/Oleg2210/gophkeeper/internal/server/service"
)

type MemoryStorage struct {
	mu      sync.RWMutex
	users   map[string]*models.User   // key = login
	secrets map[string]*models.Secret // key = id
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		users:   make(map[string]*models.User),
		secrets: make(map[string]*models.Secret),
	}
}

func (s *MemoryStorage) CreateUser(_ context.Context, user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[user.Login]; exists {
		return errors.New("user already exists")
	}

	s.users[user.Login] = user
	return nil
}

func (s *MemoryStorage) GetUserByLogin(_ context.Context, login string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[login]
	if !ok {
		return nil, service.ErrUserNotFound
	}

	return user, nil
}

func (s *MemoryStorage) GetUserByID(_ context.Context, id string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, u := range s.users {
		if u.ID == id {
			return u, nil
		}
	}

	return nil, service.ErrUserNotFound
}

func (s *MemoryStorage) SaveSecret(_ context.Context, secret *models.Secret) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.secrets[secret.ID] = secret
	return nil
}

func (s *MemoryStorage) GetSecretsByUserID(_ context.Context, userID string) ([]*models.Secret, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*models.Secret
	for _, sec := range s.secrets {
		if sec.UserID == userID {
			result = append(result, sec)
		}
	}

	return result, nil
}

func (s *MemoryStorage) GetSecretByID(_ context.Context, id, userID string) (*models.Secret, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sec, ok := s.secrets[id]
	if !ok || sec.UserID != userID {
		return nil, service.ErrSecretNotFound
	}

	return sec, nil
}

func (s *MemoryStorage) UpdateSecret(_ context.Context, secret *models.Secret) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.secrets[secret.ID]; !ok {
		return service.ErrSecretNotFound
	}

	s.secrets[secret.ID] = secret
	return nil
}

func (s *MemoryStorage) DeleteSecret(_ context.Context, id, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sec, ok := s.secrets[id]
	if !ok || sec.UserID != userID {
		return service.ErrSecretNotFound
	}

	delete(s.secrets, id)
	return nil
}
