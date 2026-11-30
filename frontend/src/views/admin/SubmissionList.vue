<template>
  <el-card shadow="never">
    <div class="toolbar">
      <el-select v-model="query.formId" placeholder="全部表单" clearable filterable style="width: 200px" @change="load(1)">
        <el-option v-for="f in forms" :key="f.id" :label="f.title" :value="f.id" />
      </el-select>
      <el-tree-select
        v-model="query.deptId"
        :data="deptTree"
        placeholder="全部部门"
        clearable
        check-strictly
        :props="{ label: 'name', children: 'children' }"
        node-key="id"
        style="width: 190px"
        @change="load(1)"
      />
      <el-select v-model="query.verifyStatus" placeholder="全部核销状态" clearable style="width: 140px" @change="load(1)">
        <el-option label="待核销" value="pending" />
        <el-option label="已核销" value="passed" />
        <el-option label="已驳回" value="rejected" />
        <el-option label="无需核销" value="none" />
      </el-select>
      <el-select v-model="query.status" placeholder="全部记录状态" clearable style="width: 140px" @change="load(1)">
        <el-option label="已提交" value="submitted" />
        <el-option label="已核销" value="verified" />
        <el-option label="已驳回" value="rejected" />
        <el-option label="已作废" value="canceled" />
      </el-select>
      <el-date-picker
        v-model="dateRange"
        type="daterange"
        range-separator="至"
        start-placeholder="开始日期"
        end-placeholder="结束日期"
        value-format="YYYY-MM-DD"
        style="width: 240px"
        @change="onDateChange"
      />
      <el-input v-model="query.keyword" placeholder="姓名 / 门店 / 核销码" clearable style="width: 190px" @keyup.enter="load(1)" @clear="load(1)">
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>
      <el-button type="primary" plain @click="load(1)">查询</el-button>
      <el-button text @click="reset">重置</el-button>
      <div class="spacer"></div>
      <el-button type="success" plain :icon="Download" :loading="exporting" @click="exportData">导出 Excel</el-button>
    </div>

    <el-table
      v-col-resize="'submission-list'"
      v-loading="loading"
      :data="list"
      stripe
      :row-class-name="rowClass"
    >
      <el-table-column label="表单 / 门店" min-width="170">
        <template #default="{ row }">
          <div class="c-main">{{ row.formTitle }}</div>
          <div class="c-sub">{{ row.storeName || '未选门店' }}</div>
        </template>
      </el-table-column>
      <el-table-column label="提交人" min-width="190">
        <template #default="{ row }">
          <div class="c-main">{{ row.employeeName }} <span class="c-sub">{{ row.mobile }}</span></div>
          <div class="c-sub">{{ row.deptNames || '-' }}</div>
          <div class="c-sub c-time">
            {{ formatTime(row.createdAt) }} · {{ row.source === 'wecom' ? '企微' : '网页' }}
          </div>
        </template>
      </el-table-column>
      <el-table-column label="填写内容" min-width="240">
        <template #default="{ row }">
          <div v-if="cellsOf(row).length" class="cells">
            <div
              v-for="c in cellsOf(row)"
              :key="c.label"
              class="cell-line"
              :title="c.label + '：' + c.text"
            >
              <span class="cell-k">{{ c.label }}</span>
              <span class="cell-v">{{ c.text }}</span>
            </div>
            <span v-if="moreCount(row) > 0" class="cell-more">还有 {{ moreCount(row) }} 项，点「详情」查看</span>
          </div>
          <span v-else class="text-light">—</span>
        </template>
      </el-table-column>
      <el-table-column label="核销状态" width="96" align="center">
        <template #default="{ row }">
          <span v-if="row.status === 'canceled'" class="text-light">—</span>
          <el-tag v-else size="small" :type="verifyType(row.verifyStatus)" effect="light">
            {{ verifyText(row.verifyStatus) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="核销码" width="130">
        <template #default="{ row }">
          <span class="code">{{ row.verifyCode || '-' }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="104" align="center">
        <template #default="{ row }">
          <el-tooltip
            v-if="row.status === 'canceled'"
            :content="cancelTip(row)"
            placement="top"
          >
            <span class="chip chip-canceled">{{ SUBMISSION_STATUS_MAP.canceled.text }}</span>
          </el-tooltip>
          <span v-else class="chip" :class="statusChip(row.status).cls">{{ statusChip(row.status).text }}</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="210" align="right" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openDetail(row)">详情</el-button>
          <el-button
            v-if="row.formType === 'verify' && row.verifyStatus !== 'passed' && row.status !== 'canceled'"
            link
            type="success"
            @click="verify(row)"
          >
            核销
          </el-button>
          <el-button
            v-if="row.formType === 'verify' && row.verifyStatus === 'pending' && row.status !== 'canceled'"
            link
            type="warning"
            @click="reject(row)"
          >
            驳回
          </el-button>
          <el-button v-if="row.status !== 'canceled'" link @click="cancel(row)">作废</el-button>
          <el-button link type="danger" @click="remove(row)">删除</el-button>
        </template>
      </el-table-column>
      <template #empty>
        <div class="empty-box">暂无提交记录</div>
      </template>
    </el-table>

    <div class="pager">
      <el-pagination
        v-model:current-page="query.page"
        v-model:page-size="query.pageSize"
        :total="total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next, jumper"
        @current-change="load()"
        @size-change="load(1)"
      />
    </div>

    <el-drawer v-model="drawer" title="提交详情" size="480px">
      <template v-if="current">
        <div class="d-head">
          <div class="d-title">{{ current.formTitle }}</div>
          <el-tag size="small" :type="verifyType(current.verifyStatus)">{{ verifyText(current.verifyStatus) }}</el-tag>
        </div>
        <div v-if="current.status === 'canceled'" class="cancel-banner">
          <span>
            <span class="b-title">该记录已作废</span>
            作废人 {{ current.cancelByName || '-' }} · {{ formatTime(current.cancelAt) }}
            <template v-if="current.cancelReason"> · 原因：{{ current.cancelReason }}</template>
          </span>
        </div>
        <el-descriptions :column="1" border size="small" class="mt12">
          <el-descriptions-item label="记录状态">{{ SUBMISSION_STATUS_MAP[current.status]?.text || current.status }}</el-descriptions-item>
          <el-descriptions-item label="提交人">{{ current.employeeName }}（{{ current.employeeNo || '-' }}）</el-descriptions-item>
          <el-descriptions-item label="部门层级">{{ current.deptNames || '-' }}</el-descriptions-item>
          <el-descriptions-item label="门店">{{ current.storeName || '-' }}</el-descriptions-item>
          <el-descriptions-item label="提交时间">{{ formatTime(current.createdAt) }}</el-descriptions-item>
          <el-descriptions-item label="核销码">{{ current.verifyCode || '-' }}</el-descriptions-item>
          <el-descriptions-item label="核销人">{{ current.verifyByName || '-' }}</el-descriptions-item>
          <el-descriptions-item label="核销时间">{{ formatTime(current.verifyAt) }}</el-descriptions-item>
          <el-descriptions-item label="核销备注">{{ current.verifyRemark || '-' }}</el-descriptions-item>
        </el-descriptions>

        <div class="section-title">填写内容</div>
        <el-descriptions :column="1" border size="small">
          <el-descriptions-item v-for="it in detailRows" :key="it.label" :label="it.label">
            <template v-if="it.images.length">
              <el-image
                v-for="(u, i) in it.images"
                :key="u + i"
                :src="u"
                :preview-src-list="it.images"
                :initial-index="i"
                fit="cover"
                style="width: 64px; height: 64px; border-radius: 6px; margin-right: 6px"
                preview-teleported
              />
            </template>
            <template v-else>{{ it.value }}</template>
          </el-descriptions-item>
        </el-descriptions>

        <div class="drawer-actions">
          <el-button
            v-if="current.formType === 'verify' && current.verifyStatus !== 'passed' && current.status !== 'canceled'"
            type="success"
            @click="verify(current)"
          >
            核销通过
          </el-button>
          <el-button
            v-if="current.verifyStatus === 'pending' && current.status !== 'canceled'"
            type="warning"
            plain
            @click="reject(current)"
          >
            驳回
          </el-button>
        </div>
      </template>
    </el-drawer>
  </el-card>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Download, Search } from '@element-plus/icons-vue'
import { adminApi } from '@/api'
import type { FormField, Submission } from '@/types'
import { formatTime, displayValue, VERIFY_STATUS_MAP, SUBMISSION_STATUS_MAP } from '@/utils/form'

const route = useRoute()

const list = ref<Submission[]>([])
const total = ref(0)
const loading = ref(false)
const exporting = ref(false)
const forms = ref<any[]>([])
const deptTree = ref<any[]>([])
const dateRange = ref<string[]>([])
const drawer = ref(false)
const current = ref<Submission | null>(null)
const currentFields = ref<FormField[]>([])

const query = reactive<any>({
  page: 1,
  pageSize: 10,
  formId: undefined,
  deptId: undefined,
  verifyStatus: '',
  status: '',
  keyword: '',
  startDate: '',
  endDate: ''
})

const detailRows = computed(() => {
  const data = current.value?.data || {}
  if (currentFields.value.length) {
    return currentFields.value.map((f) => {
      const raw = data[f.key]
      return {
        label: f.label,
        value: displayValue(f, raw),
        images: f.type === 'image' && Array.isArray(raw) ? (raw as string[]) : []
      }
    })
  }
  return Object.keys(data).map((k) => ({ label: k, value: displayValue(undefined, data[k]), images: [] }))
})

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

// formId -> 字段定义，供列表直接展示「填了什么」
const fieldMap = computed<Record<number, FormField[]>>(() => {
  const m: Record<number, FormField[]> = {}
  for (const f of forms.value) {
    const fields = parseFieldList(f.fields)
    if (fields.length) m[f.id] = fields
  }
  return m
})

const LIST_MAX = 3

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

function pickedFields(formId: number): FormField[] {
  // 门店在「表单 / 门店」列已展示，这里跳过 store 字段避免重复
  const fields = (fieldMap.value[formId] || []).filter((f) => f.type !== 'store')
  if (!fields.length) return []
  const shown = fields.filter((f) => f.showInList)
  return shown.length ? shown : fields
}

function cellsOf(row: Submission) {
  const data = row.data || {}
  const fields = pickedFields(row.formId)
  if (fields.length) {
    return fields.slice(0, LIST_MAX).map((f) => ({ label: f.label, text: cellText(f, data[f.key]) }))
  }
  // 表单已被删除、拿不到字段定义时，退回用原始 key 展示
  return Object.keys(data)
    .slice(0, LIST_MAX)
    .map((k) => ({ label: k, text: cellText(undefined, data[k]) }))
}

function moreCount(row: Submission) {
  const data = row.data || {}
  const fields = pickedFields(row.formId)
  const total = fields.length ? fields.length : Object.keys(data).length
  return Math.max(0, total - LIST_MAX)
}

function verifyText(s: string) {
  return VERIFY_STATUS_MAP[s]?.text || '-'
}

function verifyType(s: string) {
  if (s === 'passed') return 'success'
  if (s === 'pending') return 'warning'
  if (s === 'rejected') return 'danger'
  return 'info'
}

/** 记录状态标签 */
function statusChip(s: string) {
  return SUBMISSION_STATUS_MAP[s] || { text: s || '-', cls: 'chip-closed' }
}

/** 作废详情提示 */
function cancelTip(row: Submission) {
  const parts = ['已作废']
  if (row.cancelByName) parts.push('人：' + row.cancelByName)
  if (row.cancelAt) parts.push('时间：' + formatTime(row.cancelAt))
  if (row.cancelReason) parts.push('原因：' + row.cancelReason)
  return parts.join(' / ')
}

/** 作废行整行弱化 */
function rowClass({ row }: { row: Submission }) {
  return row.status === 'canceled' ? 'row-canceled' : ''
}

function onDateChange(v: any) {
  query.startDate = v?.[0] || ''
  query.endDate = v?.[1] || ''
  load(1)
}

function reset() {
  Object.assign(query, {
    page: 1,
    formId: undefined,
    deptId: undefined,
    verifyStatus: '',
    status: '',
    keyword: '',
    startDate: '',
    endDate: ''
  })
  dateRange.value = []
  load(1)
}

function buildParams() {
  return {
    page: query.page,
    pageSize: query.pageSize,
    formId: query.formId,
    deptId: query.deptId,
    verifyStatus: query.verifyStatus,
    status: query.status,
    keyword: query.keyword,
    startDate: query.startDate,
    endDate: query.endDate
  }
}

async function load(page?: number) {
  if (page) query.page = page
  loading.value = true
  try {
    const res = await adminApi.submissionList(buildParams())
    list.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

async function openDetail(row: Submission) {
  current.value = row
  drawer.value = true
  try {
    const f = await adminApi.formDetail(row.formId)
    currentFields.value = f.fields || []
  } catch {
    currentFields.value = []
  }
}

async function verify(row: Submission) {
  const { value } = await ElMessageBox.prompt('核销备注（选填）', '确认核销', {
    confirmButtonText: '确认核销',
    cancelButtonText: '取消',
    inputPlaceholder: '例如：已核对出库单'
  }).catch(() => ({ value: null } as any))
  if (value === null) return
  await adminApi.verify(row.id, value || '')
  ElMessage.success('核销成功')
  drawer.value = false
  load()
}

async function reject(row: Submission) {
  const { value } = await ElMessageBox.prompt('请填写驳回原因', '驳回记录', {
    confirmButtonText: '确认驳回',
    inputPlaceholder: '例如：信息不完整，请重新提交'
  }).catch(() => ({ value: null } as any))
  if (value === null) return
  await adminApi.reject(row.id, value || '')
  ElMessage.success('已驳回')
  drawer.value = false
  load()
}

async function cancel(row: Submission) {
  const { value } = await ElMessageBox.prompt('作废原因（选填）', '作废记录', {
    confirmButtonText: '确认作废',
    cancelButtonText: '取消'
  }).catch(() => ({ value: null } as any))
  if (value === null) return
  await adminApi.cancelSubmission(row.id, value || '')
  ElMessage.success('已作废')
  drawer.value = false
  load()
}

async function remove(row: Submission) {
  try {
    await ElMessageBox.confirm('删除后不可恢复，确定删除该记录？', '删除记录', { type: 'warning' })
  } catch {
    return
  }
  await adminApi.deleteSubmission(row.id)
  ElMessage.success('已删除')
  load()
}

async function exportData() {
  exporting.value = true
  try {
    await adminApi.exportSubmissions(buildParams())
    ElMessage.success('导出成功')
  } catch {
    /* 已提示 */
  } finally {
    exporting.value = false
  }
}

async function loadOptions() {
  const [f, t] = await Promise.all([adminApi.formList({ page: 1, pageSize: 100 }), adminApi.orgTree()])
  forms.value = f.list || []
  deptTree.value = t.list || []
}

onMounted(async () => {
  await loadOptions()
  if (route.query.formId) query.formId = Number(route.query.formId)
  load(1)
})
</script>

<style scoped>
.c-main {
  font-size: 13px;
  font-weight: 500;
}

/* 作废行：整行弱化 + 主文案删除线 */
:deep(.row-canceled) .c-main {
  text-decoration: line-through;
  color: #9ca3af;
}

:deep(.row-canceled) .c-sub,
:deep(.row-canceled) :deep(.el-table__cell) .el-button.is-link {
  margin-left: 8px;
  padding: 0;
  font-size: 12.5px;
}

:deep(.el-table__cell) .el-button.is-link:first-child {
  margin-left: 0;
}

.code {
  color: #c0c4cc;
}

:deep(.row-canceled) td {
  background: #fafafa !important;
}

.c-sub {
  font-size: 11px;
  color: var(--text-light);
  font-weight: 400;
  margin-top: 2px;
}

.c-time {
  white-space: nowrap;
  font-size: 10.5px;
}

:deep(.el-table__cell) .el-button.is-link {
  margin-left: 8px;
  padding: 0;
  font-size: 12.5px;
}

:deep(.el-table__cell) .el-button.is-link:first-child {
  margin-left: 0;
}

.code {
  font-size: 12px;
  letter-spacing: 0.4px;
  color: var(--text-sub);
}

.cells {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.cell-line {
  display: flex;
  gap: 6px;
  font-size: 12px;
  line-height: 1.5;
  min-width: 0;
}

.cell-k {
  flex: 0 0 auto;
  color: var(--text-light);
}

.cell-k::after {
  content: '：';
}

.cell-v {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: #374151;
}

.cell-more {
  font-size: 11px;
  color: #b0b7c3;
}

.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}

.d-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.d-title {
  font-weight: 600;
  font-size: 15px;
}

.drawer-actions {
  display: flex;
  gap: 10px;
  margin-top: 18px;
}
</style>
