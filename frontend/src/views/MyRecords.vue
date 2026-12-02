<template>
  <div class="page records">
    <NavBar title="我的记录" back>
      <template #right>
        <el-icon v-if="app.switches.export" :size="18" @click="exportMine"><Download /></el-icon>
      </template>
    </NavBar>

    <!-- 当前账号有导出权限的表单：查看该表单全部提交记录并导出（一个表单一个 Sheet） -->
    <div v-if="app.switches.export && formOptions.length" class="form-records card">
      <div class="fr-head">
        <span class="fr-title">表单提交记录</span>
        <span class="fr-count">{{ formOptions.length }} 个表单可查看 / 导出</span>
      </div>
      <div class="fr-ops">
        <el-select v-model="recFormId" class="fr-select" placeholder="选择表单">
          <el-option
            v-for="f in formOptions"
            :key="f.id"
            :label="`${f.title}（${f.submissionCount} 条）`"
            :value="f.id"
          />
        </el-select>
        <el-button type="primary" plain size="small" :disabled="!recFormId" @click="openFormRecords">
          查看记录
        </el-button>
        <el-button type="success" plain size="small" :loading="exportingAll" @click="exportAllForms">
          导出全部
        </el-button>
      </div>
      <div class="fr-tip">「导出全部」会把每个表单的记录写在独立的工作表（Sheet）里</div>
    </div>

    <el-drawer v-model="recDrawer" :title="recFormTitle" size="92%" direction="btt" class="rec-drawer">
      <div class="rd-ops">
        <span class="text-light">共 {{ recTotal }} 条 · 第 {{ recPage }} 页</span>
        <div class="spacer"></div>
        <el-button type="success" plain size="small" :loading="exportingOne" @click="exportCurrentForm">
          导出该表单
        </el-button>
      </div>
      <div v-loading="recLoading" class="rd-list">
        <div v-for="r in recList" :key="r.id" class="rd-item">
          <div class="rd-line1">
            <b>{{ r.employeeName }}</b>
            <span class="text-light">{{ r.employeeNo || '-' }} · {{ r.mobile || '-' }}</span>
            <span class="chip" :class="rowChip(r).cls">{{ rowChip(r).text }}</span>
          </div>
          <div class="rd-line2">{{ r.deptNames || '-' }} · {{ r.storeName || '未选门店' }}</div>
          <div v-if="recCells(r).length" class="rd-fields">
            <span v-for="c in recCells(r)" :key="c.label" class="rf"><i>{{ c.label }}</i>{{ c.text }}</span>
          </div>
          <div class="rd-line3">
            {{ formatTime(r.createdAt) }}
            <template v-if="r.verifyCode"> · 核销码 {{ r.verifyCode }}</template>
          </div>
        </div>
        <div v-if="!recLoading && !recList.length" class="empty-box">该表单还没有提交记录</div>
      </div>
      <div v-if="recList.length" class="rd-more">
        <el-button v-if="recPage * REC_PAGE_SIZE < recTotal" link :loading="recLoading" @click="loadMoreRecords">
          加载更多
        </el-button>
        <span v-else class="text-light">没有更多了</span>
      </div>
    </el-drawer>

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
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Download, Shop, Clock } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import NavBar from '@/components/NavBar.vue'
import { formApi } from '@/api'
import { useAppStore } from '@/stores/app'
import type { ExportableFormOption, FormField, Submission } from '@/types'
import { formatTime, displayValue, VERIFY_STATUS_MAP, isCanceled, SUBMISSION_STATUS_MAP } from '@/utils/form'

const router = useRouter()
const app = useAppStore()

/* ---------- 表单提交记录（有该表单导出权限才可见） ---------- */
const formOptions = ref<ExportableFormOption[]>([])
const recFormId = ref<number>(0)
const recDrawer = ref(false)
const recList = ref<Submission[]>([])
const recTotal = ref(0)
const recPage = ref(1)
const recLoading = ref(false)
const exportingAll = ref(false)
const exportingOne = ref(false)
const REC_PAGE_SIZE = 20

const recFormTitle = computed(() => {
  const f = formOptions.value.find((x) => x.id === recFormId.value)
  return f ? f.title : '表单提交记录'
})

async function loadFormOptions() {
  if (!app.switches.export) return
  try {
    const res: any = await formApi.exportableForms()
    formOptions.value = res.list || []
    if (formOptions.value.length) recFormId.value = formOptions.value[0].id
  } catch {
    formOptions.value = []
  }
}

function openFormRecords() {
  if (!recFormId.value) return
  recDrawer.value = true
  loadRecords(true)
}

async function loadRecords(reset = true) {
  if (!recFormId.value) return
  if (reset) {
    recPage.value = 1
    recList.value = []
  }
  recLoading.value = true
  try {
    const res: any = await formApi.formRecords({
      formId: recFormId.value,
      page: recPage.value,
      pageSize: REC_PAGE_SIZE
    })
    recList.value = reset ? res.list || [] : [...recList.value, ...(res.list || [])]
    recTotal.value = res.total || 0
  } finally {
    recLoading.value = false
  }
}

function loadMoreRecords() {
  recPage.value++
  loadRecords(false)
}

/** 抽屉里的「填了什么」摘要：复用表单字段定义（最多 3 项） */
function recCells(r: Submission) {
  const data = r.data || {}
  const fields = (fieldMap.value[r.formId] || []).filter((f) => f.type !== 'store')
  const shown = fields.filter((f) => f.showInList)
  const picked = (shown.length ? shown : fields).slice(0, 3)
  return picked.map((f) => ({ label: f.label, text: cellText(f, data[f.key]) }))
}

async function exportAllForms() {
  exportingAll.value = true
  try {
    await formApi.exportFormRecords({})
    ElMessage.success('导出成功')
  } catch {
    /* 已提示 */
  } finally {
    exportingAll.value = false
  }
}

async function exportCurrentForm() {
  if (!recFormId.value) return
  exportingOne.value = true
  try {
    await formApi.exportFormRecords({ formId: recFormId.value })
    ElMessage.success('导出成功')
  } catch {
    /* 已提示 */
  } finally {
    exportingOne.value = false
  }
}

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
  loadFormOptions()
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

/* ---------- 表单提交记录 ---------- */
.form-records {
  /* 与 .page-pad 的 14px 左右内边距对齐，避免贴屏幕边缘 */
  margin: 12px 14px 0;
  padding: 12px 14px;
}

.fr-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
}

.fr-title {
  font-size: 13px;
  font-weight: 600;
}

.fr-count {
  font-size: 11px;
  color: var(--text-light);
}

.fr-ops {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 10px;
}

.fr-select {
  flex: 1;
  min-width: 0;
}

.fr-tip {
  margin-top: 8px;
  font-size: 11px;
  color: var(--text-light);
}

.rec-drawer :deep(.el-drawer__body) {
  padding: 0 14px calc(14px + var(--safe-bottom));
  display: flex;
  flex-direction: column;
}

.rd-ops {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 0;
  position: sticky;
  top: 0;
  background: #fff;
  z-index: 2;
}

.rd-ops .spacer {
  flex: 1;
}

.rd-list {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow-y: auto;
  padding-bottom: 8px;
}

.rd-item {
  border: 1px solid var(--border-color);
  border-radius: 10px;
  padding: 10px 12px;
}

.rd-line1 {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  flex-wrap: wrap;
}

.rd-line1 b {
  font-weight: 600;
}

.rd-line2 {
  margin-top: 3px;
  font-size: 11.5px;
  color: var(--text-sub);
}

.rd-fields {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  margin-top: 5px;
  font-size: 12px;
  color: #4b5563;
}

.rd-fields .rf {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rd-fields .rf i {
  font-style: normal;
  color: var(--text-light);
  margin-right: 4px;
}

.rd-line3 {
  margin-top: 5px;
  font-size: 11px;
  color: var(--text-light);
}

.rd-more {
  text-align: center;
  padding: 8px 0 2px;
  font-size: 12px;
}
</style>
