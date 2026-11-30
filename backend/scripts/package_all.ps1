<#
.SYNOPSIS
    一键打包「企业内部表单中心」：前端构建 + Go 后端交叉编译 + 各平台分发包归档。

.DESCRIPTION
    默认产出 6 个平台包（Windows / Linux / macOS × amd64 / arm64）：
        dist/formcenter_<版本>_windows_amd64.zip
        dist/formcenter_<版本>_linux_amd64.tar.gz
        ...
    每个包里包含：
        server(.exe)          主服务
        passwd(.exe)          重置密码 / 查看账号的命令行工具
        web/                  前端产物（后端直接托管）
        configs/config.yaml   配置文件（可用同名大写环境变量覆盖）
        start.bat / start.sh  启动脚本
        VERSION               版本号 + 构建信息
        README.txt            部署速查

    后端使用纯 Go 依赖（glebarez/sqlite，无 cgo），因此 CGO_ENABLED=0 交叉编译即可，
    不需要在目标平台上重新编译。

.PARAMETER Version
    版本号，默认取 `git describe --tags --always --dirty`，取不到则用时间戳。

.PARAMETER OutDir
    产物目录，默认 <仓库根>/dist。

.PARAMETER Targets
    目标平台列表，形如 linux/amd64，默认全部 6 个：
    windows/amd64, windows/arm64, linux/amd64, linux/arm64, darwin/amd64, darwin/arm64

.PARAMETER SkipFrontend
    跳过后端重新构建前端（复用 frontend/dist 或 backend/web 里已有的产物）。

.PARAMETER SkipBackend
    跳过 Go 编译（只重新打包，复用上次暂存目录，需配合 -KeepWork）。

.PARAMETER NoArchive
    只生成暂存目录，不压缩成 zip / tar.gz。

.PARAMETER KeepWork
    保留下载中间目录（dist/_work），便于排查。

.EXAMPLE
    powershell -ExecutionPolicy Bypass -File backend\scripts\package_all.ps1

.EXAMPLE
    powershell -ExecutionPolicy Bypass -File backend\scripts\package_all.ps1 -Version 1.2.0 -Targets linux/amd64,linux/arm64

.EXAMPLE
    # 只打 Windows 包，且复用已有前端产物
    powershell -ExecutionPolicy Bypass -File backend\scripts\package_all.ps1 -Targets windows/amd64 -SkipFrontend
#>
[CmdletBinding()]
param(
    [string]$Version = "",
    [string]$OutDir = "",
    [string[]]$Targets = @(
        "windows/amd64",
        "windows/arm64",
        "linux/amd64",
        "linux/arm64",
        "darwin/amd64",
        "darwin/arm64"
    ),
    [switch]$SkipFrontend,
    [switch]$SkipBackend,
    [switch]$NoArchive,
    [switch]$KeepWork
)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

# powershell -File 传数组参数时会把 "a,b" 当成一个字符串，这里统一按逗号再拆一次
$Targets = @($Targets | ForEach-Object { $_ -split ',' } | ForEach-Object { $_.Trim() } | Where-Object { $_ })

# ---------------------------------------------------------------- 路径与工具函数

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$Backend = Split-Path -Parent $ScriptDir
$Root = Split-Path -Parent $Backend
$Frontend = Join-Path $Root 'frontend'
if (-not $OutDir) { $OutDir = Join-Path $Root 'dist' }
$WorkDir = Join-Path $OutDir '_work'

function Write-Step([string]$msg) {
    Write-Host ''
    Write-Host ('==> ' + $msg) -ForegroundColor Cyan
}

function Write-Detail([string]$msg) {
    Write-Host ('    ' + $msg) -ForegroundColor DarkGray
}

function Write-Ok([string]$msg) {
    Write-Host ('    OK  ' + $msg) -ForegroundColor Green
}

function Fail([string]$msg) {
    Write-Host ('    !!  ' + $msg) -ForegroundColor Red
    throw $msg
}

function Get-CommandPath([string]$name) {
    $cmd = Get-Command $name -ErrorAction SilentlyContinue
    if ($null -eq $cmd) { return $null }
    return $cmd.Source
}

# ---------------------------------------------------------------- 版本号

Write-Step '准备'

if (-not $Version) {
    $git = Get-CommandPath 'git'
    if ($git) {
        Push-Location $Root
        try {
            $described = & git describe --tags --always --dirty 2>$null
        } catch {
            $described = $null
        } finally {
            Pop-Location
        }
        if ($described) { $Version = ($described | Out-String).Trim() }
    }
    if (-not $Version) { $Version = Get-Date -Format 'yyyyMMdd-HHmm' }
}
$VersionSafe = $Version -replace '[^0-9A-Za-z._-]', '_'
Write-Detail ('仓库根目录 : ' + $Root)
Write-Detail ('输出目录   : ' + $OutDir)
Write-Detail ('版本号     : ' + $Version)

$goExe = Get-CommandPath 'go'
if (-not $goExe) { Fail '没找到 go 命令，请先安装 Go 1.23+' }
Write-Detail ('go         : ' + (& $goExe version))

# ---------------------------------------------------------------- 前端构建

$webSource = $null

if ($SkipFrontend) {
    Write-Step '跳过前端构建（-SkipFrontend）'
    foreach ($candidate in @((Join-Path $Frontend 'dist'), (Join-Path $Backend 'web'))) {
        if ((Test-Path (Join-Path $candidate 'index.html'))) { $webSource = $candidate; break }
    }
    if (-not $webSource) { Fail '跳过前端构建，但 frontend/dist 与 backend/web 里都没有 index.html' }
    Write-Ok ('复用前端产物: ' + $webSource)
} else {
    Write-Step '构建前端（pnpm build）'
    $pnpm = Get-CommandPath 'pnpm'
    if (-not $pnpm) { Fail '没找到 pnpm 命令，请先安装 Node 18+ 与 pnpm（或用 -SkipFrontend 复用已有产物）' }
    Write-Detail ('pnpm       : ' + $pnpm)
    Push-Location $Frontend
    try {
        & $pnpm build 2>&1 | ForEach-Object { Write-Detail $_ }
        $code = $LASTEXITCODE
    } finally {
        Pop-Location
    }
    if ($code -ne 0) { Fail ('前端构建失败，退出码 ' + $code) }
    $dist = Join-Path $Frontend 'dist'
    if (-not (Test-Path (Join-Path $dist 'index.html'))) { Fail ('前端构建完成但没找到 ' + (Join-Path $dist 'index.html')) }
    $webSource = $dist
    $webFiles = (Get-ChildItem $dist -Recurse -File | Measure-Object).Count
    Write-Ok ('前端产物已生成: ' + $webFiles + ' 个文件')
}

# ---------------------------------------------------------------- 输出目录

if (Test-Path $OutDir) {
    if (-not $SkipBackend) {
        Write-Detail '清理旧的输出目录…'
        Remove-Item $OutDir -Recurse -Force
    }
}
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
New-Item -ItemType Directory -Force -Path $WorkDir | Out-Null

$configSrc = Join-Path $Backend 'configs\config.yaml'
if (-not (Test-Path $configSrc)) { Fail ('没找到配置文件: ' + $configSrc) }

# ---------------------------------------------------------------- 包内容说明

$readmeText = @'
企业内部表单中心 · 部署速查
================================

一、目录说明
  server / server.exe      主服务（自带 HTTP 服务 + 前端静态托管 + MySQL/SQLite 驱动）
  passwd / passwd.exe      命令行工具：查看账号、重置密码
  web/                     前端产物（由主服务直接托管，不要改名）
  configs/config.yaml      配置文件，首次启动前按需修改
  start.bat (Windows) / start.sh (Linux、macOS)   启动脚本
  VERSION                  版本与构建信息

二、启动
  Windows：双击 start.bat，或在命令行执行
           server.exe -c configs/config.yaml
  Linux/macOS：
           chmod +x server && ./start.sh
           （或 ./server -c configs/config.yaml）
  注意：Windows 包内是 start.bat，Linux/macOS 包内是 start.sh，各取所需即可。

  启动后浏览器打开 http://<服务器IP>:8070/ 即可（端口在 configs/config.yaml 的 app.port）。
  自检：curl http://127.0.0.1:8070/healthz ，返回里 status=ok、web=true 表示前端产物正常。

三、数据库
  默认 SQLite（data/formcenter.db，零依赖，开箱即用）。
  生产建议改 MySQL：修改 configs/config.yaml 的 database.driver/dsn；
  也可以完全不改文件，用环境变量覆盖：DB_DRIVER=mysql、DB_DSN=...

四、常用环境变量（覆盖 configs/config.yaml 同名配置，均为大写）
  APP_PORT          监听端口，默认 8070
  APP_ENV           dev / prod（prod 关闭 mock 登录并切 gin release）
  WEB_URL           前端访问地址，企微授权后回跳，如 https://form.company.com/#
  DB_DRIVER         sqlite / mysql
  DB_DSN            数据库连接串
  UPLOAD_DIR        上传目录，默认 ./data/uploads
  JWT_SECRET        请务必改成随机长串
  WECOM_CORP_ID / WECOM_AGENT_ID / WECOM_SECRET   企业微信自建应用
  WECOM_REDIRECT_URI 企微回调地址，默认 <当前域名>/api/auth/wecom/callback

五、账号与密码
  演示数据（首次启动空库时写入）：admin / 123456、manager / 123456、zhangsan / 123456 等。
  生产环境把 configs/config.yaml 的 database.seed 改成 false。
  查看账号：  ./passwd -list
  重置密码：  ./passwd -u admin -p 新密码

六、升级
  1) 备份 data/ 目录与数据库；
  2) 停服务，替换 server 与 web/（configs/ 保留自己的）；
  3) 启动，主服务会自动建表/升级表结构（database.auto_migrate=true）。

七、服务化（Linux systemd 示例）
  [Unit]
  Description=FormCenter
  After=network.target
  [Service]
  WorkingDirectory=/opt/formcenter
  ExecStart=/opt/formcenter/server -c configs/config.yaml
  Restart=always
  [Install]
  WantedBy=multi-user.target

  WorkingDirectory 必须是包含 web/ 的目录，否则页面会提示「没有找到前端静态文件」。
'@

function New-StageDir([string]$os, [string]$arch) {
    $pkgName = 'formcenter_' + $VersionSafe + '_' + $os + '_' + $arch
    $stage = Join-Path $WorkDir $pkgName
    if (Test-Path $stage) { Remove-Item $stage -Recurse -Force }
    New-Item -ItemType Directory -Force -Path $stage | Out-Null
    New-Item -ItemType Directory -Force -Path (Join-Path $stage 'configs') | Out-Null
    return $stage
}

function Write-TextFile([string]$path, [string]$content, [bool]$bom) {
    $enc = New-Object System.Text.UTF8Encoding($bom)
    [IO.File]::WriteAllText($path, $content, $enc)
}

# ---------------------------------------------------------------- 逐平台构建

$built = @()

foreach ($target in $Targets) {
    $parts = $target -split '/'
    if ($parts.Count -ne 2) { Fail ('目标平台格式不对（应为 os/arch）: ' + $target) }
    $goos = $parts[0].Trim().ToLower()
    $goarch = $parts[1].Trim().ToLower()
    $isWindows = ($goos -eq 'windows')
    $exe = ''
    if ($isWindows) { $exe = '.exe' }

    Write-Step ('打包 ' + $goos + '/' + $goarch)

    $stage = New-StageDir $goos $goarch
    $pkgName = Split-Path -Leaf $stage

    # 1) 交叉编译
    if (-not $SkipBackend) {
        $env:CGO_ENABLED = '0'
        $env:GOOS = $goos
        $env:GOARCH = $goarch
        $ldflags = '-s -w -X formcenter/internal/version.Version=' + $Version

        foreach ($cmd in @(@{ dir = 'cmd\server'; name = 'server' }, @{ dir = 'cmd\passwd'; name = 'passwd' })) {
            $outFile = Join-Path $stage ($cmd.name + $exe)
            Push-Location $Backend
            try {
                & $goExe build -trimpath -ldflags $ldflags -o $outFile ('.\' + $cmd.dir) 2>&1 | ForEach-Object { Write-Detail $_ }
                $code = $LASTEXITCODE
            } finally {
                Pop-Location
            }
            if ($code -ne 0) { Fail ($cmd.name + ' 编译失败（' + $target + '），退出码 ' + $code) }
        }
        $env:CGO_ENABLED = '1'
        $env:GOOS = 'windows'
        $env:GOARCH = 'amd64'
        $serverSize = [math]::Round((Get-Item (Join-Path $stage ('server' + $exe))).Length / 1MB, 1)
        Write-Ok ('编译完成 server ' + $serverSize + 'MB + passwd')
    } else {
        Write-Detail '跳过编译（-SkipBackend）'
    }

    # 2) 前端产物
    $webDst = Join-Path $stage 'web'
    Copy-Item $webSource $webDst -Recurse -Force
    Write-Ok ('web/ ' + (Get-ChildItem $webDst -Recurse -File | Measure-Object).Count + ' 个文件')

    # 3) 配置 / 说明 / 启动脚本
    Copy-Item $configSrc (Join-Path $stage 'configs\config.yaml') -Force

    Write-TextFile (Join-Path $stage 'README.txt') $readmeText $true

    $versionText = @(
        'version: ' + $Version,
        'goos:    ' + $goos,
        'goarch:  ' + $goarch,
        'built:   ' + (Get-Date -Format 'yyyy-MM-dd HH:mm:ss zzz'),
        'built-by: backend/scripts/package_all.ps1'
    ) -join "`r`n"
    Write-TextFile (Join-Path $stage 'VERSION') ($versionText + "`r`n") $false

    $startBat = @(
        '@echo off',
        'chcp 65001 >nul',
        'cd /d "%~dp0"',
        'echo 正在启动企业内部表单中心（Ctrl+C 停止）…',
        'server.exe -c configs\config.yaml',
        'pause'
    ) -join "`r`n"
    if ($isWindows) {
        Write-TextFile (Join-Path $stage 'start.bat') ($startBat + "`r`n") $false
    }

    $startSh = @(
        '#!/usr/bin/env bash',
        'set -e',
        'cd "$(dirname "$0")"',
        'chmod +x ./server ./passwd 2>/dev/null || true',
        'echo "正在启动企业内部表单中心（Ctrl+C 停止）…"',
        'exec ./server -c configs/config.yaml'
    ) -join "`n"
    if (-not $isWindows) {
        Write-TextFile (Join-Path $stage 'start.sh') ($startSh + "`n") $false
    }

    # 4) 归档
    $archive = ''
    if (-not $NoArchive) {
        if ($isWindows) {
            $archive = Join-Path $OutDir ($pkgName + '.zip')
            if (Test-Path $archive) { Remove-Item $archive -Force }
            Compress-Archive -Path (Join-Path $stage '*') -DestinationPath $archive -CompressionLevel Optimal
        } else {
            $archive = Join-Path $OutDir ($pkgName + '.tar.gz')
            if (Test-Path $archive) { Remove-Item $archive -Force }
            $tar = Get-CommandPath 'tar.exe'
            if (-not $tar) { $tar = Get-CommandPath 'tar' }
            if (-not $tar) { Fail '没找到 tar 命令，无法打包 .tar.gz（可用 -NoArchive 只生成目录）' }
            & $tar -czf $archive -C $WorkDir $pkgName 2>&1 | ForEach-Object { Write-Detail $_ }
            if ($LASTEXITCODE -ne 0) { Fail ('tar 打包失败: ' + $pkgName) }
        }
        $size = [math]::Round((Get-Item $archive).Length / 1MB, 1)
        Write-Ok ((Split-Path -Leaf $archive) + '  ' + $size + 'MB')
        $built += [pscustomobject]@{ 平台 = ($goos + '/' + $goarch); 文件 = (Split-Path -Leaf $archive); 大小MB = $size; 路径 = $archive }
    } else {
        Write-Ok ('已生成目录: ' + $stage)
        $built += [pscustomobject]@{ 平台 = ($goos + '/' + $goarch); 文件 = $pkgName; 大小MB = 0; 路径 = $stage }
    }
}

# ---------------------------------------------------------------- 校验和 + 汇总

if (-not $NoArchive) {
    Write-Step '生成 SHA256 校验和'
    $sumFile = Join-Path $OutDir 'SHA256SUMS.txt'
    $lines = @()
    foreach ($item in $built) {
        if (Test-Path $item.路径) {
            $hash = (Get-FileHash $item.路径 -Algorithm SHA256).Hash.ToLower()
            $lines += ($hash + '  ' + $item.文件)
        }
    }
    Write-TextFile $sumFile (($lines -join "`n") + "`n") $false
    Write-Ok ('SHA256SUMS.txt（' + $lines.Count + ' 个文件）')
}

Write-Step '完成'
$built | Format-Table -AutoSize | Out-String | Write-Host

if (-not $KeepWork) {
    if (Test-Path $WorkDir) { Remove-Item $WorkDir -Recurse -Force }
    Write-Detail '已清理中间目录（如需保留加 -KeepWork）'
}

Write-Host ('全部平台打包完成，产物在: ' + $OutDir) -ForegroundColor Green

# 明确返回 0：避免 pnpm/go 的 stderr 输出让调用方误判为失败
exit 0
