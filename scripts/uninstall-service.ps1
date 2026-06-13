param(
  [string]$InstallDir = "C:\pbx-agent",
  [string]$ConfigPath = "C:\pbx-agent\config.yaml",
  [switch]$RemoveData
)

$ErrorActionPreference = "Stop"

if (-not ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltinRole]::Administrator)) {
  throw "Please run this script from an elevated PowerShell session."
}

$exe = Join-Path $InstallDir "pbx-agent.exe"
if (Test-Path $exe) {
  & $exe -config $ConfigPath stop 2>$null
  & $exe -config $ConfigPath uninstall
} else {
  Write-Warning "pbx-agent.exe not found at $exe; service may already be removed."
}

if ($RemoveData) {
  Remove-Item -Recurse -Force $InstallDir -ErrorAction SilentlyContinue
}
Write-Host "PBX Agent service uninstalled."
