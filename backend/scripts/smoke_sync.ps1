$ErrorActionPreference = 'Stop'
$base = 'http://127.0.0.1:8070/api'

function Assert($cond, $msg) {
  if (-not $cond) { Write-Host "  x $msg" -ForegroundColor Red; throw $msg }
  Write-Host "  OK $msg" -ForegroundColor Green
}

Write-Host "== 服务健康检查" -ForegroundColor Cyan
try { $h = Invoke-RestMethod -Uri 'http://127.0.0.1:8070/healthz' -TimeoutSec 3 } catch { throw '服务未启动，请先运行 bin\server.exe' }
Assert ($h.data.status -eq 'ok') '服务在线'

Write-Host "== 管理员登录" -ForegroundColor Cyan
$login = Invoke-RestMethod -Uri "$base/auth/login" -Method Post -ContentType 'application/json' -Body ([System.Text.Encoding]::UTF8.GetBytes('{"username":"admin","password":"123456"}'))
$H = @{ Authorization = "Bearer $($login.data.token)" }
Assert ($login.code -eq 0) '登录成功'

Write-Host "== 通讯录同步（异步 + 进度）" -ForegroundColor Cyan
$start = Invoke-RestMethod -Uri "$base/admin/org/sync" -Method Post -Headers $H -ContentType 'application/json' -Body ([System.Text.Encoding]::UTF8.GetBytes('{"disableMissing":false}'))
Assert ($start.code -eq 0) '启动同步返回成功'
Assert ($start.data.jobId -ne $null) "返回任务号 $($start.data.jobId)"
Assert ($start.data.status -eq 'running' -or $start.data.status -eq 'success') "任务状态 $($start.data.status)"

$job = $null
for ($i = 0; $i -lt 120; $i++) {
  Start-Sleep -Milliseconds 500
  $p = Invoke-RestMethod -Uri "$base/admin/org/sync/progress" -Headers $H
  $job = $p.data
  if ($job.status -ne 'running') { break }
}
Assert ($job.status -eq 'success') "同步完成，状态 $($job.status)"
Assert ($job.percent -eq 100) "进度 100%"
Assert ($job.result -ne $null) "返回统计：部门新增 $($job.result.deptCreated) / 更新 $($job.result.deptUpdated)，成员新增 $($job.result.userCreated) / 更新 $($job.result.userUpdated)"
Assert ($job.result.deptTotal -gt 0) "部门总量 $($job.result.deptTotal)"
Assert ($job.durationMs -ge 0) "耗时 $($job.durationMs)ms"
Write-Host "  -> $($job.message)"

Write-Host "== 同步任务重入（已在执行时复用同一任务）" -ForegroundColor Cyan
$again = Invoke-RestMethod -Uri "$base/admin/org/sync" -Method Post -Headers $H -ContentType 'application/json' -Body ([System.Text.Encoding]::UTF8.GetBytes('{"disableMissing":false}'))
Assert ($again.code -eq 0) '重复点击不报错'
Assert ($again.data.jobId -ne $null) '返回任务号（完成后为新任务号）'

Write-Host ""
Write-Host "全部同步冒烟用例通过" -ForegroundColor Green
