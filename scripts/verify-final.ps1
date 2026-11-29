$root = 'C:\Users\ai9\Documents\opentrinity'
Set-Location $root
$env:OPENTRINITY_API_KEY = (& py -3.11 scripts\claude_gateway_key.py 2>&1 | Out-String).Trim()
$m = (Get-Content .demo-userdata\logs\gateway.log).Count
Write-Output '=== CLAUDE CODE CLI ==='
$c = & "$env:USERPROFILE\.local\bin\claude.exe" -p 'Reply with exactly: CLAUDE VIA GATEWAY' 2>$null
$c | Where-Object { $_ -and $_.ToString().Trim() } | Select-Object -First 3 | ForEach-Object { Write-Output ('OUT: ' + $_.ToString().Trim()) }
Write-Output '=== CODEX CLI ==='
$x = & 'C:\Users\ai9\AppData\Local\Programs\OpenAI\Codex\bin\codex.exe' exec --skip-git-repo-check 'Reply with exactly: CODEX VIA GATEWAY' 2>$null
$x | Where-Object { $_ -and $_.ToString().Trim() } | Select-Object -Last 3 | ForEach-Object { Write-Output ('OUT: ' + $_.ToString().Trim()) }
Write-Output '=== GATEWAY STATUS LINES ==='
Get-Content .demo-userdata\logs\gateway.log | Select-Object -Skip $m | Where-Object { $_ -match 'responses|messages|chat' } | ForEach-Object { Write-Output $_ }
