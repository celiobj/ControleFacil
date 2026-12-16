@echo off
setlocal EnableExtensions
cd /d "%~dp0.."
set "PROJECT_ROOT=%CD%"

where node >nul 2>&1
if errorlevel 1 (
  echo [ERRO] Node.js nao encontrado no PATH.
  exit /b 1
)
echo [ControleFacil] Compilando backend NestJS para rollback...
call npm run build --prefix backend
if errorlevel 1 (
  echo [ERRO] Nao foi possivel compilar o backend NestJS.
  exit /b 1
)
echo [ControleFacil] Compilando frontend...
call npm run build --prefix frontend
if errorlevel 1 (
  echo [ERRO] Nao foi possivel compilar o frontend.
  exit /b 1
)

node scripts\copy-frontend.js
if errorlevel 1 exit /b 1

start "ControleFacil PRD NestJS Backend" /b cmd /c "set APP_ENV=prd&&set PORT=3000&&node backend\dist\main.js"
start "ControleFacil Frontend" /b cmd /c "npm run preview --prefix frontend -- --host 0.0.0.0 --port 4173"

echo [ControleFacil] Rollback NestJS: http://localhost:3000
echo [ControleFacil] Frontend: http://localhost:4173
exit /b 0
