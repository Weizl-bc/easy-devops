package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/crypto"
	"github.com/Weizl-bc/easy-devops/internal/model"
)

func (s *Store) scanNotification(row interface{ Scan(dest ...any) error }) (*model.NotificationChannel, error) {
	var c model.NotificationChannel
	var secretEnc, cAt, uAt string
	var enabled int
	err := row.Scan(&c.ID, &c.Name, &c.Type, &c.URL, &secretEnc, &enabled, &cAt, &uAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	c.Enabled = enabled == 1
	if secretEnc != "" {
		if plain, err := crypto.DecryptString(s.encKey, secretEnc); err == nil {
			c.Secret = plain
		}
		c.HasSecret = true
	}
	c.CreatedAt = parseTime(cAt)
	c.UpdatedAt = parseTime(uAt)
	return &c, nil
}

func (s *Store) ListNotificationChannels() ([]model.NotificationChannel, error) {
	rows, err := s.db.Query(`SELECT id, name, type, url, secret_enc, enabled, created_at, updated_at FROM notification_channels ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.NotificationChannel, 0)
	for rows.Next() {
		c, err := s.scanNotification(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (s *Store) GetNotificationChannel(id string) (*model.NotificationChannel, error) {
	row := s.db.QueryRow(`SELECT id, name, type, url, secret_enc, enabled, created_at, updated_at FROM notification_channels WHERE id = ?`, id)
	return s.scanNotification(row)
}

func (s *Store) CreateNotificationChannel(req model.NotificationUpsertRequest) (*model.NotificationChannel, error) {
	name := strings.TrimSpace(req.Name)
	url := strings.TrimSpace(req.URL)
	if name == "" || url == "" {
		return nil, fmt.Errorf("name and url are required")
	}
	typ := req.Type
	switch typ {
	case model.NotifyWebhook, model.NotifyDingTalk, model.NotifyFeishu, model.NotifyWeCom:
	default:
		return nil, fmt.Errorf("invalid notification type: %s", typ)
	}
	var secretEnc string
	var err error
	if req.Secret != "" {
		secretEnc, err = crypto.EncryptString(s.encKey, req.Secret)
		if err != nil {
			return nil, err
		}
	}
	id := "ntf_" + crypto.RandomHex(6)
	nowStr := formatTime(time.Now())
	_, err = s.db.Exec(
		`INSERT INTO notification_channels (id, name, type, url, secret_enc, enabled, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, name, typ, url, secretEnc, boolToInt(req.Enabled), nowStr, nowStr,
	)
	if err != nil {
		return nil, err
	}
	return s.GetNotificationChannel(id)
}

func (s *Store) UpdateNotificationChannel(id string, req model.NotificationUpsertRequest) (*model.NotificationChannel, error) {
	existing, err := s.GetNotificationChannel(id)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	url := strings.TrimSpace(req.URL)
	if name == "" || url == "" {
		return nil, fmt.Errorf("name and url are required")
	}
	typ := req.Type
	switch typ {
	case model.NotifyWebhook, model.NotifyDingTalk, model.NotifyFeishu, model.NotifyWeCom:
	default:
		typ = existing.Type
	}
	var secretEnc string
	if !req.ClearSecret {
		secVal := existing.Secret
		if req.Secret != "" {
			secVal = req.Secret
		}
		if secVal != "" {
			secretEnc, err = crypto.EncryptString(s.encKey, secVal)
			if err != nil {
				return nil, err
			}
		}
	}
	_, err = s.db.Exec(
		`UPDATE notification_channels SET name = ?, type = ?, url = ?, secret_enc = ?, enabled = ?, updated_at = ? WHERE id = ?`,
		name, typ, url, secretEnc, boolToInt(req.Enabled), formatTime(time.Now()), id,
	)
	if err != nil {
		return nil, err
	}
	return s.GetNotificationChannel(id)
}

func (s *Store) DeleteNotificationChannel(id string) error {
	res, err := s.db.Exec(`DELETE FROM notification_channels WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return ErrNotFound
	}
	return nil
}
