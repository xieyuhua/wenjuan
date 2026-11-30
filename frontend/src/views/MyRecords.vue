<template>
  <div class="page records">
    <NavBar title="我的记录" back>
      <template #right>
        <el-icon v-if="app.switches.export" :size="18" @click="exportMine"><Download /></el-icon>
      </template>
    </NavBar>

    <div class="page-pad">
      <div class="summary card">
        <div class="s-item">
          <b>{{ summary.total }}</b><span>全部</span>
        </div>
        <div class="s-item pending">
          <b>{{ summary.pending }}</b><span>待核销</span>
        </div>
        <div class="s-item done">
          <b>{{ summary.verified }}</b><span>已核销</span>
        </div>
        <div class="s-item danger">
          <b>{{ summary.rejected }}</b><span>已驳回</span>
        </div>
        <div class="s-item void">
          <b>{{ summary.canceled }}</b><span>已作废</span>
        </div>
      </div>

      <div class="filters">
        <span
          v-for="t in tabs"
          :key="t.value"
          class="filter"
          :class="{ active: verifyStatus === t.value }"
          @click="switchTab(t.value)"
        >
          {{ t.label }}
        </span>
      </div>

      <div v-loading="loading" class="list">
        <div v-for="r in list" :key="r.id" class="r-item card" :class="{ 'is-canceled': isCanceled(r) }" @click="open(r)">
          <div class="r-head">
            <span class="r-title">{{ r.formTitle }}</span>
            <span class="chip" :class="rowChip(r).cls">{{ rowChip(r).text }}</span>
          </div>
          <div v-if="cellsOf(r).length" class="r-fields">
            <span v-for="c in cellsOf(r)" :key="c.label" class="rf">
              <i>{{ c.label }}</i>{{ c.text }}
            </span>
          </div>
          <div class="r-body">
            <div class="r-line">
              <el-icon><Shop /></el-icon>
              <span>{{ r.storeName || '未选择门店' }}</span>
            </div>
            <div class="r-line">
              <el-icon><Clock /></el-icon>
              <span>{{ formatTime(r.createdAt) }}</span>
            </div>
          </div>
          <div class="r-foot">
            <span v-if="isCanceled(r)" class="cancel-text">
              <span class="c-line">
                <b>已作废</b><template v-if="r.cancelReason"> · {{ r.cancelReason }}</template>
              </span>
              <em>{{ r.cancelByName || '-' }} · {{ formatTime(r.cancelAt) }}</em>
            </span>
            <span v-else-if="r.verifyCode" class="code">核销码 {{ r.verifyCode }}</span>
            <span v-else class="code" />
            <span class="r-actions">
              <el-button
                v-if="r.canVerify"
                type="primary"
                size="small"
                round
                @click.stop="doVerify(r)"
              >
                核销
              </el-button>
              <span class="more">查看详情 ›</span>
            </span>
          </div>
        </div>

        <div v-if="!loading && list.length === 0" class="empty-box">
          <div class="icon">📭</div>
          <div>还没有提交记录</div>
          <el-button class="mt12" type="primary" plain round @click="router.push('/')">去填写表单</el-button>
        </div>

        <div v-if="list.length < total" class="load-more">
          <el-button link :loading="loading" @click="loadMore">加载更多</el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Download, Shop, Clock } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import NavBar from '@/components/NavBar.vue'
import { formApi } from '@/api'
import { useAppStore } from '@/stores/app'
import type { FormField, Submission } from '@/types'
import { formatTime, displayValue, VERIFY_STATUS_MAP, isCanceled, SUBMISSION_STATUS_MAP } from '@/utils/form'

const router = useRouter()
const app = useAppStore()

const list = ref<Submission[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(false)
const verifyStatus = ref('')
const summary = reactive({ total: 0, pending: 0, verified: 0, rejected: 0, canceled: 0 })

const tabs = [
  { label: '全部', value: '' },
  { label: '待核销', value: 'pending' },
  { label: '已核销', value: 'passed' },
  { label: '已驳回', value: 'rejected' },
  { label: '已作废', value: 'canceled' }
]

function verifyChip(r: Submission) {
  return VERIFY_STATUS_MAP[r.verifyStatus] || { text: r.status, cls: 'chip-closed' }
}

/* ---------- 「填了什么」摘要：取表单里勾了「记录列表展示」的字段（没有勾就取前 2 个） ---------- */
const fieldMap = ref<Record<number, FormField[]>>({})
const CARD_MAX = 2

function parseFieldList(raw: any): FormField[] {
  if (!raw) return []
  if (Array.isArray(raw)) return raw as FormField[]
  try {
    const v = JSON.parse(String(raw))
    return Array.isArray(v) ? (v as FormField[]) : []
  } catch {
    return []
  }
}

async function loadFieldMap() {
  try {
    const res: any = await formApi.cards()
    const cards = Array.isArray(res) ? res : res?.list || []
    const m: Record<number, FormField[]> = {}
    for (const c of cards) {
      const fields = parseFieldList(c.fields)
      if (fields.length) m[c.id] = fields
    }
    fieldMap.value = m
  } catch {
    fieldMap.value = {}
  }
}

function cellText(field: FormField | undefined, v: any): string {
  if (v === undefined || v === null || v === '') return '-'
  if (Array.isArray(v)) {
    const isImg = field?.type === 'image' || v.every((x) => typeof x === 'string' && /^(https?:|\/|data:image)/.test(x))
    if (isImg && v.length) return `${v.length} 张图片`
    return v.map((x) => (x && typeof x === 'object' ? JSON.stringify(x) : String(x))).join('、')
  }
  if (typeof v === 'object') return JSON.stringify(v)
  return displayValue(field, v) || String(v)
}

function cellsOf(r: Submission) {
  const data = r.data || {}
  // 门店已在卡片/表格单独展示，这里跳过 store 字段，避免重复
  const fields = (fieldMap.value[r.formId] || []).filter((f) => f.type !== 'store')
  const shown = fields.filter((f) => f.showInList)
  const picked = (shown.length ? shown : fields).slice(0, CARD_MAX)
  if (picked.length) return picked.map((f) => ({ label: f.label, text: cellText(f, data[f.key]) }))
  return []
}

/** 列表标签：已作废优先显示作废标识 */
function rowChip(r: Submission) {
  if (isCanceled(r)) return SUBMISSION_STATUS_MAP.canceled
  return verifyChip(r)
}

/** 当前筛选条件：已作废按记录状态查，其余按核销状态查 */
function queryParams() {
  const p: Record<string, any> = { page: page.value, pageSize }
  if (verifyStatus.value === 'canceled') p.status = 'canceled'
  else p.verifyStatus = verifyStatus.value
  return p
}

async function doVerify(r: Submission) {
  const { value } = await ElMessageBox.prompt('核销备注（选填）', `确认核销「${r.formTitle}」`, {
    confirmButtonText: '确认核销',
    cancelButtonText: '取消',
    inputPlaceholder: '例如：物料已收，包装完好'
  }).catch(() => ({ value: null } as any))
  if (value === null) return
  await formApi.verifySelf(r.id, value || '')
  ElMessage.success('核销成功')
  load(true)
}

async function load(reset = true) {
  if (reset) {
    page.value = 1
    list.value = []
  }
  loading.value = true
  try {
    const res = await formApi.mySubmissions(queryParams())
    list.value = reset ? res.list || [] : [...list.value, ...(res.list || [])]
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

async function loadSummary() {
  try {
    const s = await formApi.mySummary()
    Object.assign(summary, s)
  } catch {
    /* ignore */
  }
}

function switchTab(v: string) {
  verifyStatus.value = v
  load(true)
}

function loadMore() {
  page.value++
  load(false)
}

function open(r: Submission) {
  router.push(`/records/${r.id}`)
}

async function exportMine() {
  try {
    const p: Record<string, any> = { ...queryParams() }
    delete p.page
    delete p.pageSize
    await formApi.exportMine(p)
    ElMessage.success('导出成功')
  } catch {
    /* 已提示 */
  }
}

onMounted(() => {
  load(true)
  loadSummary()
  loadFieldMap()
})
</script>

<style scoped>
.page-pad {
  padding-top: 12px;
}

.summary {
  display: flex;
  padding: 14px 8px;
}

.s-item {
  flex: 1;
  text-align: center;
  border-right: 1px solid var(--border-color);
}

.s-item:last-child {
  border-right: none;
}

.s-item b {
  display: block;
  font-size: 19px;
  color: var(--text-main);
}

.s-item span {
  font-size: 11px;
  color: var(--text-light);
}

.s-item.pending b { color: #d97706; }
.s-item.done b { color: #0f9d58; }
.s-item.danger b { color: #e5484d; }
.s-item.void b { color: #9ca3af; }

.filters {
  display: flex;
  gap: 8px;
  margin: 14px 0 12px;
  overflow-x: auto;
  padding-bottom: 2px;
}

.filter {
  flex-shrink: 0;
  padding: 6px 14px;
  border-radius: 16px;
  background: #fff;
  color: var(--text-sub);
  font-size: 12px;
  border: 1px solid var(--border-color);
}

.filter.active {
  background: var(--theme-color);
  color: #fff;
  border-color: var(--theme-color);
  font-weight: 600;
}

.list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.r-item {
  padding: 13px 14px;
  cursor: pointer;
}

.r-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.r-title {
  font-size: 14px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.r-fields {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.5;
  color: #4b5563;
}

.r-fields .rf {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.r-fields .rf i {
  font-style: normal;
  color: var(--text-light);
  margin-right: 4px;
}

.r-body {
  margin-top: 8px;
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.r-line {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--text-sub);
}

.r-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 10px;
  padding-top: 9px;
  border-top: 1px dashed var(--border-color);
  font-size: 11px;
}

.code {
  color: var(--text-light);
  letter-spacing: 0.5px;
}

.cancel-text {
  display: flex;
  flex-direction: column;
  gap: 1px;
  color: #b91c1c;
  font-size: 11.5px;
  line-height: 1.4;
  max-width: 66%;
  text-align: left;
}

.cancel-text .c-line {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cancel-text b {
  font-weight: 600;
}

.cancel-text em {
  font-style: normal;
  font-size: 10.5px;
  color: var(--text-light);
}

.more {
  color: var(--theme-color);
}

.r-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.load-more {
  text-align: center;
  padding: 12px 0;
}
</style>
