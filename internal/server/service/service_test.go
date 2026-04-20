package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Oleg2210/gophkeeper/internal/models"
	"github.com/Oleg2210/gophkeeper/internal/server/repository"
	"github.com/Oleg2210/gophkeeper/internal/server/service"
)

func TestRegister(t *testing.T) {
	storage := repository.NewMemoryStorage()
	svc := service.New(storage)

	ctx := context.Background()

	user, err := svc.Register(ctx, "oleg", "password")
	require.NoError(t, err)
	require.NotNil(t, user)
	require.Equal(t, "oleg", user.Login)

	_, err = svc.Register(ctx, "oleg", "password")
	require.Error(t, err)
	require.ErrorIs(t, err, service.ErrUserAlreadyExists)
}

func TestAuthenticate(t *testing.T) {
	storage := repository.NewMemoryStorage()
	svc := service.New(storage)

	ctx := context.Background()

	_, err := svc.Register(ctx, "oleg", "password")
	require.NoError(t, err)

	user, err := svc.Authenticate(ctx, "oleg", "password")
	require.NoError(t, err)
	require.Equal(t, "oleg", user.Login)

	_, err = svc.Authenticate(ctx, "oleg", "wrong")
	require.ErrorIs(t, err, service.ErrInvalidPassword)

	_, err = svc.Authenticate(ctx, "nope", "password")
	require.ErrorIs(t, err, service.ErrUserNotFound)
}

func TestSecretsFlow(t *testing.T) {
	storage := repository.NewMemoryStorage()
	svc := service.New(storage)
	ctx := context.Background()

	user, _ := svc.Register(ctx, "oleg", "password")

	secret := &models.Secret{
		Name:    "test",
		Type:    models.SecretTypeText,
		Payload: []byte("secret-data"),
		Meta:    "meta",
	}

	created, err := svc.AddSecret(ctx, user.ID, secret)
	require.NoError(t, err)
	require.NotEmpty(t, created.ID)
	require.Equal(t, user.ID, created.UserID)

	list, err := svc.GetSecrets(ctx, user.ID)
	require.NoError(t, err)
	require.Len(t, list, 1)

	got, err := svc.GetSecret(ctx, created.ID, user.ID)
	require.NoError(t, err)
	require.Equal(t, created.ID, got.ID)
	require.Equal(t, "test", got.Name)
}

func TestUpdateSecret(t *testing.T) {
	storage := repository.NewMemoryStorage()
	svc := service.New(storage)
	ctx := context.Background()

	user, _ := svc.Register(ctx, "oleg", "password")

	secret := &models.Secret{
		Name:    "old",
		Type:    models.SecretTypeText,
		Payload: []byte("data"),
	}

	created, _ := svc.AddSecret(ctx, user.ID, secret)

	created.Name = "new"

	updated, err := svc.UpdateSecret(ctx, created, user.ID)
	require.NoError(t, err)
	require.Equal(t, "new", updated.Name)
	require.Equal(t, user.ID, updated.UserID)
}

func TestDeleteSecret(t *testing.T) {
	storage := repository.NewMemoryStorage()
	svc := service.New(storage)
	ctx := context.Background()

	user, _ := svc.Register(ctx, "oleg", "password")

	secret := &models.Secret{
		Name:    "test",
		Type:    models.SecretTypeText,
		Payload: []byte("data"),
	}

	created, _ := svc.AddSecret(ctx, user.ID, secret)

	err := svc.DeleteSecret(ctx, created.ID, user.ID)
	require.NoError(t, err)

	_, err = svc.GetSecret(ctx, created.ID, user.ID)
	require.ErrorIs(t, err, service.ErrSecretNotFound)
}
