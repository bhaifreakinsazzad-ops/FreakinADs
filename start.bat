@echo off
REM FreakinADs - start.bat
REM Launches freakinads.exe as a detached background process.
REM Run this from the FreakinADs project directory.

SET WORKDIR=%~dp0
cd /d "%WORKDIR%"

REM Kill any existing instance
taskkill /F /IM freakinads.exe >nul 2>&1
timeout /t 2 /nobreak >nul

REM Launch detached (new hidden window, independent process group)
start "" /B /MIN "%WORKDIR%freakinads.exe"

echo FreakinADs launched in background.
echo API: http://localhost:8080/api/status
echo Logs: %WORKDIR%server.log
