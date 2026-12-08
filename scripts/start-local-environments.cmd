@echo off
setlocal EnableExtensions
cd /d "%~dp0.."

call npm run build --prefix backend
if errorlevel 1 (
  echo [ERRO] Nao foi possivel compilar o backend NestJS para HML.
  exit /b 1
)
call scripts\start-prd.cmd
if errorlevel 1 exit /b 1
call scripts\start-hml.cmd
if errorlevel 1 exit /b 1

echo.
echo [ControleFacil] Ambientes locais iniciados.
echo [ControleFacil] PRD (Go): http://localhost:3000
echo [ControleFacil] HML (NestJS): http://localhost:3001
echo [ControleFacil] Frontend: http://localhost:4173
exit /b 0
