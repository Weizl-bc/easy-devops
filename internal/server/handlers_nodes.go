package server

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Weizl-bc/easy-devops/internal/model"
	"github.com/Weizl-bc/easy-devops/internal/sshclient"
	"github.com/Weizl-bc/easy-devops/internal/store"
)

func (s *Server) enrichNode(n *model.Node) {
	if n.Mode == model.NodeModeLocal {
		n.Online = true
	} else if n.Mode == model.NodeModeAgent {
		n.Online = s.hub.IsNodeOnline(n.ID)
	}
}

func (s *Server) handleListNodes(w http.ResponseWriter, r *http.Request) {
	nodes, err := s.store.ListNodes()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	for i := range nodes {
		s.enrichNode(&nodes[i])
	}
	writeJSON(w, http.StatusOK, nodes)
}

func (s *Server) handleGetNode(w http.ResponseWriter, r *http.Request) {
	n, err := s.store.GetNode(r.PathValue("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "节点不存在")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.enrichNode(n)
	writeJSON(w, http.StatusOK, n)
}

func (s *Server) handleCreateNode(w http.ResponseWriter, r *http.Request) {
	var req model.NodeUpsertRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	n, err := s.store.CreateNode(req)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.enrichNode(n)
	writeJSON(w, http.StatusCreated, n)
}

func (s *Server) handleUpdateNode(w http.ResponseWriter, r *http.Request) {
	var req model.NodeUpsertRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	n, err := s.store.UpdateNode(r.PathValue("id"), req)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "节点不存在")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.enrichNode(n)
	writeJSON(w, http.StatusOK, n)
}

func (s *Server) handleDeleteNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteNode(id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "节点不存在")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleResetNodeToken(w http.ResponseWriter, r *http.Request) {
	n, err := s.store.ResetNodeToken(r.PathValue("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "节点不存在")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.enrichNode(n)
	writeJSON(w, http.StatusOK, n)
}

func (s *Server) handleTestSSH(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	n, err := s.store.GetNode(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "节点不存在")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if n.Mode != model.NodeModeSSH {
		writeErr(w, http.StatusBadRequest, "仅 SSH 节点支持连通性测试")
		return
	}
	info, err := sshclient.TestConnection(r.Context(), sshclient.Config{
		Host:       n.SSHHost,
		Port:       n.SSHPort,
		User:       n.SSHUser,
		AuthType:   n.SSHAuthType,
		Password:   n.SSHPassword,
		PrivateKey: n.SSHPrivateKey,
		Passphrase: n.SSHPassphrase,
	})
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"output": info,
	})
}

func safeScriptFilename(name string) string {
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else if r == ' ' || r == '.' {
			b.WriteByte('-')
		}
	}
	res := strings.Trim(b.String(), "-")
	if res == "" {
		return "node"
	}
	return res
}

func (s *Server) handleNodeInstallCmd(w http.ResponseWriter, r *http.Request) {
	n, err := s.store.GetNode(r.PathValue("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "节点不存在")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if n.Mode != model.NodeModeAgent {
		writeErr(w, http.StatusBadRequest, "仅 Agent 节点支持生成接入命令")
		return
	}
	serverURL := s.engine.resolveInternalServerURL(requestBaseURL(r))
	tok := n.AgentToken
	// Strip scheme trailing slash
	serverURL = strings.TrimRight(serverURL, "/")
	safeName := safeScriptFilename(n.Name)

	shScript := fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
SERVER="%s"
TOKEN="%s"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
for bin in "$SCRIPT_DIR/easy-devops-agent" "$SCRIPT_DIR/easy-devops-agent-$(uname -s | tr '[:upper:]' '[:lower:]')-amd64" "$SCRIPT_DIR/easy-devops-agent-$(uname -s | tr '[:upper:]' '[:lower:]')-arm64"; do
  if [ -x "$bin" ]; then
    exec "$bin" --server "$SERVER" --token "$TOKEN"
  fi
done
echo "[ERROR] 未找到 easy-devops-agent 可执行文件，请先将其放到本脚本同目录。" >&2
exit 1
`, serverURL, tok)

	winCMDScript := strings.ReplaceAll(fmt.Sprintf(`@echo off
chcp 65001 >nul
setlocal
title Easy-DevOps Agent - %s
set "SCRIPT_DIR=%%~dp0"
set "SERVER_URL=%s"
set "AGENT_TOKEN=%s"
set "BIN="
if exist "%%SCRIPT_DIR%%easy-devops-agent.exe" set "BIN=%%SCRIPT_DIR%%easy-devops-agent.exe"
if "%%BIN%%"=="" if exist "%%SCRIPT_DIR%%easy-devops-agent-windows-amd64.exe" set "BIN=%%SCRIPT_DIR%%easy-devops-agent-windows-amd64.exe"
if "%%BIN%%"=="" if exist "%%SCRIPT_DIR%%easy-devops.exe" (
  "%%SCRIPT_DIR%%easy-devops.exe" agent --server "%%SERVER_URL%%" --token "%%AGENT_TOKEN%%"
  goto :end
)
if "%%BIN%%"=="" (
  echo [ERROR] 未找到 easy-devops-agent.exe 或 easy-devops-agent-windows-amd64.exe，请放到本脚本同目录。
  pause
  exit /b 1
)
"%%BIN%%" --server "%%SERVER_URL%%" --token "%%AGENT_TOKEN%%"
:end
if not "%%ERRORLEVEL%%"=="0" pause
`, n.Name, serverURL, tok), "\n", "\r\n")

	winPSScript := strings.ReplaceAll(fmt.Sprintf(`param(
    [switch]$Background,
    [switch]$InstallService
)
$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$Server = "%s"
$Token = "%s"
$Bin = @(
    (Join-Path $ScriptDir "easy-devops-agent.exe"),
    (Join-Path $ScriptDir "easy-devops-agent-windows-amd64.exe")
) | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $Bin) {
    Write-Host "[ERROR] 未找到 easy-devops-agent.exe 或 easy-devops-agent-windows-amd64.exe，请放到本脚本同目录。" -ForegroundColor Red
    exit 1
}
$agentArgs = @("--server", $Server, "--token", $Token)
if ($InstallService) {
    & $Bin service install @agentArgs
    exit $LASTEXITCODE
}
if ($Background) {
    Start-Process -FilePath $Bin -ArgumentList $agentArgs -WindowStyle Hidden
    Write-Host "[OK] Agent 已在后台启动" -ForegroundColor Green
    exit 0
}
& $Bin @agentArgs
`, serverURL, tok), "\n", "\r\n")

	writeJSON(w, http.StatusOK, map[string]any{
		"server_url": serverURL,
		"token":      tok,
		"linux": map[string]string{
			"run":      fmt.Sprintf("./easy-devops-agent --server %s --token %s", serverURL, tok),
			"service":  fmt.Sprintf("sudo ./easy-devops-agent service install --server %s --token %s", serverURL, tok),
			"script":   shScript,
			"filename": fmt.Sprintf("start-agent-%s.sh", safeName),
		},
		"darwin": map[string]string{
			"run":      fmt.Sprintf("./easy-devops-agent --server %s --token %s", serverURL, tok),
			"service":  fmt.Sprintf("./easy-devops-agent service install --server %s --token %s", serverURL, tok),
			"script":   shScript,
			"filename": fmt.Sprintf("start-agent-%s.sh", safeName),
		},
		"windows_ps": map[string]string{
			"run":      fmt.Sprintf(".\\easy-devops-agent.exe --server %s --token %s", serverURL, tok),
			"service":  fmt.Sprintf(".\\easy-devops-agent.exe service install --server %s --token %s", serverURL, tok),
			"script":   winPSScript,
			"filename": fmt.Sprintf("start-agent-%s.ps1", safeName),
		},
		"windows_cmd": map[string]string{
			"run":      fmt.Sprintf("easy-devops-agent.exe --server %s --token %s", serverURL, tok),
			"service":  fmt.Sprintf("easy-devops-agent.exe service install --server %s --token %s", serverURL, tok),
			"script":   winCMDScript,
			"filename": fmt.Sprintf("start-agent-%s.bat", safeName),
		},
	})
}
