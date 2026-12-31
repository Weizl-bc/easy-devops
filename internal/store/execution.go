package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/model"
)

type ExecutionFilter struct {
	JobID       string
	Status      string
	TriggerType string
	Page        int
	PageSize    int
}

func (s *Store) CreateExecution(e *model.Execution) error {
	paramsJSON, _ := json.Marshal(e.Params)
	var finAt any
	if e.FinishedAt != nil {
		finAt = formatTime(*e.FinishedAt)
	}
	_, err := s.db.Exec(
		`INSERT INTO executions (
			id, job_id, job_name, trigger_type, trigger_source, params_json,
			status, pre_status, pre_exit_code, pre_log_path, pre_error,
			artifact_run_token, retry_of, total_nodes, success_nodes, failed_nodes,
			started_at, finished_at, duration_ms
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.ID, e.JobID, e.JobName, e.TriggerType, e.TriggerSource, string(paramsJSON),
		e.Status, e.PreStatus, e.PreExitCode, e.PreLogPath, e.PreError,
		e.ArtifactRunToken, e.RetryOf, e.TotalNodes, e.SuccessNodes, e.FailedNodes,
		formatTime(e.StartedAt), finAt, e.DurationMs,
	)
	return err
}

func (s *Store) UpdateExecutionPre(id, status string, exitCode int, errMsg string) error {
	_, err := s.db.Exec(
		`UPDATE executions SET pre_status = ?, pre_exit_code = ?, pre_error = ? WHERE id = ?`,
		status, exitCode, errMsg, id,
	)
	return err
}

func (s *Store) UpdateExecutionStatus(id, status string, successNodes, failedNodes int, finishedAt *time.Time, durationMs int64) error {
	var fin any
	if finishedAt != nil {
		fin = formatTime(*finishedAt)
	}
	_, err := s.db.Exec(
		`UPDATE executions SET status = ?, success_nodes = ?, failed_nodes = ?, finished_at = ?, duration_ms = ? WHERE id = ?`,
		status, successNodes, failedNodes, fin, durationMs, id,
	)
	return err
}

func (s *Store) CreateNodeExecution(ne *model.NodeExecution) error {
	var startAt, finAt any
	if ne.StartedAt != nil {
		startAt = formatTime(*ne.StartedAt)
	}
	if ne.FinishedAt != nil {
		finAt = formatTime(*ne.FinishedAt)
	}
	_, err := s.db.Exec(
		`INSERT INTO node_executions (
			id, execution_id, node_id, node_name, node_mode, os_type, shell,
			status, exit_code, log_path, error_msg, started_at, finished_at, duration_ms
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ne.ID, ne.ExecutionID, ne.NodeID, ne.NodeName, ne.NodeMode, ne.OSType, ne.Shell,
		ne.Status, ne.ExitCode, ne.LogPath, ne.ErrorMsg, startAt, finAt, ne.DurationMs,
	)
	return err
}

func (s *Store) UpdateNodeExecution(id, shell, status string, exitCode int, errMsg string, startedAt, finishedAt *time.Time, durationMs int64) error {
	var sAt, fAt any
	if startedAt != nil {
		sAt = formatTime(*startedAt)
	}
	if finishedAt != nil {
		fAt = formatTime(*finishedAt)
	}
	_, err := s.db.Exec(
		`UPDATE node_executions SET
			shell = CASE WHEN ? != '' THEN ? ELSE shell END,
			status = ?, exit_code = ?, error_msg = ?,
			started_at = COALESCE(?, started_at),
			finished_at = ?,
			duration_ms = ?
		 WHERE id = ?`,
		shell, shell, status, exitCode, errMsg, sAt, fAt, durationMs, id,
	)
	return err
}

func (s *Store) scanExecution(row interface{ Scan(dest ...any) error }) (*model.Execution, error) {
	var e model.Execution
	var paramsJSON, startStr string
	var finStr sql.NullString
	err := row.Scan(
		&e.ID, &e.JobID, &e.JobName, &e.TriggerType, &e.TriggerSource, &paramsJSON,
		&e.Status, &e.PreStatus, &e.PreExitCode, &e.PreLogPath, &e.PreError,
		&e.ArtifactRunToken, &e.RetryOf, &e.TotalNodes, &e.SuccessNodes, &e.FailedNodes,
		&startStr, &finStr, &e.DurationMs,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(paramsJSON), &e.Params)
	if e.Params == nil {
		e.Params = map[string]string{}
	}
	e.StartedAt = parseTime(startStr)
	e.FinishedAt = parseNullTime(finStr)
	return &e, nil
}

const execSelectCols = `id, job_id, job_name, trigger_type, trigger_source, params_json,
	status, pre_status, pre_exit_code, pre_log_path, pre_error,
	artifact_run_token, retry_of, total_nodes, success_nodes, failed_nodes,
	started_at, finished_at, duration_ms`

func (s *Store) GetExecution(id string, withChildren bool) (*model.Execution, error) {
	row := s.db.QueryRow(`SELECT `+execSelectCols+` FROM executions WHERE id = ?`, id)
	e, err := s.scanExecution(row)
	if err != nil {
		return nil, err
	}
	if withChildren {
		nes, err := s.ListNodeExecutions(id)
		if err != nil {
			return nil, err
		}
		e.NodeExecutions = nes
		arts, err := s.ListArtifactsByExecution(id)
		if err == nil {
			e.Artifacts = arts
		}
	}
	return e, nil
}

func (s *Store) ListNodeExecutions(executionID string) ([]model.NodeExecution, error) {
	rows, err := s.db.Query(
		`SELECT id, execution_id, node_id, node_name, node_mode, os_type, shell,
			status, exit_code, log_path, error_msg, started_at, finished_at, duration_ms
		 FROM node_executions WHERE execution_id = ?
		 ORDER BY CASE WHEN started_at IS NULL THEN 1 ELSE 0 END, started_at ASC, id ASC`,
		executionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.NodeExecution, 0)
	for rows.Next() {
		var ne model.NodeExecution
		var sAt, fAt sql.NullString
		if err := rows.Scan(
			&ne.ID, &ne.ExecutionID, &ne.NodeID, &ne.NodeName, &ne.NodeMode, &ne.OSType, &ne.Shell,
			&ne.Status, &ne.ExitCode, &ne.LogPath, &ne.ErrorMsg, &sAt, &fAt, &ne.DurationMs,
		); err != nil {
			return nil, err
		}
		ne.StartedAt = parseNullTime(sAt)
		ne.FinishedAt = parseNullTime(fAt)
		out = append(out, ne)
	}
	return out, rows.Err()
}

func (s *Store) ListExecutions(f ExecutionFilter) ([]model.Execution, int, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 100 {
		f.PageSize = 20
	}
	conds := []string{}
	args := []any{}
	if strings.TrimSpace(f.JobID) != "" {
		conds = append(conds, "job_id = ?")
		args = append(args, strings.TrimSpace(f.JobID))
	}
	if strings.TrimSpace(f.Status) != "" {
		conds = append(conds, "status = ?")
		args = append(args, strings.TrimSpace(f.Status))
	}
	if strings.TrimSpace(f.TriggerType) != "" {
		conds = append(conds, "trigger_type = ?")
		args = append(args, strings.TrimSpace(f.TriggerType))
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM executions`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	queryArgs := append(append([]any{}, args...), f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := s.db.Query(
		`SELECT `+execSelectCols+` FROM executions`+where+` ORDER BY started_at DESC LIMIT ? OFFSET ?`,
		queryArgs...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]model.Execution, 0)
	for rows.Next() {
		e, err := s.scanExecution(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *e)
	}
	return out, total, rows.Err()
}

func (s *Store) DeleteExecution(id string) error {
	res, err := s.db.Exec(`DELETE FROM executions WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) GetDashboardStats(onlineNodeIDs map[string]bool) (*model.DashboardStats, error) {
	stats := &model.DashboardStats{
		Trend:       make([]model.TrendPoint, 0, 7),
		RecentExecs: make([]model.Execution, 0),
		QuickJobs:   make([]model.Job, 0),
	}

	nodes, err := s.ListNodes()
	if err != nil {
		return nil, err
	}
	stats.TotalNodes = len(nodes)
	for _, n := range nodes {
		if n.Mode == model.NodeModeLocal || onlineNodeIDs[n.ID] {
			stats.OnlineNodes++
		}
	}

	jobs, err := s.ListJobs()
	if err != nil {
		return nil, err
	}
	stats.TotalJobs = len(jobs)
	for i, j := range jobs {
		if j.CronEnabled {
			stats.CronJobs++
		}
		if i < 6 {
			stats.QuickJobs = append(stats.QuickJobs, SanitizeJob(j))
		}
	}

	_ = s.db.QueryRow(`SELECT COUNT(1) FROM executions WHERE status IN (?, ?)`, model.StatusRunning, model.StatusPending).Scan(&stats.RunningExecs)

	now := time.Now().UTC()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM executions WHERE started_at >= ?`, formatTime(todayStart)).Scan(&stats.TodayExecs)

	weekStart := todayStart.AddDate(0, 0, -6)
	dayMap := map[string]*model.TrendPoint{}
	for i := 0; i < 7; i++ {
		d := weekStart.AddDate(0, 0, i).Format("01-02")
		dayMap[d] = &model.TrendPoint{Date: d}
	}

	rows, err := s.db.Query(`SELECT started_at, status FROM executions WHERE started_at >= ?`, formatTime(weekStart))
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var sAt, status string
			if err := rows.Scan(&sAt, &status); err == nil {
				t := parseTime(sAt)
				d := t.Format("01-02")
				stats.WeekTotalExecs++
				if status == model.StatusSuccess {
					stats.WeekSuccessExecs++
				}
				if pt, ok := dayMap[d]; ok {
					pt.Total++
					if status == model.StatusSuccess {
						pt.Success++
					} else if status == model.StatusFailed || status == model.StatusPartialFailed || status == model.StatusTimeout || status == model.StatusInterrupted {
						pt.Failed++
					}
				}
			}
		}
	}
	if stats.WeekTotalExecs > 0 {
		stats.WeekSuccessRate = float64(stats.WeekSuccessExecs) * 100 / float64(stats.WeekTotalExecs)
	}
	for i := 0; i < 7; i++ {
		d := weekStart.AddDate(0, 0, i).Format("01-02")
		stats.Trend = append(stats.Trend, *dayMap[d])
	}

	recent, _, err := s.ListExecutions(ExecutionFilter{Page: 1, PageSize: 10})
	if err == nil {
		stats.RecentExecs = recent
	}
	return stats, nil
}
