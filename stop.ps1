# FreakinADs - stop.ps1
# Stops any running freakinads.exe process and frees the port.
# Usage: powershell -File stop.ps1

$WorkDir = $PSScriptRoot
$PortNum = 8080

Write-Host "Stopping FreakinADs..."

# 1. Stop by PID file if present
$pidFile = Join-Path $WorkDir "freakinads.pid"
if (Test-Path $pidFile) {
    $savedPid = Get-Content $pidFile -ErrorAction SilentlyContinue
    if ($savedPid -and ($savedPid -as [int])) {
        $p = Get-Process -Id ([int]$savedPid) -ErrorAction SilentlyContinue
        if ($p -and $p.ProcessName -like "*freakinads*") {
            Write-Host "Stopping process by PID: $savedPid"
            Stop-Process -Id ([int]$savedPid) -Force -ErrorAction SilentlyContinue
        }
    }
    Remove-Item $pidFile -Force -ErrorAction SilentlyContinue
}

# 2. Stop any remaining processes by name
$existing = Get-Process -Name "freakinads" -ErrorAction SilentlyContinue
if ($existing) {
    Write-Host "Stopping $($existing.Count) freakinads process(es) by name..."
    $existing | Stop-Process -Force -ErrorAction SilentlyContinue
}

# 3. Check and free port if still bound
$conns = Get-NetTCPConnection -LocalPort $PortNum -ErrorAction SilentlyContinue
if ($conns) {
    foreach ($c in $conns) {
        if ($c.OwningProcess -gt 4) {
            Write-Host "Freeing port $PortNum (PID $($c.OwningProcess))"
            Stop-Process -Id $c.OwningProcess -Force -ErrorAction SilentlyContinue
        }
    }
}

Start-Sleep -Seconds 1
$remaining = Get-Process -Name "freakinads" -ErrorAction SilentlyContinue
if (-not $remaining) {
    Write-Host "FreakinADs stopped successfully."
} else {
    Write-Warning "Some processes could not be stopped."
}
