# Finance Agent - Silent Plaid Sync
# This script syncs transactions and checks alerts without showing a window

$ErrorActionPreference = "SilentlyContinue"

# Change to project directory
Set-Location "C:\Fizzy\Fresh\Code\finance-report"

# Load environment variables from .env if exists
if (Test-Path ".env") {
    Get-Content ".env" | ForEach-Object {
        if ($_ -match "^([^#][^=]+)=(.*)$") {
            [Environment]::SetEnvironmentVariable($matches[1], $matches[2], "Process")
        }
    }
}

# Log file for debugging
$logFile = "C:\Fizzy\Fresh\Code\finance-report\logs\sync.log"
$logDir = Split-Path $logFile
if (-not (Test-Path $logDir)) {
    New-Item -ItemType Directory -Path $logDir -Force | Out-Null
}

# Timestamp
$timestamp = Get-Date -Format "yyyy-MM-dd HH:mm:ss"

# Run the sync
try {
    $output = & "C:\Fizzy\Fresh\Code\finance-report\finance.exe" plaid sync 2>&1
    "$timestamp - Sync completed" | Out-File -Append $logFile
    $output | Out-File -Append $logFile
} catch {
    "$timestamp - Sync failed: $_" | Out-File -Append $logFile
}
