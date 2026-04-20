package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/Oleg2210/gophkeeper/internal/models"
	"github.com/Oleg2210/gophkeeper/internal/server/service"
)

// DBStorage — реализация хранилища на основе PostgreSQL.
type DBStorage struct {
	db *sql.DB
}

// NewDBStorage открывает соединение с базой данных по DSN,
// проверяет доступность и применяет миграции.
func NewDBStorage(dsn string) (*DBStorage, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	if err := runMigrations(dsn); err != nil {
		return nil, err
	}

	return &DBStorage{db: db}, nil
}

// runMigrations применяет SQL-миграции из директории migrations/.
// Если изменений нет — не возвращает ошибку.
func runMigrations(dsn string) error {
	m, err := migrate.New("file://migrations", dsn)
	if err != nil {
		return err
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}

// Close закрывает соединение с базой данных.
func (s *DBStorage) Close() error {
	return s.db.Close()
}

// CreateUser сохраняет нового пользователя в БД.
// Возвращает service.ErrUserAlreadyExists при нарушении уникальности логина.
func (s *DBStorage) CreateUser(ctx context.Context, user *models.User) error {
	query := `
        INSERT INTO users (id, login, password_hash, created_at)
        VALUES ($1, $2, $3, $4)`

	_, err := s.db.ExecContext(ctx, query,
		user.ID, user.Login, user.PasswordHash, user.CreatedAt,
	)

	if err != nil && isUniqueViolation(err) {
		return service.ErrUserAlreadyExists
	}

	return err
}

// GetUserByLogin возвращает пользователя по логину.
// Возвращает service.ErrUserNotFound, если пользователь не найден.
func (s *DBStorage) GetUserByLogin(ctx context.Context, login string) (*models.User, error) {
	query := `
        SELECT id, login, password_hash, created_at
        FROM users WHERE login = $1`

	user := &models.User{}
	err := s.db.QueryRowContext(ctx, query, login).Scan(
		&user.ID, &user.Login, &user.PasswordHash, &user.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrUserNotFound
	}

	return user, err
}

// GetUserByID возвращает пользователя по уникальному идентификатору.
// Возвращает service.ErrUserNotFound, если пользователь не найден.
func (s *DBStorage) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	query := `
        SELECT id, login, password_hash, created_at
        FROM users WHERE id = $1`

	user := &models.User{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.Login, &user.PasswordHash, &user.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrUserNotFound
	}

	return user, err
}

// SaveSecret сохраняет новый секрет в БД.
func (s *DBStorage) SaveSecret(ctx context.Context, secret *models.Secret) error {
	query := `
        INSERT INTO secrets (id, user_id, name, type, payload, meta, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := s.db.ExecContext(ctx, query,
		secret.ID, secret.UserID, secret.Name, string(secret.Type),
		secret.Payload, secret.Meta, secret.CreatedAt, secret.UpdatedAt,
	)

	return err
}

// GetSecretsByUserID возвращает все секреты пользователя, отсортированные по дате обновления.
func (s *DBStorage) GetSecretsByUserID(ctx context.Context, userID string) ([]*models.Secret, error) {
	query := `
        SELECT id, user_id, name, type, payload, meta, created_at, updated_at
        FROM secrets WHERE user_id = $1
        ORDER BY updated_at DESC`

	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var secrets []*models.Secret
	for rows.Next() {
		sec := &models.Secret{}
		var secretType string

		if err := rows.Scan(
			&sec.ID, &sec.UserID, &sec.Name, &secretType,
			&sec.Payload, &sec.Meta, &sec.CreatedAt, &sec.UpdatedAt,
		); err != nil {
			return nil, err
		}

		sec.Type = models.SecretType(secretType)
		secrets = append(secrets, sec)
	}

	return secrets, rows.Err()
}

// GetSecretByID возвращает секрет по его ID с проверкой принадлежности пользователю.
// Возвращает service.ErrSecretNotFound, если секрет не найден или принадлежит другому пользователю.
func (s *DBStorage) GetSecretByID(ctx context.Context, id, userID string) (*models.Secret, error) {
	query := `
        SELECT id, user_id, name, type, payload, meta, created_at, updated_at
        FROM secrets WHERE id = $1 AND user_id = $2`

	sec := &models.Secret{}
	var secretType string

	err := s.db.QueryRowContext(ctx, query, id, userID).Scan(
		&sec.ID, &sec.UserID, &sec.Name, &secretType,
		&sec.Payload, &sec.Meta, &sec.CreatedAt, &sec.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrSecretNotFound
	}

	sec.Type = models.SecretType(secretType)
	return sec, err
}

// UpdateSecret обновляет поля существующего секрета.
// Возвращает service.ErrSecretNotFound, если секрет не найден или принадлежит другому пользователю.
func (s *DBStorage) UpdateSecret(ctx context.Context, secret *models.Secret) error {
	query := `
        UPDATE secrets
        SET name = $1, type = $2, payload = $3, meta = $4, updated_at = $5
        WHERE id = $6 AND user_id = $7`

	result, err := s.db.ExecContext(ctx, query,
		secret.Name, string(secret.Type), secret.Payload,
		secret.Meta, secret.UpdatedAt,
		secret.ID, secret.UserID,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return service.ErrSecretNotFound
	}

	return nil
}

// DeleteSecret удаляет секрет по ID с проверкой принадлежности пользователю.
// Возвращает service.ErrSecretNotFound, если секрет не найден или принадлежит другому пользователю.
func (s *DBStorage) DeleteSecret(ctx context.Context, id, userID string) error {
	query := `DELETE FROM secrets WHERE id = $1 AND user_id = $2`

	result, err := s.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return service.ErrSecretNotFound
	}

	return nil
}

// isUniqueViolation проверяет, является ли ошибка нарушением уникального ограничения PostgreSQL (код 23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
