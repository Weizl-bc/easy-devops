package server

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/crypto"
	"github.com/Weizl-bc/easy-devops/internal/model"
	"github.com/Weizl-bc/easy-devops/internal/store"
)

func (s *Server) decorateJob(j model.Job) model.Job {
	out := store.SanitizeJob(j)
	if out.CronEnabled && out.CronExpr != "" {
		out.NextCronRun = s.cron.NextRun(out.CronExpr)
	}
	return out
}

func (s *Server) handleListJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := s.store.ListJobs()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]model.Job, len(jobs))
	for i, j := range jobs {
		out[i] = s.decorateJob(j)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetJob(w http.ResponseWriter, r *http.Request) {
	j, err := s.store.GetJob(r.PathValue("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "任务不存在")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.decorateJob(*j))
}

func (s *Server) handleCreateJob(w http.ResponseWriter, r *http.Request) {
	var req model.JobUpsertRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if req.CronEnabled {
		ok, _, errMsg := s.cron.ValidateExpr(req.CronExpr)
		if !ok {
			writeErr(w, http.StatusBadRequest, "Cron 表达式无效: "+errMsg)
			return
		}
	}
	j, err := s.store.CreateJob(req)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = s.cron.SyncJob(j)
	writeJSON(w, http.StatusCreated, s.decorateJob(*j))
}

func (s *Server) handleUpdateJob(w http.ResponseWriter, r *http.Request) {
	var req model.JobUpsertRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if req.CronEnabled {
		ok, _, errMsg := s.cron.ValidateExpr(req.CronExpr)
		if !ok {
			writeErr(w, http.StatusBadRequest, "Cron 表达式无效: "+errMsg)
			return
		}
	}
	j, err := s.store.UpdateJob(r.PathValue("id"), req)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "任务不存在")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = s.cron.SyncJob(j)
	writeJSON(w, http.StatusOK, s.decorateJob(*j))
}

func (s *Server) handleDeleteJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteJob(id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "任务不存在")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.cron.RemoveJob(id)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleResetJobToken(w http.ResponseWriter, r *http.Request) {
	j, err := s.store.ResetJobWebhookToken(r.PathValue("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "任务不存在")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.decorateJob(*j))
}

func (s *Server) handleValidateCron(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Expr string `json:"expr"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	ok, next, errMsg := s.cron.ValidateExpr(req.Expr)
	writeJSON(w, http.StatusOK, map[string]any{
		"valid":    ok,
		"next_run": next,
		"error":    errMsg,
	})
}

func (s *Server) handleTriggerJob(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Params map[string]string `json:"params"`
		Nodes  []string          `json:"nodes"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	c := currentUser(r)
	src := "web"
	if c != nil && c.Usr != "" {
		src = "web:" + c.Usr
	}
	execRec, err := s.engine.Start(r.PathValue("id"), TriggerOptions{
		TriggerType:     model.TriggerManual,
		TriggerSource:   src,
		Params:          req.Params,
		OverrideNodeIDs: req.Nodes,
		FallbackBaseURL: requestBaseURL(r),
	})
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, store.ErrNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, ErrJobBusy) {
			status = http.StatusConflict
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, execRec)
}

func (s *Server) handleWebhookTrigger(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("job_id")
	job, err := s.store.GetJob(jobID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "job not found")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !job.WebhookEnabled {
		writeErr(w, http.StatusForbidden, "webhook trigger is disabled for this job")
		return
	}
	remoteIP := clientIP(r)
	if !crypto.MatchIPWhitelist(job.WebhookIPWhitelist, remoteIP) {
		writeErr(w, http.StatusForbidden, "ip not allowed")
		return
	}
	token := strings.TrimSpace(r.Header.Get("X-Deploy-Token"))
	if token == "" {
		token = strings.TrimSpace(r.URL.Query().Get("token"))
	}
	if job.WebhookToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(job.WebhookToken)) != 1 {
		writeErr(w, http.StatusUnauthorized, "invalid deploy token")
		return
	}

	bodyBytes, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "failed to read body")
		return
	}
	if job.WebhookHMACSecret != "" {
		sig := r.Header.Get("X-Signature-256")
		if sig == "" {
			sig = r.Header.Get("X-Hub-Signature-256")
		}
		if !crypto.VerifyHMACSHA256(job.WebhookHMACSecret, sig, bodyBytes) {
			writeErr(w, http.StatusUnauthorized, "invalid hmac signature")
			return
		}
	}

	var req struct {
		Params     map[string]string `json:"params"`
		Nodes      []string          `json:"nodes"`
		Wait       bool              `json:"wait"`
		WaitSec    int               `json:"wait_sec"`
	}
	if len(strings.TrimSpace(string(bodyBytes))) > 0 {
		if err := json.Unmarshal(bodyBytes, &req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json payload")
			return
		}
	}
	if r.URL.Query().Get("wait") == "true" || r.URL.Query().Get("wait") == "1" {
		req.Wait = true
	}

	execRec, err := s.engine.Start(job.ID, TriggerOptions{
		TriggerType:     model.TriggerAPI,
		TriggerSource:   "api:" + remoteIP,
		Params:          req.Params,
		OverrideNodeIDs: req.Nodes,
		FallbackBaseURL: requestBaseURL(r),
	})
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrJobBusy) {
			status = http.StatusConflict
		}
		writeErr(w, status, err.Error())
		return
	}

	if req.Wait {
		waitDur := 120 * time.Second
		if req.WaitSec > 0 && req.WaitSec <= 600 {
			waitDur = time.Duration(req.WaitSec) * time.Second
		}
		ctx, cancel := context.WithTimeout(r.Context(), waitDur)
		defer cancel()
		finalExec, err := s.engine.WaitExecution(ctx, execRec.ID)
		if err != nil {
			writeJSON(w, http.StatusAccepted, map[string]any{
				"execution": execRec,
				"timed_out": true,
				"message":   "still running; poll status endpoint",
			})
			return
		}
		writeJSON(w, http.StatusOK, finalExec)
		return
	}
	writeJSON(w, http.StatusAccepted, execRec)
}

func (s *Server) handleWebhookExecutionStatus(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("job_id")
	execID := r.PathValue("exec_id")
	job, err := s.store.GetJob(jobID)
	if err != nil {
		writeErr(w, http.StatusNotFound, "job not found")
		return
	}
	if !job.WebhookEnabled {
		writeErr(w, http.StatusForbidden, "webhook disabled")
		return
	}
	token := strings.TrimSpace(r.Header.Get("X-Deploy-Token"))
	if token == "" {
		token = strings.TrimSpace(r.URL.Query().Get("token"))
	}
	if job.WebhookToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(job.WebhookToken)) != 1 {
		writeErr(w, http.StatusUnauthorized, "invalid deploy token")
		return
	}
	execRec, err := s.store.GetExecution(execID, true)
	if err != nil || execRec.JobID != jobID {
		writeErr(w, http.StatusNotFound, "execution not found")
		return
	}
	if r.URL.Query().Get("include_logs") == "true" || r.URL.Query().Get("include_logs") == "1" {
		logs := map[string]string{}
		if execRec.PreLogPath != "" {
			txt, _, _ := s.logStore.Read(execRec.PreLogPath, 256*1024)
			logs["pre"] = txt
		}
		for _, ne := range execRec.NodeExecutions {
			txt, _, _ := s.logStore.Read(ne.LogPath, 256*1024)
			logs[ne.ID] = txt
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"execution": execRec,
			"logs":      logs,
		})
		return
	}
	writeJSON(w, http.StatusOK, execRec)
}

func (s *Server) handleListExecutions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	pageSize, _ := strconv.Atoi(q.Get("page_size"))
	list, total, err := s.store.ListExecutions(store.ExecutionFilter{
		JobID:       q.Get("job_id"),
		Status:      q.Get("status"),
		TriggerType: q.Get("trigger_type"),
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":     list,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (s *Server) handleGetExecution(w http.ResponseWriter, r *http.Request) {
	execRec, err := s.store.GetExecution(r.PathValue("id"), true)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "执行记录不存在")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, execRec)
}

func (s *Server) handleDeleteExecution(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteExecution(id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "执行记录不存在")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = s.logStore.RemoveExecutionLogs(id)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleGetExecutionLogs(w http.ResponseWriter, r *http.Request) {
	execRec, err := s.store.GetExecution(r.PathValue("id"), true)
	if err != nil {
		writeErr(w, http.StatusNotFound, "执行记录不存在")
		return
	}
	target := strings.TrimSpace(r.URL.Query().Get("target"))
	const maxLogBytes = 2 * 1024 * 1024
	if target == "pre" {
		if execRec.PreLogPath == "" {
			writeJSON(w, http.StatusOK, map[string]any{"content": "", "truncated": false})
			return
		}
		txt, trunc, err := s.logStore.Read(execRec.PreLogPath, maxLogBytes)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"content": txt, "truncated": trunc})
		return
	}
	for _, ne := range execRec.NodeExecutions {
		if ne.ID == target {
			txt, trunc, err := s.logStore.Read(ne.LogPath, maxLogBytes)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"content": txt, "truncated": trunc})
			return
		}
	}
	writeErr(w, http.StatusNotFound, "日志目标不存在")
}

func (s *Server) handleCancelExecution(w http.ResponseWriter, r *http.Request) {
	if err := s.engine.Cancel(r.PathValue("id")); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleRetryFailed(w http.ResponseWriter, r *http.Request) {
	c := currentUser(r)
	src := "retry"
	if c != nil && c.Usr != "" {
		src = "retry:" + c.Usr
	}
	execRec, err := s.engine.RetryFailed(r.PathValue("id"), src, requestBaseURL(r))
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrJobBusy) {
			status = http.StatusConflict
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, execRec)
}
