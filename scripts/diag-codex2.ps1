$root = 'C:\Users\ai9\Documents\opentrinity'
Set-Location $root
$env:OPENTRINITY_API_KEY = (& py -3.11 scripts\claude_gateway_key.py 2>&1 | Out-String).Trim()
$marker = (Get-Content .demo-userdata\logs\gateway.log).Count
Write-Output '=== CODEX RUN ==='
$out = & 'C:\Users\ai9\AppData\Local\Programs\OpenAI\Codex\bin\codex.exe' exec --skip-git-repo-check 'Reply with exactly: CODEX VIA GATEWAY' 2>&1
Write-Output '--- codex stdout+stderr ---'
$out | Select-Object -Last 10 | ForEach-Object { Write-Output $_.ToString() }
Write-Output '--- exit: ' + $LASTEXITCODE
Write-Output '=== NEW GATEWAY LOG LINES ==='
Get-Content .demo-userdata\logs\gateway.log | Select-Object -Skip $marker | ForEach-Object { Write-Output $_ }
