@echo off
setlocal
cd /d "%~dp0.."

if not exist ".env" (
  echo [error] Missing .env in repository root.
  exit /b 1
)

docker compose --progress plain --env-file .env -f docker\compose.yaml build
