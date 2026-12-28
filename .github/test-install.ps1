# Runs the real .exe like a double-click, with a minimal PhoneBox config, and checks the result.
$ErrorActionPreference = 'Stop'
$env:CGO_ENABLED = '0'
go build -ldflags '-H windowsgui' -o "$env:RUNNER_TEMP\sc-phonebox.exe" .
if ($LASTEXITCODE) { throw 'build' }
$cfg = "$env:APPDATA\PhoneBox\config.json"
New-Item -ItemType Directory -Force (Split-Path $cfg) | Out-Null
# like the default file of a new PhoneBox: comments, and pages that are only template names
@'
{
  // Settings: http://127.0.0.1:8765
  "port": 8765,
  "pages": [
    { "template": "home" }, /* first page */
  ],
  "shortcuts": []
}
'@ | Set-Content $cfg
$exe = "$env:LOCALAPPDATA\sc-phonebox\sc-phonebox.exe"

foreach ($n in 1, 2) {   # the second time is an update, with sc-phonebox already running
  $p = Start-Process "$env:RUNNER_TEMP\sc-phonebox.exe" -PassThru
  $serve = $null
  foreach ($i in 1..60) {
    Start-Sleep -Milliseconds 500
    $serve = @(Get-CimInstance Win32_Process -Filter "Name='sc-phonebox.exe'" | Where-Object { $_.CommandLine -like '*serve*' })
    if ($serve) { break }
  }
  Start-Sleep 2
  $p.Refresh()
  "run ${n}: window = '$($p.MainWindowTitle)', running copies = $($serve.Count)"
  if ($serve.Count -ne 1 -or $serve[0].ExecutablePath -ne $exe) { throw 'sc-phonebox is not running' }
  Stop-Process $p -ErrorAction SilentlyContinue
}
$run = (Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run').'sc-phonebox'
if ($run -ne "`"$exe`" serve") { throw "start with Windows: $run" }
$c = Get-Content $cfg -Raw | ConvertFrom-Json
if (@($c.pages | Where-Object id -eq starcitizen).Count -ne 1 -or @($c.shortcuts | Where-Object id -eq sc).Count -ne 1 -or $c.shortcuts[0].cmd -ne $exe) { throw 'config PhoneBox' }
if (-not (Test-Path "$env:APPDATA\sc-phonebox\config.json")) { throw 'sc-phonebox config' }
Get-Content "$env:LOCALAPPDATA\sc-phonebox\log.txt"
Get-Process sc-phonebox | Stop-Process
'Install, update and start with Windows: OK'
