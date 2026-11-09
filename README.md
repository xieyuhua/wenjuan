# 企业内部表单中心（登记核销 + 信息收集）

一套同时服务 **企业微信 H5** 与 **外部网页** 的企业内部表单平台：后台可视化定义表单、装修站点、维护门店与组织架构；员工登录后看到「待填写的表单」方格卡片列表，填写提交后可查看自己的记录；管理员按部门核销、按组织层级导出 Excel。

- 后端：**Go + Gin + GORM**，严格分层（handler / service / repository / model / dto / pkg）
- 前端：**Vue 3 + Vite + TypeScript + Element Plus + Pinia**，移动端自适应（企业微信内可直接使用）
- 数据库：**开发用 SQLite（纯 Go 驱动，免 cgo）、上线用 MySQL**，一套代码切换
- 登录：**企业微信网页授权（snsapi_base 静默授权）** + 账号密码登录，可后台开关

![登录页](docs/screenshots/login.png)

登录页在手机 / 企业微信内是单列卡片，PC 宽屏（≥900px）自动变成「左侧品牌介绍 + 右侧登录卡片」两栏，卡片宽度固定 400px 并垂直居中，不会铺满整屏、也不会出现左右滑动：`docs/screenshots/login-pc.png`。

---

## 一、功能清单

| 需求 | 实现 |
| --- | --- |
| 企业微信 + 外部网页都能用 | 同一套 H5 与 REST API；登录页按 UA 自动选择登录方式：企业微信内默认「一键登录」，外部浏览器默认「账号密码」，卡片顶部可一键切换 |
| 登记核销表 / 信息收集表 | 表单类型 `verify`（提交后待核销）/ `collect`（纯收集）；核销状态机 pending → passed / rejected |
| 门店下拉搜索 | `GET /api/stores/search`，按名称/编码/城市/区域模糊搜索，表单字段类型 `store` |
| 表单后台自定义 | 字段设计器：18 种字段类型、必填、长度/数值区间/正则校验、选项、半行/整行布局、列表展示开关 |
| 提交后查看自己的记录 | 「我的记录」页 + 记录详情；是否允许查看由全局开关与表单开关双重控制 |
| 开关控制 | 全局 8 个开关（企微登录、密码登录、表单中心、我的记录、导出、核销、注册、通讯录同步）+ 核销权限档 + 每个表单 8 个开关（启停、需核销、可重复提交、次数上限、本人可见、可导出、必须选门店、仅管理员提交、起止时间） |
| 核销台（核销窗口） | 员工端「核销」页：按表单筛选、输入核销码 / 姓名 / 手机号 / 门店查询，命中后一键核销；记录详情与「我的记录」里也可直接核销 |
| 核销权限双重开关 | 角色档（系统设置：仅后台 / 本人 / 本人+同部门同事 / 本部门及下级 / 该表单全部）+ 表单档（每个表单单独配置），两者同时生效、取更严格的一档；另有「可核销他人记录的角色名单」与数据范围判断，服务端逐条返回 `canVerify` 与不可核销原因 |
| 作废留痕与标识 | 作废时记录 `作废人 / 作废时间 / 作废原因`；前端：虚线「已作废」胶囊、标题删除线、整卡置灰、顶部作废提示条、「我的记录」新增「已作废」筛选与第五格统计，后台提交记录新增「记录状态」列与筛选；待核销列表/统计自动排除作废记录；导出新增 记录状态 / 作废人 / 作废时间 / 作废原因 四列 |
| 导出自带组织层级 | Excel 导出自动展开 `1级部门 / 2级部门 / 3级部门 …` + 完整层级路径 + 提交人 + 门店 + 全部字段 + 核销信息 |
| 企业内部信息维护 | 部门树（多级、自动维护 path/level）、员工账号、角色权限、企业微信通讯录一键同步 |
| 组织 / 门店 / 人员 Excel 批量导入 | 一个 xlsx 三个 Sheet（组织架构 / 门店 / 门店人员），按「企业编码 + 区域编码 / 门店编码」自动关联，店长与区域经理用固定编码 `STORE_MANAGER` / `AREA_MANAGER` 标识；按编码 upsert，可重复导入覆盖 |
| 导入导出核查 | 后台一键「下载导入模板 / 导出当前数据 / 关联核查」：导出文件与模板同结构可直接回导，另附「关联核查」Sheet 列出断链问题（区域编码不存在、门店未绑定区域、人员门店编码不存在等） |
| 列表列宽可拖动 | 后台所有表格表头可拖拽调整列宽，按页面记忆在 localStorage，双击表头手柄复位 |
| 机构树宽度可拖拽 | 组织架构页左侧机构树与员工列表之间有分隔条，拖动即可加宽（默认 300px，范围 200~620px），宽度按 localStorage 记忆，双击分隔条复位；部门名过长自动折成两行并保留完整 tooltip |
| 企微授权登录 | 获取 code → `gettoken` → `auth/getuserinfo` → `user/get` → 自动开户/绑定本地账号 → 签发 JWT |
| 后台装修 | 站点名称、Logo、主题色、Banner、公告、页脚、卡片列数/圆角/背景色、表单图标与配色 |
| 自适应好看 | 移动端网格卡片（2/3 列可配）、渐变头图、状态胶囊、底部 Tab；后台在窄屏自动收起侧边栏 |

### 界面预览

| 待办表单（移动端） | 填写表单 | 我的记录 |
| --- | --- | --- |
| ![](docs/screenshots/home.png) | ![](docs/screenshots/form-fill.png) | ![](docs/screenshots/my-records.png) |

| 核销台（按表单筛选 + 关键字查询） | 后台概览 |
| --- | --- |
| ![](docs/screenshots/verify-desk.png) | ![](docs/screenshots/admin-dashboard.png) |

| 提交记录与核销 | 系统设置（含核销权限档） |
| --- | --- |
| ![](docs/screenshots/admin-submissions.png) | ![](docs/screenshots/admin-settings.png) |

| 表单设计器（实时预览） | 装修设置 | 组织架构 |
| --- | --- | --- |
| ![](docs/screenshots/admin-form-edit.png) | ![](docs/screenshots/admin-appearance.png) | ![](docs/screenshots/admin-org.png) |

| 门店管理（企业 / 区域 / 门店编码） | 批量导入（模板 / 导出 / 核查） |
| --- | --- |
| ![](docs/screenshots/store-list.png) | ![](docs/screenshots/import-dialog.png) |

---

## 二、目录结构

```
wenjuan/
├── backend/                    Go 服务（分层架构）
│   ├── cmd/server/main.go      入口：加载配置 → 装配 → 启动 → 优雅退出
│   ├── cmd/passwd/main.go      运维小工具：查看账号列表、重置账号密码（忘记管理员密码时用）
│   ├── configs/config.yaml     配置文件（全部可用环境变量覆盖）
│   ├── internal/
│   │   ├── bootstrap/          依赖装配容器（DB + Repo + Service + Handler）
│   │   ├── config/             配置解析与环境变量覆盖
│   │   ├── database/           连接池（sqlite/mysql）、自动迁移、演示数据
│   │   ├── model/              数据模型（部门/员工/门店/表单/提交/设置/日志/附件）
│   │   ├── dto/                请求与响应结构体
│   │   ├── repository/         数据访问层（只做 CRUD 与查询拼装）
│   │   ├── service/            业务逻辑层（鉴权、表单、提交核销、导出、装修、企微）
│   │   ├── handler/            HTTP 层（参数绑定、调用 service、统一响应）
│   │   ├── middleware/         JWT 鉴权、角色校验、CORS、审计日志
│   │   ├── router/             路由注册 + 生产环境托管前端静态资源
│   │   └── pkg/                通用能力：apperr/response/jwtutil/pagination/formfield
│   └── scripts/                smoke_api.ps1 / smoke_verify.ps1 / smoke_import.ps1 + gen_import_sample.py
├── frontend/                   Vue 3 H5 + 管理后台
│   ├── src/api/                axios 封装与接口定义
│   ├── src/stores/             Pinia（用户、装修与开关配置）
│   ├── src/router/             路由与权限守卫
│   ├── src/layouts/            MobileLayout（底部 Tab）/ AdminLayout（侧边栏）
│   ├── src/components/         NavBar、FieldsRenderer、StoreSelect、ImageUploader、ImportOrgDialog
│   ├── src/directives/         colResize（表格列宽拖动 + 本地记忆）
│   ├── src/views/              员工端 6 页（含核销台）+ 后台 9 页
│   ├── src/utils/form.ts       字段渲染/校验/字典工具
│   └── scripts/                UI 自动化（CDP）与截图脚本
├── docs/                       架构、接口、部署文档 + 截图
├── scripts/                    dev.ps1 / build.ps1 一键脚本
└── README.md
```

---

## 三、快速开始

### 1. 环境要求

| 组件 | 版本 |
| --- | --- |
| Go | 1.23+（本机验证 1.26） |
| Node.js | 18+（本机验证 24） |
| pnpm / npm | pnpm 10 / npm 10 |

### 2. 启动后端（SQLite，自动建表 + 演示数据）

```powershell
cd backend
go mod download
go run ./cmd/server -c configs/config.yaml
# 或先编译：go build -o bin/server.exe ./cmd/server && .\bin\server.exe -c configs/config.yaml
```

启动后：

- 接口地址：`http://localhost:8070/api`
- 健康检查：`http://localhost:8070/healthz`
- 上传文件：`http://localhost:8070/uploads/...`

> 端口统一使用 **8070**，配置在 `backend/configs/config.yaml` 的 `app.port`，可用 `APP_PORT` 覆盖（前后端代理端口需保持一致）。

### 3. 启动前端

```powershell
cd frontend
pnpm install
pnpm dev
# 浏览器打开 http://localhost:5173
```

Vite 已把 `/api`、`/uploads` 代理到 `http://127.0.0.1:8070`，无需额外配置 CORS。

### 4. 端口如何自定义

默认统一为 **8070**，三处都可改，改一处不够、需前后端对齐：

| 位置 | 作用 | 改法 |
| --- | --- | --- |
| 后端 | 服务监听端口 | 改 `backend/configs/config.yaml` 的 `app.port`，或启动前设环境变量 `$env:APP_PORT="9000"` |
| 前端开发 | Vite 代理指向的后端 | 设 `$env:VITE_API_TARGET="http://127.0.0.1:9000"`，再 `pnpm dev` |
| 前端开发 | 前端自身端口 | `pnpm dev --port 8081`（或 `vite.config.ts` 的 `server.port`） |

一键脚本把这三件事都包好了，直接传参即可：

```powershell
# 后端 9000 + 前端 8081
powershell -ExecutionPolicy Bypass -File scripts/dev.ps1 -ApiPort 9000 -WebPort 8081
```

上线时（`APP_ENV=prod`，后端托管 `./web`）只需改后端端口，Nginx 的 `proxy_pass` 与 systemd 的 `APP_PORT` 同步即可：

```powershell
$env:APP_ENV="prod"; $env:APP_PORT="9000"
```

```nginx
location / { proxy_pass http://127.0.0.1:9000; }
```

### 5. 演示账号

| 账号 | 密码 | 角色 | 部门 | 说明 |
| --- | --- | --- | --- | --- |
| `admin` | `123456` | 超级管理员 | 信息技术部 | 全部权限 |
| `manager` | `123456` | 部门管理员 | 华东大区 | 只能看本部门及下级数据 |
| `zhangsan` | `123456` | 普通员工 | 上海一部 | 填报 + 我的记录 + 核销台 |
| `sunqi` | `123456` | 普通员工 | 上海一部 | 与张三同部门，用于演示「同事代核销」 |
| `lisi` / `wangwu` / `ops` | `123456` | 普通员工 | 杭州分部 / 广州分部 / 运营中心 | 演示数据 |

未配置企业微信时自动进入 **Mock 模式**：登录页点「企业微信一键登录」会弹出模拟身份列表（admin / manager / zhangsan / lisi / wangwu / sunqi），用于本地验证授权链路。

#### 密码如何查看、如何重置

密码用 **bcrypt 单向哈希**存库，**没有明文可查**（数据库里只能看到 `$2a$10$...` 这样的摘要），只能重置。三条重置路径：

| 场景 | 做法 |
| --- | --- |
| 已登录后台，给别人重置 | 后台「组织架构」→ 选中员工 → **重置密码**（不填新密码时默认重置为 `123456`）；接口 `POST /api/admin/org/employees/:id/reset-password` |
| 自己改自己的 | 员工端「我的」→ **修改密码**（需输入原密码，新密码至少 6 位）；接口 `POST /api/auth/change-password` |
| 管理员密码忘了、进不去后台 | 命令行重置（在 `backend` 目录执行）↓ |

```bash
# 列出所有账号（含工号、角色、状态、企微绑定）
go run ./cmd/passwd -list

# 把 admin 重置为 123456
go run ./cmd/passwd -u admin

# 指定新密码（也可用工号定位账号，如 -u A0001）
go run ./cmd/passwd -u admin -p MyNew@2026
```

- 该命令直接用 `configs/config.yaml` 的数据库配置（`DB_DRIVER` / `DB_DSN`），生产环境把 `-c` 指到对应配置文件即可，例如 `go run ./cmd/passwd -c configs/config.yaml -u admin -p 新密码`；建议在停机窗口执行（SQLite 单写）。
- 编译后用二进制同样可以：`go build -o bin/passwd.exe ./cmd/passwd` → `./bin/passwd.exe -u admin -p 新密码`。
- MySQL 环境也可以直接改库：`UPDATE employees SET password_hash='<bcrypt 摘要>' WHERE username='admin';`（摘要可用上面命令生成）。
- 重置密码**不会**让已登录的旧 token 失效（JWT 24 小时有效），需要彻底踢下线就把 `JWT_SECRET` 换掉并重启。

### 6. 登录页的登录方式

登录页会按运行环境自动选择默认登录方式，卡片顶部还有一条「企业微信登录 / 账号登录」切换，随时可以换另一种：

| 打开环境 | 识别方式 | 默认展示 |
| --- | --- | --- |
| 企业微信内置浏览器（工作台 / 聊天窗口打开） | 浏览器 UA 含 `wxwork` | **企业微信一键登录**（大按钮 + 「已识别企业微信环境」提示） |
| 普通浏览器 / 手机浏览器 / PC 网页 | UA 不含 `wxwork` | **账号密码登录**（账号 / 工号 + 密码） |

- 切换条只在「企业微信登录」与「账号密码登录」两个开关都打开时出现；只开一个时直接展示那一种，不做切换。
- Mock 模式下没有真实企业 ID，浏览器里默认走账号密码，点切换条上的「企业微信登录」仍可打开模拟身份列表。
- 登录页**不展示任何演示账号**（页面上没有账号密码提示），演示账号见上面「### 5. 演示账号」。

---

## 四、配置说明

配置文件：`backend/configs/config.yaml`，全部字段可用环境变量覆盖（上线更推荐用环境变量注入）。

| 环境变量 | 说明 | 默认 |
| --- | --- | --- |
| `APP_ENV` | `dev` / `prod`（prod 开启 gin release 并关闭 mock 登录） | `dev` |
| `APP_PORT` | 监听端口 | `8070` |
| `UPLOAD_DIR` | 图片上传目录 | `./data/uploads` |
| `WEB_URL` | 前端访问地址，企微授权后跳转（前端为 hash 路由，配 `http://域名` 即可，服务端会自动补成 `http://域名/#`） | `http://localhost:5173` |
| `DB_DRIVER` | `sqlite` / `mysql` | `sqlite` |
| `DB_DSN` | sqlite 文件路径 或 MySQL DSN | `./data/formcenter.db` |
| `DB_AUTO_MIGRATE` | 启动自动建表/升级 | `true` |
| `DB_SEED` | 空库写入演示数据（生产建议 `false`） | `true` |
| `JWT_SECRET` | 签发密钥，**生产必须替换** | 示例值 |
| `JWT_EXPIRE_HOURS` | 登录有效期（小时） | `24` |
| `WECOM_CORP_ID` | 企业 ID | 空（空则 Mock） |
| `WECOM_AGENT_ID` | 自建应用 AgentId | 空 |
| `WECOM_SECRET` | 自建应用 Secret | 空 |
| `WECOM_REDIRECT_URI` | 授权回调地址，不填自动拼当前域名 | 空 |
| `EXPORT_MAX_ROWS` | 单次导出最大行数 | `20000` |

### 切到 MySQL（上线）

```yaml
# backend/configs/config.yaml
database:
  driver: mysql
  dsn: "user:password@tcp(127.0.0.1:3306)/formcenter?charset=utf8mb4&parseTime=True&loc=Local"
  auto_migrate: true
  seed: false
```

或直接用环境变量：

```powershell
$env:DB_DRIVER="mysql"
$env:DB_DSN="root:123456@tcp(127.0.0.1:3306)/formcenter?charset=utf8mb4&parseTime=True&loc=Local"
$env:DB_SEED="false"
.\bin\server.exe -c configs/config.yaml
```

建库语句：

```sql
CREATE DATABASE formcenter DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
```

表结构由 GORM AutoMigrate 自动创建（部门、员工、门店、表单、提交记录、设置、操作日志、附件），无手工 SQL 脚本依赖。

---

## 五、企业微信接入（3 步）

1. 企业微信管理后台 → 应用管理 → 自建应用，记录 `CorpID`、`AgentId`、`Secret`。
2. 应用「网页授权及 JS-SDK」中把 **可信域名** 配成你的部署域名；「企业微信授权登录」中设置授权回调域。
3. 配置后端并重启：

```yaml
wecom:
  corp_id: "wwxxxxxxxxxxxxxxxx"
  agent_id: "1000002"
  secret: "xxxxxxxxxxxxxxxxxxxxxxxxxxxx"
  enable_mock: false
  redirect_uri: "https://form.your-company.com/api/auth/wecom/callback"
```

授权链路：

```
企微内打开 H5 → 前端请求 /api/auth/wecom/url 拿授权地址
  → 跳转 open.weixin.qq.com/connect/oauth2/authorize?scope=snsapi_base
  → 企微回调 /api/auth/wecom/callback?code=xxx
  → 后端 code 换 userid → 取成员详情 → 绑定/开户本地账号 → 签发 JWT
  → 302 到 {WEB_URL}/#/auth/callback?token=xxx&redirect=/...
```

已在通讯录中的成员自动按 `wecom_user_id` 绑定；也支持按 `username`（工号）或手机号匹配存量账号，都匹配不到时自动开户（默认角色 `user`、部门按企微部门映射）。

---

## 六、角色与权限

| 能力 | 超级管理员 | 管理员 | 部门管理员 | 普通员工 |
| --- | --- | --- | --- | --- |
| 填报 / 我的记录 | ✅ | ✅ | ✅ | ✅ |
| 查看全部提交记录 | ✅ | ✅ | ✅（仅本部门及下级） | ❌ |
| 核销 / 驳回 | ✅ | ✅ | ✅（本部门） | 由「核销档位 + 角色名单 + 数据范围」共同判定 |
| 导出 Excel | ✅ | ✅ | ✅（本部门） | 仅本人记录 |
| 表单设计 / 装修 / 系统设置 | ✅ | ✅ | ❌ | ❌ |
| 组织架构 / 门店维护 | ✅ | ✅ | ❌ | ❌ |

部门管理员的数据边界由 `employees.dept_path` 前缀匹配实现（如 `/1/3/` 覆盖华东大区全部下级）。

### 核销档位（角色档 + 表单档，双重开关）

| 生效位置 | 取值 | 说明 |
| --- | --- | --- |
| 系统设置 · 核销权限（角色档） | `admin` / `self` / `peer` / `dept` / `all` | 全局默认：仅后台核销 / 本人可核销 / 本人+同部门同事 / 本部门及下级 / 该表单全部 |
| 表单设计器 · 核销权限（表单档） | 空（跟随）/ 上述五值 | 单个表单可配置，只能比角色档更严格 |

宽松度 `admin` < `self` < `peer` < `dept` < `all`，两者同时生效 **取更严格的一档**：角色档与表单档都允许才可核销。

### 核销的三重判断（谁能核销谁的记录）

1. **档位**：`admin` 只有后台能核销；`self` 只能核销本人提交的；`peer` 本人 + 同部门同事；`dept` 本部门及下级人员；`all` 该表单全部**可见**记录。
2. **角色名单**（系统设置 · 可核销他人记录的角色，默认 `super_admin,admin,manager`）：只有名单内的角色才能享受 `dept` / `all` 两档的扩大范围；名单外的角色最多到"本人 + 同部门同事"。后台账号（`manager` 及以上）在自身数据范围内始终可核销。
3. **数据范围**（`ScopeDeptPath`）：任何核销都必须落在自己的可见范围内——部门管理员只在本部门子树内，管理员/超管全公司；超出范围返回「超出你可查看的数据范围，不能核销」。

判定全部在服务端完成，接口逐条返回 `canVerify` / `verifyDeniedReason` / `effectiveVerifyMode`，前端据此显示核销按钮或原因。核销台在 `self` / `admin` 档下只列本人的记录，`peer` 及以上才列出同部门同事的记录。

---

## 七、组织 / 门店 / 人员批量导入

后台「门店管理」和「组织架构」右上角都有 **批量导入** / **导出核查** 两个入口（弹窗内提供三个动作：下载导入模板、导出当前数据（可回导 + 核查）、关联核查）。

一个 Excel 里三个数据 Sheet，表头固定（与导出完全一致，因此导出的文件可以直接改完再回导）：

| Sheet | 列 |
| --- | --- |
| 组织架构 | 企业编码、区域编码、区域名称、上级区域编码、负责人、状态 |
| 门店 | 企业编码、门店编码、门店名称、区域编码、门店简称、省、市、区县、详细地址、店长、店长手机、联系电话、状态 |
| 门店人员 | 企业编码、门店编码、工号、姓名、手机号、岗位固定编码、所属区域编码、状态 |

### 关联规则（编码即外键）

| 关联 | 用什么编码 | 说明 |
| --- | --- | --- |
| 门店 → 组织架构 | 企业编码 + 区域编码 | 门店的「区域编码」必须等于组织架构 Sheet 里的「区域编码」，导入时自动写入 `dept_id` / `dept_name` |
| 门店人员 → 门店 | 企业编码 + 门店编码 | 导入时自动写入 `store_id` / `store_code` / `store_name` |
| 门店人员 → 组织架构 | 所属区域编码（可空） | 留空时自动跟随门店所属区域 |
| 店长 / 区域经理 | 岗位固定编码 | `STORE_MANAGER`（店长，别名 店长/DM）、`AREA_MANAGER`（区域经理，别名 区域经理/大区经理） |

- **企业编码** 是「企业特定」字段：多企业/多品牌共用一套系统时用它隔离数据，唯一性按 `企业编码 + 编码` 判定
- 店长（`STORE_MANAGER`）导入后自动回填门店的「店长 / 店长手机」，区域经理（`AREA_MANAGER`）自动回填区域的「负责人」
- 导入按编码 **upsert**：新编码新建、老编码更新（内容没变计「未变」），同一文件可重复导入，不会产生重复数据
- 上级区域可后置：同一文件里子区域排在父区域前面也能正确建层级，导入结束统一重算 `path` / `level`
- 人员首次出现时自动开户（默认密码 `123456`、角色 `user`），已有账号按 工号 → 工号字段 → 手机号 匹配
- 断链不会中断导入：问题行会随响应返回（Sheet / 行号 / 字段 / 原因），例如「区域编码在组织架构中不存在，门店已导入但未关联部门」

### 导出与核查

- **导出当前数据**：与模板同结构的三个 Sheet（可直接回导），另加一张「关联核查」Sheet 列出所有断链问题
- **关联核查**（`GET /api/admin/import/check`）检查：门店未填区域编码 / 区域编码不存在 / 区域编码与归属部门不一致 / 门店没有店长 / 人员门店编码不存在
- 列宽可拖动：所有后台表格拖动表头右侧手柄即可调宽，宽度按页面记忆（`localStorage`），双击手柄复位
- 机构树宽度可拖动：组织架构页拖动树与表格之间的分隔条即可加宽机构树（默认 300px，范围 200~620px，key `fc_org_tree_w`），双击分隔条复位；部门名过长显示两行 + 悬停看全名

---

## 八、导出说明

`GET /api/admin/export/submissions?formId=1&deptId=3&verifyStatus=pending&startDate=2026-11-01&endDate=2026-11-30`

生成的 `.xlsx` 列顺序：

```
序号 | 提交时间 | 1级部门 | 2级部门 | 3级部门 | 完整部门层级 | 提交人 | 工号 | 手机号 | 门店
     | …表单字段（按定义顺序）… | 核销状态 | 核销人 | 核销时间 | 核销备注 | 核销码
     | 记录状态 | 作废人 | 作废时间 | 作废原因 | 提交来源
```

- 部门层级列数按数据中最大层级动态生成（最少 3 列，最多 5 列）
- 记录落库时即写入部门快照（`dept_l1..l5`、`dept_path`、`dept_names`），员工调岗/部门改名不影响历史数据的层级正确性
- 表头冻结、筛选器、边框与配色已内置，可直接交付业务方

### 记录状态与作废

记录状态（`status`）：`submitted` 已提交 / `verified` 已核销 / `rejected` 已驳回 / `canceled` 已作废，与「核销状态」（`verifyStatus`）是两个维度。

作废时后端会同时落 4 个留痕字段：`cancelAt` 作废时间、`cancelById` / `cancelByName` 作废人、`cancelReason` 作废原因（不填则记为「未填写作废原因」）。

| 位置 | 作废后的表现 |
| --- | --- |
| 我的记录 | 卡片整块置灰、标题加删除线、右上角虚线「已作废」胶囊，底部红字「已作废 · 原因」+「作废人 · 时间」；顶部统计新增第五格「已作废」，筛选新增「已作废」标签 |
| 记录详情 | 顶部虚线作废提示条（作废人 / 时间 / 原因），隐藏核销信息与核销、作废按钮 |
| 后台提交记录 | 新增「状态」列（虚线「已作废」胶囊，hover 显示原因）、工具栏「全部记录状态」筛选、作废行整行置灰 + 标题删除线、核销状态显示「—」、只保留 详情 / 删除 |
| 核销台 / 待核销 | 待核销列表与待核销统计一律排除已作废记录（作废记录的 `verify_status` 仍是 pending，必须显式排除） |
| Excel 导出 | 新增 记录状态 / 作废人 / 作废时间 / 作废原因 四列 |

撤销作废：接口层未提供「反作废」，需要恢复请重新提交（种子数据里内置 1 条已作废记录用于演示）。

---

## 九、验证方式（已执行通过）

```powershell
# 1) 后端接口全链路：登录 → 表单 → 门店搜索 → 提交 → 校验拦截 → 我的记录 → 核销 → 导出 → 权限 → Mock 企微登录
cd backend
go build -o bin/server.exe ./cmd/server
.\scripts\smoke_api.ps1        # 35+ 断言全部通过，导出文件 8.1KB
.\scripts\smoke_verify.ps1     # 核销台筛选/关键字查询 + 五档核销（admin/self/peer/dept/all）+ 角色名单 + 表单档收紧 + 越权与数据范围拦截
.\scripts\smoke_import.ps1     # 模板下载 → 导出回导幂等 → 关联核查 → 导入区域/门店/人员 → 关联校验 → 断链问题行

# 2) 前端构建
cd ../frontend
pnpm build                     # 1742 modules，无报错

# 3) UI 自动化（需要本机 Edge/Chrome + 后端已启动）
node scripts/ui-flow.mjs http://127.0.0.1:8070   # 后台建表单 → 员工端填写提交 → 落库校验 → 清理
node scripts/shots.mjs  http://127.0.0.1:8070   # 输出 18 张页面截图（含核销台、系统设置、门店管理、导入弹窗）
```

---

## 十、文档

- [架构设计](docs/架构设计.md)：分层职责、数据模型、关键流程时序、扩展点
- [接口文档](docs/API.md)：全部 REST 接口、参数与返回示例
- [部署运维](docs/部署运维.md)：生产部署（MySQL + Nginx + 静态托管）、备份、升级、常见问题

---

## 十一、常见问题

**Q：企业微信里打开提示「非企业成员」？**
A：`snsapi_base` 只能拿到本企业成员 `userid`；请确认打开链接的人在该企业通讯录内，且应用可见范围包含其部门。

**Q：企业微信登录报「创建本地账号失败 … Duplicate entry 'wx_xxxx' for key 'idx_employees_username'」？**
A：这是早期版本在「本地已有 `wx_企业微信userId` 账号但没绑定 `wecom_user_id`」时又去新建同账号导致的冲突，现已修复（当前版本按 `wecom_user_id` → 用户名（`userId` 与 `wx_userId` 两种）→ 手机号 依次匹配，命中即绑定复用；并发首次登录撞唯一索引时也会回查复用，用户名被占用则自动用 `wx_xxx_2` 之类的新名开户）。如果线上仍报该错，说明跑的是旧二进制，重新 `go build` 并重启即可；历史遗留的重复账号可在「组织架构 → 员工」里手工停用。

**Q：本地没有配置企业微信，能测授权吗？**
A：可以。`wecom.corp_id` 为空时自动使用 Mock 客户端，登录页会列出模拟身份，走的是与真实链路相同的 `upsertWeComEmployee` 逻辑。

**Q：8070 端口被占用？**
A：改 `configs/config.yaml` 的 `app.port` 或设置 `APP_PORT`；同时把 `frontend/vite.config.ts` 的代理目标改成同一端口（当前默认 8070）。

**Q：员工端看不到「核销」Tab？**
A：核销档位为「仅后台核销」时员工端不显示核销入口；到「系统设置 → 核销权限」改成「本人可核销」「本人 / 同部门同事」「本部门及下级」或「该表单全部」即可。注意表单档只能更严格，不能放宽角色档。

**Q：员工能打开核销台，但看不到同事的记录 / 核销按钮是灰的？**
A：两种原因——① 档位是「仅后台核销」或「本人可核销」，此时核销台只列本人记录；② 需要「本部门及下级 / 该表单全部」两档，且提交人角色在「可核销他人记录的角色」名单内。把角色加进名单（系统设置 → 核销权限 → 可核销他人记录的角色）即可，后台账号不受该名单限制。记录卡片上会直接给出不可核销的原因，例如「当前角色不在可核销他人记录的角色名单内」「超出你可查看的数据范围，不能核销」。

**Q：导入后门店没有归属区域 / 人员没挂到门店？**
A：先确认「企业编码」在三个 Sheet 里完全一致，再确认门店的「区域编码」在组织架构 Sheet 里存在、人员的「门店编码」在门店 Sheet 里存在；点「关联核查」或看导入返回的问题行即可定位是哪个编码断链。

**Q：作废之后怎么区分？能撤销作废吗？**
A：作废记录在「我的记录」和后台提交记录里都是灰底 + 标题删除线 + 虚线「已作废」胶囊，并写明作废人、时间、原因，详情页顶部还有作废提示条；核销台与「待核销」统计不会包含作废记录，导出会多出「记录状态 / 作废人 / 作废时间 / 作废原因」四列。当前不支持「反作废」，如果需要继续办理，请重新提交一条记录（作废记录仍保留在「已作废」标签里可查）。

**Q：导出数据中文乱码？**
A：文件为 UTF-8 的 xlsx（非 CSV），用 Excel / WPS 直接打开不会有乱码；PowerShell 控制台打印乱码只是终端编码问题。

**Q：员工离职后数据会丢吗？**
A：提交记录保存了人员与部门快照，删除/停用员工不影响历史记录与导出结果。
