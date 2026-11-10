<template>
  <el-card shadow="never">
    <div class="stat-row">
      <div class="s-item">
        <em>今日预约</em>
        <b>{{ stats.today }}</b>
      </div>
      <div class="s-item warn">
        <em>待确认</em>
        <b>{{ stats.pending }}</b>
      </div>
      <div class="s-item ok">
        <em>近 7 天</em>
        <b>{{ stats.week }}</b>
      </div>
      <div class="s-item">
        <em>已取消</em>
        <b>{{ stats.canceled }}</b>
      </div>
      <div class="s-item">
        <em>累计预约</em>
        <b>{{ stats.total }}</b>
      </div>
    </div>

    <div class="toolbar">
      <el-input
        v-model="query.keyword"
        placeholder="预约号 / 姓名 / 工号 / 手机号"
        clearable
        style="width: 230px"
        @keyup.enter="load(1)"
        @clear="load(1)"
      >
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>
      <el-select v-model="query.storeId" placeholder="全部门店" clearable filterable style="width: 180px" @change="load(1)">
        <el-option v-for="s in stores" :key="s.id" :label="s.name" :value="s.id" />
      </el-select>
      <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 130px" @change="load(1)">
        <el-option v-for="s in STATUS" :key="s.value" :label="s.label" :value="s.value" />
      </el-select>
      <el-select v-model="query.source" placeholder="全部来源" clearable style="width: 132px" @change="load(1)">
        <el-option label="员工预约" value="employee" />
        <el-option label="外部预约" value="guest" />
      </el-select>
      <el-date-picker
        v-model="range"
        type="daterange"
        value-format="YYYY-MM-DD"
        start-placeholder="开始日期"
        end-placeholder="结束日期"
        style="width: 250px"
        @change="load(1)"
      />
      <el-button type="primary" plain @click="load(1)">查询</el-button>
      <el-button plain @click="copyGuestLink">外部预约链接</el-button>
    </div>

    <el-table v-col-resize="'admin-booking-orders'" v-loading="loading" :data="list" stripe>
      <el-table-column prop="code" label="预约号" width="140" />
      <el-table-column label="来源" width="92">
        <template #default="{ row }">
          <span class="src" :class="row.source === 'guest' ? 'src-guest' : 'src-emp'">
            {{ row.source === 'guest' ? '外部' : '员工' }}
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="storeName" label="门店" min-width="140" show-overflow-tooltip />
      <el-table-column label="预约时段" width="200">
        <template #default="{ row }">{{ row.shiftDate }} {{ row.startTime }}-{{ row.endTime }}</template>
      </el-table-column>
      <el-table-column label="预约人" width="150">
        <template #default="{ row }">
          <div class="who">{{ row.employeeName }}</div>
          <div class="who-sub">{{ row.employeeNo || '—' }}</div>
        </template>
      </el-table-column>
      <el-table-column prop="mobile" label="手机号" width="126" />
      <el-table-column label="状态" width="96">
        <template #default="{ row }">
          <span class="chip" :class="'chip-' + row.status">{{ statusText(row.status) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="提交时间" width="160">
        <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
      </el-table-column>
      <el-table-column label="操作人 / 备注" min-width="180" show-overflow-tooltip>
        <template #default="{ row }">
          <span v-if="row.status === 'canceled'" class="muted">取消：{{ row.cancelReason }}</span>
          <span v-else>{{ row.operatorName || '—' }}<span v-if="row.remark" class="muted"> · {{ row.remark }}</span></span>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="190" fixed="right">
        <template #default="{ row }">
          <el-button v-if="row.status === 'booked'" link type="primary" @click="confirm(row)">确认</el-button>
          <el-button v-if="row.status === 'booked' || row.status === 'confirmed'" link type="success" @click="done(row)">到店完成</el-button>
          <el-button v-if="row.status === 'booked' || row.status === 'confirmed'" link type="danger" @click="cancel(row)">取消</el-button>
          <span v-if="row.status === 'done' || row.status === 'canceled'" class="muted">—</span>
        </template>
      </el-table-column>
      <template #empty><div class="empty-box">暂无预约记录</div></template>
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
  </el-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import { adminApi } from '@/api'
import { formatTime } from '@/utils/form'
import type { BookingOrder, BookingStats, BookingStore } from '@/types'

const STATUS = [
  { value: 'booked', label: '待使用' },
  { value: 'confirmed', label: '已确认' },
  { value: 'done', label: '已完成' },
  { value: 'canceled', label: '已取消' }
]
const statusText = (s: string) => STATUS.find((x) => x.value === s)?.label || s

const stores = ref<BookingStore[]>([])
const list = ref<BookingOrder[]>([])
const total = ref(0)
const loading = ref(false)
const range = ref<[string, string] | null>(null)
const stats = ref<BookingStats>({ today: 0, pending: 0, week: 0, canceled: 0, total: 0 })

const query = reactive({
  keyword: '',
  storeId: undefined as number | undefined,
  status: undefined as string | undefined,
  source: undefined as string | undefined,
  page: 1,
  pageSize: 20
})

async function loadStores() {
  try {
    const res = await adminApi.bookingStores()
    stores.value = res.list || []
  } catch {
    stores.value = []
  }
}

async function loadStats() {
  try {
    stats.value = await adminApi.bookingStats()
  } catch {
    /* ignore */
  }
}

async function load(page?: number) {
  if (typeof page === 'number') query.page = page
  loading.value = true
  try {
    const params: Record<string, any> = { page: query.page, pageSize: query.pageSize, keyword: query.keyword }
    if (query.storeId) params.storeId = query.storeId
    if (query.status) params.status = query.status
    if (query.source) params.source = query.source
    if (range.value?.length === 2) {
      params.dateFrom = range.value[0]
      params.dateTo = range.value[1]
    }
    const res = await adminApi.adminBookingOrders(params)
    list.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

async function confirm(row: BookingOrder) {  await adminApi.confirmBookingOrder(row.id)
  ElMessage.success('已确认该预约')
  await Promise.all([load(), loadStats()])
}

async function done(row: BookingOrder) {
  await adminApi.doneBookingOrder(row.id)
  ElMessage.success('已标记到店完成')
  await Promise.all([load(), loadStats()])
}

async function cancel(row: BookingOrder) {
  try {
    const { value } = await ElMessageBox.prompt('请填写取消原因（会同步给预约人）', '取消预约', {
      confirmButtonText: '确认取消',
      cancelButtonText: '返回',
      inputPlaceholder: '例如：门店临时停业',
      inputValidator: (v: string) => (v && v.trim().length > 0 ? true : '请填写原因')
    })
    await adminApi.cancelBookingOrder(row.id, value)
    ElMessage.success('已取消该预约')
    await Promise.all([load(), loadStats()])
  } catch {
    /* ignore */
  }
}

/** 复制外部预约（免登录）入口地址，可发给客户或贴到公众号 */
async function copyGuestLink() {
  const url = `${window.location.origin}/#/booking/guest`
  try {
    await navigator.clipboard.writeText(url)
    ElMessage.success(`外部预约链接已复制：${url}`)
  } catch {
    ElMessage.info(`外部预约链接：${url}`)
  }
}

onMounted(async () => {  await loadStores()
  await Promise.all([load(1), loadStats()])
})
</script>

<style scoped>
.stat-row { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 10px; margin-bottom: 14px; }
.s-item {
  border-radius: 10px; padding: 11px 14px; background: #f8fafc;
  border: 1px solid #eef2f7; display: flex; align-items: baseline; justify-content: space-between;
}
.s-item em { font-style: normal; font-size: 12.5px; color: #64748b; }
.s-item b { font-size: 20px; color: #0f172a; }
.s-item.warn b { color: #d97706; }
.s-item.ok b { color: #16a34a; }
.who { font-size: 13px; color: #0f172a; }
.who-sub { font-size: 11.5px; color: #94a3b8; }
.muted { color: #94a3b8; font-size: 12px; }
.chip { font-size: 11.5px; padding: 2px 8px; border-radius: 999px; white-space: nowrap; }
.src { font-size: 11.5px; padding: 2px 8px; border-radius: 6px; white-space: nowrap; }
.src-emp { background: #eff6ff; color: #2563eb; }
.src-guest { background: #fff7ed; color: #c2410c; }
.chip-booked { background: #eff6ff; color: #2563eb; }
.chip-confirmed { background: #ecfdf5; color: #16a34a; }
.chip-done { background: #f1f5f9; color: #64748b; }
.chip-canceled { background: #f4f4f5; color: #9ca3af; border: 1px dashed #d4d4d8; }
.empty-box { color: #94a3b8; padding: 18px 0; }
@media (max-width: 900px) {
  .stat-row { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
