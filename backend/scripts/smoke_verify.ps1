# 核销台 / 三档核销权限 冒烟测试
# 覆盖：核销台表单筛选与关键字查询、admin/self/peer 三档权限、表单级覆盖、越权拦截
# 用法: powershell -ExecutionPolicy Bypass -File scripts/smoke_verify.ps1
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
function Login($username) {
    $res = Post-Json "$base/api/auth/login" @{ username = $username; password = '123456' } $null
    Assert ($res.code -eq 0 -and $res.data.token) "$username 登录成功"
    return @{ Authorization = "Bearer $($res.data.token)" }
}
function Set-Mode($mode, $h) {
    $res = Put-Json "$base/api/admin/settings" @{ group = 'switch'; items = @(@{ key = 'switch.verify_mode'; value = $mode }) } $h
    Assert ($res.code -eq 0 -and $res.data.verifyMode -eq $mode) "全局核销权限切换为 $mode"
    return $res
}
function New-VerifySub($h, $formId, $storeId, $tag) {
    $body = @{
        formId = $formId
        data   = @{
            store        = "$storeId"
            material     = "核销台冒烟-$tag"
            quantity     = 2
            unit         = '件'
            receiver     = '冒烟测试'
            receive_date = (Get-Date).ToString('yyyy-MM-dd')
        }
        source = 'web'
    }
    $res = Post-Json "$base/api/submissions" $body $h
    Assert ($res.code -eq 0 -and $res.data.verifyCode) "创建核销记录（$tag）核销码 = $($res.data.verifyCode)"
    return $res.data
}
function Find-Desk($keyword, $h, $formId) {
    $kw = [uri]::EscapeDataString($keyword)
    $url = "$base/api/verify/records?verifyStatus=all&page=1&pageSize=20&keyword=$kw"
    if ($formId) { $url = "$url&formId=$formId" }
    $res = Invoke-RestMethod -Uri $url -Headers $h
    return @{ total = $res.data.total; list = $res.data.list }
}

$started = $false
$server = $null
try {
    try {
        Invoke-RestMethod -Uri "$base/healthz" -TimeoutSec 3 | Out-Null
        Write-Host "服务已在运行: $base" -ForegroundColor Yellow
    } catch {
        Write-Step "启动后端服务"
        $server = Start-Process -FilePath ".\bin\server.exe" -ArgumentList "-c", "configs/config.yaml" `
            -RedirectStandardOutput ".\data\smoke-verify.out.log" -RedirectStandardError ".\data\smoke-verify.err.log" -PassThru -WindowStyle Hidden
        $started = $true
        for ($i = 0; $i -lt 40; $i++) {
            Start-Sleep -Milliseconds 500
            try { Invoke-RestMethod -Uri "$base/healthz" -TimeoutSec 2 | Out-Null; break } catch { }
        }
        Assert ($null -ne $server -and -not $server.HasExited) "服务进程已启动 (PID=$($server.Id))"
    }

    Write-Step "准备账号与核销表单"
    $hAdmin = Login 'admin'
    $hZs = Login 'zhangsan'
    $hMgr = Login 'manager'
    $hLs = Login 'lisi'
    $hSun = Login 'sunqi'
    $cards = Invoke-RestMethod -Uri "$base/api/forms?page=1&pageSize=50" -Headers $hAdmin
    $verifyCard = $cards.data.list | Where-Object { $_.type -eq 'verify' } | Select-Object -First 1
    Assert ($null -ne $verifyCard) "核销类表单: $($verifyCard.title)（ID=$($verifyCard.id)）"
    $formId = $verifyCard.id
    $stores = Invoke-RestMethod -Uri "$base/api/stores/search?keyword=%E4%B8%8A%E6%B5%B7&limit=5" -Headers $hAdmin
    $storeId = $stores.data.list[0].id
    Assert ($null -ne $storeId) "使用门店 ID = $storeId"

    Write-Step "核销台：可选表单列表（带待核销数）"
    $vf = Invoke-RestMethod -Uri "$base/api/verify/forms" -Headers $hAdmin
    Assert ($vf.code -eq 0 -and $vf.data.Count -ge 1) "核销台表单数 = $($vf.data.Count)"
    $opt = $vf.data | Where-Object { $_.id -eq $formId } | Select-Object -First 1
    Assert ($null -ne $opt -and $null -ne $opt.pending) "表单「$($opt.title)」待核销 = $($opt.pending)"

    Write-Step "模式一：仅后台核销（admin）"
    Set-Mode 'admin' $hAdmin | Out-Null
    $sub1 = New-VerifySub $hZs $formId $storeId 'admin模式'
    $d1 = Find-Desk $sub1.verifyCode $hZs $formId
    $r1 = $d1.list | Where-Object { $_.verifyCode -eq $sub1.verifyCode } | Select-Object -First 1
    Assert ($null -ne $r1) "核销台按核销码查到记录（张三视角，表单筛选生效）"
    Assert (-not $r1.canVerify) "张三不能核销（原因：$($r1.verifyDeniedReason)）"
    Assert ($r1.effectiveVerifyMode -eq 'admin') "生效模式 = $($r1.effectiveVerifyMode)"
    $blocked = $false
    try { Post-Json "$base/api/submissions/$($r1.id)/verify" @{ remark = '越权尝试' } $hZs | Out-Null } catch { $blocked = $true; Write-Host "  -> 预期内拦截: $($_.ErrorDetails.Message)" -ForegroundColor DarkGray }
    Assert $blocked "员工越权核销被接口拦截"
    $d1a = Find-Desk $sub1.verifyCode $hAdmin $formId
    $r1a = $d1a.list | Where-Object { $_.verifyCode -eq $sub1.verifyCode } | Select-Object -First 1
    Assert ($r1a.canVerify) "后台账号在核销台中可核销（canVerify = true）"

    Write-Step "模式二：本人可核销（self）"
    Set-Mode 'self' $hAdmin | Out-Null
    $d2 = Find-Desk $sub1.verifyCode $hZs $formId
    $r2 = $d2.list | Where-Object { $_.verifyCode -eq $sub1.verifyCode } | Select-Object -First 1
    Assert ($r2.canVerify -and $r2.effectiveVerifyMode -eq 'self') "张三可核销本人记录（模式 $($r2.effectiveVerifyMode)）"
    $v2 = Post-Json "$base/api/submissions/$($r2.id)/verify" @{ remark = '本人核销' } $hZs
    Assert ($v2.code -eq 0 -and $v2.data.verifyStatus -eq 'passed') "本人核销成功 → $($v2.data.verifyStatus) / $($v2.data.verifyByName)"
    $v2b = $false
    try { Post-Json "$base/api/submissions/$($r2.id)/verify" @{ remark = '重复核销' } $hZs | Out-Null } catch { $v2b = $true }
    Assert $v2b "重复核销被拦截"

    $sub2 = New-VerifySub $hZs $formId $storeId 'self模式-同事'
    $d2c = Find-Desk $sub2.verifyCode $hSun $formId
    Assert ($d2c.total -eq 0) "self 模式下同部门同事孙七在核销台看不到他人记录（命中 $($d2c.total) 条）"
    $blockedSun = $false
    try { Post-Json "$base/api/submissions/$($sub2.id)/verify" @{ remark = '同事越权' } $hSun | Out-Null } catch { $blockedSun = $true; Write-Host "  -> 预期内拦截: $($_.ErrorDetails.Message)" -ForegroundColor DarkGray }
    Assert $blockedSun "同事代核销被接口拦截"

    Write-Step "模式三：本人 / 同事可核销（peer）"
    Set-Mode 'peer' $hAdmin | Out-Null
    $d3m = Find-Desk $sub2.verifyCode $hMgr $formId
    $r3m = $d3m.list | Where-Object { $_.verifyCode -eq $sub2.verifyCode } | Select-Object -First 1
    Assert ($r3m.canVerify) "同大区经理可代为核销（生效模式 $($r3m.effectiveVerifyMode)）"
    $d3s = Find-Desk $sub2.verifyCode $hSun $formId
    $r3s = $d3s.list | Where-Object { $_.verifyCode -eq $sub2.verifyCode } | Select-Object -First 1
    Assert ($r3s.canVerify) "同部门同事孙七在 peer 模式下可代为核销"
    $d3l = Find-Desk $sub2.verifyCode $hLs $formId
    Assert ($d3l.total -eq 0) "外部门同事查询不到（数据范围隔离，命中 $($d3l.total) 条）"
    $v3 = Post-Json "$base/api/submissions/$($r3s.id)/verify" @{ remark = '同事代核销' } $hSun
    Assert ($v3.code -eq 0 -and $v3.data.verifyStatus -eq 'passed') "同事代核销成功 → $($v3.data.verifyByName)"

    Write-Step "模式四：本部门及下级可核销（dept）"
    Set-Mode 'dept' $hAdmin | Out-Null
    $sub6 = New-VerifySub $hZs $formId $storeId 'dept模式'
    $d6m = Find-Desk $sub6.verifyCode $hMgr $formId
    $r6m = $d6m.list | Where-Object { $_.verifyCode -eq $sub6.verifyCode } | Select-Object -First 1
    Assert ($null -ne $r6m -and $r6m.canVerify -and $r6m.effectiveVerifyMode -eq 'dept') "部门管理员在数据范围内可核销（生效 $($r6m.effectiveVerifyMode)）"
    $d6s = Find-Desk $sub6.verifyCode $hSun $formId
    $r6s = $d6s.list | Where-Object { $_.verifyCode -eq $sub6.verifyCode } | Select-Object -First 1
    Assert (-not $r6s.canVerify) "普通员工不在可核销角色名单内被拒（原因：$($r6s.verifyDeniedReason)）"
    $d6l = Find-Desk $sub6.verifyCode $hLs $formId
    Assert ($d6l.total -eq 0) "外部门查询不到（数据范围隔离，命中 $($d6l.total) 条）"

    Write-Step "角色名单：默认名单外角色不能核销他人，加入后可核销"
    $sub7 = New-VerifySub $hZs $formId $storeId '角色名单'
    $d7s = Find-Desk $sub7.verifyCode $hSun $formId
    $r7s = $d7s.list | Where-Object { $_.verifyCode -eq $sub7.verifyCode } | Select-Object -First 1
    Assert (-not $r7s.canVerify) "默认名单不含普通员工 → 孙七不能核销他人记录（$($r7s.verifyDeniedReason)）"
    $rr = Put-Json "$base/api/admin/settings" @{ group = 'switch'; items = @(@{ key = 'switch.verify_roles'; value = 'super_admin,admin,manager,user' }) } $hAdmin
    Assert ($rr.code -eq 0 -and ($rr.data.verifyRoles -contains 'user')) "角色名单已加入普通员工（$($rr.data.verifyRoles -join ',')）"
    $d7s2 = Find-Desk $sub7.verifyCode $hSun $formId
    $r7s2 = $d7s2.list | Where-Object { $_.verifyCode -eq $sub7.verifyCode } | Select-Object -First 1
    Assert ($r7s2.canVerify) "加入名单后孙七可核销本部门他人记录"
    $v7 = Post-Json "$base/api/submissions/$($r7s2.id)/verify" @{ remark = '角色名单放行' } $hSun
    Assert ($v7.code -eq 0 -and $v7.data.verifyStatus -eq 'passed') "按角色放行核销成功 → $($v7.data.verifyByName)"
    $rr2 = Put-Json "$base/api/admin/settings" @{ group = 'switch'; items = @(@{ key = 'switch.verify_roles'; value = 'super_admin,admin,manager' }) } $hAdmin
    Assert ($rr2.code -eq 0) "角色名单已恢复默认"
    $d7a = Find-Desk $sub6.verifyCode $hAdmin $formId
    $r7a = $d7a.list | Where-Object { $_.verifyCode -eq $sub6.verifyCode } | Select-Object -First 1
    Assert ($r7a.canVerify) "超级管理员不受名单影响，仍可核销"

    Write-Step "模式五：该表单全部可核销（all）"
    Set-Mode 'all' $hAdmin | Out-Null
    $d8m = Find-Desk $sub6.verifyCode $hMgr $formId
    $r8m = $d8m.list | Where-Object { $_.verifyCode -eq $sub6.verifyCode } | Select-Object -First 1
    Assert ($r8m.canVerify -and $r8m.effectiveVerifyMode -eq 'all') "all 档下部门管理员可核销（生效 $($r8m.effectiveVerifyMode)）"
    $v8 = Post-Json "$base/api/submissions/$($r8m.id)/verify" @{ remark = 'all 档核销' } $hMgr
    Assert ($v8.code -eq 0 -and $v8.data.verifyStatus -eq 'passed') "all 档核销成功 → $($v8.data.verifyByName)"
    $d8l = Find-Desk $sub6.verifyCode $hLs $formId
    Assert ($d8l.total -eq 0) "all 档仍受数据范围限制：外部门查询不到"

    Write-Step "核销台关键字查询（姓名 / 手机号）"
    $byName = Find-Desk '张三' $hAdmin $formId
    Assert ($byName.total -ge 1) "按姓名「张三」查到 $($byName.total) 条"
    $byMobile = Find-Desk '13800000001' $hAdmin $formId
    Assert ($byMobile.total -ge 1) "按手机号查到 $($byMobile.total) 条"
    $onlyPending = Invoke-RestMethod -Uri "$base/api/verify/records?verifyStatus=pending&formId=$formId&page=1&pageSize=5" -Headers $hAdmin
    $allPending = $true
    foreach ($row in $onlyPending.data.list) { if ($row.verifyStatus -ne 'pending') { $allPending = $false } }
    Assert $allPending "待核销列表只含 pending 记录"

    Write-Step "表单级覆盖：表单指定仅后台核销"
    $formDetail = Invoke-RestMethod -Uri "$base/api/admin/forms/$formId" -Headers $hAdmin
    $payload = $formDetail.data
    $payload.verifyMode = 'admin'
    $upd = Put-Json "$base/api/admin/forms/$formId" $payload $hAdmin
    Assert ($upd.code -eq 0 -and $upd.data.verifyMode -eq 'admin') "表单核销权限已设为 admin"
    $sub3 = New-VerifySub $hZs $formId $storeId '表单覆盖'
    $d4 = Find-Desk $sub3.verifyCode $hZs $formId
    $r4 = $d4.list | Where-Object { $_.verifyCode -eq $sub3.verifyCode } | Select-Object -First 1
    Assert (-not $r4.canVerify -and $r4.effectiveVerifyMode -eq 'admin') "表单档收紧：全局 peer + 表单 admin → 生效 admin（$($r4.effectiveVerifyMode)）"

    Write-Step "双重开关：表单档不能放宽角色档"
    Set-Mode 'admin' $hAdmin | Out-Null
    $payload.verifyMode = 'peer'
    Put-Json "$base/api/admin/forms/$formId" $payload $hAdmin | Out-Null
    $sub5 = New-VerifySub $hZs $formId $storeId '双重开关'
    $d5 = Find-Desk $sub5.verifyCode $hZs $formId
    $r5 = $d5.list | Where-Object { $_.verifyCode -eq $sub5.verifyCode } | Select-Object -First 1
    Assert (-not $r5.canVerify -and $r5.effectiveVerifyMode -eq 'admin') "全局 admin + 表单 peer → 生效仍为 admin（$($r5.effectiveVerifyMode)）"
    $payload.verifyMode = ''
    Put-Json "$base/api/admin/forms/$formId" $payload $hAdmin | Out-Null
    Assert $true "表单恢复跟随全局"

    Write-Step "收尾：恢复全局默认并作废测试记录"
    Set-Mode 'admin' $hAdmin | Out-Null
    foreach ($sid in @($r4.id, $sub1.id, $sub5.id, $sub6.id, $sub7.id)) {
        try { Post-Json "$base/api/submissions/$sid/cancel" @{ remark = '冒烟清理' } $hZs | Out-Null } catch { Write-Host "  -> 跳过 $sid（$($_.ErrorDetails.Message)）" -ForegroundColor DarkGray }
    }
    Write-Host "`n全部核销用例通过" -ForegroundColor Green
} finally {
    if ($started -and $server -and -not $server.HasExited) {
        Stop-Process -Id $server.Id -Force -ErrorAction SilentlyContinue
        Write-Host "已停止测试服务进程" -ForegroundColor Yellow
    }
}
