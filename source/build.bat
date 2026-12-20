@echo off
REM Needs Go 1.22+, Node.js (npm) and Windows tar. Fetches tools (SHA-256 verified) then builds.
powershell -ExecutionPolicy Bypass -File fetch_assets.ps1
if errorlevel 1 exit /b 1
go build -trimpath -ldflags "-H=windowsgui -s -w" -o F21Pro_Studio.exe .
