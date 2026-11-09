<template>
  <div class="settings-page">
    <el-card shadow="never" class="panel">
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

    <el-card shadow="never" class="panel">
      <template #header>
        <div class="head">
          <b>核销权限</b>
          <span class="text-light">按角色档控制的核销权限；表单里还能再收紧（两者同时生效）</span>
        </div>
      </template>
      <el-radio-group
        :model-value="app.verifyMode"
        :disabled="savingMode"
        @change="saveVerifyMode"
      >
        <el-radio-button value="admin">仅后台核销</el-radio-button>
        <el-radio-button value="self">本人可核销</el-radio-button>
        <el-radio-button value="peer">本人 / 同事可核销</el-radio-button>
      </el-radio-group>
      <div class="mode-tip">{{ modeTip }}</div>
    </el-card>

    <el-card shadow="never" class="panel">
      <template #header><b>基础信息</b></template>
      <el-form label-position="top" style="max-width: 480px">
        <el-form-item label="企业名称">
          <el-input v-model="companyName" maxlength="60" placeholder="显示在登录页与页脚" />
        </el-form-item>
        <el-button type="primary" :loading="savingBasic" @click="saveBasic">保存</el-button>
      </el-form>
    </el-card>

    <el-card shadow="never" class="panel">
      <template #header><b>企业微信接入状态</b></template>
      <el-descriptions :column="1" border size="small">
        <el-descriptions-item label="运行环境">{{ app.env === 'prod' ? '生产' : '开发' }}</el-descriptions-item>
        <el-descriptions-item label="企业微信登录">
          <el-tag size="small" :type="app.wecomEnabled ? 'success' : 'warning'">
            {{ app.wecomEnabled ? (app.mockLogin ? 'Mock 模式（未配置企业 ID）' : '已配置') : '未启用' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="授权回调地址">
          <span class="mono">{{ callbackUrl }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="配置方式">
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
  peer: '员工除本人记录外，还可核销同部门同事提交的记录。'
}
const modeTip = computed(() => {
  const base = MODE_TIPS[app.verifyMode] || MODE_TIPS.admin
  return base + '表单里配置的核销权限只能在此基础上更严格，两者同时满足才能核销。'
})

async function saveVerifyMode(v: any) {
  const value = String(v || 'admin')
  savingMode.value = true
  try {
    const res: any = await adminApi.updateSettings('switch', [
      { key: 'switch.verify_mode', value }
    ])
    app.verifyMode = (res?.verifyMode || value) as VerifyMode
    ElMessage.success('核销权限已更新')
  } finally {
    savingMode.value = false
  }
}

const switchDefs = [
  { key: 'switch.wecom_login', name: 'wecomLogin', label: '企业微信登录', desc: '员工在企业微信中打开自动授权登录' },
  { key: 'switch.password_login', name: 'passwordLogin', label: '账号密码登录', desc: '外部网页 / 后台使用账号密码登录' },
  { key: 'switch.form_center', name: 'formCenter', label: '表单中心开放', desc: '关闭后员工端无法访问表单' },
  { key: 'switch.self_view', name: 'selfView', label: '查看我的提交', desc: '员工可查看本人提交记录' },
  { key: 'switch.export', name: 'export', label: '导出功能', desc: '允许导出提交数据（Excel，含组织层级）' },
  { key: 'switch.verify', name: 'verify', label: '核销功能', desc: '关闭后无法核销 / 驳回记录' },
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
  grid-template-columns: 1fr;
  gap: 14px;
  max-width: 900px;
}

.head {
  display: flex;
  align-items: baseline;
  gap: 10px;
}

.switch-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 10px;
}

.switch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border: 1px solid #eef1f6;
  border-radius: 10px;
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
}
</style>
