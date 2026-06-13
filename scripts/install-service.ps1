param(
  [string]$InstallDir = "C:\pbx-agent",
  [string]$ConfigPath = "C:\pbx-agent\config.yaml",
  [string]$BinaryPath = ""
)

$ErrorActionPreference = "Stop"

if (-not ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltinRole]::Administrator)) {
  throw "Please run this script from an elevated PowerShell session."
}

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
New-Item -ItemType Directory -Force -Path (Join-Path $InstallDir "state") | Out-Null
New-Item -ItemType Directory -Force -Path "C:\pbx\logs" | Out-Null

if ([string]::IsNullOrWhiteSpace($BinaryPath)) {
  $BinaryPath = Join-Path $PSScriptRoot "..\dist\pbx-agent-windows-amd64.exe"
}
if (-not (Test-Path $BinaryPath)) {
  throw "Binary not found: $BinaryPath. Build with scripts\build-cross.sh or provide -BinaryPath."
}

Copy-Item -Force $BinaryPath (Join-Path $InstallDir "pbx-agent.exe")
if (-not (Test-Path $ConfigPath)) {
  Copy-Item -Force (Join-Path $PSScriptRoot "..\configs\config.yaml") $ConfigPath
}

& (Join-Path $InstallDir "pbx-agent.exe") -config $ConfigPath install
& (Join-Path $InstallDir "pbx-agent.exe") -config $ConfigPath start
Write-Host "PBX Agent installed and started. Metrics: http://localhost:2112/metrics Web: http://localhost:8088/"
