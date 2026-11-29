$root = 'C:\Users\ai9\Documents\opentrinity'
Set-Location $root
$key = (& py -3.11 scripts\claude_gateway_key.py 2>&1 | Out-String).Trim()
$hdr = @{ Authorization = "Bearer $key"; 'Content-Type'='application/json' }
$m = (Get-Content .demo-userdata\logs\litellm.log).Count
foreach ($inc in @(@(), @('reasoning.encrypted_content'))) {
  $b = @{ model='nenifix-coder'; input='Say hi'; stream=$false }
  if ($inc.Count -gt 0) { $b['include'] = $inc }
  $js = $b | ConvertTo-Json -Depth 5 -Compress
  Write-Output ('--- include=' + ($inc -join ',') + ' ---')
  try { $res = Invoke-WebRequest -Uri http://127.0.0.1:3888/v1/responses -Headers $hdr -Method POST -Body $js -UseBasicParsing -TimeoutSec 120; Write-Output ('HTTP ' + $res.StatusCode) } catch { Write-Output ('ERR ' + $_.Exception.Message) }
}
Write-Output '=== LITELLM DELTA ==='
Get-Content .demo-userdata\logs\litellm.log | Select-Object -Skip $m | Select-String -Pattern 'Error|error|invalid|raw|maximum|path' | Select-Object -First 6 | ForEach-Object { $_.Line.Substring(0,[Math]::Min(600,$_.Line.Length)) }
