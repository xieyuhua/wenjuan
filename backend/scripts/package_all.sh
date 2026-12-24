#!/usr/bin/env bash
#
# 一键打包「企业内部表单中心」：前端构建 + Go 后端交叉编译 + 各平台分发包归档。
# 与同目录 package_all.ps1 等价，供 Linux / macOS / Git Bash（Windows）使用。
#
# 默认产出 6 个平台包（Windows / Linux / macOS × amd64 / arm64）：
#   dist/formcenter_<版本>_windows_amd64.zip
#   dist/formcenter_<版本>_linux_amd64.tar.gz
#   ...
# 每个包里包含：server(.exe) / passwd(.exe) / web/ / configs/config.yaml /
#              start.bat 或 start.sh / VERSION / README.txt
#
# 后端是纯 Go 依赖（glebarez/sqlite，无 cgo），CGO_ENABLED=0 即可交叉编译。
#
# 用法：
#   ./backend/scripts/package_all.sh                              # 全部 6 个平台
#   ./backend/scripts/package_all.sh -t linux/amd64,linux/arm64   # 只打 Linux
#   ./backend/scripts/package_all.sh -v 1.2.0                     # 指定版本号
#   ./backend/scripts/package_all.sh --skip-frontend              # 复用已有前端产物
#   ./backend/scripts/package_all.sh --no-archive --keep-work     # 只生成目录

set -euo pipefail

# ---------------------------------------------------------------- 参数

VERSION=""
OUT_DIR=""
TARGETS_RAW=""
SKIP_FRONTEND=0
SKIP_BACKEND=0
NO_ARCHIVE=0
KEEP_WORK=0

usage() {
    sed -n '3,30p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

need_val() {
    if [ $# -lt 2 ] || [ -z "${2:-}" ]; then
        echo "参数 $1 缺少取值" >&2
        exit 1
    fi
}

while [ $# -gt 0 ]; do
    case "$1" in
        -v|--version)     need_val "$@"; VERSION="$2"; shift 2 ;;
        -o|--out-dir)     need_val "$@"; OUT_DIR="$2"; shift 2 ;;
        -t|--targets)     need_val "$@"; TARGETS_RAW="${TARGETS_RAW:+$TARGETS_RAW,}$2"; shift 2 ;;
        --skip-frontend)  SKIP_FRONTEND=1; shift ;;
        --skip-backend)   SKIP_BACKEND=1; shift ;;
        --no-archive)     NO_ARCHIVE=1; shift ;;
        --keep-work)      KEEP_WORK=1; shift ;;
        -h|--help)        usage; exit 0 ;;
        *) echo "未知参数: $1（-h 查看用法）" >&2; exit 1 ;;
    esac
done

# ---------------------------------------------------------------- 路径与输出

# Git Bash 的 pwd 可能返回 Windows 风格路径（E:\xxx）：统一转成 POSIX（/e/xxx），
# 否则 tar 会把盘符当远程主机、sha256sum 会转义反斜杠，产物里就会出现脏数据。
to_posix() {
    if command -v cygpath >/dev/null 2>&1; then
        cygpath -u "$1"
    else
        printf '%s' "$1"
    fi
}

SCRIPT_DIR="$(to_posix "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)")"
BACKEND="$(to_posix "$(dirname "$SCRIPT_DIR")")"
ROOT="$(to_posix "$(dirname "$BACKEND")")"
FRONTEND="$ROOT/frontend"
[ -n "$OUT_DIR" ] || OUT_DIR="$ROOT/dist"
OUT_DIR="$(to_posix "$OUT_DIR")"
WORK_DIR="$OUT_DIR/_work"

if [ -t 1 ]; then
    C_CYAN=$'\033[36m'; C_GRAY=$'\033[90m'; C_GREEN=$'\033[32m'; C_RED=$'\033[31m'; C_OFF=$'\033[0m'
else
    C_CYAN=''; C_GRAY=''; C_GREEN=''; C_RED=''; C_OFF=''
fi

step()   { echo; echo "${C_CYAN}==> $*${C_OFF}"; }
detail() { echo "    ${C_GRAY}$*${C_OFF}"; }
ok()     { echo "    ${C_GREEN}OK  $*${C_OFF}"; }
fail()   { echo "    ${C_RED}!!  $*${C_OFF}" >&2; exit 1; }

# ---------------------------------------------------------------- 版本号

step '准备'

if [ -z "$VERSION" ] && command -v git >/dev/null 2>&1; then
    VERSION="$(cd "$ROOT" && git describe --tags --always --dirty 2>/dev/null || true)"
fi
[ -n "$VERSION" ] || VERSION="$(date '+%Y%m%d-%H%M')"
VERSION_SAFE="$(printf '%s' "$VERSION" | sed 's/[^0-9A-Za-z._-]/_/g')"

detail "仓库根目录 : $ROOT"
detail "输出目录   : $OUT_DIR"
detail "版本号     : $VERSION"

command -v go >/dev/null 2>&1 || fail '没找到 go 命令，请先安装 Go 1.23+'
detail "go         : $(go version)"

# ---------------------------------------------------------------- 前端构建

WEB_SOURCE=""

if [ "$SKIP_FRONTEND" = 1 ]; then
    step '跳过前端构建（--skip-frontend）'
    for candidate in "$FRONTEND/dist" "$BACKEND/web"; do
        if [ -f "$candidate/index.html" ]; then WEB_SOURCE="$candidate"; break; fi
    done
    [ -n "$WEB_SOURCE" ] || fail '跳过前端构建，但 frontend/dist 与 backend/web 里都没有 index.html'
    ok "复用前端产物: $WEB_SOURCE"
else
    step '构建前端（pnpm build）'
    command -v pnpm >/dev/null 2>&1 || fail '没找到 pnpm 命令，请先安装 Node 18+ 与 pnpm（或用 --skip-frontend 复用已有产物）'
    detail "pnpm       : $(command -v pnpm)"
    ( cd "$FRONTEND" && pnpm build ) || fail '前端构建失败'
    [ -f "$FRONTEND/dist/index.html" ] || fail "前端构建完成但没找到 $FRONTEND/dist/index.html"
    WEB_SOURCE="$FRONTEND/dist"
    ok "前端产物已生成: $(find "$WEB_SOURCE" -type f | wc -l | tr -d ' ') 个文件"
fi

# ---------------------------------------------------------------- 输出目录

case "$OUT_DIR" in
    ""|/|"$HOME"|.) fail "输出目录不安全: $OUT_DIR" ;;
esac

if [ "$SKIP_BACKEND" != 1 ] && [ -d "$OUT_DIR" ]; then
    detail '清理旧的输出目录…'
    rm -rf "$OUT_DIR"
fi
mkdir -p "$OUT_DIR" "$WORK_DIR"

CONFIG_SRC="$BACKEND/configs/config.yaml"
[ -f "$CONFIG_SRC" ] || fail "没找到配置文件: $CONFIG_SRC"

# ---------------------------------------------------------------- 目标平台

TARGETS="${TARGETS_RAW:-windows/amd64,windows/arm64,linux/amd64,linux/arm64,darwin/amd64,darwin/arm64}"

# ---------------------------------------------------------------- 包内说明文件

write_readme() {
    {
        printf '\xef\xbb\xbf'
        cat <<'EOF'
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
EOF
    } > "$1"
}

# zip 优先用系统 zip；没有则退回 python 的 zipfile（Git Bash / 精简 Linux 常见）
make_zip() { # zip文件 工作目录 包目录名
    local archive="$1" work="$2" pkg="$3"
    rm -f "$archive"
    if command -v zip >/dev/null 2>&1; then
        ( cd "$work" && zip -qr "$archive" "$pkg" )
        return 0
    fi
    local py
    # Windows 上 python3 常是 Microsoft Store 占位程序（调用即退出 49），
    # 先用一段小脚本探测能否真正执行，再决定用哪个解释器。
    for py in python python3; do
        command -v "$py" >/dev/null 2>&1 || continue
        if ! "$py" -c 'import sys, zipfile' >/dev/null 2>&1; then
            continue
        fi
        "$py" - "$archive" "$work" "$pkg" <<'PY'
import os, sys, zipfile
archive, work, pkg = sys.argv[1], sys.argv[2], sys.argv[3]
root = os.path.join(work, pkg)
with zipfile.ZipFile(archive, 'w', zipfile.ZIP_DEFLATED, compresslevel=9) as z:
    for dirpath, _, filenames in os.walk(root):
        for f in filenames:
            full = os.path.join(dirpath, f)
            arc = os.path.relpath(full, work).replace(os.sep, '/')
            z.write(full, arc)
PY
        return 0
    done
    fail '没找到 zip 或 python，无法生成 .zip 包（可用 --no-archive 只生成目录）'
}

sha256_of() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | awk '{print $1}'
    else
        shasum -a 256 "$1" | awk '{print $1}'
    fi
}

# ---------------------------------------------------------------- 逐平台构建

BUILT_PLATFORMS=()
BUILT_FILES=()
BUILT_SIZES=()

IFS=',' read -r -a TARGET_LIST <<< "$TARGETS"

for target in "${TARGET_LIST[@]}"; do
    target="$(printf '%s' "$target" | tr -d '[:space:]')"
    [ -n "$target" ] || continue
    goos="${target%%/*}"
    goarch="${target##*/}"
    if [ "$goos" = "$target" ] || [ -z "$goos" ] || [ -z "$goarch" ]; then
        fail "目标平台格式不对（应为 os/arch）: $target"
    fi
    goos="$(printf '%s' "$goos" | tr 'A-Z' 'a-z')"
    goarch="$(printf '%s' "$goarch" | tr 'A-Z' 'a-z')"

    exe=''
    [ "$goos" = windows ] && exe='.exe'

    step "打包 $goos/$goarch"

    pkg="formcenter_${VERSION_SAFE}_${goos}_${goarch}"
    stage="$WORK_DIR/$pkg"
    rm -rf "$stage"
    mkdir -p "$stage/configs"

    # 1) 交叉编译
    if [ "$SKIP_BACKEND" != 1 ]; then
        ldflags="-s -w -X formcenter/internal/version.Version=$VERSION"
        for cmd in server passwd; do
            ( cd "$BACKEND" && CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" \
                go build -trimpath -ldflags "$ldflags" -o "$stage/$cmd$exe" "./cmd/$cmd" ) \
                || fail "$cmd 编译失败（$target）"
        done
        server_mb="$(awk -v b="$(wc -c < "$stage/server$exe")" 'BEGIN{printf "%.1f", b/1048576}')"
        ok "编译完成 server ${server_mb}MB + passwd"
    else
        detail '跳过编译（--skip-backend）'
    fi

    # 2) 前端产物
    cp -R "$WEB_SOURCE" "$stage/web"
    ok "web/ $(find "$stage/web" -type f | wc -l | tr -d ' ') 个文件"

    # 3) 配置 / 说明 / 启动脚本
    cp "$CONFIG_SRC" "$stage/configs/config.yaml"

    write_readme "$stage/README.txt"

    {
        printf 'version: %s\r\n' "$VERSION"
        printf 'goos:    %s\r\n' "$goos"
        printf 'goarch:  %s\r\n' "$goarch"
        printf 'built:   %s\r\n' "$(date '+%Y-%m-%d %H:%M:%S %z')"
        printf 'built-by: backend/scripts/package_all.sh\r\n'
    } > "$stage/VERSION"

    if [ "$goos" = windows ]; then
        {
            printf '@echo off\r\n'
            printf 'chcp 65001 >nul\r\n'
            printf 'cd /d "%%~dp0"\r\n'
            printf 'echo 正在启动企业内部表单中心（Ctrl+C 停止）…\r\n'
            printf 'server.exe -c configs\\config.yaml\r\n'
            printf 'pause\r\n'
        } > "$stage/start.bat"
    else
        {
            printf '#!/usr/bin/env bash\n'
            printf 'set -e\n'
            printf 'cd "$(dirname "$0")"\n'
            printf 'chmod +x ./server ./passwd 2>/dev/null || true\n'
            printf 'echo "正在启动企业内部表单中心（Ctrl+C 停止）…"\n'
            printf 'exec ./server -c configs/config.yaml\n'
        } > "$stage/start.sh"
        chmod +x "$stage/start.sh" "$stage/server" "$stage/passwd" 2>/dev/null || true
    fi

    # 4) 归档
    if [ "$NO_ARCHIVE" = 1 ]; then
        ok "已生成目录: $stage"
        BUILT_PLATFORMS+=("$goos/$goarch")
        BUILT_FILES+=("$pkg")
        BUILT_SIZES+=("0")
        continue
    fi

    if [ "$goos" = windows ]; then
        archive="$OUT_DIR/$pkg.zip"
        make_zip "$archive" "$WORK_DIR" "$pkg"
    else
        archive="$OUT_DIR/$pkg.tar.gz"
        rm -f "$archive"
        # 在输出目录内用相对文件名调用 tar：Windows 盘符（E:\）里的冒号会被
        # GNU tar 当成远程主机，报 "Cannot connect to E: resolve failed"。
        ( cd "$OUT_DIR" && tar -czf "$pkg.tar.gz" -C "$WORK_DIR" "$pkg" ) \
            || fail "tar 打包失败: $pkg"
    fi
    size_mb="$(awk -v b="$(wc -c < "$archive")" 'BEGIN{printf "%.1f", b/1048576}')"
    ok "$(basename "$archive")  ${size_mb}MB"

    BUILT_PLATFORMS+=("$goos/$goarch")
    BUILT_FILES+=("$(basename "$archive")")
    BUILT_SIZES+=("$size_mb")

done

# ---------------------------------------------------------------- 校验和 + 汇总

if [ "$NO_ARCHIVE" != 1 ]; then
    step '生成 SHA256 校验和'
    sum_file="$OUT_DIR/SHA256SUMS.txt"
    : > "$sum_file"
    count=0
    for f in "${BUILT_FILES[@]}"; do
        path="$OUT_DIR/$f"
        if [ -f "$path" ]; then
            printf '%s  %s\n' "$(sha256_of "$path")" "$f" >> "$sum_file"
            count=$((count + 1))
        fi
    done
    ok "SHA256SUMS.txt（$count 个文件）"
fi

step '完成'
printf '%-16s %-46s %s\n' '平台' '文件' '大小MB'
for i in "${!BUILT_PLATFORMS[@]}"; do
    printf '%-16s %-46s %s\n' "${BUILT_PLATFORMS[$i]}" "${BUILT_FILES[$i]}" "${BUILT_SIZES[$i]}"
done

if [ "$KEEP_WORK" != 1 ] && [ -d "$WORK_DIR" ]; then
    rm -rf "$WORK_DIR"
    detail '已清理中间目录（如需保留加 --keep-work）'
fi

echo
echo "${C_GREEN}全部平台打包完成，产物在: $OUT_DIR${C_OFF}"
