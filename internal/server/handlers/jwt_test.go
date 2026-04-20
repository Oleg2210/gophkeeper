package handlers

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testSecret = "super-secret-key"
	testUserID = "user-123"
)

func newTestService(ttl time.Duration) *JWTService {
	return NewJWTService(testSecret, ttl)
}

func TestGenerate_Success(t *testing.T) {
	svc := newTestService(time.Hour)

	token, err := svc.Generate(testUserID)

	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestValidate_Success(t *testing.T) {
	svc := newTestService(time.Hour)

	token, err := svc.Generate(testUserID)
	require.NoError(t, err)

	userID, err := svc.Validate(token)

	require.NoError(t, err)
	assert.Equal(t, testUserID, userID)
}

func TestValidate_ExpiredToken(t *testing.T) {
	svc := newTestService(-time.Second)

	token, err := svc.Generate(testUserID)
	require.NoError(t, err)

	_, err = svc.Validate(token)

	assert.Error(t, err)
}

func TestValidate_InvalidSignature(t *testing.T) {
	svc := newTestService(time.Hour)
	otherSvc := NewJWTService("other-secret", time.Hour)

	token, err := otherSvc.Generate(testUserID)
	require.NoError(t, err)

	_, err = svc.Validate(token)

	assert.Error(t, err)
}

func TestValidate_MalformedToken(t *testing.T) {
	svc := newTestService(time.Hour)

	_, err := svc.Validate("not.a.valid.token")

	assert.Error(t, err)
}

func TestValidate_WrongSigningMethod(t *testing.T) {
	svc := newTestService(time.Hour)

	claims := Claims{
		UserID: testUserID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS384, claims)
	tokenStr, err := token.SignedString([]byte(testSecret))
	require.NoError(t, err)

	_, err = svc.Validate(tokenStr)

	assert.Error(t, err)
}

func TestValidate_EmptyUserID(t *testing.T) {
	svc := newTestService(time.Hour)

	now := time.Now()
	claims := Claims{
		UserID: "",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(svc.secret)
	require.NoError(t, err)

	_, err = svc.Validate(tokenStr)

	assert.ErrorContains(t, err, "empty user id")
}
