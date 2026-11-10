<template>
  <el-card shadow="never">
    <div class="toolbar">
      <el-select v-model="query.storeId" placeholder="全部门店" clearable filterable style="width: 156px" @change="load(1)">
        <el-option v-for="s in stores" :key="s.id" :label="s.name" :value="s.id" />
      </el-select>
      <el-date-picker
        v-model="range"
        type="daterange"
        value-format="YYYY-MM-DD"
        start-placeholder="开始日期"
        end-placeholder="结束日期"
        style="width: 224px"
        @change="load(1)"
      />
      <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 116px" @change="load(1)">
        <el-option label="可预约" :value="1" />
        <el-option label="已停用" :value="0" />
      </el-select>
      <el-button type="primary" plain @click="load(1)">查询</el-button>
      <div class="spacer" />
      <el-button @click="downloadTemplate">下载模板</el-button>
      <el-button @click="openImport">导入表格</el-button>
      <el-button @click="exportShifts">导出</el-button>
      <el-button type="primary" @click="openCreate">新增排班</el-button>
      <el-button plain @click="openBulk">批量生成</el-button>
    </div>

    <el-table v-col-resize="'admin-booking-shifts'" v-loading="loading" :data="list" stripe>
      <el-table-column prop="storeName" label="门店" min-width="150" show-overflow-tooltip />
      <el-table-column prop="shiftDate" label="日期" width="118" />
      <el-table-column label="时段" width="128">
        <template #default="{ row }">{{ row.startTime }} - {{ row.endTime }}</template>
      </el-table-column>
      <el-table-column label="名额" width="136">
        <template #default="{ row }">
          <span v-if="!row.capacity" class="muted">不限</span>
          <span v-else>{{ row.booked }} / {{ row.capacity }}</span>
        </template>
      </el-table-column>
      <el-table-column label="剩余" width="86">
        <template #default="{ row }">
          <span v-if="!row.capacity" class="muted">—</span>
          <span v-else :class="row.capacity - row.booked <= 0 ? 'full' : ''">{{ Math.max(row.capacity - row.booked, 0) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="92">
        <template #default="{ row }">
          <el-switch
            :model-value="Number(row.status) === 1"
            size="small"
            @change="(v: any) => toggle(row, v)"
          />
        </template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" min-width="140" show-overflow-tooltip />
      <el-table-column label="操作" width="130" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button link type="danger" @click="remove(row)">删除</el-button>
        </template>
      </el-table-column>
      <template #empty><div class="empty-box">暂无排班，先「新增排班」「批量生成」或「导入表格」</div></template>
    </el-table>

    <div class="pager">
      <el-pagination
        v-model:current-page="query.page"
        v-model:page-size="query.pageSize"
        :total="total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next"
        @current-change="load()"
        @size-change="load(1)"
      />
    </div>

    <!-- 新增 / 编辑 -->
    <el-dialog v-model="editVisible" :title="form.id ? '编辑排班' : '新增排班'" width="min(520px, 92vw)">
      <el-form label-width="96px">
        <el-form-item label="门店" required>
          <el-select v-model="form.storeId" placeholder="请选择门店" filterable style="width: 100%">
            <el-option v-for="s in stores" :key="s.id" :label="s.name" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="日期" required>
          <el-date-picker v-model="form.shiftDate" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item label="开始时间" required>
          <el-time-select v-model="form.startTime" start="06:00" step="00:30" end="23:30" placeholder="09:00" style="width: 140px" />
          <span class="tip-inline">至</span>
          <el-time-select v-model="form.endTime" start="06:00" step="00:30" end="23:59" placeholder="10:00" style="width: 140px" />
        </el-form-item>
        <el-form-item label="可预约人数">
          <el-input-number v-model="form.capacity" :min="0" :max="999" />
          <span class="tip-inline">0 表示不限人数</span>
        </el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :value="1">可预约</el-radio>
            <el-radio :value="0">停用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" maxlength="120" show-word-limit placeholder="选填，例如：仅办理换货业务" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <!-- 表格导入 -->
    <el-dialog v-model="importVisible" title="表格导入排班" width="min(640px, 94vw)">
      <div class="bulk-tip">
        列顺序：<b>门店编码</b> / 门店名称（可空） / 日期 / 开始时间 / 结束时间 / 名额 / 状态 / 备注。
        门店编码必须是「门店管理」里已有的编码；名额写 <code>0</code> 表示不限人数；
        已存在的同门店同日同时段会被跳过（不会覆盖已有的已预约数）。
      </div>
      <el-upload
        drag
        :auto-upload="false"
        :limit="1"
        accept=".xlsx"
        :on-change="onPick"
        :on-exceed="onExceed"
        :file-list="fileList"
      >
        <div class="up-text">把排班 Excel 拖到这里，或点击选择文件</div>
        <template #tip>
          <div class="tip-block">只支持 .xlsx；建议先「下载模板」按表头填写（模板里的示例行会自动跳过）。</div>
        </template>
      </el-upload>

      <div v-if="importResult" class="imp-result">
        <div class="imp-stats">
          <span>共 <b>{{ importResult.total }}</b> 行</span>
          <span class="ok">新增 <b>{{ importResult.created }}</b></span>
          <span>未变化 <b>{{ importResult.unchanged }}</b></span>
          <span :class="importResult.failed ? 'bad' : ''">失败 <b>{{ importResult.failed }}</b></span>
          <span class="muted">{{ (importResult.durationMs / 1000).toFixed(2) }}s</span>
        </div>
        <el-table v-if="importResult.errors?.length" :data="importResult.errors" size="small" max-height="220" stripe>
          <el-table-column prop="row" label="行号" width="70" />
          <el-table-column prop="storeCode" label="门店编码" width="110" />
          <el-table-column prop="date" label="日期" width="110" />
          <el-table-column prop="slot" label="时段" width="110" />
          <el-table-column prop="message" label="问题" min-width="200" show-overflow-tooltip />
        </el-table>
      </div>

      <template #footer>
        <el-button @click="importVisible = false">关闭</el-button>
        <el-button type="primary" :loading="importing" :disabled="!importFile" @click="doImport">开始导入</el-button>
      </template>
    </el-dialog>

    <!-- 批量生成 -->
    <el-dialog v-model="bulkVisible" title="批量生成排班" width="min(620px, 94vw)">
      <div class="bulk-tip">
        按「门店 + 日期区间 + 星期 + 时段」一次生成多个排班；已存在的同门店同日同时段会自动跳过。
      </div>
      <el-form label-width="96px">
        <el-form-item label="门店" required>
          <el-select v-model="bulk.storeIds" multiple filterable collapse-tags placeholder="可多选" style="width: 100%">
            <el-option v-for="s in stores" :key="s.id" :label="s.name" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="日期区间" required>
          <el-date-picker
            v-model="bulkRange"
            type="daterange"
            value-format="YYYY-MM-DD"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="星期">
          <el-checkbox-group v-model="bulk.weekdays">
            <el-checkbox v-for="w in WEEK" :key="w.value" :value="w.value">{{ w.label }}</el-checkbox>
          </el-checkbox-group>
          <div class="tip-block">不勾选表示每天都生成</div>
        </el-form-item>
        <el-form-item label="时段">
          <div class="slot-editor">
            <div v-for="(sl, i) in bulk.slots" :key="i" class="slot-row">
              <el-time-select v-model="sl.startTime" start="06:00" step="00:30" end="23:30" placeholder="09:00" style="width: 120px" />
              <span class="tip-inline">至</span>
              <el-time-select v-model="sl.endTime" start="06:00" step="00:30" end="23:59" placeholder="10:00" style="width: 120px" />
              <el-input-number v-model="sl.capacity" :min="0" :max="999" :controls="false" style="width: 90px" />
              <span class="tip-inline">人</span>
              <el-button link type="danger" :disabled="bulk.slots.length <= 1" @click="bulk.slots.splice(i, 1)">移除</el-button>
            </div>
            <el-button link type="primary" @click="bulk.slots.push({ startTime: '14:00', endTime: '15:00', capacity: 6 })">
              + 添加时段
            </el-button>
          </div>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="bulk.remark" maxlength="120" placeholder="会写到每个排班上" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="bulkVisible = false">取消</el-button>
        <el-button type="primary" :loading="bulkSaving" @click="saveBulk">开始生成</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi } from '@/api'
import type { BookingShift, BookingStore } from '@/types'

const WEEK = [
  { value: 1, label: '周一' },
  { value: 2, label: '周二' },
  { value: 3, label: '周三' },
  { value: 4, label: '周四' },
  { value: 5, label: '周五' },
  { value: 6, label: '周六' },
  { value: 7, label: '周日' }
]

const stores = ref<BookingStore[]>([])
const list = ref<BookingShift[]>([])
const total = ref(0)
const loading = ref(false)
const range = ref<[string, string] | null>(null)

const query = reactive({ storeId: undefined as number | undefined, status: undefined as number | undefined, page: 1, pageSize: 20 })

const editVisible = ref(false)
const saving = ref(false)
const form = reactive({
  id: 0,
  storeId: undefined as number | undefined,
  shiftDate: '',
  startTime: '09:00',
  endTime: '10:00',
  capacity: 6,
  status: 1,
  remark: ''
})

const bulkVisible = ref(false)
const bulkSaving = ref(false)
const bulkRange = ref<[string, string] | null>(null)
const bulk = reactive({
  storeIds: [] as number[],
  weekdays: [] as number[],
  slots: [{ startTime: '09:00', endTime: '10:00', capacity: 6 }],
  remark: ''
})

// ---- 表格导入 / 导出 ----
const importVisible = ref(false)
const importing = ref(false)
const importFile = ref<File | null>(null)
const fileList = ref<any[]>([])
const importResult = ref<any>(null)

function downloadTemplate() {
  adminApi.bookingShiftTemplate().catch(() => ElMessage.error('下载模板失败'))
}

function openImport() {
  importFile.value = null
  fileList.value = []
  importResult.value = null
  importVisible.value = true
}

function onPick(file: any) {
  importFile.value = (file?.raw as File) || null
  fileList.value = file?.raw ? [file] : []
  importResult.value = null
}

function onExceed(files: File[]) {
  const f = files[0]
  importFile.value = f || null
  fileList.value = f ? [{ name: f.name, raw: f }] : []
  importResult.value = null
}

async function doImport() {
  if (!importFile.value) return ElMessage.warning('请先选择 Excel 文件')
  importing.value = true
  try {
    const res = await adminApi.bookingShiftImport(importFile.value)
    importResult.value = res
    if (res.failed) ElMessage.warning(`导入完成：新增 ${res.created} 条，未变化 ${res.unchanged} 条，失败 ${res.failed} 条`)
    else ElMessage.success(`导入完成：新增 ${res.created} 条，未变化 ${res.unchanged} 条`)
    await load(1)
  } catch {
    // 错误提示由 http 拦截器统一弹出
  } finally {
    importing.value = false
  }
}

function exportShifts() {
  const params: Record<string, any> = {}
  if (query.storeId) params.storeId = query.storeId
  if (query.status !== undefined && query.status !== null && query.status !== ('' as any)) params.status = query.status
  if (range.value?.length === 2) {
    params.dateFrom = range.value[0]
    params.dateTo = range.value[1]
  }
  adminApi.bookingShiftExport(params).catch(() => ElMessage.error('导出失败'))
}

const todayStr = computed(() => {
  const d = new Date()
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
})

async function loadStores() {
  try {
    const res = await adminApi.bookingStores()
    stores.value = res.list || []
  } catch {
    stores.value = []
  }
}

async function load(page?: number) {
  if (typeof page === 'number') query.page = page
  loading.value = true
  try {
    const params: Record<string, any> = { page: query.page, pageSize: query.pageSize }
    if (query.storeId) params.storeId = query.storeId
    if (query.status !== undefined && query.status !== null && query.status !== ('' as any)) params.status = query.status
    if (range.value?.length === 2) {
      params.dateFrom = range.value[0]
      params.dateTo = range.value[1]
    }
    const res = await adminApi.adminBookingShifts(params)
    list.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

function openCreate() {
  form.id = 0
  form.storeId = query.storeId || stores.value[0]?.id
  form.shiftDate = todayStr.value
  form.startTime = '09:00'
  form.endTime = '10:00'
  form.capacity = 6
  form.status = 1
  form.remark = ''
  editVisible.value = true
}

function openEdit(row: BookingShift) {
  form.id = row.id
  form.storeId = row.storeId
  form.shiftDate = row.shiftDate
  form.startTime = row.startTime
  form.endTime = row.endTime
  form.capacity = row.capacity
  form.status = Number(row.status)
  form.remark = row.remark
  editVisible.value = true
}

async function save() {
  if (!form.storeId) return ElMessage.warning('请选择门店')
  if (!form.shiftDate) return ElMessage.warning('请选择日期')
  if (!form.startTime || !form.endTime) return ElMessage.warning('请选择时段')
  saving.value = true
  try {
    const payload = { ...form }
    if (form.id) await adminApi.updateBookingShift(form.id, payload)
    else await adminApi.createBookingShift(payload)
    ElMessage.success('已保存')
    editVisible.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function toggle(row: BookingShift, v: any) {
  const status = v ? 1 : 0
  try {
    await adminApi.updateBookingShift(row.id, {
      storeId: row.storeId,
      shiftDate: row.shiftDate,
      startTime: row.startTime,
      endTime: row.endTime,
      capacity: row.capacity,
      remark: row.remark,
      status
    })
    row.status = status
    ElMessage.success(status ? '已开启预约' : '已停用该时段')
  } catch {
    await load()
  }
}

async function remove(row: BookingShift) {
  try {
    await ElMessageBox.confirm(`确认删除「${row.storeName} ${row.shiftDate} ${row.startTime}-${row.endTime}」的排班？`, '删除排班', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  await adminApi.deleteBookingShift(row.id)
  ElMessage.success('已删除')
  await load()
}

function openBulk() {
  bulk.storeIds = query.storeId ? [query.storeId] : []
  bulk.weekdays = []
  bulk.slots = [{ startTime: '09:00', endTime: '10:00', capacity: 6 }]
  bulk.remark = ''
  const start = todayStr.value
  const end = new Date(Date.now() + 6 * 86400000)
  const p = (n: number) => String(n).padStart(2, '0')
  bulkRange.value = [start, `${end.getFullYear()}-${p(end.getMonth() + 1)}-${p(end.getDate())}`]
  bulkVisible.value = true
}

async function saveBulk() {
  if (!bulk.storeIds.length) return ElMessage.warning('请至少选择一个门店')
  if (!bulkRange.value || bulkRange.value.length !== 2) return ElMessage.warning('请选择日期区间')
  bulkSaving.value = true
  try {
    const res = await adminApi.bulkBookingShifts({
      storeIds: bulk.storeIds,
      dateFrom: bulkRange.value[0],
      dateTo: bulkRange.value[1],
      weekdays: bulk.weekdays,
      slots: bulk.slots,
      remark: bulk.remark
    })
    ElMessage.success(`已生成 ${res.created || 0} 个时段`)
    bulkVisible.value = false
    await load(1)
  } finally {
    bulkSaving.value = false
  }
}

onMounted(async () => {
  await loadStores()
  await load(1)
})
</script>

<style scoped>
.spacer { flex: 1 1 auto; }
.muted { color: #94a3b8; }
.full { color: #dc2626; font-weight: 600; }
.tip-inline { color: #94a3b8; font-size: 12px; margin: 0 6px; }
.tip-block { width: 100%; color: #94a3b8; font-size: 12px; margin-top: 4px; }
.bulk-tip {
  margin-bottom: 12px; padding: 10px 12px; border-radius: 8px;
  background: #f5f9ff; color: #475569; font-size: 12.5px; line-height: 1.6;
}
.slot-editor { display: flex; flex-direction: column; gap: 8px; width: 100%; }
.slot-row { display: flex; align-items: center; gap: 2px; }
.empty-box { color: #94a3b8; padding: 18px 0; }
.up-text { color: #475569; font-size: 13px; line-height: 1.8; }
.imp-result { margin-top: 14px; }
.imp-stats {
  display: flex; flex-wrap: wrap; gap: 14px; align-items: baseline;
  padding: 10px 12px; border-radius: 8px; background: #f8fafc;
  color: #475569; font-size: 12.5px; margin-bottom: 10px;
}
.imp-stats b { color: #1f2937; font-size: 14px; }
.imp-stats .ok b { color: #16a34a; }
.imp-stats .bad b { color: #dc2626; }
.imp-stats .muted { color: #94a3b8; margin-left: auto; }
</style>
