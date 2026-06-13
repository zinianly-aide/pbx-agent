param([string]$Config="C:\pbx-agent\config.yaml")
New-Item -ItemType Directory -Force C:\pbx-agent\state | Out-Null
.\pbx-agent.exe -config $Config install
.\pbx-agent.exe start
