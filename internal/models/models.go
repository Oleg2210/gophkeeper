package models

import "time"

type User struct {
	ID           string
	Login        string
	PasswordHash string
	CreatedAt    time.Time
}

type SecretType string

const (
	SecretTypeLoginPassword SecretType = "login_password"
	SecretTypeText          SecretType = "text"
	SecretTypeBinary        SecretType = "binary"
	SecretTypeCard          SecretType = "card"
	SecretTypeOTP           SecretType = "otp"
)

type Secret struct {
	ID        string
	UserID    string
	Name      string
	Type      SecretType
	Payload   []byte
	Meta      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
