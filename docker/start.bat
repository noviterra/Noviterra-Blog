@echo off
setlocal
cd /d "%~dp0.."

if not exist ".env" (
  echo [error] Missing .env in repository root.
  exit /b 1
)

docker compose --env-file .env -f docker\compose.yaml up -d
