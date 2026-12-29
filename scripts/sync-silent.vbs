' Finance Agent - Silent Sync Launcher
' This VBS script runs the PowerShell sync completely hidden (no window)

Set objShell = CreateObject("WScript.Shell")
objShell.Run "powershell.exe -ExecutionPolicy Bypass -WindowStyle Hidden -File ""C:\Fizzy\Fresh\Code\finance-report\scripts\sync.ps1""", 0, False
