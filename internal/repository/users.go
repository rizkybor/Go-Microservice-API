package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"example.com/jcdservice/internal/models"
)

// Migrate creates required tables if they do not exist.
// If you already have a Migrate implementation elsewhere, merge accordingly.
func (p *Postgres) Migrate() error {
	if p == nil || p.DB == nil {
		return fmt.Errorf("database not initialized")
	}

	tx, err := p.DB.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			email TEXT NOT NULL UNIQUE,
			password TEXT NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
		);`,
		`CREATE TABLE IF NOT EXISTS token_blacklist (
			token TEXT PRIMARY KEY,
			expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
		);`,
		`CREATE TABLE IF NOT EXISTS products (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			price NUMERIC(12,2) NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
		);`,
	}

	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migrate exec: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("migrate commit: %w", err)
	}
	return nil
}

// CreateUser inserts a new user into the users table.
// It fills u.ID with a UUID if empty.
func (p *Postgres) CreateUser(u *models.User) error {
	if p == nil || p.DB == nil {
		return sql.ErrConnDone
	}
	if u == nil {
		return fmt.Errorf("user is nil")
	}

	if u.ID == "" {
		u.ID = uuid.New().String()
	}

	_, err := p.DB.Exec(`
		INSERT INTO users (id, email, password, created_at)
		VALUES ($1, $2, $3, $4)
	`, u.ID, u.Email, u.Password, time.Now().UTC())
	if err != nil {
		return err
	}
	return nil
}

// GetUserByEmail returns user by email or (nil, nil) if not found.
func (p *Postgres) GetUserByEmail(email string) (*models.User, error) {
	if p == nil || p.DB == nil {
		return nil, sql.ErrConnDone
	}
	row := p.DB.QueryRow(`
		SELECT id, email, password, created_at FROM users WHERE email = $1
	`, email)

	var u models.User
	var createdAt sql.NullTime
	if err := row.Scan(&u.ID, &u.Email, &u.Password, &createdAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if createdAt.Valid {
		u.CreatedAt = createdAt.Time
	}
	return &u, nil
}

// ListUsers returns all users ordered by created_at desc.
func (p *Postgres) ListUsers() ([]models.User, error) {
	if p == nil || p.DB == nil {
		return nil, sql.ErrConnDone
	}

	rows, err := p.DB.Query(`
		SELECT id, email, password, created_at
		FROM users
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.User
	for rows.Next() {
		var u models.User
		var createdAt sql.NullTime
		if err := rows.Scan(&u.ID, &u.Email, &u.Password, &createdAt); err != nil {
			return nil, err
		}
		if createdAt.Valid {
			u.CreatedAt = createdAt.Time
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
