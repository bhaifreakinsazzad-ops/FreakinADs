# FreakinADs - run.ps1
# Starts freakinads.exe as a persistent detached background process.
# Uses WMI Win32_Process.Create to escape PowerShell job objects.
# Usage: powershell -File run.ps1

$WorkDir = $PSScriptRoot
$AppName = "FreakinADs"
$PortNum = 8080

# ── 1. Load .env file ────────────────────────────────────────────────────────
$envFile = Join-Path $WorkDir "freakinads.env"
if (Test-Path $envFile) {
    Write-Host "Loading environment from $envFile"
    Get-Content $envFile | ForEach-Object {
        if ($_ -match "^\s*#") { return }
        if ($_ -match "^\s*$") { return }
        $pair = $_ -split "=", 2
        if ($pair.Length -eq 2) {
            [System.Environment]::SetEnvironmentVariable($pair[0].Trim(), $pair[1].Trim(), "Process")
        }
    }
}

# ── 2. Ensure data/ directory ────────────────────────────────────────────────
$dataDir = Join-Path $WorkDir "data"
if (-not (Test-Path $dataDir)) {
    New-Item -ItemType Directory -Path $dataDir | Out-Null
    Write-Host "Created data/ directory."
}

# ── 3. Check binary ──────────────────────────────────────────────────────────
$binary = Join-Path $WorkDir "freakinads.exe"
if (-not (Test-Path $binary)) {
    Write-Error "Binary not found at $binary. Run: go build -o freakinads.exe ."
    exit 1
}

# ── 4. Stop existing instances ───────────────────────────────────────────────
$existing = Get-Process -Name "freakinads" -ErrorAction SilentlyContinue
if ($existing) {
    Write-Host "Stopping $($existing.Count) existing freakinads process(es)..."
    $existing | Stop-Process -Force -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 2
}

$conns = Get-NetTCPConnection -LocalPort $PortNum -ErrorAction SilentlyContinue
if ($conns) {
    foreach ($c in $conns) {
        if ($c.OwningProcess -gt 4) {
            Write-Host "Freeing port $PortNum (PID $($c.OwningProcess))"
            Stop-Process -Id $c.OwningProcess -Force -ErrorAction SilentlyContinue
        }
    }
    Start-Sleep -Seconds 2
}

# ── 5. Launch via WMI (escapes job object, no admin needed) ─────────────────
Write-Host "Launching $AppName..."
$wmi    = [wmiclass]"Win32_Process"
$result = $wmi.Create($binary, $WorkDir, $null)

if ($result.ReturnValue -ne 0) {
    Write-Error "WMI process creation failed (code $($result.ReturnValue)). See docs.microsoft.com/Win32_Process_Create"
    exit 1
}

$serverPID = $result.ProcessId
Write-Host "Launched PID: $serverPID"
$serverPID | Out-File (Join-Path $WorkDir "freakinads.pid") -Force

# ── 6. Health check (up to 30s) ──────────────────────────────────────────────
Write-Host "Waiting for server to become ready..."
$ready = $false
for ($i = 0; $i -lt 15; $i++) {
    Start-Sleep -Seconds 2
    # Abort early if the process already died
    $check = Get-Process -Id $serverPID -ErrorAction SilentlyContinue
    if (-not $check) {
        Write-Warning "Process $serverPID exited unexpectedly."
        break
    }
    try {
        $r = Invoke-WebRequest -Uri "http://localhost:${PortNum}/api/status" -UseBasicParsing -ErrorAction Stop
        if ($r.StatusCode -eq 200) {
            $ready = $true
            break
        }
    } catch { }
}

if ($ready) {
    Write-Host ""
    Write-Host "============================================================"
    Write-Host "  $AppName is UP at http://localhost:${PortNum}"
    Write-Host "  API Status : http://localhost:${PortNum}/api/status"
    Write-Host "  PID        : $serverPID"
    Write-Host "  Logs       : $(Join-Path $WorkDir 'server.log')"
    Write-Host "  Stop       : Stop-Process -Id $serverPID -Force"
    Write-Host "============================================================"
} else {
    $logPath = Join-Path $WorkDir "server.log"
    if (Test-Path $logPath) {
        Write-Warning "Last 20 lines of server.log:"
        Get-Content $logPath -Tail 20 | ForEach-Object { Write-Warning $_ }
    }
    Write-Error "$AppName did not become ready within 30 seconds. See server.log."
    exit 1
}
