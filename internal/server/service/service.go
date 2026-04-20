// Package service содержит бизнес-логику приложения и интерфейс хранилища.
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/Oleg2210/gophkeeper/internal/models"
)

var (
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrUserNotFound      = errors.New("user not found")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrSecretNotFound    = errors.New("secret not found")
	ErrAccessDenied      = errors.New("access denied")
)

type Storage interface {
	CreateUser(ctx context.Context, user *models.User) error

	GetUserByLogin(ctx context.Context, login string) (*models.User, error)

	GetUserByID(ctx context.Context, id string) (*models.User, error)

	SaveSecret(ctx context.Context, secret *models.Secret) error

	GetSecretsByUserID(ctx context.Context, userID string) ([]*models.Secret, error)

	GetSecretByID(ctx context.Context, id, userID string) (*models.Secret, error)

	UpdateSecret(ctx context.Context, secret *models.Secret) error

	DeleteSecret(ctx context.Context, id, userID string) error
}

type Service struct {
	storage Storage
}

func New(storage Storage) *Service {
	return &Service{storage: storage}
}

// Register регистрирует нового пользователя.
// Проверяет, что пользователь с таким логином не существует,
// хэширует пароль и сохраняет пользователя в хранилище.
func (s *Service) Register(ctx context.Context, login, password string) (*models.User, error) {
	existing, err := s.storage.GetUserByLogin(ctx, login)
	if err != nil && !errors.Is(err, ErrUserNotFound) {
		return nil, fmt.Errorf("проверка пользователя: %w", err)
	}
	if existing != nil {
		return nil, ErrUserAlreadyExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("хэширование пароля: %w", err)
	}

	user := &models.User{
		ID:           uuid.New().String(),
		Login:        login,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
	}

	if err := s.storage.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("создание пользователя: %w", err)
	}

	return user, nil
}

// Authenticate выполняет аутентификацию пользователя по логину и паролю.
// Возвращает ErrUserNotFound, если пользователь не найден,
// и ErrInvalidPassword, если пароль неверный.
func (s *Service) Authenticate(ctx context.Context, login, password string) (*models.User, error) {
	user, err := s.storage.GetUserByLogin(ctx, login)
	if err != nil || user == nil {
		return nil, ErrUserNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidPassword
	}

	return user, nil
}

// AddSecret создаёт новый секрет для пользователя.
// Генерирует ID, устанавливает временные метки и сохраняет в хранилище.
func (s *Service) AddSecret(ctx context.Context, userID string, secret *models.Secret) (*models.Secret, error) {
	now := time.Now()
	secret.ID = uuid.New().String()
	secret.UserID = userID
	secret.CreatedAt = now
	secret.UpdatedAt = now

	if err := s.storage.SaveSecret(ctx, secret); err != nil {
		return nil, err
	}

	return secret, nil
}

// GetSecrets возвращает список всех секретов пользователя.
func (s *Service) GetSecrets(ctx context.Context, userID string) ([]*models.Secret, error) {
	return s.storage.GetSecretsByUserID(ctx, userID)
}

// GetSecret возвращает секрет по ID, проверяя принадлежность пользователю.
// Возвращает ErrSecretNotFound, если секрет не найден или доступ запрещён.
func (s *Service) GetSecret(ctx context.Context, id, userID string) (*models.Secret, error) {
	secret, err := s.storage.GetSecretByID(ctx, id, userID)
	if err != nil {
		return nil, ErrSecretNotFound
	}
	return secret, nil
}

// UpdateSecret обновляет существующий секрет пользователя.
// Проверяет, что секрет принадлежит пользователю.
// Обновляет UpdatedAt.
func (s *Service) UpdateSecret(ctx context.Context, secret *models.Secret, userID string) (*models.Secret, error) {
	existing, err := s.storage.GetSecretByID(ctx, secret.ID, userID)
	if err != nil || existing == nil {
		return nil, ErrSecretNotFound
	}

	secret.UserID = userID
	secret.UpdatedAt = time.Now()

	if err := s.storage.UpdateSecret(ctx, secret); err != nil {
		return nil, err
	}

	return secret, nil
}

// DeleteSecret удаляет секрет пользователя по ID.
// Возвращает ErrSecretNotFound, если секрет не найден или не принадлежит пользователю.
func (s *Service) DeleteSecret(ctx context.Context, id, userID string) error {
	existing, err := s.storage.GetSecretByID(ctx, id, userID)
	if err != nil || existing == nil {
		return ErrSecretNotFound
	}

	return s.storage.DeleteSecret(ctx, id, userID)
}
