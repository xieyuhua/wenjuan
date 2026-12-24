# 组织架构 / 门店 / 门店人员 批量导入导出 冒烟测试
# 覆盖：模板下载、导出（可回导）+ 回导幂等、关联核查(0 问题)、正常导入（区域/门店/人员/关联/店长回填）、
#       断链文件的问题行报告、门店人员接口
# 说明：人员接口只支持「停用」不支持物理删除，脚本结束会删除测试门店并停用测试人员；
#       需要完全恢复演示数据时删除 backend/data/formcenter.db* 后重启即可。
# 用法: powershell -ExecutionPolicy Bypass -File scripts/smoke_import.ps1
$ErrorActionPreference = 'Stop'
$base = if ($env:API_BASE) { $env:API_BASE } else { 'http://127.0.0.1:8070' }
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
# curl.exe 的输出按控制台代码页解码，非 UTF-8 代码页（如 936）下中文 JSON 会乱码导致 ConvertFrom-Json 失败
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8

$tmp = Join-Path $env:TEMP 'fc_import'
New-Item -ItemType Directory -Force -Path $tmp | Out-Null
$py = 'C:\Program Files\DSH Desktop\resources\office-runtime\primary-runtime\dependencies\python\python.exe'

function Write-Step($msg) { Write-Host "`n== $msg" -ForegroundColor Cyan }
function Assert($cond, $msg) {
    if (-not $cond) { Write-Host "  x $msg" -ForegroundColor Red; throw $msg }
    Write-Host "  OK $msg" -ForegroundColor Green
}
function Post-Json($url, $obj, $headers) {
    $bytes = [System.Text.Encoding]::UTF8.GetBytes(($obj | ConvertTo-Json -Depth 8 -Compress))
    if ($headers) { return Invoke-RestMethod -Uri $url -Method Post -ContentType 'application/json; charset=utf-8' -Body $bytes -Headers $headers }
    return Invoke-RestMethod -Uri $url -Method Post -ContentType 'application/json; charset=utf-8' -Body $bytes
}
function Login($username) {
    $res = Post-Json "$base/api/auth/login" @{ username = $username; password = '123456' } $null
    Assert ($res.code -eq 0 -and $res.data.token) "$username 登录成功"
    return @{ Authorization = "Bearer $($res.data.token)" }
}
function Get-Download($url, $outFile, $h) {
    if (Test-Path $outFile) { Remove-Item $outFile -Force }
    curl.exe -s -f -H "Authorization: $($h.Authorization)" -o $outFile $url | Out-Null
    Assert ((Test-Path $outFile) -and (Get-Item $outFile).Length -gt 4000) ("下载成功 " + (Split-Path -Leaf $outFile) + " (" + [math]::Round((Get-Item $outFile).Length / 1kb, 1) + " KB)")
}
function Import-File($file, $h) {
    $raw = curl.exe -s -X POST "$base/api/admin/import/org" -H "Authorization: $($h.Authorization)" -F "file=@$file"
    return ($raw | ConvertFrom-Json)
}
function Sheet-Line($data) {
    return (($data.sheets | ForEach-Object { "$($_.sheet) 总$($_.total)/新增$($_.created)/更新$($_.updated)/未变$($_.unchanged)/失败$($_.failed)" }) -join ' | ')
}
function Flatten($nodes, $acc) {
    foreach ($n in $nodes) {
        $acc.Add($n) | Out-Null
        if ($n.children) { Flatten $n.children $acc }
    }
}
function Remove-Quiet($url, $h) {
    try { Invoke-RestMethod -Uri $url -Method Delete -Headers $h | Out-Null } catch { }
}

# ---------- 0. 服务可达 ----------
Write-Step '服务健康检查'
$health = Invoke-RestMethod -Uri "$base/healthz"
Assert ($health -ne $null) "服务在线 $base"

$admin = Login 'admin'

# ---------- 1. 模板与导出 ----------
Write-Step '下载导入模板 / 导出当前数据'
$tpl = Join-Path $tmp 'template.xlsx'
Get-Download "$base/api/admin/import/template" $tpl $admin
$exp = Join-Path $tmp 'export.xlsx'
Get-Download "$base/api/admin/import/export" $exp $admin

# ---------- 2. 回导幂等 ----------
Write-Step '导出文件回导（应全部「未变」）'
$r1 = Import-File $exp $admin
Assert ($r1.code -eq 0) "回导返回成功"
Write-Host "  $((Sheet-Line $r1.data))"
Assert (@($r1.data.errors).Count -eq 0) "回导无问题行"
Assert ($r1.data.deptCreated -eq 0 -and $r1.data.storeCreated -eq 0 -and $r1.data.memberCreated -eq 0) "回导不产生新记录（幂等）"

# ---------- 3. 关联核查 ----------
Write-Step '关联核查'
$chk = Invoke-RestMethod -Uri "$base/api/admin/import/check" -Headers $admin
Assert ($chk.code -eq 0) "核查接口返回成功"
Assert ($chk.data.total -eq 0) "当前数据无关联问题（total=0）"

# ---------- 4. 生成并导入新数据 ----------
Write-Step '生成测试 Excel 并导入（北京大区 / 王府井区域 / 王府井店 / 3 名人员）'
if (-not (Test-Path $py)) { throw "找不到 python: $py" }
& $py 'scripts/gen_import_sample.py' $tmp | Out-Null
$okFile = Join-Path $tmp 'import_ok.xlsx'
Assert (Test-Path $okFile) "已生成 import_ok.xlsx"

$r2 = Import-File $okFile $admin
Assert ($r2.code -eq 0) "导入返回成功"
Write-Host "  $((Sheet-Line $r2.data))"
Assert (@($r2.data.errors).Count -eq 0) "导入无问题行"
$s = @($r2.data.sheets)
Assert ($s[0].total -eq 2 -and $s[0].failed -eq 0) "组织架构 Sheet 处理 2 行、无失败"
Assert ($s[1].total -eq 1 -and $s[1].failed -eq 0) "门店 Sheet 处理 1 行、无失败"
Assert ($s[2].total -eq 3 -and $s[2].failed -eq 0) "门店人员 Sheet 处理 3 行、无失败"
Assert ($r2.data.linkedStores -ge 1) "门店按区域编码关联到组织架构"
Assert ($r2.data.linkedMembers -ge 2) "人员按门店编码关联到门店"

# ---------- 5. 关联结果校验 ----------
Write-Step '校验关联结果'
$stores = Invoke-RestMethod -Uri "$base/api/admin/stores?keyword=BJ001&page=1&pageSize=5" -Headers $admin
$store = $stores.data.list[0]
Assert ($store -ne $null -and $store.code -eq 'BJ001') "门店 BJ001 已入库"
Assert ($store.areaCode -eq 'BJ101') "门店区域编码 = BJ101"
Assert ($store.deptName -eq '北京王府井区域') "门店归属区域 = 北京王府井区域"
Assert ($store.manager -eq '诸葛亮') "店长 = 诸葛亮（STORE_MANAGER 回填）"
Assert ($store.managerMobile -eq '13900000001') "店长手机回填"

$members = Invoke-RestMethod -Uri "$base/api/admin/stores/$($store.id)/members" -Headers $admin
Assert ($members.data.total -eq 2) "门店人员接口返回 2 人（诸葛亮 / 小兵）"

$tree = Invoke-RestMethod -Uri "$base/api/admin/org/tree" -Headers $admin
$all = New-Object System.Collections.ArrayList
Flatten $tree.data.list $all
$bj1 = $all | Where-Object { $_.code -eq 'BJ1' }
$bj101 = $all | Where-Object { $_.code -eq 'BJ101' }
Assert ($bj1 -ne $null -and $bj101 -ne $null) "区域 BJ1 / BJ101 已创建"
Assert ($bj101.path -eq "/$($bj1.id)/$($bj101.id)/") "层级路径正确（/$($bj1.id)/$($bj101.id)/）"
Assert ($bj1.leaderName -eq '张飞') "区域负责人按 AREA_MANAGER 回填"

$dup = Import-File $okFile $admin
Write-Host "  重复导入： $((Sheet-Line $dup.data))"
Assert ($dup.data.deptCreated -eq 0 -and $dup.data.storeCreated -eq 0 -and $dup.data.memberCreated -eq 0) "同一文件重复导入不产生重复数据"

# ---------- 6. 断链文件的问题行 ----------
Write-Step '导入断链文件（应报告问题行）'
$badFile = Join-Path $tmp 'import_bad.xlsx'
Assert (Test-Path $badFile) "已生成 import_bad.xlsx"
$r3 = Import-File $badFile $admin
Assert ($r3.code -eq 0) "断链文件仍可导入（部分成功）"
$errs = @($r3.data.errors)
Write-Host "  问题行 $($errs.Count) 条："
$errs | ForEach-Object { Write-Host "    [$($_.sheet) 第$($_.row)行] $($_.field): $($_.msg)" }
Assert ($errs.Count -ge 2) "至少报告 2 条关联问题（门店区域编码 / 人员门店编码）"
Assert (($errs | Where-Object { $_.msg -like '*区域编码*不存在*' }) -ne $null) "报告门店区域编码不存在"
Assert (($errs | Where-Object { $_.msg -like '*门店编码不存在*' }) -ne $null) "报告人员门店编码不存在"

# ---------- 7. 清理（尽力而为） ----------
Write-Step '清理测试数据'
foreach ($code in @('BJ001', 'BAD001')) {
    $st = Invoke-RestMethod -Uri "$base/api/admin/stores?keyword=$code&page=1&pageSize=10" -Headers $admin
    foreach ($x in $st.data.list) { Remove-Quiet "$base/api/admin/stores/$($x.id)" $admin }
}
foreach ($name in @('诸葛亮', '小兵', '张飞', '断链测试员')) {
    $emps = Invoke-RestMethod -Uri "$base/api/admin/org/employees?keyword=$([uri]::EscapeDataString($name))&page=1&pageSize=10" -Headers $admin
    foreach ($e in $emps.data.list) { Remove-Quiet "$base/api/admin/org/employees/$($e.id)" $admin }
}
$left = Invoke-RestMethod -Uri "$base/api/admin/stores?keyword=BJ001&page=1&pageSize=5" -Headers $admin
Assert ($left.data.total -eq 0) "测试门店已删除"
Write-Host "  提示：测试人员已停用、测试区域保留（人员无法物理删除）；需要干净演示数据请删除 data\formcenter.db* 后重启服务。" -ForegroundColor Yellow

Write-Host "`n全部导入冒烟用例通过。" -ForegroundColor Green
