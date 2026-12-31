@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

title Easy-DevOps Agent

set "SCRIPT_DIR=%~dp0"

rem 可在此处直接修改默认中控地址和 Token，或通过命令行参数 / 环境变量传入
set "SERVER_URL=%EASY_DEVOPS_SERVER%"
set "AGENT_TOKEN=%EASY_DEVOPS_TOKEN%"
set "NODE_NAME=%EASY_DEVOPS_NODE_NAME%"
set "WORK_DIR=%EASY_DEVOPS_WORK_DIR%"

if not "%~1"=="" set "SERVER_URL=%~1"
if not "%~2"=="" set "AGENT_TOKEN=%~2"

if "%SERVER_URL%"=="" goto :usage
if "%AGENT_TOKEN%"=="" goto :usage

set "BIN="
set "MODE=agent_bin"

if exist "%SCRIPT_DIR%easy-devops-agent.exe" (
  set "BIN=%SCRIPT_DIR%easy-devops-agent.exe"
) else if exist "%SCRIPT_DIR%..\easy-devops-agent.exe" (
  set "BIN=%SCRIPT_DIR%..\easy-devops-agent.exe"
) else if exist "%SCRIPT_DIR%..\bin\easy-devops-agent.exe" (
  set "BIN=%SCRIPT_DIR%..\bin\easy-devops-agent.exe"
) else if exist "%SCRIPT_DIR%..\bin\easy-devops-agent-windows-amd64.exe" (
  set "BIN=%SCRIPT_DIR%..\bin\easy-devops-agent-windows-amd64.exe"
) else if exist "easy-devops-agent.exe" (
  set "BIN=easy-devops-agent.exe"
) else if exist "%SCRIPT_DIR%easy-devops.exe" (
  set "BIN=%SCRIPT_DIR%easy-devops.exe"
  set "MODE=main_bin"
) else if exist "%SCRIPT_DIR%..\bin\easy-devops.exe" (
  set "BIN=%SCRIPT_DIR%..\bin\easy-devops.exe"
  set "MODE=main_bin"
) else if exist "%SCRIPT_DIR%..\bin\easy-devops-windows-amd64.exe" (
  set "BIN=%SCRIPT_DIR%..\bin\easy-devops-windows-amd64.exe"
  set "MODE=main_bin"
)

if "%BIN%"=="" (
  echo [ERROR] 未找到 easy-devops-agent.exe 或 easy-devops.exe。
  echo 请将可执行文件放到本脚本同目录、项目根目录或 bin\ 目录下。
  echo.
  pause
  exit /b 1
)

set "ARGS=--server "%SERVER_URL%" --token "%AGENT_TOKEN%""
if not "%NODE_NAME%"=="" set "ARGS=%ARGS% --name "%NODE_NAME%""
if not "%WORK_DIR%"=="" set "ARGS=%ARGS% --work-dir "%WORK_DIR%""

echo ========================================================
echo   Easy-DevOps Agent 启动
echo   程序: %BIN%
echo   中控: %SERVER_URL%
echo ========================================================
echo.

if "%MODE%"=="main_bin" (
  "%BIN%" agent %ARGS%
) else (
  "%BIN%" %ARGS%
)
set "EXIT_CODE=%ERRORLEVEL%"

if not "%EXIT_CODE%"=="0" (
  echo.
  echo [ERROR] Agent 异常退出，退出码: %EXIT_CODE%
  pause
)
exit /b %EXIT_CODE%

:usage
echo 用法:
echo   start-agent.bat ^<中控内网地址^> ^<节点Token^>
echo.
echo 示例:
echo   start-agent.bat http://10.0.0.10:8080 agt_xxxxxxxxxxxx
echo.
echo 也可以设置环境变量 EASY_DEVOPS_SERVER 和 EASY_DEVOPS_TOKEN，
echo 或直接编辑本脚本顶部的 SERVER_URL 与 AGENT_TOKEN 变量。
echo.
pause
exit /b 1
