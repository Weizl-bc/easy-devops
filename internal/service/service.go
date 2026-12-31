package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func quoteArg(a string) string {
	if strings.ContainsAny(a, " \t\"") {
		return `"` + strings.ReplaceAll(a, `"`, `\"`) + `"`
	}
	return a
}

func Install(role string, args []string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	exe, _ = filepath.Abs(exe)
	workDir := filepath.Dir(exe)

	switch runtime.GOOS {
	case "linux":
		svcName := fmt.Sprintf("easy-devops-%s", role)
		unitPath := filepath.Join("/etc/systemd/system", svcName+".service")
		var quoted []string
		for _, a := range args {
			quoted = append(quoted, quoteArg(a))
		}
		execStart := strings.TrimSpace(quoteArg(exe) + " " + strings.Join(quoted, " "))
		unit := fmt.Sprintf(`[Unit]
Description=Easy-DevOps (%s)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=%s
ExecStart=%s
Restart=always
RestartSec=5
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
`, role, workDir, execStart)

		if err := os.WriteFile(unitPath, []byte(unit), 0o644); err != nil {
			return fmt.Sprintf("写入 %s 失败（可能需要 sudo 权限）。\n请手动保存以下内容并执行 systemctl enable --now %s：\n\n%s", unitPath, svcName, unit), err
		}
		if out, err := exec.Command("systemctl", "daemon-reload").CombinedOutput(); err != nil {
			return string(out), err
		}
		if out, err := exec.Command("systemctl", "enable", "--now", svcName).CombinedOutput(); err != nil {
			return string(out), err
		}
		return fmt.Sprintf("已安装并启动 systemd 服务：%s (%s)", svcName, unitPath), nil

	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		label := fmt.Sprintf("com.easy-devops.%s", role)
		dir := filepath.Join(home, "Library", "LaunchAgents")
		_ = os.MkdirAll(dir, 0o755)
		plistPath := filepath.Join(dir, label+".plist")

		var progArgs strings.Builder
		fmt.Fprintf(&progArgs, "        <string>%s</string>\n", exe)
		for _, a := range args {
			fmt.Fprintf(&progArgs, "        <string>%s</string>\n", a)
		}
		logFile := filepath.Join(home, "Library", "Logs", label+".log")
		plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>%s</string>
    <key>ProgramArguments</key>
    <array>
%s    </array>
    <key>WorkingDirectory</key>
    <string>%s</string>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardOutPath</key>
    <string>%s</string>
    <key>StandardErrorPath</key>
    <string>%s</string>
</dict>
</plist>
`, label, progArgs.String(), workDir, logFile, logFile)

		if err := os.WriteFile(plistPath, []byte(plist), 0o644); err != nil {
			return "", err
		}
		_ = exec.Command("launchctl", "unload", plistPath).Run()
		if out, err := exec.Command("launchctl", "load", plistPath).CombinedOutput(); err != nil {
			return string(out), err
		}
		return fmt.Sprintf("已安装并启动 LaunchAgent：%s (%s)\n日志：%s", label, plistPath, logFile), nil

	case "windows":
		taskName := fmt.Sprintf("EasyDevOps-%s", role)
		var quoted []string
		for _, a := range args {
			quoted = append(quoted, quoteArg(a))
		}
		tr := strings.TrimSpace(quoteArg(exe) + " " + strings.Join(quoted, " "))
		// Use schtasks instead of sc.exe to avoid Error 1053 on standard console binaries.
		cmd := exec.Command("schtasks", "/Create", "/TN", taskName, "/SC", "ONSTART", "/RU", "SYSTEM", "/RL", "HIGHEST", "/F", "/TR", tr)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("创建计划任务失败（请以管理员身份运行）：%w", err)
		}
		_ = exec.Command("schtasks", "/Run", "/TN", taskName).Run()
		return fmt.Sprintf("已创建并启动 Windows 开机自启任务：%s\n%s", taskName, strings.TrimSpace(string(out))), nil

	default:
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

func Uninstall(role string) (string, error) {
	switch runtime.GOOS {
	case "linux":
		svcName := fmt.Sprintf("easy-devops-%s", role)
		unitPath := filepath.Join("/etc/systemd/system", svcName+".service")
		_ = exec.Command("systemctl", "disable", "--now", svcName).Run()
		if err := os.Remove(unitPath); err != nil && !os.IsNotExist(err) {
			return "", err
		}
		_ = exec.Command("systemctl", "daemon-reload").Run()
		return fmt.Sprintf("已卸载 systemd 服务：%s", svcName), nil
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		label := fmt.Sprintf("com.easy-devops.%s", role)
		plistPath := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
		_ = exec.Command("launchctl", "unload", plistPath).Run()
		if err := os.Remove(plistPath); err != nil && !os.IsNotExist(err) {
			return "", err
		}
		return fmt.Sprintf("已卸载 LaunchAgent：%s", label), nil
	case "windows":
		taskName := fmt.Sprintf("EasyDevOps-%s", role)
		_ = exec.Command("schtasks", "/End", "/TN", taskName).Run()
		out, err := exec.Command("schtasks", "/Delete", "/TN", taskName, "/F").CombinedOutput()
		if err != nil {
			return string(out), err
		}
		return fmt.Sprintf("已卸载 Windows 计划任务：%s", taskName), nil
	default:
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}
