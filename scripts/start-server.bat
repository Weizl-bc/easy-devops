@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

title Easy-DevOps Server

set "SCRIPT_DIR=%~dp0"
if "%HOST%"=="" set "HOST=0.0.0.0"
if "%PORT%"=="" set "PORT=8080"
if "%DATA_DIR%"=="" set "DATA_DIR=%SCRIPT_DIR%..\data"
if "%INTERNAL_URL%"=="" set "INTERNAL_URL=%EASY_DEVOPS_INTERNAL_URL%"
if "%EXTERNAL_URL%"=="" set "EXTERNAL_URL=%EASY_DEVOPS_EXTERNAL_URL%"

set "BIN="
if exist "%SCRIPT_DIR%easy-devops.exe" (
  set "BIN=%SCRIPT_DIR%easy-devops.exe"
) else if exist "%SCRIPT_DIR%..\easy-devops.exe" (
  set "BIN=%SCRIPT_DIR%..\easy-devops.exe"
) else if exist "%SCRIPT_DIR%..\bin\easy-devops.exe" (
  set "BIN=%SCRIPT_DIR%..\bin\easy-devops.exe"
) else if exist "%SCRIPT_DIR%..\bin\easy-devops-windows-amd64.exe" (
  set "BIN=%SCRIPT_DIR%..\bin\easy-devops-windows-amd64.exe"
) else if exist "easy-devops.exe" (
  set "BIN=easy-devops.exe"
)

if "%BIN%"=="" (
  echo [ERROR] 未找到 easy-devops.exe 或 easy-devops-windows-amd64.exe。
  echo 请将可执行文件放到本脚本同目录、项目根目录或 bin\ 目录下，或先运行 scripts\build.ps1 构建。
  echo.
  pause
  exit /b 1
)

if not exist "%DATA_DIR%" mkdir "%DATA_DIR%"

set "ARGS=server --host %HOST% --port %PORT% --data-dir "%DATA_DIR%""
if not "%INTERNAL_URL%"=="" set "ARGS=%ARGS% --internal-url "%INTERNAL_URL%""
if not "%EXTERNAL_URL%"=="" set "ARGS=%ARGS% --external-url "%EXTERNAL_URL%""

echo ========================================================
echo   Easy-DevOps 中控服务启动
echo   程序: %BIN%
echo   监听: http://%HOST%:%PORT%
echo   数据: %DATA_DIR%
if not "%INTERNAL_URL%"=="" echo   内网地址: %INTERNAL_URL%
if not "%EXTERNAL_URL%"=="" echo   外网地址: %EXTERNAL_URL%
echo ========================================================
echo.

"%BIN%" %ARGS% %*
set "EXIT_CODE=%ERRORLEVEL%"

if not "%EXIT_CODE%"=="0" (
  echo.
  echo [ERROR] 服务异常退出，退出码: %EXIT_CODE%
  pause
)

exit /b %EXIT_CODE%
