$ErrorActionPreference = 'Continue'
$root = 'C:\Users\ai9\Documents\opentrinity'
Set-Location $root
$env:OT_USER_DATA = "$root\.demo-userdata"
$env:OT_LITELLM_EXE = "$root\.phase0\venv2\Scripts\litellm.exe"
& .\dist\opentrinity.exe stop 2>&1 | Write-Output
Start-Sleep -Seconds 6
& .\dist\opentrinity.exe start 2>&1 | Write-Output
for ($i=0; $i -lt 40; $i++) { Start-Sleep -Seconds 5; try { $r = Invoke-WebRequest -Uri http://127.0.0.1:3888/ready -UseBasicParsing -TimeoutSec 5; if ($r.StatusCode -eq 200) { Write-Output ('READY after ' + (($i+1)*5) + 's'); break } } catch {} }
$env:OPENTRINITY_API_KEY = (& py -3.11 scripts\claude_gateway_key.py 2>&1 | Out-String).Trim()
Write-Output '=== CODEX ==='
& 'C:\Users\ai9\AppData\Local\Programs\OpenAI\Codex\bin\codex.exe' exec --skip-git-repo-check 'Reply with exactly: CODEX VIA GATEWAY' 2>&1 | Select-Object -Last 8
Write-Output '=== CLAUDE ==='
& "$env:USERPROFILE\.local\bin\claude.exe" -p 'Reply with exactly: CLAUDE VIA GATEWAY' 2>&1 | Select-Object -Last 8
Write-Output '=== REJECTED MODELS ==='
Get-Content .demo-userdata\logs\gateway.log -Tail 60 | Select-String -Pattern 'rejected_model' | Select-Object -Last 10 | ForEach-Object { $_.Line }
Write-Output '=== DONE ==='
