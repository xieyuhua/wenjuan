# 接口冒烟测试：启动服务 → 走通「登录 → 表单 → 提交 → 我的记录 → 核销 → 导出」全链路
# 用法: powershell -ExecutionPolicy Bypass -File scripts/smoke_api.ps1
$ErrorActionPreference = 'Stop'
$base = if ($env:API_BASE) { $env:API_BASE } else { 'http://127.0.0.1:8070' }
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

function Write-Step($msg) { Write-Host "`n== $msg" -ForegroundColor Cyan }
function Assert($cond, $msg) {
    if (-not $cond) { Write-Host "  x $msg" -ForegroundColor Red; throw $msg }
    Write-Host "  OK $msg" -ForegroundColor Green
}
# 统一以 UTF-8 字节发送 JSON（兼容 Windows PowerShell 5.1 中文编码）
function Post-Json($url, $obj, $headers) {
    $json = $obj | ConvertTo-Json -Depth 8 -Compress
    $bytes = [System.Text.Encoding]::UTF8.GetBytes($json)
    if ($headers) {
        return Invoke-RestMethod -Uri $url -Method Post -ContentType 'application/json; charset=utf-8' -Body $bytes -Headers $headers
    }
    return Invoke-RestMethod -Uri $url -Method Post -ContentType 'application/json; charset=utf-8' -Body $bytes
}

function Put-Json($url, $obj, $headers) {
    $json = $obj | ConvertTo-Json -Depth 8 -Compress
    $bytes = [System.Text.Encoding]::UTF8.GetBytes($json)
    return Invoke-RestMethod -Uri $url -Method Put -ContentType 'application/json; charset=utf-8' -Body $bytes -Headers $headers
}

$server = $null
$started = $false
try {
    try {
        Invoke-RestMethod -Uri "$base/healthz" -TimeoutSec 3 | Out-Null
        Write-Host "服务已在运行: $base" -ForegroundColor Yellow
    } catch {
        Write-Step "启动后端服务"
        $server = Start-Process -FilePath ".\bin\server.exe" -ArgumentList "-c", "configs/config.yaml" `
            -RedirectStandardOutput ".\data\smoke.out.log" -RedirectStandardError ".\data\smoke.err.log" -PassThru -WindowStyle Hidden
        $started = $true
        for ($i = 0; $i -lt 40; $i++) {
            Start-Sleep -Milliseconds 500
            try { Invoke-RestMethod -Uri "$base/healthz" -TimeoutSec 2 | Out-Null; break } catch { }
        }
        Assert ($null -ne $server -and -not $server.HasExited) "服务进程已启动 (PID=$($server.Id))"
    }

    Write-Step "健康检查 / 公共配置"
    $health = Invoke-RestMethod -Uri "$base/healthz"
    Assert ($health.code -eq 0) "GET /healthz 正常"
    $pub = Invoke-RestMethod -Uri "$base/api/public/config"
    Assert ($pub.code -eq 0 -and $null -ne $pub.data.switches) "GET /api/public/config 返回开关与装修配置"
    Assert ($pub.data.appearance.siteName) "装修配置 siteName = $($pub.data.appearance.siteName)"

    Write-Step "账号密码登录"
    $login = Post-Json "$base/api/auth/login" @{ username = 'admin'; password = '123456' } $null
    Assert ($login.code -eq 0 -and $login.data.token) "admin 登录成功"
    $h = @{ Authorization = "Bearer $($login.data.token)" }
    Assert ($login.data.profile.deptFullName) "返回组织层级: $($login.data.profile.deptFullName)"

    Write-Step "当前用户 / 组织架构"
    $me = Invoke-RestMethod -Uri "$base/api/auth/me" -Headers $h
    Assert ($me.data.role -eq 'super_admin') "GET /api/auth/me → 角色 $($me.data.roleName)"
    $tree = Invoke-RestMethod -Uri "$base/api/admin/org/tree" -Headers $h
    Assert ($tree.data.list.Count -ge 1) "部门树根节点数 = $($tree.data.list.Count)"

    Write-Step "门店下拉搜索"
    $stores = Invoke-RestMethod -Uri "$base/api/stores/search?keyword=%E4%B8%8A%E6%B5%B7&limit=10" -Headers $h
    Assert ($stores.data.list.Count -ge 1) "搜索「上海」命中 $($stores.data.list.Count) 家门店"

    Write-Step "表单列表（待办卡片）"
    $cards = Invoke-RestMethod -Uri "$base/api/forms" -Headers $h
    Assert ($cards.data.total -ge 1) "可见表单 $($cards.data.total) 个"
    $verifyCard = $cards.data.list | Where-Object { $_.type -eq 'verify' } | Select-Object -First 1
    $collectCard = $cards.data.list | Where-Object { $_.type -eq 'collect' } | Select-Object -First 1
    Assert ($null -ne $verifyCard) "存在核销类表单: $($verifyCard.title)"
    Assert ($null -ne $collectCard) "存在收集类表单: $($collectCard.title)"

    Write-Step "表单详情（字段定义）"
    $detail = Invoke-RestMethod -Uri "$base/api/forms/$($verifyCard.id)" -Headers $h
    Assert ($detail.data.fields.Count -ge 3) "字段数 = $($detail.data.fields.Count)"

    Write-Step "提交信息收集表"
    $store = $stores.data.list[0]
    $submitBody = @{
        formId = $collectCard.id
        data   = @{
            store        = "$($store.id)"
            inspect_date = (Get-Date).ToString('yyyy-MM-dd')
            inspector    = '系统管理员'
            score        = 4
            issues       = @('陈列不规范')
            detail       = '冒烟测试提交'
        }
        source = 'web'
    }
    $sub = Post-Json "$base/api/submissions" $submitBody $h
    Assert ($sub.code -eq 0 -and $sub.data.id) "提交成功，记录 ID = $($sub.data.id)"
    Assert ($sub.data.deptL1 -and $sub.data.storeName) "记录已带组织层级($($sub.data.deptL1)/$($sub.data.deptL2)) 与门店($($sub.data.storeName))"

    Write-Step "提交登记核销表 + 字段校验"
    $verifyBody = @{
        formId = $verifyCard.id
        data   = @{
            store        = "$($store.id)"
            material     = '冒烟测试物料'
            quantity     = 3
            unit         = '件'
            receiver     = '系统管理员'
            receive_date = (Get-Date).ToString('yyyy-MM-dd')
        }
    }
    $vsub = Post-Json "$base/api/submissions" $verifyBody $h
    Assert ($vsub.code -eq 0 -and $vsub.data.verifyStatus -eq 'pending') "核销类提交成功，核销状态 = pending，核销码 = $($vsub.data.verifyCode)"
    $badOk = $false
    try { Post-Json "$base/api/submissions" @{ formId = $verifyCard.id; data = @{ store = "$($store.id)"; material = '缺字段' } } $h | Out-Null }
    catch { $badOk = $true; Write-Host "  -> 预期内的校验失败: $($_.ErrorDetails.Message)" -ForegroundColor DarkGray }
    Assert $badOk "缺必填字段被拦截"

    Write-Step "我的提交记录"
    $mine = Invoke-RestMethod -Uri "$base/api/my/submissions?page=1&pageSize=10" -Headers $h
    Assert ($mine.data.total -ge 2) "我的记录 total = $($mine.data.total)"
    $summary = Invoke-RestMethod -Uri "$base/api/my/submissions/summary" -Headers $h
    Assert ($summary.code -eq 0) "我的记录统计: 总 $($summary.data.total) / 待核销 $($summary.data.pending)"

    Write-Step "核销操作"
    $rec = Invoke-RestMethod -Uri "$base/api/admin/submissions?formId=$($verifyCard.id)&verifyStatus=pending&page=1&pageSize=5" -Headers $h
    Assert ($rec.data.total -ge 1) "待核销记录 $($rec.data.total) 条"
    $target = $rec.data.list[0]
    $v = Post-Json "$base/api/admin/submissions/$($target.id)/verify" @{ remark = '冒烟测试核销' } $h
    Assert ($v.code -eq 0 -and $v.data.verifyStatus -eq 'passed') "核销成功 → $($v.data.verifyStatus) / $($v.data.verifyByName)"

    Write-Step "统计与日志"
    $stats = Invoke-RestMethod -Uri "$base/api/admin/stats" -Headers $h
    Assert ($stats.data.submissionCount -ge 2) "提交总数 = $($stats.data.submissionCount)"
    $logs = Invoke-RestMethod -Uri "$base/api/admin/logs?page=1&pageSize=5" -Headers $h
    Assert ($logs.data.total -ge 1) "操作日志 $($logs.data.total) 条（审计中间件生效）"

    Write-Step "导出 Excel（含组织层级）"
    $out = Join-Path $root "data\export-smoke.xlsx"
    if (Test-Path $out) { Remove-Item $out -Force }
    Invoke-WebRequest -Uri "$base/api/admin/export/submissions?formId=$($verifyCard.id)" -Headers $h -OutFile $out
    $fi = Get-Item $out
    Assert ($fi.Length -gt 4000) "导出文件生成，大小 $([math]::Round($fi.Length/1KB,1)) KB"

    Write-Step "后台表单管理：新建 → 编辑 → 停用 → 删除"
    $newForm = Post-Json "$base/api/admin/forms" @{
        title       = '冒烟测试表单'
        subtitle    = '自动化用例'
        type        = 'collect'
        requireStore = $false
        badge       = '测试'
        fields      = @(
            @{ key = 'name'; label = '姓名'; type = 'text'; required = $true; width = 'half'; showInList = $true },
            @{ key = 'level'; label = '评级'; type = 'select'; required = $false; options = @(@{ label = 'A'; value = 'A' }, @{ label = 'B'; value = 'B' }) }
        )
    } $h
    Assert ($newForm.code -eq 0 -and $newForm.data.id) "新建表单成功 id=$($newForm.data.id)"
    $fid = $newForm.data.id

    $edited = Put-Json "$base/api/admin/forms/$fid" @{
        title        = '冒烟测试表单-已修改'
        subtitle     = '自动化用例'
        type         = 'collect'
        requireStore = $false
        status       = 1
        fields       = $newForm.data.fields
    } $h
    Assert ($edited.code -eq 0 -and $edited.data.title -eq '冒烟测试表单-已修改') "编辑表单成功（字段定义保留 $($edited.data.fields.Count) 个）"

    $off = Put-Json "$base/api/admin/forms/$fid/status" @{ status = 0 } $h
    Assert ($off.code -eq 0) "表单开关：停用成功"

    $del = Invoke-RestMethod -Uri "$base/api/admin/forms/${fid}?force=1" -Method Delete -Headers $h
    Assert ($del.code -eq 0) "删除表单成功"

    Write-Step "权限校验"
    $login2 = Post-Json "$base/api/auth/login" @{ username = 'zhangsan'; password = '123456' } $null
    $h2 = @{ Authorization = "Bearer $($login2.data.token)" }
    $forbidden = $false
    try { Invoke-RestMethod -Uri "$base/api/admin/stats" -Headers $h2 | Out-Null } catch { $forbidden = $true }
    Assert $forbidden "普通员工访问后台接口被拒绝"
    $mine2 = Invoke-RestMethod -Uri "$base/api/my/submissions" -Headers $h2
    Assert ($mine2.code -eq 0) "普通员工可查看自己的记录 total=$($mine2.data.total)"
    $other = $false
    try { Invoke-RestMethod -Uri "$base/api/submissions/$($sub.data.id)" -Headers $h2 | Out-Null } catch { $other = $true }
    Assert $other "普通员工无法查看他人记录"

    Write-Step "企业微信首次登录：用户名已占用时复用账号（线上 1062 回归用例）"
    $tag = Get-Random -Minimum 1000 -Maximum 9999
    $probeUid = "probe$tag"
    $probeName = "wx_$probeUid"
    $probe = Post-Json "$base/api/admin/org/employees" @{ username = $probeName; name = '企微冲突测试'; deptId = 5; role = 'user'; password = '123456'; status = 1 } $h
    Assert ($probe.code -eq 0) "预置账号 $probeName 创建成功（未绑定企微 ID）"
    $wl = Post-Json "$base/api/auth/wecom/mock-login" @{ userId = $probeUid; name = '企微冲突测试' } $null
    Assert ($wl.code -eq 0 -and $wl.data.profile.username -eq $probeName) "同一 userId 授权登录复用已有账号 → $($wl.data.profile.username)（不再报 Duplicate entry）"
    $wl2 = Post-Json "$base/api/auth/wecom/mock-login" @{ userId = $probeUid } $null
    Assert ($wl2.code -eq 0 -and $wl2.data.profile.id -eq $wl.data.profile.id) "再次登录按 wecom_user_id 命中，未重复开户"
    try { Invoke-RestMethod -Uri "$base/api/admin/org/employees/$($probe.data.id)" -Method Delete -Headers $h | Out-Null } catch {}

    Write-Step "企业微信 UserID 即工号：按工号匹配已有账号"
    $eno = "E9$tag"
    $probe2 = Post-Json "$base/api/admin/org/employees" @{ username = "user$tag"; name = '工号匹配测试'; employeeNo = $eno; deptId = 5; role = 'user'; password = '123456'; status = 1 } $h
    Assert ($probe2.code -eq 0) "预置账号 user$tag / 工号 $eno 创建成功"
    $wl3 = Post-Json "$base/api/auth/wecom/mock-login" @{ userId = $eno; name = '工号匹配测试' } $null
    Assert ($wl3.code -eq 0 -and $wl3.data.profile.id -eq $probe2.data.id) "企微 userId=$eno 按工号命中 → 复用账号 $($wl3.data.profile.username)"
    $newEno = "E7$tag"
    $wl4 = Post-Json "$base/api/auth/wecom/mock-login" @{ userId = $newEno; name = '新入职同事' } $null
    Assert ($wl4.code -eq 0 -and $wl4.data.profile.username -eq $newEno -and $wl4.data.profile.employeeNo -eq $newEno) "未登记的工号自动开户：用户名与工号均为 $($wl4.data.profile.username)"
    try { Invoke-RestMethod -Uri "$base/api/admin/org/employees/$($probe2.data.id)" -Method Delete -Headers $h | Out-Null } catch {}

    Write-Step "企业微信 mock 登录"
    $mock = Post-Json "$base/api/auth/wecom/mock-login" @{ userId = 'lisi' } $null
    Assert ($mock.code -eq 0 -and $mock.data.profile.name) "mock 授权登录成功 → $($mock.data.profile.name)"

    Write-Host "`n全部冒烟用例通过" -ForegroundColor Green
}
finally {
    if ($started -and $server -and -not $server.HasExited) {
        Stop-Process -Id $server.Id -Force -ErrorAction SilentlyContinue
        Write-Host "`n已停止测试服务 (PID=$($server.Id))" -ForegroundColor Yellow
    }
}
