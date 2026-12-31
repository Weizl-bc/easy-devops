package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/config"
	"github.com/Weizl-bc/easy-devops/internal/crypto"
	"github.com/Weizl-bc/easy-devops/internal/store"
	"github.com/Weizl-bc/easy-devops/internal/version"
	"github.com/Weizl-bc/easy-devops/web"
	"github.com/gorilla/websocket"
)

type ctxKey string

const ctxUserKey ctxKey = "auth_user"

type Server struct {
	cfg      config.ServerConfig
	store    *store.Store
	logStore *store.LogStore
	hub      *Hub
	notifier *Notifier
	engine   *Engine
	cron     *CronScheduler
	upgrader websocket.Upgrader
	mux      *http.ServeMux
	httpSrv  *http.Server
}

func New(cfg config.ServerConfig) (*Server, error) {
	st, err := store.Open(cfg)
	if err != nil {
		return nil, err
	}
	ls := store.NewLogStore(cfg.LogsDir())
	hub := NewHub()
	notifier := NewNotifier(st)
	eng := NewEngine(cfg, st, ls, hub, notifier)
	cs := NewCronScheduler(st, eng)

	s := &Server{
		cfg:      cfg,
		store:    st,
		logStore: ls,
		hub:      hub,
		notifier: notifier,
		engine:   eng,
		cron:     cs,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		mux: http.NewServeMux(),
	}
	s.registerRoutes()
	return s, nil
}

func (s *Server) Handler() http.Handler {
	return s.withCORS(s.mux)
}

func (s *Server) Start(ctx context.Context) error {
	if err := s.cron.Start(); err != nil {
		log.Printf("[server] cron start warning: %v", err)
	}
	StartCleanerLoop(ctx, s.store, s.logStore)

	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	s.httpSrv = &http.Server{
		Addr:              addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 15 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("[server] Easy-DevOps %s listening on http://%s (db: %s, data: %s)", version.Version, addr, s.store.Summary(), s.cfg.DataDir)
		if err := s.httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		s.Shutdown()
		return nil
	case err := <-errCh:
		s.Shutdown()
		return err
	}
}

func (s *Server) Shutdown() {
	if s.cron != nil {
		s.cron.Stop()
	}
	if s.hub != nil {
		s.hub.CloseAll()
	}
	if s.httpSrv != nil {
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.httpSrv.Shutdown(shutCtx)
	}
	if s.store != nil {
		_ = s.store.Close()
	}
}

func (s *Server) StartBackground(ctx context.Context) error {
	if err := s.cron.Start(); err != nil {
		return err
	}
	StartCleanerLoop(ctx, s.store, s.logStore)
	return nil
}

func (s *Server) registerRoutes() {
	// Public health & auth
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/auth/status", s.handleAuthStatus)
	s.mux.HandleFunc("POST /api/v1/auth/setup", s.handleAuthSetup)
	s.mux.HandleFunc("POST /api/v1/auth/login", s.handleAuthLogin)

	// WebSocket endpoints
	s.mux.HandleFunc("GET /ws/agent", s.handleAgentWS)
	s.mux.HandleFunc("GET /ws/executions/{id}", s.handleExecutionWS)

	// Public Webhook / API trigger endpoints (job token protected)
	s.mux.HandleFunc("POST /api/v1/trigger/{job_id}", s.handleWebhookTrigger)
	s.mux.HandleFunc("GET /api/v1/trigger/{job_id}/executions/{exec_id}", s.handleWebhookExecutionStatus)

	// Offline internal artifact download (artifact token protected)
	s.mux.HandleFunc("GET /dl/{token}/{filename}", s.handleArtifactDownload)

	// Protected management APIs
	auth := s.requireAuth
	s.mux.HandleFunc("GET /api/v1/auth/me", auth(s.handleAuthMe))
	s.mux.HandleFunc("POST /api/v1/auth/change-password", auth(s.handleChangePassword))

	s.mux.HandleFunc("GET /api/v1/dashboard", auth(s.handleDashboard))

	s.mux.HandleFunc("GET /api/v1/nodes", auth(s.handleListNodes))
	s.mux.HandleFunc("POST /api/v1/nodes", auth(s.handleCreateNode))
	s.mux.HandleFunc("GET /api/v1/nodes/{id}", auth(s.handleGetNode))
	s.mux.HandleFunc("PUT /api/v1/nodes/{id}", auth(s.handleUpdateNode))
	s.mux.HandleFunc("DELETE /api/v1/nodes/{id}", auth(s.handleDeleteNode))
	s.mux.HandleFunc("POST /api/v1/nodes/{id}/test-ssh", auth(s.handleTestSSH))
	s.mux.HandleFunc("POST /api/v1/nodes/{id}/reset-token", auth(s.handleResetNodeToken))
	s.mux.HandleFunc("GET /api/v1/nodes/{id}/install-cmd", auth(s.handleNodeInstallCmd))

	s.mux.HandleFunc("GET /api/v1/jobs", auth(s.handleListJobs))
	s.mux.HandleFunc("POST /api/v1/jobs", auth(s.handleCreateJob))
	s.mux.HandleFunc("GET /api/v1/jobs/{id}", auth(s.handleGetJob))
	s.mux.HandleFunc("PUT /api/v1/jobs/{id}", auth(s.handleUpdateJob))
	s.mux.HandleFunc("DELETE /api/v1/jobs/{id}", auth(s.handleDeleteJob))
	s.mux.HandleFunc("POST /api/v1/jobs/{id}/trigger", auth(s.handleTriggerJob))
	s.mux.HandleFunc("POST /api/v1/jobs/{id}/reset-token", auth(s.handleResetJobToken))
	s.mux.HandleFunc("POST /api/v1/cron/validate", auth(s.handleValidateCron))

	s.mux.HandleFunc("GET /api/v1/executions", auth(s.handleListExecutions))
	s.mux.HandleFunc("GET /api/v1/executions/{id}", auth(s.handleGetExecution))
	s.mux.HandleFunc("DELETE /api/v1/executions/{id}", auth(s.handleDeleteExecution))
	s.mux.HandleFunc("GET /api/v1/executions/{id}/logs", auth(s.handleGetExecutionLogs))
	s.mux.HandleFunc("POST /api/v1/executions/{id}/cancel", auth(s.handleCancelExecution))
	s.mux.HandleFunc("POST /api/v1/executions/{id}/retry-failed", auth(s.handleRetryFailed))

	s.mux.HandleFunc("GET /api/v1/artifacts", auth(s.handleListArtifacts))
	s.mux.HandleFunc("POST /api/v1/artifacts", auth(s.handleUploadArtifact))
	s.mux.HandleFunc("PATCH /api/v1/artifacts/{id}", auth(s.handlePinArtifact))
	s.mux.HandleFunc("DELETE /api/v1/artifacts/{id}", auth(s.handleDeleteArtifact))

	s.mux.HandleFunc("GET /api/v1/notifications", auth(s.handleListNotifications))
	s.mux.HandleFunc("POST /api/v1/notifications", auth(s.handleCreateNotification))
	s.mux.HandleFunc("PUT /api/v1/notifications/{id}", auth(s.handleUpdateNotification))
	s.mux.HandleFunc("DELETE /api/v1/notifications/{id}", auth(s.handleDeleteNotification))
	s.mux.HandleFunc("POST /api/v1/notifications/{id}/test", auth(s.handleTestNotification))

	s.mux.HandleFunc("GET /api/v1/settings", auth(s.handleGetSettings))
	s.mux.HandleFunc("PUT /api/v1/settings", auth(s.handleUpdateSettings))
	s.mux.HandleFunc("POST /api/v1/settings/cleanup-now", auth(s.handleCleanupNow))

	// Embedded SPA static files
	s.mux.HandleFunc("/", s.handleSPA)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"version":   version.Version,
		"db_driver": s.store.Driver(),
		"time":      time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/ws/") || strings.HasPrefix(r.URL.Path, "/dl/") {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	sub, err := web.DistFS()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "frontend assets unavailable")
		return
	}
	reqPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if reqPath == "" || reqPath == "." {
		reqPath = "index.html"
	}
	data, err := fs.ReadFile(sub, reqPath)
	if err != nil {
		// SPA fallback
		reqPath = "index.html"
		data, err = fs.ReadFile(sub, reqPath)
		if err != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("Easy-DevOps server is running. Build frontend (cd web && pnpm run build) to enable UI."))
			return
		}
	}
	ext := path.Ext(reqPath)
	ct := mime.TypeByExtension(ext)
	if ct == "" {
		if ext == ".html" {
			ct = "text/html; charset=utf-8"
		} else {
			ct = http.DetectContentType(data)
		}
	}
	w.Header().Set("Content-Type", ct)
	if strings.HasPrefix(reqPath, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Deploy-Token, X-Signature-256")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := extractBearerToken(r)
		if token == "" {
			writeErr(w, http.StatusUnauthorized, "未登录或令牌缺失")
			return
		}
		claims, err := crypto.VerifyJWT(s.store.JWTSecret(), token)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "登录已过期，请重新登录")
			return
		}
		ctx := context.WithValue(r.Context(), ctxUserKey, claims)
		next(w, r.WithContext(ctx))
	}
}

func currentUser(r *http.Request) *crypto.JWTClaims {
	c, _ := r.Context().Value(ctxUserKey).(*crypto.JWTClaims)
	return c
}

func extractBearerToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return strings.TrimSpace(r.URL.Query().Get("token"))
}

func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := r.Host
	if fwd := r.Header.Get("X-Forwarded-Host"); fwd != "" {
		host = fwd
	}
	return fmt.Sprintf("%s://%s", scheme, host)
}

func readJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	return r.RemoteAddr
}
