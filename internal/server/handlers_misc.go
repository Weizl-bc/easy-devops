package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/crypto"
	"github.com/Weizl-bc/easy-devops/internal/model"
	"github.com/Weizl-bc/easy-devops/internal/protocol"
	"github.com/Weizl-bc/easy-devops/internal/store"
)

func (s *Server) handleAgentWS(w http.ResponseWriter, r *http.Request) {
	token := extractBearerToken(r)
	node, err := s.store.GetNodeByToken(token)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, "invalid agent token")
		return
	}

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	ac := s.hub.RegisterAgent(node.ID, conn)
	defer func() {
		s.hub.UnregisterAgent(node.ID, ac)
		_ = conn.Close()
	}()

	_ = s.store.UpdateNodeHeartbeat(node.ID, "", "", "", "")
	_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	})

	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		var env struct {
			Type    string          `json:"type"`
			Payload json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal(raw, &env); err != nil {
			continue
		}
		switch env.Type {
		case protocol.MsgRegister:
			var p protocol.RegisterPayload
			if err := json.Unmarshal(env.Payload, &p); err == nil {
				_ = s.store.UpdateNodeHeartbeat(node.ID, p.OS, p.Arch, p.Hostname, p.Version)
			}
		case protocol.MsgHeartbeat:
			_ = s.store.UpdateNodeHeartbeat(node.ID, "", "", "", "")
			s.hub.HandleAgentMessage(ac, env.Type, env.Payload)
		default:
			s.hub.HandleAgentMessage(ac, env.Type, env.Payload)
		}
	}
}

func (s *Server) handleExecutionWS(w http.ResponseWriter, r *http.Request) {
	token := extractBearerToken(r)
	if _, err := crypto.VerifyJWT(s.store.JWTSecret(), token); err != nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	execID := r.PathValue("id")
	execRec, err := s.store.GetExecution(execID, true)
	if err != nil {
		writeErr(w, http.StatusNotFound, "execution not found")
		return
	}

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	// Subscribe BEFORE sending snapshot to avoid missing events during replay.
	ch, unsub := s.hub.SubscribeExecution(execID)
	defer unsub()

	var writeMu sync.Mutex
	sendEvent := func(ev StreamEvent) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		return conn.WriteJSON(ev)
	}

	// Send existing logs snapshot
	if execRec.PreLogPath != "" {
		if txt, _, err := s.logStore.Read(execRec.PreLogPath, 512*1024); err == nil && txt != "" {
			_ = sendEvent(StreamEvent{
				Type:        "log",
				ExecutionID: execID,
				Target:      "pre",
				Stream:      "stdout",
				Data:        txt,
			})
		}
	}
	for _, ne := range execRec.NodeExecutions {
		if txt, _, err := s.logStore.Read(ne.LogPath, 512*1024); err == nil && txt != "" {
			_ = sendEvent(StreamEvent{
				Type:        "log",
				ExecutionID: execID,
				Target:      ne.ID,
				Stream:      "stdout",
				Data:        txt,
			})
		}
	}

	// Detect client disconnect
	doneRead := make(chan struct{})
	go func() {
		defer close(doneRead)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	pingTicker := time.NewTicker(25 * time.Second)
	defer pingTicker.Stop()
	for {
		select {
		case <-doneRead:
			return
		case ev := <-ch:
			if err := sendEvent(ev); err != nil {
				return
			}
		case <-pingTicker.C:
			writeMu.Lock()
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			err := conn.WriteJSON(map[string]string{"type": "ping"})
			writeMu.Unlock()
			if err != nil {
				return
			}
		}
	}
}

// --- Artifacts (offline internal file distribution) ---

func (s *Server) handleListArtifacts(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListArtifacts()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	serverURL := s.engine.resolveInternalServerURL(requestBaseURL(r))
	writeJSON(w, http.StatusOK, map[string]any{
		"items":      items,
		"server_url": serverURL,
	})
}

func (s *Server) handleUploadArtifact(w http.ResponseWriter, r *http.Request) {
	maxBytes := s.cfg.MaxUploadMB * 1024 * 1024
	if maxBytes <= 0 {
		maxBytes = 512 * 1024 * 1024
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+10*1024*1024)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeErr(w, http.StatusBadRequest, "解析上传文件失败或超过大小限制")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "请选择要上传的文件")
		return
	}
	defer file.Close()

	filename := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	if filename == "" || filename == "." || filename == ".." {
		writeErr(w, http.StatusBadRequest, "无效文件名")
		return
	}

	pinned := r.FormValue("pinned") == "true" || r.FormValue("pinned") == "1"
	ttlHours := 168
	if settings, err := s.store.GetSystemSettings(); err == nil && settings.ArtifactTTLHours > 0 {
		ttlHours = settings.ArtifactTTLHours
	}
	if rawTTL := strings.TrimSpace(r.FormValue("ttl_hours")); rawTTL != "" {
		if n, err := strconv.Atoi(rawTTL); err == nil && n > 0 {
			ttlHours = n
		}
	}

	id := "art_" + crypto.RandomHex(6)
	token := "dl_" + crypto.RandomToken(18)
	destDir := filepath.Join(s.cfg.ArtifactsDir(), "uploads", id)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	destPath := filepath.Join(destDir, filename)
	out, err := os.Create(destPath)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h), file)
	_ = out.Close()
	if err != nil {
		_ = os.Remove(destPath)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	exp := time.Now().UTC().Add(time.Duration(ttlHours) * time.Hour)
	art := &model.Artifact{
		ID:          id,
		Token:       token,
		Filename:    filename,
		StoragePath: destPath,
		SizeBytes:   n,
		SHA256:      hex.EncodeToString(h.Sum(nil)),
		Source:      "upload",
		Pinned:      pinned,
		ExpiresAt:   &exp,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.store.CreateArtifact(art); err != nil {
		_ = os.Remove(destPath)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, art)
}

func (s *Server) handlePinArtifact(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Pinned bool `json:"pinned"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	art, err := s.store.SetArtifactPinned(r.PathValue("id"), req.Pinned)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "产物不存在")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, art)
}

func (s *Server) handleDeleteArtifact(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteArtifact(r.PathValue("id")); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "产物不存在")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleArtifactDownload(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	filename := r.PathValue("filename")
	if strings.Contains(filename, "/") || strings.Contains(filename, "\\") || strings.Contains(filename, "..") {
		writeErr(w, http.StatusBadRequest, "invalid filename")
		return
	}
	art, err := s.store.GetArtifactByTokenAndName(token, filename)
	if err != nil {
		writeErr(w, http.StatusNotFound, "artifact not found")
		return
	}
	if !art.Pinned && art.ExpiresAt != nil && time.Now().UTC().After(*art.ExpiresAt) {
		writeErr(w, http.StatusGone, "artifact expired")
		return
	}
	// Ensure path stays inside artifacts dir
	baseAbs, _ := filepath.Abs(s.cfg.ArtifactsDir())
	fileAbs, _ := filepath.Abs(art.StoragePath)
	if !strings.HasPrefix(fileAbs, baseAbs+string(os.PathSeparator)) {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, art.Filename))
	if art.SHA256 != "" {
		w.Header().Set("X-Content-SHA256", art.SHA256)
	}
	http.ServeFile(w, r, fileAbs)
}

// --- Notification channels ---

func (s *Server) handleListNotifications(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListNotificationChannels()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleCreateNotification(w http.ResponseWriter, r *http.Request) {
	var req model.NotificationUpsertRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	ch, err := s.store.CreateNotificationChannel(req)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, ch)
}

func (s *Server) handleUpdateNotification(w http.ResponseWriter, r *http.Request) {
	var req model.NotificationUpsertRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	ch, err := s.store.UpdateNotificationChannel(r.PathValue("id"), req)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "通知渠道不存在")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ch)
}

func (s *Server) handleDeleteNotification(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteNotificationChannel(r.PathValue("id")); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "通知渠道不存在")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleTestNotification(w http.ResponseWriter, r *http.Request) {
	ch, err := s.store.GetNotificationChannel(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "通知渠道不存在")
		return
	}
	if err := s.notifier.SendTest(ch); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// --- Settings ---

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := s.store.GetSystemSettings()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	settings.LogUsedBytes = s.logStore.UsedBytes()
	artBytes, artCnt, _ := s.store.ArtifactStats()
	settings.ArtifactUsedBytes = artBytes
	settings.ArtifactFileCount = artCnt
	writeJSON(w, http.StatusOK, settings)
}

func (s *Server) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var in model.SystemSettings
	if err := readJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := s.store.UpdateSystemSettings(in); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.handleGetSettings(w, r)
}

func (s *Server) handleCleanupNow(w http.ResponseWriter, r *http.Request) {
	res := RunCleanup(s.store, s.logStore)
	writeJSON(w, http.StatusOK, res)
}
