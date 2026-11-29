$ErrorActionPreference = 'Continue'
$root = 'C:\Users\ai9\Documents\opentrinity'
Set-Location $root
$env:OT_USER_DATA = "$root\.demo-userdata"
$env:OT_LITELLM_EXE = "$root\.phase0\venv2\Scripts\litellm.exe"
Write-Output '=== START ==='
& .\dist\opentrinity.exe start 2>&1 | Write-Output
for ($i=0; $i -lt 40; $i++) { Start-Sleep -Seconds 5; try { $r = Invoke-WebRequest -Uri http://127.0.0.1:3888/ready -UseBasicParsing -TimeoutSec 5; if ($r.StatusCode -eq 200) { Write-Output ('READY after ' + (($i+1)*5) + 's'); break } } catch {} }
$key = (& py -3.11 scripts\claude_gateway_key.py 2>&1 | Out-String).Trim()
$hdr = @{ Authorization = "Bearer $key"; 'Content-Type'='application/json' }
Write-Output '=== CODEX-SHAPED SSE ==='
$body = @{ model='nenifix-coder'; instructions='You are a coding assistant.'; input=@(@{type='message'; role='user'; content=@(@{type='input_text'; text='Say hi'})}); tools=@(@{type='function'; name='shell'; description='run a command'; parameters=@{type='object'; properties=@{command=@{type='string'}}; required=@('command')}}); tool_choice='auto'; parallel_tool_calls=$true; reasoning=@{effort='low'; summary='auto'}; store=$false; stream=$true } | ConvertTo-Json -Depth 10 -Compress
try { $res = Invoke-WebRequest -Uri http://127.0.0.1:3888/v1/responses -Headers $hdr -Method POST -Body $body -UseBasicParsing -TimeoutSec 180; Write-Output ('HTTP ' + $res.StatusCode); $c = $res.Content; Write-Output ('len ' + $c.Length); $errs = @($c -split "`n" | Select-String -Pattern 'error'); Write-Output ('error lines: ' + $errs.Count); $errs | Select-Object -First 5 | ForEach-Object { Write-Output $_.ToString().Substring(0,[Math]::Min(400,$_.ToString().Length)) } } catch { Write-Output ('ERR ' + $_.Exception.Message) }
Write-Output '=== DONE ==='
