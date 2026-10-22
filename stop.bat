@echo off
REM FreakinADs - stop.bat
REM Stops any running freakinads.exe process.
taskkill /F /IM freakinads.exe >nul 2>&1
if exist "%~dp0freakinads.pid" del /F "%~dp0freakinads.pid" >nul 2>&1
echo FreakinADs stopped.
