# Installs nexusql-setup.exe on a real Windows, uses it, installs over it and removes it. For CI.
param([Parameter(Mandatory)][string]$Setup)
$ErrorActionPreference = 'Stop'
if (-not $env:CI) { throw 'This replaces your PATH; it is only for a throwaway CI machine.' }
$dir = "$env:LOCALAPPDATA\Programs\NexusQL"
$link = "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\NexusQL.lnk"
$entry = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\NexusQL'
$health = 'http://127.0.0.1:7080/api/health'

function Check($what, $ok) { if (-not $ok) { throw "FAILED: $what" }; Write-Host "ok: $what" }
function Until($what, [scriptblock]$test) {
  foreach ($i in 1..60) { if (& $test) { Write-Host "ok: $what"; return }; Start-Sleep -Milliseconds 500 }
  Get-Content "$HOME\.nexusql\nexusql.log" -ErrorAction SilentlyContinue | Write-Host
  throw "FAILED: $what"
}
function RawPath { (Get-Item 'HKCU:\Environment').GetValue('Path', '', 'DoNotExpandEnvironmentNames') }
function Answers {
  try { $t = (Get-Content "$HOME\.nexusql\token" -Raw).Trim(); (Invoke-RestMethod $health -Headers @{Authorization = "Bearer $t"} -TimeoutSec 2).version -eq '9.9.9' } catch { $false }
}
function Install { (Start-Process $Setup '/S' -Wait -PassThru).ExitCode }
function Open { Start-Process "$dir\nexusql-launcher.exe" '-browser=false', '-keychain=false' }

$before = '%USERPROFILE%\my tools;C:\other'
New-ItemProperty 'HKCU:\Environment' Path -Value $before -PropertyType ExpandString -Force | Out-Null

Check 'it installs' ((Install) -eq 0)
Check 'the files, the Start menu icon and the Settings entry are there' ((Test-Path "$dir\nexusql.exe") -and (Test-Path $link) -and (Test-Path $entry))
Check 'PATH gains only its folder' ((RawPath) -eq "$before;$dir")
Check 'PATH keeps its type' ((Get-Item 'HKCU:\Environment').GetValueKind('Path') -eq 'ExpandString')

Open
Until 'the launcher starts it' { Answers }
Check 'no window shows' (-not (Get-Process nexusql | Where-Object { $_.MainWindowHandle -ne 0 }))
Check 'it installs over a running one' ((Install) -eq 0)
Check 'which it stopped' (-not (Answers))
Check 'PATH is not added twice' ((RawPath) -eq "$before;$dir")

Open
Until 'it starts again' { Answers }
& "$dir\nexusql.exe" quit
Check 'nexusql quit stops it' ($LASTEXITCODE -eq 0 -and -not (Answers))

Open
Until 'it runs before the uninstall' { Answers }
Start-Process "$dir\uninstall.exe" '/S'
Until 'it uninstalls while running' { -not (Test-Path $dir) -and -not (Test-Path $entry) }
Check 'the icon is gone' (-not (Test-Path $link))
Check 'PATH is as it was' ((RawPath) -eq $before)
Check 'saved projects stay' (Test-Path "$HOME\.nexusql\token")
