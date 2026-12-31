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

type storedEnvVar struct {
	Key      string `json:"key"`
	Value    string `json:"value,omitempty"`
	ValueEnc string `json:"value_enc,omitempty"`
	Secret   bool   `json:"secret"`
}

const jobSelectCols = `id, name, description, target_node_ids_json, target_tags_json,
	strategy, fail_fast, allow_concurrent, detached, timeout_sec, work_dir, shell_override,
	script_default, script_linux, script_darwin, script_windows,
	pre_script_enabled, pre_script, params_json, env_vars_json,
	webhook_enabled, webhook_token, webhook_hmac_secret_enc, webhook_ip_whitelist,
	cron_enabled, cron_expr, notify_channel_ids_json, notify_on_json,
	created_at, updated_at`

func (s *Store) scanJob(row interface{ Scan(dest ...any) error }) (*model.Job, error) {
	var j model.Job
	var targetIDsJSON, targetTagsJSON, paramsJSON, envJSON, notifyChJSON, notifyOnJSON string
	var hmacEnc, cAt, uAt string
	var failFast, allowConc, detached, preEn, whEn, cronEn int
	err := row.Scan(
		&j.ID, &j.Name, &j.Description, &targetIDsJSON, &targetTagsJSON,
		&j.Strategy, &failFast, &allowConc, &detached, &j.TimeoutSec, &j.WorkDir, &j.ShellOverride,
		&j.ScriptDefault, &j.ScriptLinux, &j.ScriptDarwin, &j.ScriptWindows,
		&preEn, &j.PreScript, &paramsJSON, &envJSON,
		&whEn, &j.WebhookToken, &hmacEnc, &j.WebhookIPWhitelist,
		&cronEn, &j.CronExpr, &notifyChJSON, &notifyOnJSON,
		&cAt, &uAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	j.FailFast = failFast == 1
	j.AllowConcurrent = allowConc == 1
	j.Detached = detached == 1
	j.PreScriptEnabled = preEn == 1
	j.WebhookEnabled = whEn == 1
	j.CronEnabled = cronEn == 1

	_ = json.Unmarshal([]byte(targetIDsJSON), &j.TargetNodeIDs)
	if j.TargetNodeIDs == nil {
		j.TargetNodeIDs = []string{}
	}
	_ = json.Unmarshal([]byte(targetTagsJSON), &j.TargetTags)
	if j.TargetTags == nil {
		j.TargetTags = []string{}
	}
	_ = json.Unmarshal([]byte(paramsJSON), &j.Params)
	if j.Params == nil {
		j.Params = []model.JobParam{}
	}
	var rawEnvs []storedEnvVar
	_ = json.Unmarshal([]byte(envJSON), &rawEnvs)
	j.EnvVars = make([]model.EnvVar, 0, len(rawEnvs))
	for _, ev := range rawEnvs {
		if ev.Secret {
			val := ev.Value
			if ev.ValueEnc != "" {
				if plain, err := crypto.DecryptString(s.encKey, ev.ValueEnc); err == nil {
					val = plain
				}
			}
			j.EnvVars = append(j.EnvVars, model.EnvVar{
				Key:      ev.Key,
				Value:    val,
				Secret:   true,
				HasValue: val != "" || ev.ValueEnc != "",
			})
		} else {
			j.EnvVars = append(j.EnvVars, model.EnvVar{
				Key:      ev.Key,
				Value:    ev.Value,
				Secret:   false,
				HasValue: ev.Value != "",
			})
		}
	}
	if hmacEnc != "" {
		if plain, err := crypto.DecryptString(s.encKey, hmacEnc); err == nil {
			j.WebhookHMACSecret = plain
		}
		j.HasHMACSecret = true
	}
	_ = json.Unmarshal([]byte(notifyChJSON), &j.NotifyChannelIDs)
	if j.NotifyChannelIDs == nil {
		j.NotifyChannelIDs = []string{}
	}
	_ = json.Unmarshal([]byte(notifyOnJSON), &j.NotifyOn)
	if j.NotifyOn == nil {
		j.NotifyOn = []string{}
	}
	j.CreatedAt = parseTime(cAt)
	j.UpdatedAt = parseTime(uAt)
	return &j, nil
}

// SanitizeJob strips secret values before returning a Job to the frontend API.
func SanitizeJob(j model.Job) model.Job {
	envs := make([]model.EnvVar, len(j.EnvVars))
	for i, ev := range j.EnvVars {
		if ev.Secret {
			envs[i] = model.EnvVar{
				Key:      ev.Key,
				Value:    "",
				Secret:   true,
				HasValue: ev.HasValue || ev.Value != "",
			}
		} else {
			envs[i] = ev
		}
	}
	j.EnvVars = envs
	j.WebhookHMACSecret = ""
	return j
}

func (s *Store) ListJobs() ([]model.Job, error) {
	rows, err := s.db.Query(`SELECT ` + jobSelectCols + ` FROM jobs ORDER BY updated_at DESC, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Job, 0)
	for rows.Next() {
		j, err := s.scanJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *j)
	}
	return out, rows.Err()
}

func (s *Store) GetJob(id string) (*model.Job, error) {
	row := s.db.QueryRow(`SELECT `+jobSelectCols+` FROM jobs WHERE id = ?`, id)
	return s.scanJob(row)
}

func (s *Store) encodeEnvVars(incoming []model.EnvVar, existing []model.EnvVar) (string, error) {
	prevSecrets := map[string]string{}
	for _, ev := range existing {
		if ev.Secret && ev.Value != "" {
			prevSecrets[ev.Key] = ev.Value
		}
	}
	stored := make([]storedEnvVar, 0, len(incoming))
	for _, ev := range incoming {
		key := strings.TrimSpace(ev.Key)
		if key == "" {
			continue
		}
		if ev.Secret {
			val := ev.Value
			if val == "" && ev.HasValue {
				val = prevSecrets[key]
			}
			enc := ""
			if val != "" {
				var err error
				enc, err = crypto.EncryptString(s.encKey, val)
				if err != nil {
					return "", err
				}
			}
			stored = append(stored, storedEnvVar{
				Key:      key,
				ValueEnc: enc,
				Secret:   true,
			})
		} else {
			stored = append(stored, storedEnvVar{
				Key:    key,
				Value:  ev.Value,
				Secret: false,
			})
		}
	}
	b, err := json.Marshal(stored)
	return string(b), err
}

func (s *Store) CreateJob(req model.JobUpsertRequest) (*model.Job, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("job name is required")
	}
	strategy := req.Strategy
	if strategy != model.StrategySerial {
		strategy = model.StrategyParallel
	}
	timeout := req.TimeoutSec
	if timeout <= 0 {
		timeout = 600
	}
	targetIDsJSON, _ := json.Marshal(normalizeTags(req.TargetNodeIDs))
	targetTagsJSON, _ := json.Marshal(normalizeTags(req.TargetTags))
	params := req.Params
	if params == nil {
		params = []model.JobParam{}
	}
	paramsJSON, _ := json.Marshal(params)
	envJSON, err := s.encodeEnvVars(req.EnvVars, nil)
	if err != nil {
		return nil, err
	}
	var hmacEnc string
	if req.WebhookHMACSecret != "" {
		hmacEnc, err = crypto.EncryptString(s.encKey, req.WebhookHMACSecret)
		if err != nil {
			return nil, err
		}
	}
	notifyChJSON, _ := json.Marshal(normalizeTags(req.NotifyChannelIDs))
	notifyOn := normalizeTags(req.NotifyOn)
	if len(notifyOn) == 0 {
		notifyOn = []string{model.StatusFailed, model.StatusPartialFailed, model.StatusTimeout}
	}
	notifyOnJSON, _ := json.Marshal(notifyOn)

	id := "job_" + crypto.RandomHex(6)
	webhookToken := "wh_" + crypto.RandomToken(24)
	nowStr := formatTime(time.Now())

	_, err = s.db.Exec(
		`INSERT INTO jobs (
			id, name, description, target_node_ids_json, target_tags_json,
			strategy, fail_fast, allow_concurrent, detached, timeout_sec, work_dir, shell_override,
			script_default, script_linux, script_darwin, script_windows,
			pre_script_enabled, pre_script, params_json, env_vars_json,
			webhook_enabled, webhook_token, webhook_hmac_secret_enc, webhook_ip_whitelist,
			cron_enabled, cron_expr, notify_channel_ids_json, notify_on_json,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, name, strings.TrimSpace(req.Description), string(targetIDsJSON), string(targetTagsJSON),
		strategy, boolToInt(req.FailFast), boolToInt(req.AllowConcurrent), boolToInt(req.Detached), timeout, strings.TrimSpace(req.WorkDir), strings.TrimSpace(req.ShellOverride),
		req.ScriptDefault, req.ScriptLinux, req.ScriptDarwin, req.ScriptWindows,
		boolToInt(req.PreScriptEnabled), req.PreScript, string(paramsJSON), envJSON,
		boolToInt(req.WebhookEnabled), webhookToken, hmacEnc, strings.TrimSpace(req.WebhookIPWhitelist),
		boolToInt(req.CronEnabled), strings.TrimSpace(req.CronExpr), string(notifyChJSON), string(notifyOnJSON),
		nowStr, nowStr,
	)
	if err != nil {
		return nil, err
	}
	return s.GetJob(id)
}

func (s *Store) UpdateJob(id string, req model.JobUpsertRequest) (*model.Job, error) {
	existing, err := s.GetJob(id)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("job name is required")
	}
	strategy := req.Strategy
	if strategy != model.StrategySerial {
		strategy = model.StrategyParallel
	}
	timeout := req.TimeoutSec
	if timeout <= 0 {
		timeout = 600
	}
	targetIDsJSON, _ := json.Marshal(normalizeTags(req.TargetNodeIDs))
	targetTagsJSON, _ := json.Marshal(normalizeTags(req.TargetTags))
	params := req.Params
	if params == nil {
		params = []model.JobParam{}
	}
	paramsJSON, _ := json.Marshal(params)
	envJSON, err := s.encodeEnvVars(req.EnvVars, existing.EnvVars)
	if err != nil {
		return nil, err
	}

	var hmacEnc string
	if !req.ClearHMACSecret {
		hmacVal := existing.WebhookHMACSecret
		if req.WebhookHMACSecret != "" {
			hmacVal = req.WebhookHMACSecret
		}
		if hmacVal != "" {
			hmacEnc, err = crypto.EncryptString(s.encKey, hmacVal)
			if err != nil {
				return nil, err
			}
		}
	}
	notifyChJSON, _ := json.Marshal(normalizeTags(req.NotifyChannelIDs))
	notifyOn := normalizeTags(req.NotifyOn)
	notifyOnJSON, _ := json.Marshal(notifyOn)
	nowStr := formatTime(time.Now())

	_, err = s.db.Exec(
		`UPDATE jobs SET
			name = ?, description = ?, target_node_ids_json = ?, target_tags_json = ?,
			strategy = ?, fail_fast = ?, allow_concurrent = ?, detached = ?, timeout_sec = ?, work_dir = ?, shell_override = ?,
			script_default = ?, script_linux = ?, script_darwin = ?, script_windows = ?,
			pre_script_enabled = ?, pre_script = ?, params_json = ?, env_vars_json = ?,
			webhook_enabled = ?, webhook_hmac_secret_enc = ?, webhook_ip_whitelist = ?,
			cron_enabled = ?, cron_expr = ?, notify_channel_ids_json = ?, notify_on_json = ?,
			updated_at = ?
		 WHERE id = ?`,
		name, strings.TrimSpace(req.Description), string(targetIDsJSON), string(targetTagsJSON),
		strategy, boolToInt(req.FailFast), boolToInt(req.AllowConcurrent), boolToInt(req.Detached), timeout, strings.TrimSpace(req.WorkDir), strings.TrimSpace(req.ShellOverride),
		req.ScriptDefault, req.ScriptLinux, req.ScriptDarwin, req.ScriptWindows,
		boolToInt(req.PreScriptEnabled), req.PreScript, string(paramsJSON), envJSON,
		boolToInt(req.WebhookEnabled), hmacEnc, strings.TrimSpace(req.WebhookIPWhitelist),
		boolToInt(req.CronEnabled), strings.TrimSpace(req.CronExpr), string(notifyChJSON), string(notifyOnJSON),
		nowStr, id,
	)
	if err != nil {
		return nil, err
	}
	return s.GetJob(id)
}

func (s *Store) ResetJobWebhookToken(id string) (*model.Job, error) {
	if _, err := s.GetJob(id); err != nil {
		return nil, err
	}
	tok := "wh_" + crypto.RandomToken(24)
	_, err := s.db.Exec(`UPDATE jobs SET webhook_token = ?, updated_at = ? WHERE id = ?`, tok, formatTime(time.Now()), id)
	if err != nil {
		return nil, err
	}
	return s.GetJob(id)
}

func (s *Store) DeleteJob(id string) error {
	res, err := s.db.Exec(`DELETE FROM jobs WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return ErrNotFound
	}
	return nil
}
