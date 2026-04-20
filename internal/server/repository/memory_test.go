package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Oleg2210/gophkeeper/internal/models"
	"github.com/Oleg2210/gophkeeper/internal/server/service"
)

var ctx = context.Background()

func newUser(id, login string) *models.User {
	return &models.User{
		ID:           id,
		Login:        login,
		PasswordHash: "hash",
		CreatedAt:    time.Now(),
	}
}

func newSecret(id, userID string) *models.Secret {
	return &models.Secret{
		ID:        id,
		UserID:    userID,
		Name:      "test-secret",
		Type:      "text",
		Payload:   []byte("payload"),
		UpdatedAt: time.Now(),
	}
}

func TestCreateUser_Success(t *testing.T) {
	s := NewMemoryStorage()
	user := newUser("id-1", "alice")

	err := s.CreateUser(ctx, user)

	require.NoError(t, err)
}

func TestCreateUser_DuplicateLogin(t *testing.T) {
	s := NewMemoryStorage()
	user := newUser("id-1", "alice")

	require.NoError(t, s.CreateUser(ctx, user))
	err := s.CreateUser(ctx, newUser("id-2", "alice"))

	assert.Error(t, err)
}

func TestGetUserByLogin_Success(t *testing.T) {
	s := NewMemoryStorage()
	user := newUser("id-1", "alice")
	require.NoError(t, s.CreateUser(ctx, user))

	got, err := s.GetUserByLogin(ctx, "alice")

	require.NoError(t, err)
	assert.Equal(t, user, got)
}

func TestGetUserByLogin_NotFound(t *testing.T) {
	s := NewMemoryStorage()

	_, err := s.GetUserByLogin(ctx, "nobody")

	assert.ErrorIs(t, err, service.ErrUserNotFound)
}

func TestGetUserByID_Success(t *testing.T) {
	s := NewMemoryStorage()
	user := newUser("id-1", "alice")
	require.NoError(t, s.CreateUser(ctx, user))

	got, err := s.GetUserByID(ctx, "id-1")

	require.NoError(t, err)
	assert.Equal(t, user, got)
}

func TestGetUserByID_NotFound(t *testing.T) {
	s := NewMemoryStorage()

	_, err := s.GetUserByID(ctx, "nonexistent")

	assert.ErrorIs(t, err, service.ErrUserNotFound)
}

func TestSaveAndGetSecret_Success(t *testing.T) {
	s := NewMemoryStorage()
	sec := newSecret("sec-1", "user-1")

	require.NoError(t, s.SaveSecret(ctx, sec))

	got, err := s.GetSecretByID(ctx, "sec-1", "user-1")

	require.NoError(t, err)
	assert.Equal(t, sec, got)
}

func TestGetSecretByID_NotFound(t *testing.T) {
	s := NewMemoryStorage()

	_, err := s.GetSecretByID(ctx, "nonexistent", "user-1")

	assert.ErrorIs(t, err, service.ErrSecretNotFound)
}

func TestGetSecretByID_WrongUser(t *testing.T) {
	s := NewMemoryStorage()
	require.NoError(t, s.SaveSecret(ctx, newSecret("sec-1", "user-1")))

	_, err := s.GetSecretByID(ctx, "sec-1", "user-2")

	assert.ErrorIs(t, err, service.ErrSecretNotFound)
}

func TestGetSecretsByUserID_Success(t *testing.T) {
	s := NewMemoryStorage()
	require.NoError(t, s.SaveSecret(ctx, newSecret("sec-1", "user-1")))
	require.NoError(t, s.SaveSecret(ctx, newSecret("sec-2", "user-1")))
	require.NoError(t, s.SaveSecret(ctx, newSecret("sec-3", "user-2")))

	result, err := s.GetSecretsByUserID(ctx, "user-1")

	require.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestGetSecretsByUserID_Empty(t *testing.T) {
	s := NewMemoryStorage()

	result, err := s.GetSecretsByUserID(ctx, "user-1")

	require.NoError(t, err)
	assert.Empty(t, result)
}

func TestUpdateSecret_Success(t *testing.T) {
	s := NewMemoryStorage()
	sec := newSecret("sec-1", "user-1")
	require.NoError(t, s.SaveSecret(ctx, sec))

	updated := newSecret("sec-1", "user-1")
	updated.Name = "updated-name"

	err := s.UpdateSecret(ctx, updated)

	require.NoError(t, err)
	got, _ := s.GetSecretByID(ctx, "sec-1", "user-1")
	assert.Equal(t, "updated-name", got.Name)
}

func TestUpdateSecret_NotFound(t *testing.T) {
	s := NewMemoryStorage()

	err := s.UpdateSecret(ctx, newSecret("nonexistent", "user-1"))

	assert.ErrorIs(t, err, service.ErrSecretNotFound)
}

func TestDeleteSecret_Success(t *testing.T) {
	s := NewMemoryStorage()
	require.NoError(t, s.SaveSecret(ctx, newSecret("sec-1", "user-1")))

	err := s.DeleteSecret(ctx, "sec-1", "user-1")

	require.NoError(t, err)
	_, err = s.GetSecretByID(ctx, "sec-1", "user-1")
	assert.ErrorIs(t, err, service.ErrSecretNotFound)
}

func TestDeleteSecret_NotFound(t *testing.T) {
	s := NewMemoryStorage()

	err := s.DeleteSecret(ctx, "nonexistent", "user-1")

	assert.ErrorIs(t, err, service.ErrSecretNotFound)
}

func TestDeleteSecret_WrongUser(t *testing.T) {
	s := NewMemoryStorage()
	require.NoError(t, s.SaveSecret(ctx, newSecret("sec-1", "user-1")))

	err := s.DeleteSecret(ctx, "sec-1", "user-2")

	assert.ErrorIs(t, err, service.ErrSecretNotFound)
}
