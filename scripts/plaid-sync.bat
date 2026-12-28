@echo off
setlocal enabledelayedexpansion
cd /d C:\Fizzy\Fresh\Code\finance-report

:: Rotate log if > 1MB (1048576 bytes)
set "logfile=logs\plaid-sync.log"
set "maxsize=1048576"

if exist "%logfile%" (
    for %%A in ("%logfile%") do set filesize=%%~zA
    if !filesize! gtr %maxsize% (
        del "logs\plaid-sync.old.log" 2>nul
        move "%logfile%" "logs\plaid-sync.old.log" >nul
    )
)

:: Run sync with timestamp
echo. >> "%logfile%"
echo [%date% %time%] >> "%logfile%"
finance.exe plaid sync >> "%logfile%" 2>&1
