package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/crypto"
	"github.com/Weizl-bc/easy-devops/internal/model"
)

func (s *Store) scanNode(row interface{ Scan(dest ...any) error }) (*model.Node, error) {
	var n model.Node
	var tagsJSON, pwEnc, keyEnc, passEnc, cAt, uAt string
	var lastHB sql.NullString
	err := row.Scan(
		&n.ID, &n.Name, &n.Description, &n.Mode, &n.OSType, &n.Arch, &n.Hostname,
		&n.DefaultShell, &tagsJSON, &n.AgentToken,
		&n.SSHHost, &n.SSHPort, &n.SSHUser, &n.SSHAuthType,
		&pwEnc, &keyEnc, &passEnc, &lastHB, &n.AgentVersion, &cAt, &uAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(tagsJSON), &n.Tags)
	if n.Tags == nil {
		n.Tags = []string{}
	}
	if pwEnc != "" {
		if plain, err := crypto.DecryptString(s.encKey, pwEnc); err == nil {
			n.SSHPassword = plain
		}
		n.HasSSHPassword = true
	}
	if keyEnc != "" {
		if plain, err := crypto.DecryptString(s.encKey, keyEnc); err == nil {
			n.SSHPrivateKey = plain
		}
		n.HasSSHPrivateKey = true
	}
	if passEnc != "" {
		if plain, err := crypto.DecryptString(s.encKey, passEnc); err == nil {
			n.SSHPassphrase = plain
		}
		n.HasSSHPassphrase = true
	}
	n.LastHeartbeat = parseNullTime(lastHB)
	n.CreatedAt = parseTime(cAt)
	n.UpdatedAt = parseTime(uAt)
	if n.Mode == model.NodeModeLocal {
		n.Online = true
	}
	return &n, nil
}

const nodeSelectCols = `id, name, description, mode, os_type, arch, hostname, default_shell, tags_json, agent_token,
	ssh_host, ssh_port, ssh_user, ssh_auth_type, ssh_password_enc, ssh_private_key_enc, ssh_passphrase_enc,
	last_heartbeat, agent_version, created_at, updated_at`

func (s *Store) ListNodes() ([]model.Node, error) {
	rows, err := s.db.Query(`SELECT ` + nodeSelectCols + ` FROM nodes ORDER BY CASE WHEN mode = 'local' THEN 0 ELSE 1 END, created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Node, 0)
	for rows.Next() {
		n, err := s.scanNode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *n)
	}
	return out, rows.Err()
}

func (s *Store) GetNode(id string) (*model.Node, error) {
	row := s.db.QueryRow(`SELECT `+nodeSelectCols+` FROM nodes WHERE id = ?`, id)
	return s.scanNode(row)
}

func (s *Store) GetNodeByToken(token string) (*model.Node, error) {
	if strings.TrimSpace(token) == "" {
		return nil, ErrNotFound
	}
	row := s.db.QueryRow(`SELECT `+nodeSelectCols+` FROM nodes WHERE agent_token = ? AND mode = 'agent'`, token)
	return s.scanNode(row)
}

func normalizeTags(tags []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	return out
}

func (s *Store) CreateNode(req model.NodeUpsertRequest) (*model.Node, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("node name is required")
	}
	mode := req.Mode
	if mode != model.NodeModeAgent && mode != model.NodeModeSSH {
		return nil, fmt.Errorf("invalid node mode: %s", mode)
	}
	osType := strings.ToLower(strings.TrimSpace(req.OSType))
	if osType == "" {
		osType = "linux"
	}
	tags := normalizeTags(req.Tags)
	tagsJSON, _ := json.Marshal(tags)

	id := "node_" + crypto.RandomHex(6)
	now := time.Now().UTC()
	nowStr := formatTime(now)

	var agentToken, pwEnc, keyEnc, passEnc string
	if mode == model.NodeModeAgent {
		agentToken = "agt_" + crypto.RandomToken(24)
	}
	sshPort := req.SSHPort
	if sshPort <= 0 {
		sshPort = 22
	}
	authType := req.SSHAuthType
	if authType == "" {
		authType = "password"
	}
	var err error
	if req.SSHPassword != "" {
		pwEnc, err = crypto.EncryptString(s.encKey, req.SSHPassword)
		if err != nil {
			return nil, err
		}
	}
	if req.SSHPrivateKey != "" {
		keyEnc, err = crypto.EncryptString(s.encKey, req.SSHPrivateKey)
		if err != nil {
			return nil, err
		}
	}
	if req.SSHPassphrase != "" {
		passEnc, err = crypto.EncryptString(s.encKey, req.SSHPassphrase)
		if err != nil {
			return nil, err
		}
	}

	_, err = s.db.Exec(
		`INSERT INTO nodes (id, name, description, mode, os_type, arch, hostname, default_shell, tags_json, agent_token,
			ssh_host, ssh_port, ssh_user, ssh_auth_type, ssh_password_enc, ssh_private_key_enc, ssh_passphrase_enc,
			created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, '', '', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, name, strings.TrimSpace(req.Description), mode, osType, strings.TrimSpace(req.DefaultShell),
		string(tagsJSON), agentToken,
		strings.TrimSpace(req.SSHHost), sshPort, strings.TrimSpace(req.SSHUser), authType,
		pwEnc, keyEnc, passEnc, nowStr, nowStr,
	)
	if err != nil {
		return nil, err
	}
	return s.GetNode(id)
}

func (s *Store) UpdateNode(id string, req model.NodeUpsertRequest) (*model.Node, error) {
	existing, err := s.GetNode(id)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = existing.Name
	}
	osType := strings.ToLower(strings.TrimSpace(req.OSType))
	if osType == "" {
		osType = existing.OSType
	}
	tags := normalizeTags(req.Tags)
	tagsJSON, _ := json.Marshal(tags)

	sshPort := req.SSHPort
	if sshPort <= 0 {
		sshPort = existing.SSHPort
		if sshPort <= 0 {
			sshPort = 22
		}
	}
	authType := req.SSHAuthType
	if authType == "" {
		authType = existing.SSHAuthType
		if authType == "" {
			authType = "password"
		}
	}

	// Preserve existing secrets unless explicitly updated or cleared
	var pwEnc, keyEnc, passEnc string
	if !req.ClearPassword {
		pwVal := existing.SSHPassword
		if req.SSHPassword != "" {
			pwVal = req.SSHPassword
		}
		if pwVal != "" {
			pwEnc, err = crypto.EncryptString(s.encKey, pwVal)
			if err != nil {
				return nil, err
			}
		}
	}
	if !req.ClearKey {
		keyVal := existing.SSHPrivateKey
		if req.SSHPrivateKey != "" {
			keyVal = req.SSHPrivateKey
		}
		if keyVal != "" {
			keyEnc, err = crypto.EncryptString(s.encKey, keyVal)
			if err != nil {
				return nil, err
			}
		}
	}
	if !req.ClearPass {
		passVal := existing.SSHPassphrase
		if req.SSHPassphrase != "" {
			passVal = req.SSHPassphrase
		}
		if passVal != "" {
			passEnc, err = crypto.EncryptString(s.encKey, passVal)
			if err != nil {
				return nil, err
			}
		}
	}

	nowStr := formatTime(time.Now())
	_, err = s.db.Exec(
		`UPDATE nodes SET name = ?, description = ?, os_type = ?, default_shell = ?, tags_json = ?,
			ssh_host = ?, ssh_port = ?, ssh_user = ?, ssh_auth_type = ?,
			ssh_password_enc = ?, ssh_private_key_enc = ?, ssh_passphrase_enc = ?,
			updated_at = ?
		 WHERE id = ?`,
		name, strings.TrimSpace(req.Description), osType, strings.TrimSpace(req.DefaultShell), string(tagsJSON),
		strings.TrimSpace(req.SSHHost), sshPort, strings.TrimSpace(req.SSHUser), authType,
		pwEnc, keyEnc, passEnc, nowStr, id,
	)
	if err != nil {
		return nil, err
	}
	return s.GetNode(id)
}

func (s *Store) ResetNodeToken(id string) (*model.Node, error) {
	n, err := s.GetNode(id)
	if err != nil {
		return nil, err
	}
	if n.Mode != model.NodeModeAgent {
		return nil, fmt.Errorf("only agent nodes have tokens")
	}
	tok := "agt_" + crypto.RandomToken(24)
	_, err = s.db.Exec(`UPDATE nodes SET agent_token = ?, updated_at = ? WHERE id = ?`, tok, formatTime(time.Now()), id)
	if err != nil {
		return nil, err
	}
	return s.GetNode(id)
}

func (s *Store) UpdateNodeHeartbeat(id, osType, arch, hostname, agentVersion string) error {
	nowStr := formatTime(time.Now())
	_, err := s.db.Exec(
		`UPDATE nodes SET
			os_type = CASE WHEN ? != '' THEN ? ELSE os_type END,
			arch = CASE WHEN ? != '' THEN ? ELSE arch END,
			hostname = CASE WHEN ? != '' THEN ? ELSE hostname END,
			agent_version = CASE WHEN ? != '' THEN ? ELSE agent_version END,
			last_heartbeat = ?,
			updated_at = ?
		 WHERE id = ?`,
		osType, osType, arch, arch, hostname, hostname, agentVersion, agentVersion, nowStr, nowStr, id,
	)
	return err
}

func (s *Store) DeleteNode(id string) error {
	if id == "local" {
		return fmt.Errorf("built-in local node cannot be deleted")
	}
	res, err := s.db.Exec(`DELETE FROM nodes WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return ErrNotFound
	}
	return nil
}
