package store

import (
	"database/sql"
	"errors"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/model"
)

func (s *Store) HasUsers() (bool, error) {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM users`).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Store) CreateUser(username, passwordHash string) (*model.User, error) {
	now := time.Now().UTC()
	nowStr := formatTime(now)
	res, err := s.db.Exec(
		`INSERT INTO users (username, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		username, passwordHash, nowStr, nowStr,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &model.User{
		ID:           id,
		Username:     username,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

func (s *Store) GetUserByUsername(username string) (*model.User, error) {
	var u model.User
	var cAt, uAt string
	err := s.db.QueryRow(
		`SELECT id, username, password_hash, created_at, updated_at FROM users WHERE username = ?`,
		username,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &cAt, &uAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.CreatedAt = parseTime(cAt)
	u.UpdatedAt = parseTime(uAt)
	return &u, nil
}

func (s *Store) GetUserByID(id int64) (*model.User, error) {
	var u model.User
	var cAt, uAt string
	err := s.db.QueryRow(
		`SELECT id, username, password_hash, created_at, updated_at FROM users WHERE id = ?`,
		id,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &cAt, &uAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.CreatedAt = parseTime(cAt)
	u.UpdatedAt = parseTime(uAt)
	return &u, nil
}

func (s *Store) UpdateUserPassword(id int64, passwordHash string) error {
	now := formatTime(time.Now())
	_, err := s.db.Exec(
		`UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`,
		passwordHash, now, id,
	)
	return err
}
