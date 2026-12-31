package store

import (
	"database/sql"
	"errors"
	"os"
	"sort"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/model"
)

func (s *Store) CreateArtifact(a *model.Artifact) error {
	var exp any
	if a.ExpiresAt != nil {
		exp = formatTime(*a.ExpiresAt)
	}
	_, err := s.db.Exec(
		`INSERT INTO artifacts (id, token, filename, storage_path, size_bytes, sha256, source, execution_id, pinned, expires_at, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.Token, a.Filename, a.StoragePath, a.SizeBytes, a.SHA256, a.Source, a.ExecutionID, boolToInt(a.Pinned), exp, formatTime(a.CreatedAt),
	)
	return err
}

func (s *Store) scanArtifact(row interface{ Scan(dest ...any) error }) (*model.Artifact, error) {
	var a model.Artifact
	var pinned int
	var exp sql.NullString
	var cAt string
	err := row.Scan(&a.ID, &a.Token, &a.Filename, &a.StoragePath, &a.SizeBytes, &a.SHA256, &a.Source, &a.ExecutionID, &pinned, &exp, &cAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.Pinned = pinned == 1
	a.ExpiresAt = parseNullTime(exp)
	a.CreatedAt = parseTime(cAt)
	return &a, nil
}

const artifactCols = `id, token, filename, storage_path, size_bytes, sha256, source, execution_id, pinned, expires_at, created_at`

func (s *Store) ListArtifacts() ([]model.Artifact, error) {
	rows, err := s.db.Query(`SELECT ` + artifactCols + ` FROM artifacts ORDER BY pinned DESC, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Artifact, 0)
	for rows.Next() {
		a, err := s.scanArtifact(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (s *Store) ListArtifactsByExecution(execID string) ([]model.Artifact, error) {
	rows, err := s.db.Query(`SELECT `+artifactCols+` FROM artifacts WHERE execution_id = ? ORDER BY created_at ASC`, execID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Artifact, 0)
	for rows.Next() {
		a, err := s.scanArtifact(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (s *Store) GetArtifact(id string) (*model.Artifact, error) {
	row := s.db.QueryRow(`SELECT `+artifactCols+` FROM artifacts WHERE id = ?`, id)
	return s.scanArtifact(row)
}

func (s *Store) GetArtifactByTokenAndName(token, filename string) (*model.Artifact, error) {
	row := s.db.QueryRow(`SELECT `+artifactCols+` FROM artifacts WHERE token = ? AND filename = ?`, token, filename)
	return s.scanArtifact(row)
}

func (s *Store) SetArtifactPinned(id string, pinned bool) (*model.Artifact, error) {
	res, err := s.db.Exec(`UPDATE artifacts SET pinned = ? WHERE id = ?`, boolToInt(pinned), id)
	if err != nil {
		return nil, err
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return nil, ErrNotFound
	}
	return s.GetArtifact(id)
}

func (s *Store) DeleteArtifact(id string) error {
	a, err := s.GetArtifact(id)
	if err != nil {
		return err
	}
	if a.StoragePath != "" {
		_ = os.Remove(a.StoragePath)
	}
	_, err = s.db.Exec(`DELETE FROM artifacts WHERE id = ?`, id)
	return err
}

func (s *Store) ArtifactStats() (totalBytes int64, count int, err error) {
	err = s.db.QueryRow(`SELECT COALESCE(SUM(size_bytes), 0), COUNT(1) FROM artifacts`).Scan(&totalBytes, &count)
	return
}

// CleanupArtifacts removes expired unpinned artifacts and then oldest unpinned artifacts exceeding maxMB.
func (s *Store) CleanupArtifacts(maxMB int64) (removed int, freedBytes int64) {
	now := time.Now().UTC()
	all, err := s.ListArtifacts()
	if err != nil {
		return 0, 0
	}
	var kept []model.Artifact
	var totalBytes int64
	for _, a := range all {
		expired := !a.Pinned && a.ExpiresAt != nil && now.After(*a.ExpiresAt)
		if expired {
			if a.StoragePath != "" {
				_ = os.Remove(a.StoragePath)
			}
			_, _ = s.db.Exec(`DELETE FROM artifacts WHERE id = ?`, a.ID)
			removed++
			freedBytes += a.SizeBytes
			continue
		}
		kept = append(kept, a)
		totalBytes += a.SizeBytes
	}

	limit := maxMB * 1024 * 1024
	if limit > 0 && totalBytes > limit {
		// Sort oldest first
		sort.Slice(kept, func(i, j int) bool {
			return kept[i].CreatedAt.Before(kept[j].CreatedAt)
		})
		for _, a := range kept {
			if totalBytes <= limit {
				break
			}
			if a.Pinned {
				continue
			}
			if a.StoragePath != "" {
				_ = os.Remove(a.StoragePath)
			}
			_, _ = s.db.Exec(`DELETE FROM artifacts WHERE id = ?`, a.ID)
			totalBytes -= a.SizeBytes
			removed++
			freedBytes += a.SizeBytes
		}
	}
	return removed, freedBytes
}
