@echo off
cd /d "%~dp0"

echo [1/2] Starting game server in a new window...
start "RPG server" cmd /k go run ./cmd/server
timeout /t 4 /nobreak >nul

echo.
echo [2/2] Starting tunnel.
echo Find the link like https://xxxx.trycloudflare.com below and send it to players.
echo Do NOT close this window or the server window while people are playing.
echo.
cloudflared-windows-amd64.exe tunnel --url http://127.0.0.1:8080

echo.
echo Tunnel stopped.
pause