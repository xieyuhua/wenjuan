# 接口文档

- Base URL：`http://localhost:8070/api`（开发，端口可自定义）
- 健康检查：`GET /healthz`（根路径，非 `/api`）
- 认证方式：除标注「公开」的接口外，均需携带请求头 `Authorization: Bearer <token>`
- 编码：请求与响应均为 `application/json; charset=utf-8`

## 0. 通用约定

### 0.1 统一响应结构

```json
{ "code": 0, "message": "ok", "data": {} }
```

| code | HTTP | 含义 |
| --- | --- | --- |
| 0 | 200 | 成功 |
| 40000 | 400 | 参数错误 / 字段校验失败 |
| 40100 | 401 | 未登录或 token 失效 |
| 40300 | 403 | 无权限（含核销权限不足、数据范围之外） |
| 40400 | 404 | 资源不存在 |
| 40900 | 409 | 状态冲突（重复提交、已核销、已作废等） |
| 50000 | 500 | 服务端错误 |

分页响应的 `data` 结构：

```json
{ "list": [], "total": 128, "page": 1, "pageSize": 20 }
```

### 0.2 角色

| 角色 | 说明 |
| --- | --- |
| `super_admin` | 超级管理员，全部数据与配置 |
| `admin` | 管理员，全部数据 |
| `manager` | 部门管理员，仅本部门（含子部门）数据 |
| `user` | 普通员工，仅本人提交的数据 |

### 0.3 组织层级快照

提交记录写入时固化 `deptPath`（形如 `/1/2/10/`）、`deptNames`（`["示例企业有限公司","运营管理中心","信息技术部"]`）、`deptL1..deptL5`、门店与人员快照，保证历史数据与导出层级不受后续组织调整影响。

---

## 1. 认证

### 1.1 公开配置（公开）

`GET /public/config`

无需登录，用于登录页展示开关与装修信息。

```json
{
  "siteName": "企业内部表单中心",
  "wecomLogin": true,
  "passwordLogin": true,
  "register": false,
  "verifyMode": "peer",
  "verifyRoles": ["super_admin", "admin", "manager"],
  "appearance": { "themeColor": "#2f6fed", "logoUrl": "", "notice": "" }
}
```

`verifyMode`：全局核销档位，`admin` 仅后台 / `self` 本人 / `peer` 本人 + 同部门同事 / `dept` 本部门及下级 / `all` 该表单全部。`verifyRoles`：可核销他人记录的角色名单（只影响 `dept` / `all` 两档）。前端据此决定是否在员工端展示「核销台」、核销按钮以及档位提示文案。

### 1.2 账号密码登录（公开）

`POST /auth/login`

```json
{ "username": "zhangsan", "password": "123456" }
```

响应：

```json
{
  "token": "eyJhbGciOi...",
  "expiresAt": "2026-11-10T12:00:00+08:00",
  "profile": {
    "id": 3, "username": "zhangsan", "name": "张三", "role": "user", "roleName": "普通员工",
    "deptId": 10, "deptName": "信息技术部", "deptPath": "/1/2/10/",
    "deptFullName": "示例企业有限公司 / 运营管理中心 / 信息技术部",
    "deptNames": ["示例企业有限公司", "运营管理中心", "信息技术部"],
    "isAdmin": false, "isSuperAdmin": false
  }
}
```

### 1.3 企业微信授权地址（公开）

`GET /auth/wecom/url?redirect=<前端路由>`

返回 `{ "url": "https://open.weixin.qq.com/connect/oauth2/authorize?..." }`，前端直接 `location.href = url`。

### 1.4 企业微信回调（公开）

`GET /auth/wecom/callback?code=xxx&state=xxx`

服务端完成 `gettoken → auth/getuserinfo → user/get`，按 `wecom_user_id` 绑定，未命中再按用户名（`userId` 与 `wx_userId` 两种写法）或手机号兜底匹配并回写 `wecom_user_id`，仍未匹配时自动开户（用户名 `wx_企业微信userId`，被占用则追加 `_2`/`_3`；并发首次登录撞唯一索引会回查复用，不会返回 1062），随后签发 JWT 并 302 跳转：

```
{WEB_URL}/#/auth/callback?token=<jwt>&redirect=<前端路由>
```

### 1.5 企业微信模拟登录（开发/测试）

`POST /auth/wecom/mock-login`

`corp_id` 为空且 `env != prod` 时可用，走与真实链路一致的内部流程。

```json
{ "userId": "zhangsan", "name": "张三", "deptId": 10 }
```

### 1.6 当前用户

`GET /auth/me` → 返回与登录响应中 `profile` 相同的结构。

### 1.7 退出登录

`POST /auth/logout`

### 1.8 修改密码

`PUT /auth/password`

```json
{ "oldPassword": "123456", "newPassword": "abc12345" }
```

---

## 2. 员工端

### 2.1 表单卡片列表

`GET /forms`

返回当前用户可见、已上架且在有效期内的表单卡片（含图标、主题色、角标、我的提交数）。

```json
[
  {
    "id": 1, "title": "门店巡检登记表", "subtitle": "每日闭店前提交",
    "type": "collect", "iconUrl": "/uploads/icons/inspect.png", "iconBg": "#eaf1ff",
    "themeColor": "#2f6fed", "badge": "必填", "cardStyle": "gradient",
    "needVerify": false, "requireStore": true, "myCount": 2, "allowMultiple": true
  }
]
```

`type`：`collect`（信息收集表）| `verify`（登记核销表）。

### 2.2 表单详情（填写页）

`GET /forms/:id`

```json
{
  "id": 1, "title": "门店巡检登记表", "description": "请如实填写",
  "requireStore": true, "needVerify": false,
  "fields": [
    { "key": "store_name", "label": "门店", "type": "store", "required": true, "width": "full" },
    { "key": "photos", "label": "现场照片", "type": "image", "required": false, "maxCount": 3 },
    { "key": "result", "label": "巡检结果", "type": "radio", "required": true,
      "options": [{ "label": "合格", "value": "ok" }, { "label": "不合格", "value": "bad" }] }
  ]
}
```

### 2.3 门店搜索

`GET /stores/search?keyword=徐汇&limit=20`

按门店名称、简称、编码、地区模糊匹配，供「门店」类型字段下拉使用。

```json
[{ "id": 6, "code": "SH-006", "name": "上海徐汇门店", "shortName": "徐汇店", "region": "华东", "city": "上海" }]
```

### 2.4 提交表单

`POST /submissions`

```json
{
  "formId": 1,
  "data": { "store_name": "6", "photos": ["/uploads/2026/11/a.jpg"], "result": "ok" },
  "storeId": 6,
  "remark": "已完成整改",
  "source": "wecom"
}
```

服务端为唯一权威校验方：必填、类型、选项合法性、数字范围、正则（手机/邮箱/身份证）、图片数量与后缀、单选/多选取值、开关与有效期、提交次数限制（`allowMultiple` / `maxSubmitPerUser`）、门店必填与部门范围，任一不满足返回 `40000` 并指明字段。

响应返回新建记录（含 `id`），前端跳转记录详情。

### 2.5 我的记录

`GET /my/submissions?page=1&pageSize=20&formId=1&status=0&keyword=`

`status`：`0` 待核销 | `1` 已核销 | `2` 已驳回 | `3` 已取消（按表单配置）。

### 2.6 我的记录统计

`GET /my/submissions/summary` → `{ "total": 8, "pending": 3, "verified": 4, "rejected": 1 }`

### 2.7 我的记录导出

`GET /my/export?formId=1` → `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`

响应头：`Content-Disposition: attachment; filename*=UTF-8''%E6%88%91%E7%9A%84%E8%AE%B0%E5%BD%95.xlsx`

受全局开关 `switch.export` 与表单 `allowExport` 双重控制。

### 2.7.1 表单提交记录（员工端）

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/my/exportable-forms` | 当前账号可查看 / 导出记录的表单（由表单 `recordExportMode` 决定） |
| GET | `/my/form-records?formId=1&page=1&pageSize=20` | 指定表单的全部提交记录（需有该表单导出权限） |
| GET | `/my/form-export?formId=1` | 导出指定表单；不带 `formId` 导出全部可导出表单，**一个表单一个 Sheet** |

表单字段 `recordExportMode`：`all` 全部成员（默认）/ `employee` 仅指定工号（`recordExportEmpNos` 工号数组）/ `dept` 指定部门含下级 + 指定工号（`recordExportDeptIds` 部门 ID 数组，可与 `recordExportEmpNos` 组合，命中其一即可）/ `off` 关闭（员工端不可见，后台仍可导出）。管理员与超管不受该字段限制（dept 模式下「可见」需同时满足表单的 `scopeDeptIds` 可见范围）；全局开关 `switch.export` 关闭时以上接口统一返回「导出功能已关闭」。

### 2.8 记录详情

`GET /submissions/:id`

普通员工仅可查看本人记录（否则 `40300`）；`manager` 限本部门范围；`admin` 及以上不限。

```json
{
  "id": 12, "formId": 1, "formTitle": "门店巡检登记表", "status": 0, "statusText": "待核销",
  "data": { "store_name": "6", "result": "ok" },
  "submitterName": "张三", "submitterMobile": "13800000003",
  "deptPath": "/1/2/10/", "deptNames": ["示例企业有限公司", "运营管理中心", "信息技术部"],
  "deptL1": "示例企业有限公司", "deptL2": "运营管理中心", "deptL3": "信息技术部",
  "storeName": "上海徐汇门店", "createdAt": "2026-11-09 10:21:33",
  "verifiedAt": "", "verifyRemark": ""
}
```

### 2.9 撤销（作废）本人记录

`POST /submissions/:id/cancel`，body `{ "reason": "填错了" }`（`reason` 可空，空则记为「未填写作废原因」）。

- 已核销记录 → `40900`「已核销记录需先撤销核销」；已作废记录 → `40900`「该记录已作废」。
- 作废会写入 4 个留痕字段，并在响应/详情里返回：

```json
{
  "id": 9, "status": "canceled", "cancelAt": "2026-11-09 18:07:39",
  "cancelById": 3, "cancelByName": "张三", "cancelReason": "重复提交",
  "canVerify": false, "verifyDeniedReason": "该记录已作废"
}
```

- 记录状态 `status`：`submitted` 已提交 / `verified` 已核销 / `rejected` 已驳回 / `canceled` 已作废（与 `verifyStatus` 是两个维度）。
- 作废记录的 `verifyStatus` 仍是 `pending`，因此所有「待核销」列表与统计都会显式排除 `status = canceled`。

### 2.10 上传文件

`POST /upload`，`multipart/form-data`，字段名 `file`。

限制：图片 jpg/jpeg/png/gif/webp，单文件 ≤ 5MB，按 `年/月` 分目录落盘。

```json
{ "url": "/uploads/2026/11/9f2c1a.jpg", "name": "a.jpg", "size": 183422 }
```

### 2.11 核销台（员工端核销）

`GET /verify/forms` — 可核销表单列表：仅启用、类型为 `verify`、当前账号可见的表单，并附待核销条数。

```json
[ { "id": 1, "title": "门店物料登记核销表", "verifyMode": "", "pending": 4 } ]
```

`GET /verify/records?formId=1&keyword=HX261109&verifyStatus=pending&page=1&pageSize=10`

- `keyword` 同时匹配核销码 / 姓名 / 手机号 / 门店名（「核销窗口」的关键信息查询）
- `verifyStatus`：`pending`（默认）/ `passed` / `rejected` / `all`
- 数据范围：普通员工限本部门 `deptPath` 前缀；`manager` 及以上按 `ScopeDeptPath`；不限表单时跨表单查询
- 每条记录带 `canVerify`（当前账号能否核销）、`verifyDeniedReason`（不能核销的原因）、`effectiveVerifyMode`（该表单实际生效的核销权限）

```json
{
  "list": [
    {
      "id": 12, "formId": 1, "formTitle": "门店物料登记核销表",
      "employeeName": "张三", "deptNames": ["示例企业有限公司", "华东大区", "上海一部"],
      "storeName": "上海南京东路店", "verifyCode": "HX2611097931", "verifyStatus": "pending",
      "canVerify": true, "verifyDeniedReason": "", "effectiveVerifyMode": "peer",
      "createdAt": "2026-11-09 13:52:00"
    }
  ],
  "total": 1, "page": 1, "pageSize": 10
}
```

`POST /submissions/:id/verify` — 员工端核销，body `{ "remark": "包装完好" }`，成功返回记录（`verifyStatus = passed`）。

核销权限判定（服务端为唯一权威，失败返回 `40300` 并说明原因）：

| 场景 | 结果 |
| --- | --- |
| `switch.verify` 关闭 / 非核销类表单 / 已核销 / 已驳回 / 已作废 | 拒绝 |
| 记录不在自己的数据范围内（`ScopeDeptPath`） | 拒绝：超出你可查看的数据范围，不能核销 |
| 后台账号（`manager` 及以上） | 数据范围内可核销 |
| 本人记录，生效模式 `admin` | 拒绝：该表单仅后台可核销 |
| 本人记录，生效模式 `self` / `peer` / `dept` / `all` | 允许 |
| 他人记录，生效模式 `self` | 拒绝：该表单仅提交人本人可核销 |
| 他人记录，生效模式 `peer` | 同部门可核销，否则拒绝：仅同部门同事可代为核销 |
| 他人记录，生效模式 `dept` / `all`，角色在名单内 | 同部门及下级可核销 |
| 他人记录，生效模式 `dept` / `all`，角色不在名单内 | 拒绝：当前角色不在可核销他人记录的角色名单内 |

生效模式 = **角色档**（全局 `switch.verify_mode`）与**表单档**（`Form.verifyMode`）双重开关，取更严格的一档（宽松度 `admin` < `self` < `peer` < `dept` < `all`）：

| 全局 `switch.verify_mode` | 表单 `verifyMode` | 生效模式 |
| --- | --- | --- |
| `all` | 空（跟随） | `all` |
| `all` | `peer` | `peer`（表单收紧） |
| `admin` | `all` | `admin`（表单不能放宽角色档） |
| `peer` | `admin` | `admin`（表单收紧） |
| `self` | `self` | `self` |

五档语义：

| 生效模式 | 含义 |
| --- | --- |
| `admin` | 仅后台账号可核销 |
| `self` | 提交人本人可核销 |
| `peer` | 本人 + 同部门（含上级部门）同事 |
| `dept` | 本人 + 本部门及下级人员；需角色在 `switch.verify_roles` 名单内 |
| `all` | 该表单全部**可见**记录（仍受各自数据范围约束）；需角色在名单内 |

即两者都允许才可以核销；非法值回落 `admin`。

### 2.12 工作台（员工端首页）

`GET /workbench` — 返回当前账号可见的分类与入口（启用 + 在可见范围内 + 绑定模块可用）。

```json
{
  "groups": [
    {
      "id": 1, "name": "常用工具", "icon": "🧰", "sort": 1,
      "apps": [
        { "id": 1, "categoryId": 1, "categoryName": "常用工具", "moduleKey": "form",
          "name": "待办表单", "icon": "📝", "color": "#1677ff", "url": "/#/forms",
          "openType": "self", "authFields": "userid,name,mobile,ts,sign",
          "scopeType": "all", "scopeDeptIds": "", "scopeEmployeeIds": "",
          "sort": 1, "status": 1, "clickCount": 0, "remark": "我要填写的表单" }
      ]
    }
  ]
}
```

- 可见范围：管理员 / 超管始终可见；其余按 `scopeType`（`all` 全部 / `dept` 指定部门含下级 / `employee` 指定人员）判定
- 绑定了 `moduleKey` 的入口，在模块停用或当前人不在模块可见范围内时**不返回**
- 没有任何可见入口的分类不返回

`POST /workbench/apps/:id/open` — 打开入口，返回已追加授权参数的最终地址，并累加点击量。

```json
{
  "id": 2, "name": "数据看板", "openType": "blank",
  "url": "https://example.com/dashboard?from=workbench&userid=E1001&name=%E5%BC%A0%E4%B8%89&mobile=13800000001&ts=1794271204&sign=99bf491aa840444272fb3dcca5c650af",
  "authPart": "userid=E1001&name=%E5%BC%A0%E4%B8%89&mobile=13800000001&ts=1794271204&sign=99bf491aa840444272fb3dcca5c650af"
}
```

- 追加哪些参数由入口的 `authFields` 决定（白名单 `userid,name,mobile,dept,deptid,ts,sign`）
- `userid` = 工号（无工号时用账号名）；`sign` = `HMAC-SHA256(userid + "|" + ts, JWT_SECRET)` 十六进制前 32 位
- 地址里的 `{userid}` / `{name}` / `{mobile}` / `{dept}` / `{deptid}` 占位符会被替换
- **以 `/` 开头的站内地址直接返回，不追加任何参数**
- 入口停用返回 `40000`；入口不存在返回 `40400`

### 2.13 插件模块（当前登录人）

`GET /plugins` — 当前账号可用（启用 + 在可见范围内）的模块；前端据此决定显示哪些 Tab / 菜单。

```json
{ "list": [ { "key": "form", "name": "表单中心", "icon": "📝", "description": "表单设计、待办表单、我的记录、核销台与导出", "version": "1.0.0", "sort": 1,
  "menus": [ { "path": "/admin/dashboard", "title": "概览", "icon": "DataBoard", "sort": 1 },
             { "path": "/admin/forms", "title": "表单管理", "icon": "Document", "sort": 2 },
             { "path": "/admin/submissions", "title": "提交记录", "icon": "Tickets", "sort": 3 } ] } ] }
```

`menus` 是该模块的管理端菜单，后台左侧导航按「模块名 → 菜单」渲染成二级菜单（配置入口：`PUT /admin/plugins/:id`）。

模块被停用或超出可见范围时，该模块下的接口统一返回：

```json
{ "code": 40300, "message": "「表单中心」模块已停用，请联系管理员" }
{ "code": 40300, "message": "你所在的部门 / 账号没有「表单中心」模块的使用权限，请联系管理员开通" }
```

---

### 2.14 外部预约（免登录公开接口）

客户没有账号时用这一组接口，路径前缀 `/public/booking`，**不需要 token**；页面地址是 `/#/booking/guest`（前端路由 `meta.public = true`，守卫放行）。开关 `switch.booking_guest`（系统设置 → 外部预约）关闭后，除 `config` 外的接口统一 `40000 当前未开放外部预约，请联系门店工作人员`。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/public/booking/config` | 页面初始化：`{ "enabled": true, "stores": [{ "id": 1, "code": "SH001", "name": "上海南京东路店", "city": "上海" }], "dates": ["2026-11-10", ...] }`（`dates` 为今天起 14 天） |
| GET | `/public/booking/shifts` | 可预约时段，参数 `storeId`、`date`（`YYYY-MM-DD`）；返回与员工端一致（`id` / `startTime` / `endTime` / `capacity` / `booked` / `remain` / `slot`） |
| POST | `/public/booking/orders` | 提交预约，body `{ "shiftId": 12, "name": "王女士", "mobile": "13900000009", "remark": "带老人" }` |
| POST | `/public/booking/orders/mine` | 按手机号查自己的预约，body `{ "mobile": "13900000009" }`；每条含 `code` / `status` / `statusLabel` / `storeName` / `shiftDate` / `startTime` / `endTime` / `employeeName` / `mobile` / `canCancel` |
| POST | `/public/booking/orders/:id/cancel` | 取消本人预约，body `{ "mobile": "13900000009", "reason": "" }`（手机号必须与预约一致，否则 `40300 只能取消本人手机号下的预约`） |

下单成功响应：

```json
{
  "code": 0,
  "message": "预约成功，请按时到店",
  "data": {
    "order": {
      "id": 21,
      "code": "YY26111036687",
      "source": "guest",
      "storeName": "上海南京东路店",
      "shiftDate": "2026-11-11",
      "startTime": "10:30",
      "endTime": "11:30",
      "employeeName": "王女士",
      "mobile": "13900000009",
      "status": "booked",
      "statusLabel": "已预约"
    }
  }
}
```

约束与错误：

- 姓名 2–20 字，否则 `40000 请填写 2-20 个字的姓名`；手机号必须 `1[3-9]xxxxxxxxx`，否则 `40000 手机号格式不正确`
- 同一手机号同一时段不能重复预约：`40900 该手机号已预约该时段，请勿重复提交`
- 限流：同一手机号每秒 1 次 / 每分钟 5 次，同一 IP 每分钟 20 次提交、30 次查询，超限 `42900 操作过于频繁，请稍后再试`
- 外部预约落库为 `source = guest`、`employeeId = 0`、`employeeName` 为客户填的姓名；后台「预约记录」按 `source` 区分（`employee` / `guest`），取消操作人记为「外部预约-138****2222」

---

## 3. 管理端（`/admin/*`，需 admin 及以上）

### 3.1 仪表盘统计

`GET /admin/stats?days=7`

```json
{
  "formCount": 3, "submissionCount": 8, "todayCount": 2, "pendingCount": 3,
  "employeeCount": 6, "storeCount": 9,
  "trend": [{ "date": "2026-11-03", "count": 1 }],
  "byForm": [{ "formId": 1, "title": "门店巡检登记表", "type": "collect", "count": 5, "pending": 2 }],
  "byDept": [{ "name": "信息技术部", "count": 4 }]
}
```

`byDept` 取最深一级非空部门作为统计口径。

### 3.2 字段类型字典

`GET /admin/form-field-types` → 18 种字段类型的 label/默认配置，供设计器渲染。

### 3.3 表单管理

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/admin/forms` | 列表（`keyword`/`type`/`status` 过滤，分页） |
| POST | `/admin/forms` | 新建 |
| GET | `/admin/forms/:id` | 详情（含 `fields`） |
| PUT | `/admin/forms/:id` | 编辑 |
| PUT | `/admin/forms/:id/status` | 上架/下架，body `{ "status": 1 }` |
| DELETE | `/admin/forms/:id` | 删除（`?force=1` 连提交记录一并删除） |

新建/编辑请求体：

```json
{
  "title": "门店巡检登记表",
  "subtitle": "每日闭店前提交",
  "type": "collect",
  "description": "请如实填写",
  "iconUrl": "/uploads/icons/inspect.png",
  "iconBg": "#eaf1ff",
  "coverUrl": "",
  "themeColor": "#2f6fed",
  "badge": "必填",
  "cardStyle": "gradient",
  "fields": [ ... ],
  "status": 1,
  "needVerify": false,
  "verifyMode": "peer",
  "allowMultiple": true,
  "maxSubmitPerUser": 0,
  "allowSelfView": true,
  "allowExport": true,
  "recordExportMode": "all",
  "recordExportEmpNos": [],
  "recordExportDeptIds": [],
  "recordExportEmpNos": [],
  "requireStore": true,
  "adminOnly": false,
  "scopeDeptIds": [2, 10],
  "startAt": "2026-11-01 00:00:00",
  "endAt": "2026-12-31 23:59:59",
  "sort": 0
}
```

`maxSubmitPerUser = 0` 表示不限；`scopeDeptIds` 为空表示全员可见。

### 3.4 提交记录管理

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/admin/submissions` | 列表（`formId`/`status`/`verifyStatus`/`deptId`/`keyword`/`startDate`/`endDate` 过滤） |
| GET | `/admin/submissions/:id` | 详情 |
| POST | `/admin/submissions/:id/verify` | 核销，body `{ "remark": "已确认" }` |
| POST | `/admin/submissions/:id/reject` | 驳回，body `{ "remark": "信息不全" }` |
| POST | `/admin/submissions/:id/cancel` | 作废，body `{ "reason": "重复提交" }` |
| DELETE | `/admin/submissions/:id` | 删除 |

`status` 取值 `submitted` / `verified` / `rejected` / `canceled`；`verifyStatus` 取值 `pending` / `passed` / `rejected` / `none`。
传 `verifyStatus=pending` 且不传 `status` 时，服务端自动排除作废记录（`status <> canceled`），待核销统计同理。

记录对象新增作废留痕字段：`cancelAt`、`cancelById`、`cancelByName`、`cancelReason`；另返回 `statusText`（已提交/已核销/已驳回/已作废）、`canVerify`、`verifyDeniedReason`。

`manager` 只能操作 `deptPath` 前缀范围内的记录，越权返回 `40300`。

### 3.5 导出

`GET /admin/export/submissions?formId=1&deptId=2&status=0&startDate=&endDate=`

Excel 结构：

1. 合并标题行（表单名 + 导出时间）
2. 冻结表头 + 开启 AutoFilter
3. 部门层级列：`1级部门` … `N级部门`（按数据实际深度 3~5 列）+ `完整层级`（`A / B / C`）
4. 人员列：姓名、工号、手机号；门店列：门店编码、门店名称、区域
5. 动态字段列：按表单 `fields` 顺序、以 `label` 为表头
6. 核销信息：核销状态、核销人、核销时间、核销备注、核销码
7. 记录状态与作废留痕：记录状态（已提交/已核销/已驳回/已作废）、作废人、作废时间、作废原因

**图片字段（`type=image`）特殊处理**：不是写链接文本，而是把图片本体嵌进单元格（`service/export_image.go`）：

- 每格一排 2 张、按原比例缩到 96×96 px 以内，超过 2 张自动往下叠、行高同步撑高；图片列宽固定 30 字符
- 只处理本机 `APP.UPLOAD_DIR`（默认 `./data/uploads`）下的 `png/jpg/jpeg/gif`，`/uploads/...` 与绝对 URL 都能识别
- 外链、文件缺失、格式不支持、超出总预算（单次最多 800 张）时退化为写原链接文本；部分失败时把未嵌入的链接写进单元格批注

### 3.6 门店维护

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/admin/stores` | 列表（`keyword`/`region`/`areaCode`/`status`，分页） |
| GET | `/admin/stores/regions` | 区域字典 |
| GET | `/admin/stores/:id` | 详情 |
| GET | `/admin/stores/:id/members` | 门店人员（`{ store, list, total }`） |
| POST | `/admin/stores` | 新建 |
| PUT | `/admin/stores/:id` | 编辑 |
| DELETE | `/admin/stores/:id` | 删除 |

```json
{
  "code": "SH-006", "name": "上海徐汇门店", "shortName": "徐汇店",
  "enterpriseCode": "DEMO", "areaCode": "SH1",
  "region": "华东", "province": "上海", "city": "上海", "district": "徐汇区",
  "address": "漕溪北路 100 号", "manager": "李四", "managerMobile": "13900000000",
  "phone": "13900000000", "deptId": 10, "status": 1, "sort": 0, "remark": ""
}
```

`enterpriseCode` 为企业特定编码，门店编码的唯一性按 `企业编码 + 门店编码` 判定；`areaCode` 是区域编码，填了但没给 `deptId` 时会按「企业编码 + 区域编码」自动关联组织架构里的部门。

### 3.7 组织架构

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/admin/org/tree` | 部门树（含员工数与上报表单数） |
| GET | `/admin/org/depts/options` | 部门下拉（扁平，带 `path`/`level`） |
| POST | `/admin/org/depts` | 新建部门 |
| PUT | `/admin/org/depts/:id` | 编辑（可改父级，自动重算 `path`/`level`） |
| DELETE | `/admin/org/depts/:id` | 删除（存在子部门或员工时拒绝） |
| GET | `/admin/org/employees` | 员工列表（`deptId`/`keyword`/`role`/`status`） |
| POST | `/admin/org/employees` | 新建员工 |
| PUT | `/admin/org/employees/:id` | 编辑员工 |
| DELETE | `/admin/org/employees/:id` | 删除员工 |
| POST | `/admin/org/employees/:id/reset-password` | 重置密码 |
| POST | `/admin/org/sync` | 从企业微信同步部门与人员（`switch.org_sync`） |

部门请求体：

```json
{ "parentId": 2, "name": "信息技术部", "code": "IT", "enterpriseCode": "DEMO", "leaderId": 3, "sort": 0, "status": 1, "remark": "", "wecomDeptId": 1002 }
```

员工请求体：

```json
{
  "username": "zhangsan", "password": "123456", "name": "张三",
  "employeeNo": "E1003", "mobile": "13800000003", "email": "zhangsan@example.com",
  "avatar": "", "deptId": 10, "position": "工程师", "role": "user", "status": 1,
  "enterpriseCode": "DEMO", "storeCode": "SH001", "storeId": 0, "positionCode": "STORE_MANAGER"
}
```

`role` 限 `super_admin` | `admin` | `manager` | `user`。
`positionCode` 限 `STORE_MANAGER`（店长）/ `AREA_MANAGER`（区域经理），服务端按别名归一（店长、DM、区域经理、大区经理）。`storeCode` 与 `storeId` 二选一，都会回填 `storeId`/`storeCode`/`storeName` 快照。

密码相关说明：密码以 **bcrypt 摘要**存库，任何接口都**不返回明文、也无法查看**，只能重置。

| 场景 | 接口 | 说明 |
| --- | --- | --- |
| 管理员重置他人密码 | `POST /admin/org/employees/:id/reset-password`，body `{ "password": "新密码" }` | `password` 省略或为空时重置为默认 `123456`；新密码至少 6 位 |
| 本人修改密码 | `POST /auth/change-password`，body `{ "oldPassword": "旧", "newPassword": "新" }` | 需校验原密码，新密码至少 6 位 |
| 忘记密码、无法登录后台 | 运维命令 `bin/passwd -u admin -p 新密码`（`-list` 列出账号） | 直接改库，读取 `-c` 指定配置里的数据库；重置后旧 JWT 仍有效，需失效请更换 `JWT_SECRET` 并重启 |

### 3.8 设置与装修

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/admin/settings` | 全部设置（按 group 分组） |
| PUT | `/admin/settings` | 批量写入，body `{ "group": "switch", "items": [{ "key": "export", "value": "true" }] }` |
| PUT | `/admin/settings/switch` | 快捷改开关，body `{ "items": [{ "key": "wecom_login", "value": "true" }] }` |
| PUT | `/admin/settings/appearance` | 装修配置 |

全局开关（`switch.*`）：

| key | 含义 |
| --- | --- |
| `wecom_login` | 企业微信扫码/授权登录 |
| `password_login` | 账号密码登录 |
| `form_center` | 员工端表单中心（关闭后仅提示） |
| `self_view` | 员工查看本人记录 |
| `export` | 导出功能 |
| `verify` | 核销功能总开关 |
| `register` | 自助注册 |
| `org_sync` | 企微组织同步 |
| `verify_mode` | 核销档位（字符串，非布尔）：`admin` 仅后台 / `self` 本人 / `peer` 本人 + 同部门同事 / `dept` 本部门及下级 / `all` 该表单全部 |
| `verify_roles` | 可核销他人记录的角色名单（逗号分隔，默认 `super_admin,admin,manager`），只影响 `dept` / `all` 两档 |
| `booking_checkin` | 是否允许员工端确认到店（布尔，默认 `true`） |
| `booking_mode` | 确认到店档位：`self` 仅本人 / `store` 本人或同门店员工（默认） / `admin` 仅后台 |
| `booking_view` | 员工端「我的预约」数据范围：`self` 只看自己的 / `store` 含同门店同事与外部预约（默认） |
| `booking_guest` | 是否开放外部预约（布尔，默认 `true`）；关闭后 `/public/booking/*` 除 `config` 外一律 `40000 当前未开放外部预约，请联系门店工作人员` |

`GET/PUT /admin/settings` 与 `GET /public/config` 响应额外返回 `verifyMode`（当前生效的全局核销档位）与 `verifyRoles`（角色名单数组）、`bookingConfirm`（确认到店档位）、`bookingView`（预约查看范围），便于前端保存后即时刷新；表单可在 `PUT /admin/forms/:id` 里用 `verifyMode` 设置表单档（留空表示跟随全局，取值同样为 `admin|self|peer|dept|all`）。表单档与角色档同时生效、只能更严格，两者都允许才能核销；后台账号（`manager` 及以上）在自己数据范围内不受角色名单限制。

装修配置（`PUT /admin/settings/appearance`）：

```json
{
  "siteName": "企业内部表单中心", "logoUrl": "/uploads/logo.png",
  "themeColor": "#2f6fed", "bannerUrl": "", "notice": "本周五系统升级",
  "footerText": "示例企业有限公司 · 信息技术部",
  "cardColumns": 2, "cardRadius": 12, "bgColor": "#f5f7fb",
  "showNotice": true, "showSearch": true,
  "homeTitle": "请选择需要办理的表单", "homeSubtitle": "共 3 项待办"
}
```

装修配置前端拆成两个页面，但**共用这一个接口、同一份配置**，保存时只提交本页字段（另一页字段原样回传，不会被覆盖）：

| 页面 | 路由 | 负责字段 | 归属 |
| --- | --- | --- | --- |
| 工作台装修 | `/admin/appearance` | `siteName` / `logoUrl` / `themeColor` / `bgColor` / `footerText` | 平台级，不受插件开关影响 |
| 表单中心装修 | `/admin/appearance/form` | `homeTitle` / `homeSubtitle` / `bannerUrl` / `notice` / `showNotice` / `showSearch` / `cardColumns` / `cardRadius` | 表单中心插件（菜单项在 `plugin_modules.menus` 里，模块停用或越权时页面不可进） |

### 3.9 审计日志

`GET /admin/logs?page=1&pageSize=20&action=&username=&startDate=&endDate=`

```json
{ "list": [{ "id": 88, "username": "admin", "action": "form.update", "target": "form:1", "ip": "127.0.0.1", "createdAt": "2026-11-09 11:02:10" }], "total": 88 }
```

### 3.10 组织 / 门店 / 人员 批量导入导出

一个 Excel（.xlsx）承载三类数据，表头与导出完全一致，导出文件可直接回导。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/admin/import/template` | 下载导入模板（三个数据 Sheet + 填写说明，示例行企业编码为 `SAMPLE`，导入时自动跳过） |
| POST | `/admin/import/org` | 上传 Excel 导入（`multipart/form-data`，字段名 `file`，≤10MB） |
| GET | `/admin/import/export` | 导出当前数据（三个 Sheet，同结构可回导）+「关联核查」Sheet |
| GET | `/admin/import/check` | 关联核查，返回 `{ "total": 0, "issues": [] }` |

Sheet 与表头：

| Sheet | 表头 |
| --- | --- |
| 组织架构 | 企业编码、区域编码、区域名称、上级区域编码、负责人、状态 |
| 门店 | 企业编码、门店编码、门店名称、区域编码、门店简称、省、市、区县、详细地址、店长、店长手机、联系电话、状态 |
| 门店人员 | 企业编码、门店编码、工号、姓名、手机号、岗位固定编码、所属区域编码、状态 |

关联规则：

| 关联 | 编码 |
| --- | --- |
| 门店 → 组织架构 | 企业编码 + 区域编码（对应部门 `code`） |
| 门店人员 → 门店 | 企业编码 + 门店编码 |
| 门店人员 → 组织架构 | 所属区域编码（留空则跟随门店区域） |
| 店长 / 区域经理 | 岗位固定编码 `STORE_MANAGER` / `AREA_MANAGER`（别名 店长、DM、区域经理、大区经理） |

导入按 `企业编码 + 编码` upsert（新建/更新/未变分别计数）；子区域可排在父区域之前，导入结束统一重算 `path`/`level`；店长回填门店 `manager`/`managerMobile`，区域经理回填部门 `leaderName`；人员首次出现自动开户（密码 `123456`、角色 `user`），匹配顺序 工号 → 员工工号字段 → 手机号。

响应示例：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "sheets": [
      { "sheet": "组织架构", "total": 2, "created": 2, "updated": 0, "unchanged": 0, "failed": 0 },
      { "sheet": "门店", "total": 1, "created": 1, "updated": 0, "unchanged": 0, "failed": 0 },
      { "sheet": "门店人员", "total": 3, "created": 3, "updated": 0, "unchanged": 0, "failed": 0 }
    ],
    "errors": [],
    "deptCreated": 2, "deptUpdated": 0,
    "storeCreated": 1, "storeUpdated": 0,
    "memberCreated": 3, "memberUpdated": 0,
    "linkedStores": 1, "linkedMembers": 2, "managerFilled": 1,
    "durationMs": 42
  }
}
```

断链不中断导入，问题行随响应返回：

```json
{ "sheet": "门店", "row": 2, "field": "区域编码", "value": "NOPE", "msg": "区域编码在组织架构中不存在，门店已导入但未关联部门" }
```

### 3.11 工作台维护

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/admin/workbench` | 全部分类 + 全部入口（含停用项） |
| POST | `/admin/workbench/categories` | 新增分类 |
| PUT | `/admin/workbench/categories/:id` | 修改分类（改名会同步入口的分类名快照） |
| DELETE | `/admin/workbench/categories/:id` | 删除分类；分类下仍有入口返回 `40900`「该分类下还有 N 个入口，请先移动或删除」 |
| PUT | `/admin/workbench/sort/categories` | 分类排序，body `{ "items": [{ "id": 1, "sort": 1 }] }` |
| POST | `/admin/workbench/apps` | 新增入口 |
| PUT | `/admin/workbench/apps/:id` | 修改入口 |
| DELETE | `/admin/workbench/apps/:id` | 删除入口 |
| PUT | `/admin/workbench/sort/apps` | 入口排序，body `{ "items": [{ "id": 1, "sort": 1, "categoryId": 1 }] }`（`categoryId` 用于拖动换分类） |

分类字段：`name`、`icon`、`sort`、`status`、`remark`。

入口字段（新增/修改同一个结构）：

| 字段 | 说明 |
| --- | --- |
| `categoryId` | 所属分类 |
| `name` / `icon` / `color` | 名称、图标（emoji 或图片地址）、图标底色 |
| `url` | 地址，支持 `{userid}{name}{mobile}{dept}{deptid}` 占位符；只允许 `http(s)://` 或 `/` 开头（`javascript:` / `data:` 直接拒绝） |
| `openType` | `blank`（新窗口）/ `self`（当前窗口） |
| `authFields` | 逗号分隔，白名单 `userid,name,mobile,dept,deptid,ts,sign`，留空用默认 `userid,name,mobile,ts,sign` |
| `scopeType` | `all` / `dept` / `employee` |
| `scopeDeptIds` | `scopeType=dept` 时的部门 ID 逗号串（含下级部门） |
| `scopeEmployeeIds` | `scopeType=employee` 时的员工 ID 逗号串 |
| `moduleKey` | 绑定的插件模块标识（如 `form`），空表示不绑定、始终显示 |
| `sort` / `status` / `remark` | 排序、启停、备注 |

`scopeType=dept` 未选部门返回 `40000`「可见范围选择「指定部门」时，请至少勾选一个部门」；`employee` 档同理。

### 3.12 通讯录同步（异步任务）

`POST /admin/org/sync` — 启动同步，立即返回任务快照（不等待同步完成，避免大通讯录超时）。

```json
{ "disableMissing": false }
```

```json
{
  "code": 0, "message": "同步任务已启动",
  "data": { "jobId": "sync-1794270954610446200", "status": "running", "phase": "准备中", "percent": 3, "message": "正在准备同步…" }
}
```

- 已有任务在跑时**不重复启动**，直接返回当前快照（幂等）
- `disableMissing=true` 时，企业微信里已移除的成员会被**停用**（不删除）；Mock 模式、管理员账号、非本次同步范围内的部门成员都不会被停用

`GET /admin/org/sync/progress` — 轮询进度（前端 800ms 一次）。

```json
{
  "jobId": "sync-1794270954610446200", "status": "success", "phase": "已完成",
  "current": 4, "total": 4, "percent": 100,
  "message": "同步完成：部门 新增 0 / 更新 4，成员 新增 0 / 更新 1（耗时 0.0s）",
  "startedAt": "2026-11-10 08:12:31", "finishedAt": "2026-11-10 08:12:31", "durationMs": 29,
  "result": {
    "deptCreated": 0, "deptUpdated": 4, "userCreated": 0, "userUpdated": 1, "userDisabled": 0,
    "deptTotal": 4, "userTotal": 1, "durationMs": 29
  }
}
```

`status`：`idle`（从未执行，`message` 为「尚未执行过同步」）/ `running` / `success` / `failed`；`phase` 依次为 准备中 → 同步部门 → 同步成员 → 处理离职成员 → 已完成。

同步语义：部门按企业微信部门 ID 匹配（命中更新名称与上级、未命中新建），成员按 **UserID（工号）→ 用户名 → 手机号** 匹配；**不删除**任何部门或成员，历史提交记录里的组织快照不受影响。

### 3.13 插件模块管理

`GET /admin/plugins` — 全部模块（含停用）。

```json
{
  "list": [
    { "id": 1, "key": "form", "name": "表单中心", "icon": "📝",
      "description": "表单设计、待办表单、我的记录、核销台与导出", "version": "1.0.0",
      "sort": 1, "status": 1, "scopeType": "all", "scopeDeptIds": "", "scopeEmployeeIds": "",
      "menus": [
        { "path": "/admin/dashboard", "title": "概览", "icon": "DataBoard", "sort": 1 },
        { "path": "/admin/forms", "title": "表单管理", "icon": "Document", "sort": 2 },
        { "path": "/admin/submissions", "title": "提交记录", "icon": "Tickets", "sort": 3 }
      ],
      "builtin": true, "createdAt": "2026-11-09 18:00:00", "updatedAt": "2026-11-10 08:00:00" }
  ]
}
```

`menus` 是该模块的**管理端菜单**（前端左侧导航按「模块名 → 菜单」渲染成二级菜单）；`GET /plugins` 返回的模块同样带 `menus`，员工端只拿到自己可见模块的菜单。

`PUT /admin/plugins/:id` — 修改模块（`key` 不可改）。

| 字段 | 说明 |
| --- | --- |
| `name` / `icon` / `description` / `version` / `sort` | 展示信息 |
| `status` | `1` 启用 / `0` 停用 |
| `scopeType` | `all` / `dept` / `employee` |
| `scopeDeptIds` / `scopeEmployeeIds` | 与工作台入口同样的可见范围规则（`dept` 含下级部门） |
| `menus` | 管理端菜单数组 `[{ "path": "/admin/forms", "title": "表单管理", "icon": "Document", "sort": 2 }]`；`path` 必须以 `/` 开头，空标题/空地址的行会被忽略，重复 `path` 去重，最多 20 条，返回时按 `sort` 升序 |

- 管理员与超级管理员不受模块开关与可见范围限制
- 模块停用 / 越界时，该模块前缀下的接口统一返回 `40300`；前缀映射见 `internal/handler/plugin_gate.go`（`/forms`、`/submissions`、`/verify`、`/my` 与 `/admin/forms`、`/admin/submissions`、`/admin/export`、`/admin/stats`、`/admin/form-field-types` 归 `form`）
- 前端菜单图标名可用：`DataBoard` / `Document` / `Tickets` / `Shop` / `OfficeBuilding` / `Brush` / `Box` / `Setting` / `Memo`（未识别的名字回落为 `Document`）
- `/api/plugins`、`/api/workbench` 不受模块门禁影响（停用后前端仍能渲染并给出提示）

### 3.14 门店预约（插件 `booking`）

门店排班与时段预约，整套接口归 `booking` 模块（模块停用 / 越界时统一 `40300`）。员工端需要「门店预约」工作台入口（`/` 站内地址 `/#/booking`，`moduleKey = booking`）。

**员工端**

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/booking/stores` | 可选门店列表（取 `stores` 里启用的门店） |
| GET | `/booking/shifts` | 可预约时段，参数 `storeId`、`date`（`YYYY-MM-DD`）、`dateFrom` / `dateTo`、`status` + 分页 |
| GET | `/booking/orders/mine` | 我的预约，参数 `status`（`booked` / `confirmed` / `done` / `canceled`）+ 分页；每条额外返回 `canCheckin` / `checkinReason` / `canCancel` / `statusLabel` |
| GET | `/booking/orders/scope` | 「我的预约」按权限范围取数（`switch.booking_view = store` 时含同门店同事的预约），参数同上 |
| GET | `/booking/config` | 当前登录人的预约权限：`{ "viewMode": "self", "checkinEnabled": true, "confirmMode": "self", "canCheckin": true }` |
| POST | `/booking/orders` | 提交预约，body `{ "shiftId": 12, "remark": "带资料" }`；名额满 / 时段停用 / 重复预约返回 `40000` |
| POST | `/booking/orders/:id/checkin` | 移动端确认到店（`booked` / `confirmed` → `done`）；无权限 `40300`，已取消 `40900`，已完成幂等返回成功 |
| POST | `/booking/orders/:id/cancel` | 取消本人预约，body `{ "reason": "" }`（可空） |

**确认到店权限**（系统设置 →「门店预约权限」，键 `switch.booking_checkin` / `switch.booking_mode` / `switch.booking_view`）：

| 档位 | `checkin` 接口行为 |
| --- | --- |
| `self` | 仅预约人本人；他人调用 `40300 仅预约人本人可以确认到店` |
| `store`（默认） | 预约人本人，或 `employees.store_id` 与预约门店相同的员工（含外部预约 `source=guest`，此时 `employee_id = 0`，只能由同门店员工确认）；否则 `40300 仅本门店员工或预约人本人可以确认到店` |
| `admin` | 员工端一律拒绝：`40300 到店确认仅限后台操作，请联系门店工作人员` |
| 开关关闭 | 直接拒绝（`switch.booking_checkin = false`） |

管理员 / 超管始终可以确认；`switch.booking_view` 只影响员工端列表范围（`self` / `store`，默认 `store`，含同门店同事与外部预约），不影响后台。

**管理端**

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/admin/booking/shifts` | 排班列表，参数 `storeId`、`date`、`dateFrom` / `dateTo`、`status` + 分页 |
| POST | `/admin/booking/shifts` | 新增排班，body `{ storeId, shiftDate, startTime, endTime, capacity, status, remark }`（`capacity = 0` 表示不限人数） |
| POST | `/admin/booking/shifts/bulk` | 批量生成，body `{ storeIds: [], dateFrom, dateTo, weekdays: [1,2,3], slots: [{ startTime, endTime, capacity }], remark }` |
| PUT | `/admin/booking/shifts/:id` | 修改排班（已被预约的时段改人数不能小于已预约数） |
| DELETE | `/admin/booking/shifts/:id` | 删除排班（有未完成预约时拒绝） |
| GET | `/admin/booking/shifts/template` | 下载排班导入模板（`排班` Sheet，含 3 行示例，示例行门店编码为 `SAMPLE`，导入时自动跳过） |
| POST | `/admin/booking/shifts/import` | 表格导入，`multipart/form-data` 字段名 `file`（≤10MB）；返回 `{ total, created, unchanged, failed, durationMs, errors: [{ row, storeCode, date, slot, message }] }`；同门店同日同时段已存在计入 `unchanged`（不覆盖 `booked`），单次上限 2000 行 |
| GET | `/admin/booking/shifts/export` | 导出排班，支持与列表相同的筛选参数（`storeId` / `dateFrom` / `dateTo` / `status`），最多 5000 行；表头与模板同构，末尾多「已预约 / 剩余」两列 |
| GET | `/admin/booking/orders` | 预约记录，参数 `storeId`、`shiftId`、`status`、`source`（`employee` 员工预约 / `guest` 外部预约）、`dateFrom` / `dateTo`、`keyword`（预约码 / 姓名 / 工号 / 手机号）+ 分页；每条含 `source` 与 `employeeName` / `mobile` |
| POST | `/admin/booking/orders/:id/confirm` | 确认预约（`booked` → `confirmed`） |
| POST | `/admin/booking/orders/:id/done` | 标记到店完成（`confirmed` → `done`） |
| POST | `/admin/booking/orders/:id/cancel` | 后台取消，body `{ "reason": "门店临时闭店" }`，写 `cancelAt` / `cancelReason` / `operatorName` |
| GET | `/admin/booking/stats` | 预约统计（按状态 / 门店 / 日期汇总） |

**状态流转**：`booked`（已预约）→ `confirmed`（已确认）→ `done`（已完成）；`canceled`（已取消）可由员工本人或后台发起。预约单号 `code` 形如 `YY26111012345`（`YY` + `yyMMdd` + 5 位随机数，唯一），排班上的 `booked` 名额随预约 / 取消自动增减。

**来源（`source`）**：`employee` = 员工预约（登录后在 `/#/booking` 下单，自动带姓名 / 工号 / 手机号），`guest` = 外部预约（免登录，见 [2.14 外部预约](#214-外部预约免登录公开接口)，`employeeId` 为 `0`、姓名与手机号由客户填写）。两类预约共用同一张表和同一套名额扣减逻辑，后台「预约记录」用 `source` 区分并支持按来源筛选。

---

## 4. 附录：字段类型

| type | 说明 | 关键配置 |
| --- | --- | --- |
| `text` | 单行文本 | `maxLength`、`regex` |
| `textarea` | 多行文本 | `rows`、`maxLength` |
| `number` | 数字 | `min`、`max`、`precision` |
| `select` | 单选下拉 | `options` |
| `multi_select` | 多选下拉 | `options` |
| `radio` | 单选 | `options` |
| `checkbox` | 多选 | `options` |
| `date` / `datetime` / `time` | 日期 / 日期时间 / 时间 | `format`、`min`、`max` |
| `store` | 门店（服务端下拉搜索） | `single` |
| `employee` | 员工选择 | `single` |
| `phone` / `email` / `idcard` | 正则校验类文本 | `regex` |
| `image` | 图片上传 | `maxCount`、`maxSize` |
| `switch` | 开关 | — |
| `rate` | 评分 | `count` |

字段通用属性：`key`、`label`、`type`、`required`、`width`（`half`/`full`）、`placeholder`、`default`、`showInList`、`hint`、`options`。
