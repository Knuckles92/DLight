@echo off
cd /d "%~dp0"
set "app=dist\dlight-windows-amd64.exe"
if exist "dlight-windows-amd64.exe" set "app=dlight-windows-amd64.exe"
if not exist "%app%" (
 echo Build or extract the Windows release first.
 pause
 exit /b 1
)
start "" /b powershell.exe -NoProfile -NonInteractive -Command "Start-Sleep -Seconds 1; Start-Process 'http://127.0.0.1:8738/'"
"%app%" -demo
if errorlevel 1 pause
