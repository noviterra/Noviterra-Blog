@echo off
setlocal
cd /d "%~dp0"

if not exist "%~dp0.env" (
  echo [error] Missing .env. Copy .env.example to .env and replace all secrets.
  exit /b 1
)
for /f "usebackq eol=# tokens=1,* delims==" %%A in ("%~dp0.env") do set "%%A=%%B"

echo [1/3] Close Old Service...
taskkill /f /im userapi.exe    >nul 2>&1
taskkill /f /im userrpc.exe    >nul 2>&1
taskkill /f /im articleapi.exe >nul 2>&1
taskkill /f /im articlerpc.exe >nul 2>&1
taskkill /f /im identityapi.exe >nul 2>&1
taskkill /f /im identityrpc.exe >nul 2>&1
taskkill /f /im commentapi.exe >nul 2>&1
taskkill /f /im commentrpc.exe >nul 2>&1
taskkill /f /im noticeapi.exe  >nul 2>&1
taskkill /f /im noticerpc.exe  >nul 2>&1
taskkill /f /im siteapi.exe    >nul 2>&1
taskkill /f /im siterpc.exe    >nul 2>&1
taskkill /f /im agentapi.exe   >nul 2>&1
taskkill /f /im agentrpc.exe   >nul 2>&1

echo [2/3] Close Old CMD Windows...
taskkill /f /fi "WINDOWTITLE eq userapi"    >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq userrpc"    >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq articleapi" >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq articlerpc" >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq identityapi" >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq identityrpc" >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq commentapi"  >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq commentrpc"  >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq noticeapi"   >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq noticerpc"   >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq siteapi"     >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq siterpc"     >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq agentapi"    >nul 2>&1
taskkill /f /fi "WINDOWTITLE eq agentrpc"    >nul 2>&1

rem 等 1 秒，确保 exe 文件锁和端口释放，否则 go build 覆盖 exe 会 Access is denied
timeout /t 1 /nobreak >nul

echo [3/3] go build .exe...
go build -o bin\userapi.exe    ./server/app/user/userapi       || goto :fail
go build -o bin\userrpc.exe    ./server/app/user/userrpc       || goto :fail
go build -o bin\articleapi.exe ./server/app/article/articleapi || goto :fail
go build -o bin\articlerpc.exe ./server/app/article/articlerpc || goto :fail
go build -o bin\identityapi.exe ./server/app/identity/identityapi || goto :fail
go build -o bin\identityrpc.exe ./server/app/identity/identityrpc || goto :fail
go build -o bin\commentapi.exe  ./server/app/comment/commentapi  || goto :fail
go build -o bin\commentrpc.exe  ./server/app/comment/commentrpc  || goto :fail
go build -o bin\noticeapi.exe   ./server/app/notice/noticeapi    || goto :fail
go build -o bin\noticerpc.exe   ./server/app/notice/noticerpc    || goto :fail
go build -o bin\siteapi.exe     ./server/app/site/siteapi        || goto :fail
go build -o bin\siterpc.exe     ./server/app/site/siterpc        || goto :fail
go build -o bin\agentapi.exe    ./server/app/agent/agentapi     || goto :fail
go build -o bin\agentrpc.exe    ./server/app/agent/agentrpc     || goto :fail

echo start...
start "identityrpc" cmd /k "%~dp0bin\identityrpc.exe"
start "identityapi" cmd /k "%~dp0bin\identityapi.exe"
start "userrpc"     cmd /k "%~dp0bin\userrpc.exe"
start "userapi"     cmd /k "%~dp0bin\userapi.exe"
start "articlerpc"  cmd /k "%~dp0bin\articlerpc.exe"
start "articleapi"  cmd /k "%~dp0bin\articleapi.exe"
start "commentrpc"  cmd /k "%~dp0bin\commentrpc.exe"
start "commentapi"  cmd /k "%~dp0bin\commentapi.exe"
start "noticerpc"   cmd /k "%~dp0bin\noticerpc.exe"
start "noticeapi"   cmd /k "%~dp0bin\noticeapi.exe"
start "siterpc"     cmd /k "%~dp0bin\siterpc.exe"
start "siteapi"     cmd /k "%~dp0bin\siteapi.exe"
start "agentrpc"    cmd /k "%~dp0bin\agentrpc.exe"
start "agentapi"    cmd /k "%~dp0bin\agentapi.exe"
goto :eof

:fail
echo.
echo go build err
pause
exit /b 1
