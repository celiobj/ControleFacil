@echo off
setlocal EnableExtensions
cd /d "%~dp0.."
call scripts\start-prd.cmd
if errorlevel 1 exit /b 1
echo [ControleFacil] PRD usando Go; frontend em http://localhost:4173
exit /b 0
