@echo off
setlocal EnableExtensions
cd /d "%~dp0.."
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0start-go-prd.ps1"
if errorlevel 1 exit /b 1
exit /b 0
