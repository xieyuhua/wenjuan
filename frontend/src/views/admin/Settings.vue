<template>
  <div class="settings-page">
    <el-card shadow="never" class="panel p-switch">
      <template #header>
        <div class="head">
          <b>功能开关</b>
          <span class="text-light">保存后立即生效</span>
        </div>
      </template>
      <div class="switch-list">
        <div v-for="s in switchDefs" :key="s.key" class="switch-row">
          <div class="s-info">
            <div class="s-label">{{ s.label }}</div>
            <div class="s-desc">{{ s.desc }}</div>
          </div>
          <el-switch
            :model-value="!!app.switches[s.name]"
            :loading="loadingKey === s.key"
            @change="(v: boolean) => toggle(s, v)"
          />
        </div>
      </div>
    </el-card>

    <el-card shadow="never" class="panel p-verify">
      <template #header>
        <div class="head">
          <b>核销权限</b>
          <span class="text-light">角色档管「谁能在多大范围核销」；表单里还能再收紧（两者同时生效，取更严格的一档）</span>
        </div>
      </template>
      <el-radio-group
        class="mode-group"
        :model-value="app.verifyMode"
        :disabled="savingMode"
        @change="saveVerifyMode"
      >
        <el-radio-button value="admin">仅后台核销</el-radio-button>
        <el-radio-button value="self">本人可核销</el-radio-button>
        <el-radio-button value="peer">本人 / 同部门同事</el-radio-button>
        <el-radio-button value="dept">本部门及下级</el-radio-button>
        <el-radio-button value="all">该表单全部</el-radio-button>
      </el-radio-group>
      <div class="role-row">
        <div class="role-label">
          可核销他人记录的角色
          <span class="text-light">不在名单内的角色只能核销自己提交的记录</span>
        </div>
        <el-select
          class="role-select"
          :model-value="app.verifyRoles"
          multiple
          collapse-tags
          collapse-tags-tooltip
          :disabled="savingRoles"
          placeholder="选择角色"
          @change="saveVerifyRoles"
        >
          <el-option v-for="r in roleOptions" :key="r.value" :label="r.label" :value="r.value" />
        </el-select>
      </div>
      <div class="mode-tip">{{ modeTip }}</div>
    </el-card>

    <el-card shadow="never" class="panel p-booking">
      <template #header>
        <div class="head">
          <b>门店预约权限</b>
          <span class="text-light">控制员工端「门店预约」页面里能看到哪些预约、谁能点「确认到店」</span>
        </div>
      </template>
      <div class="bk-row">
        <div class="bk-label">
          确认到店
          <span class="text-light">谁可以在移动端把预约标记为「已到店」</span>
        </div>
        <el-radio-group
          class="mode-group"
          :model-value="app.bookingConfirm"
          :disabled="savingBookingConfirm"
          @change="saveBookingConfirm"
        >
          <el-radio-button value="self">仅本人</el-radio-button>
          <el-radio-button value="store">本人 / 同门店员工</el-radio-button>
          <el-radio-button value="admin">仅后台</el-radio-button>
        </el-radio-group>
      </div>
      <div class="bk-row">
        <div class="bk-label">
          可查看范围
          <span class="text-light">员工端「我的预约」列表的数据范围</span>
        </div>
        <el-radio-group
          class="mode-group"
          :model-value="app.bookingView"
          :disabled="savingBookingView"
          @change="saveBookingView"
        >
          <el-radio-button value="self">只看自己的</el-radio-button>
          <el-radio-button value="store">自己的 + 同门店</el-radio-button>
        </el-radio-group>
      </div>
      <div class="mode-tip">{{ bookingTip }}</div>
    </el-card>

    <el-card shadow="never" class="panel p-basic">
      <template #header><b>基础信息</b></template>
      <el-form label-position="top">
        <el-form-item label="企业名称">
          <el-input v-model="companyName" maxlength="60" placeholder="显示在登录页与页脚" />
        </el-form-item>
        <el-button type="primary" :loading="savingBasic" @click="saveBasic">保存</el-button>
      </el-form>
    </el-card>

    <el-card shadow="never" class="panel p-wecom">
      <template #header><b>企业微信接入状态</b></template>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="运行环境">{{ app.env === 'prod' ? '生产' : '开发' }}</el-descriptions-item>
        <el-descriptions-item label="企业微信登录">
          <el-tag size="small" :type="app.wecomEnabled ? 'success' : 'warning'">
            {{ app.wecomEnabled ? (app.mockLogin ? 'Mock 模式（未配置企业 ID）' : '已配置') : '未启用' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="授权回调地址" :span="2">
          <span class="mono">{{ callbackUrl }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="配置方式" :span="2">
          在 <span class="mono">backend/configs/config.yaml</span> 的 <span class="mono">wecom</span> 段或环境变量
          <span class="mono">WECOM_CORP_ID / WECOM_AGENT_ID / WECOM_SECRET</span> 中设置
        </el-descriptions-item>
      </el-descriptions>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { adminApi } from '@/api'
import { useAppStore } from '@/stores/app'
import type { VerifyMode } from '@/types'

const app = useAppStore()
const loadingKey = ref('')
const savingMode = ref(false)
const savingBasic = ref(false)
const companyName = ref('')
const callbackUrl = `${location.origin}/api/auth/wecom/callback`

const MODE_TIPS: Record<string, string> = {
  admin: '仅后台账号可在「提交记录」里核销，员工端不显示核销入口。',
  self: '员工可在「核销台」或记录详情里核销本人提交的记录。',
  peer: '员工除本人记录外，还可核销同部门同事提交的记录。',
  dept: '名单内的角色可核销本部门及下级部门人员提交的全部核销类记录（仍受各自数据范围限制）。',
  all: '名单内的角色可核销该表单下全部可见记录（部门管理员仍只在本部门范围内）。'
}
const modeTip = computed(() => {
  const base = MODE_TIPS[app.verifyMode] || MODE_TIPS.admin
  return `${base}表单里配置的核销档位只能在此基础上更严格，两者同时满足才能核销；后台账号在自己数据范围内始终可核销。`
})

const roleOptions = [
  { value: 'super_admin', label: '超级管理员' },
  { value: 'admin', label: '管理员' },
  { value: 'manager', label: '部门管理员' },
  { value: 'user', label: '普通员工' }
]

async function saveVerifyMode(v: any) {
  const value = String(v || 'admin')
  savingMode.value = true
  try {
    const res: any = await adminApi.updateSettings('switch', [
      { key: 'switch.verify_mode', value }
    ])
    app.verifyMode = (res?.verifyMode || value) as VerifyMode
    if (Array.isArray(res?.verifyRoles)) app.verifyRoles = res.verifyRoles
    ElMessage.success('核销权限已更新')
  } finally {
    savingMode.value = false
  }
}

const savingRoles = ref(false)
async function saveVerifyRoles(v: string[]) {
  const roles = Array.isArray(v) ? v : []
  savingRoles.value = true
  try {
    const res: any = await adminApi.updateSettings('switch', [
      { key: 'switch.verify_roles', value: roles.join(',') }
    ])
    if (Array.isArray(res?.verifyRoles)) app.verifyRoles = res.verifyRoles
    ElMessage.success('可核销角色已更新')
  } finally {
    savingRoles.value = false
  }
}

const savingBookingConfirm = ref(false)
async function saveBookingConfirm(v: any) {
  const value = ['self', 'store', 'admin'].includes(String(v)) ? String(v) : 'self'
  savingBookingConfirm.value = true
  try {
    const res: any = await adminApi.updateSettings('switch', [{ key: 'switch.booking_mode', value }])
    if (res?.bookingConfirm) app.bookingConfirm = res.bookingConfirm
    else app.bookingConfirm = value as any
    ElMessage.success('到店确认权限已更新')
  } finally {
    savingBookingConfirm.value = false
  }
}

const savingBookingView = ref(false)
async function saveBookingView(v: any) {
  const value = String(v) === 'store' ? 'store' : 'self'
  savingBookingView.value = true
  try {
    const res: any = await adminApi.updateSettings('switch', [{ key: 'switch.booking_view', value }])
    if (res?.bookingView) app.bookingView = res.bookingView
    else app.bookingView = value as any
    ElMessage.success('预约查看范围已更新')
  } finally {
    savingBookingView.value = false
  }
}

const bookingTip = computed(() => {
  const confirm =
    app.bookingConfirm === 'admin'
      ? '员工端不显示「确认到店」按钮，由门店在后台「预约记录」里标记到店。'
      : app.bookingConfirm === 'store'
        ? '预约人本人可以确认到店，同一门店的员工（员工资料里设置了所属门店）也可以代为确认。'
        : '只有预约人本人可以确认到店。'
  const view = app.bookingView === 'store' ? '列表里能看到本门店的所有预约。' : '列表里只显示自己的预约。'
  return `${confirm}${view}后台账号与管理员始终可以操作全部预约；已取消、已完成的预约不能再确认。`
})

const switchDefs = [
  { key: 'switch.wecom_login', name: 'wecomLogin', label: '企业微信登录', desc: '员工在企业微信中打开自动授权登录' },
  { key: 'switch.password_login', name: 'passwordLogin', label: '账号密码登录', desc: '外部网页 / 后台使用账号密码登录' },
  { key: 'switch.form_center', name: 'formCenter', label: '表单中心开放', desc: '关闭后员工端无法访问表单' },
  { key: 'switch.self_view', name: 'selfView', label: '查看我的提交', desc: '员工可查看本人提交记录' },
  { key: 'switch.export', name: 'export', label: '导出功能', desc: '允许导出提交数据（Excel，含组织层级）' },
  { key: 'switch.verify', name: 'verify', label: '核销功能', desc: '关闭后无法核销 / 驳回记录' },
  { key: 'switch.booking_checkin', name: 'bookingCheckin', label: '移动端确认到店', desc: '关闭后门店预约只能在后台标记到店' },
  { key: 'switch.booking_guest', name: 'bookingGuest', label: '外部预约', desc: '开启后客户可用免登录链接填姓名 + 手机号预约' },
  { key: 'switch.org_sync', name: 'orgSync', label: '企微通讯录同步', desc: '允许从企业微信同步部门与成员' },
  { key: 'switch.register', name: 'register', label: '员工自主注册', desc: '开启后允许员工自行注册账号' }
]

async function toggle(s: any, v: boolean) {
  loadingKey.value = s.key
  try {
    const res = await adminApi.updateSwitch(s.key, v)
    app.switches = { ...app.switches, ...(res.switches || {}) }
    ElMessage.success(`${s.label}已${v ? '开启' : '关闭'}`)
  } finally {
    loadingKey.value = ''
  }
}

async function saveBasic() {
  savingBasic.value = true
  try {
    await adminApi.updateSettings('basic', [{ key: 'basic.company_name', value: companyName.value }])
    app.companyName = companyName.value
    ElMessage.success('已保存')
  } finally {
    savingBasic.value = false
  }
}

onMounted(async () => {
  await app.loadConfig(true)
  companyName.value = app.companyName || ''
  try {
    const res = await adminApi.settings()
    app.switches = { ...app.switches, ...(res.switches || {}) }
    if (res.verifyMode) app.verifyMode = res.verifyMode as VerifyMode
    if (Array.isArray(res.verifyRoles)) app.verifyRoles = res.verifyRoles
    if (res.bookingView) app.bookingView = res.bookingView === 'store' ? 'store' : 'self'
    if (res.bookingConfirm)
      app.bookingConfirm = ['self', 'store', 'admin'].includes(res.bookingConfirm) ? res.bookingConfirm : 'self'
    const basic = (res.settings || []).find((x: any) => x.key === 'basic.company_name')
    if (basic) companyName.value = basic.value
  } catch {
    /* ignore */
  }
})
</script>

<style scoped>
.settings-page {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: 14px;
  width: 100%;
  align-items: start;
}

/* 铺满后的栅格分布：开关 / 核销各占整行，基础信息 5 栏 + 企微状态 7 栏 */
.p-switch {
  grid-column: span 12;
}

.p-verify {
  grid-column: span 12;
}

.p-booking {
  grid-column: span 12;
}

.bk-row {
  display: flex;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}

.bk-label {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 13px;
  font-weight: 600;
  color: #0f172a;
  flex: 0 0 190px;
}

.bk-row .mode-group {
  flex: 1 1 320px;
}

.p-basic {
  grid-column: span 5;
}

.p-wecom {
  grid-column: span 7;
}

.panel :deep(.el-card__header) {
  padding: 13px 18px;
}

.panel :deep(.el-card__body) {
  padding: 16px 18px;
}

.head {
  display: flex;
  align-items: baseline;
  gap: 10px;
  flex-wrap: wrap;
}

.switch-list {
  display: grid;
  grid-template-columns: 1fr;
  gap: 10px;
}

@media (min-width: 700px) {
  .switch-list {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (min-width: 1100px) {
  .switch-list {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

.switch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border: 1px solid #eef1f6;
  border-radius: 10px;
  min-width: 0;
}

.s-info {
  min-width: 0;
}

.s-label {
  font-size: 13px;
  font-weight: 600;
}

.s-desc {
  font-size: 11px;
  color: var(--text-light);
  margin-top: 3px;
  line-height: 1.5;
}

/* 五档核销按钮等宽铺满一行 */
.mode-group {
  display: flex;
  width: 100%;
}

.mode-group :deep(.el-radio-button) {
  flex: 1;
  min-width: 0;
}

.mode-group :deep(.el-radio-button__inner) {
  width: 100%;
  padding-left: 8px;
  padding-right: 8px;
}

.role-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-top: 14px;
  padding: 12px 14px;
  border: 1px solid #eef1f6;
  border-radius: 10px;
  flex-wrap: wrap;
}

.role-label {
  font-size: 13px;
  font-weight: 600;
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.role-label .text-light {
  font-weight: 400;
  font-size: 11px;
}

.role-select {
  width: 100%;
  max-width: 460px;
  margin-left: auto;
}

.p-wecom :deep(.el-descriptions__label) {
  white-space: nowrap;
  width: 118px;
}

.mode-tip {
  margin-top: 10px;
  font-size: 12px;
  color: var(--text-light);
  background: #f7f9fc;
  border-radius: 8px;
  padding: 9px 12px;
  line-height: 1.6;
}

.mono {
  font-family: ui-monospace, Menlo, Consolas, monospace;
  font-size: 12px;
  color: #475569;
  word-break: break-all;
}

/* 窄屏：卡片依次铺满整行 */
@media (max-width: 1200px) {
  .p-basic,
  .p-wecom {
    grid-column: span 12;
  }
}

@media (max-width: 760px) {
  .settings-page {
    gap: 12px;
  }

  .role-select {
    max-width: none;
    margin-left: 0;
  }
}
</style>
