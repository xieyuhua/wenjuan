<template>
  <div class="booking-page">
    <section class="hero">
      <div class="h-left">
        <h2>门店预约</h2>
        <p>选择门店与时段，到店免排队；预约后请按时到店</p>
      </div>
      <div class="h-right">
        <div class="h-num">{{ pendingCount }}</div>
        <div class="h-label">待使用预约</div>
      </div>
    </section>

    <section class="card">
      <div class="pick-row">
        <span class="p-label">门店</span>
        <el-select v-model="storeId" placeholder="请选择门店" filterable class="store-select" @change="onStoreChange">
          <el-option v-for="s in stores" :key="s.id" :label="s.name" :value="s.id">
            <span>{{ s.name }}</span>
            <span class="opt-code">{{ s.code }}{{ s.city ? ' · ' + s.city : '' }}</span>
          </el-option>
        </el-select>
      </div>
      <div class="dates">
        <button
          v-for="d in days"
          :key="d.value"
          class="date-chip"
          :class="{ active: d.value === date }"
          @click="pickDate(d.value)"
        >
          <em>{{ d.week }}</em>
          <b>{{ d.day }}</b>
        </button>
      </div>
    </section>

    <section class="card slots-card">
      <div class="sec-head">
        <span class="sec-title">可预约时段</span>
        <span class="sec-sub">{{ dateText }}</span>
      </div>
      <div v-loading="shiftLoading" class="slot-list">
        <el-empty v-if="!shiftLoading && !shifts.length" description="当天暂无可预约时段，换一天看看" :image-size="72" />
        <div v-for="sh in shifts" :key="sh.id" class="slot">
          <div class="s-left">
            <div class="s-time">{{ sh.startTime }} - {{ sh.endTime }}</div>
            <div class="s-meta">
              <span>{{ sh.storeName }}</span>
              <span v-if="sh.remark" class="dot">·</span>
              <span v-if="sh.remark">{{ sh.remark }}</span>
            </div>
          </div>
          <div class="s-right">
            <span class="s-cap">{{ capacityText(sh) }}</span>
            <el-button type="primary" size="small" round @click="openBook(sh)">预约</el-button>
          </div>
        </div>
      </div>
    </section>

    <section class="card">
      <div class="sec-head">
        <span class="sec-title">我的预约</span>
        <span class="sec-sub">共 {{ mine.length }} 条</span>
      </div>
      <el-empty v-if="!mine.length" description="还没有预约记录" :image-size="72" />
      <div v-for="o in mine" :key="o.id" class="order" :class="{ 'is-canceled': o.status === 'canceled' }">
        <div class="o-head">
          <span class="o-store">{{ o.storeName }}</span>
          <span class="chip" :class="'chip-' + o.status">{{ statusText(o.status) }}</span>
        </div>
        <div class="o-line">
          <span class="o-time">{{ o.shiftDate }} {{ o.startTime }}-{{ o.endTime }}</span>
          <span class="o-code">{{ o.code }}</span>
        </div>
        <div v-if="o.remark" class="o-remark">备注：{{ o.remark }}</div>
        <div v-if="o.status === 'canceled'" class="o-cancel">已取消 · {{ o.cancelReason }}</div>
        <div class="o-actions">
          <el-button
            v-if="o.status === 'booked' || o.status === 'confirmed'"
            size="small"
            text
            type="danger"
            @click="cancelMine(o)"
          >取消预约</el-button>
        </div>
      </div>
    </section>

    <el-dialog v-model="bookVisible" title="确认预约" width="min(420px, 92vw)" append-to-body>
      <div v-if="current" class="book-box">
        <div class="b-row"><span>门店</span><b>{{ current.storeName }}</b></div>
        <div class="b-row"><span>时段</span><b>{{ current.shiftDate }} {{ current.startTime }}-{{ current.endTime }}</b></div>
        <div class="b-row"><span>名额</span><b>{{ capacityText(current) }}</b></div>
        <el-input v-model="remark" type="textarea" :rows="3" maxlength="120" show-word-limit placeholder="备注（选填），例如：到店办理的业务" />
      </div>
      <template #footer>
        <el-button @click="bookVisible = false">取消</el-button>
        <el-button type="primary" :loading="booking" @click="submitBook">确认预约</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi } from '@/api'
import type { BookingOrder, BookingShift, BookingStore } from '@/types'

const stores = ref<BookingStore[]>([])
const storeId = ref<number | undefined>()
const shifts = ref<BookingShift[]>([])
const mine = ref<BookingOrder[]>([])
const date = ref('')
const shiftLoading = ref(false)

const bookVisible = ref(false)
const booking = ref(false)
const current = ref<BookingShift | null>(null)
const remark = ref('')

const STATUS_TEXT: Record<string, string> = {
  booked: '待使用',
  confirmed: '已确认',
  done: '已完成',
  canceled: '已取消'
}
const statusText = (s: string) => STATUS_TEXT[s] || s

const pendingCount = computed(() => mine.value.filter((o) => o.status === 'booked' || o.status === 'confirmed').length)
const dateText = computed(() => date.value.replace(/-/g, '/'))

function dayStr(d: Date) {
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

const days = computed(() => {
  const out: { value: string; week: string; day: string }[] = []
  const now = new Date()
  for (let i = 0; i < 14; i++) {
    const d = new Date(now.getFullYear(), now.getMonth(), now.getDate() + i)
    const week = i === 0 ? '今天' : i === 1 ? '明天' : ['周日', '周一', '周二', '周三', '周四', '周五', '周六'][d.getDay()]
    out.push({ value: dayStr(d), week, day: `${d.getMonth() + 1}/${d.getDate()}` })
  }
  return out
})

function capacityText(sh: BookingShift) {
  if (!sh.capacity) return '不限名额'
  const left = Math.max(sh.capacity - sh.booked, 0)
  return `剩余 ${left} / ${sh.capacity}`
}

async function loadStores() {
  try {
    const res = await adminApi.bookingStores()
    stores.value = res.list || []
    if (!storeId.value && stores.value.length) {
      storeId.value = stores.value[0].id
    }
  } catch {
    stores.value = []
  }
}

async function loadShifts() {
  if (!storeId.value) return
  shiftLoading.value = true
  try {
    const res = await adminApi.bookingShifts({ storeId: storeId.value, date: date.value })
    shifts.value = res.list || []
  } catch {
    shifts.value = []
  } finally {
    shiftLoading.value = false
  }
}

async function loadMine() {
  try {
    const res = await adminApi.bookingMine({ page: 1, pageSize: 50 })
    mine.value = res.list || []
  } catch {
    mine.value = []
  }
}

function onStoreChange() {
  loadShifts()
}

function pickDate(v: string) {
  date.value = v
  loadShifts()
}

function openBook(sh: BookingShift) {
  current.value = sh
  remark.value = ''
  bookVisible.value = true
}

async function submitBook() {
  if (!current.value) return
  booking.value = true
  try {
    await adminApi.bookingCreate({ shiftId: current.value.id, remark: remark.value })
    ElMessage.success('预约成功')
    bookVisible.value = false
    await Promise.all([loadShifts(), loadMine()])
  } finally {
    booking.value = false
  }
}

async function cancelMine(o: BookingOrder) {
  try {
    const { value } = await ElMessageBox.prompt('请填写取消原因', '取消预约', {
      confirmButtonText: '确认取消',
      cancelButtonText: '再想想',
      inputPlaceholder: '例如：临时有事',
      inputValidator: (v: string) => (v && v.trim().length > 0 ? true : '请填写原因')
    })
    await adminApi.bookingCancelMine(o.id, value)
    ElMessage.success('已取消预约')
    await Promise.all([loadShifts(), loadMine()])
  } catch {
    /* 用户取消 */
  }
}

onMounted(async () => {
  date.value = days.value[0].value
  await Promise.all([loadStores(), loadMine()])
  await loadShifts()
})
</script>

<style scoped>
.booking-page {
  padding: 14px 14px 26px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-width: 720px;
  margin: 0 auto;
}
.hero {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 18px 18px;
  border-radius: 16px;
  color: #fff;
  background: linear-gradient(135deg, var(--theme-color, #1677ff) 0%, #5c9dff 100%);
  box-shadow: 0 10px 24px rgba(22, 119, 255, 0.22);
}
.h-left h2 { margin: 0 0 6px; font-size: 19px; }
.h-left p { margin: 0; font-size: 12px; opacity: 0.9; line-height: 1.5; }
.h-right { text-align: center; flex: 0 0 auto; }
.h-num { font-size: 26px; font-weight: 700; line-height: 1; }
.h-label { font-size: 11px; opacity: 0.9; margin-top: 4px; }
.card { background: #fff; border-radius: 14px; padding: 14px; box-shadow: 0 2px 10px rgba(15, 23, 42, 0.05); }
.pick-row { display: flex; align-items: center; gap: 10px; }
.p-label { font-size: 13px; color: #475569; white-space: nowrap; }
.store-select { flex: 1 1 auto; }
.opt-code { float: right; color: #94a3b8; font-size: 12px; }
.dates { display: flex; gap: 8px; overflow-x: auto; padding: 12px 2px 2px; scrollbar-width: none; }
.dates::-webkit-scrollbar { display: none; }
.date-chip {
  flex: 0 0 auto; width: 56px; padding: 7px 0; border-radius: 10px; border: 1px solid #e2e8f0;
  background: #f8fafc; color: #475569; cursor: pointer; display: flex; flex-direction: column;
  align-items: center; gap: 2px; transition: all 0.15s;
}
.date-chip em { font-style: normal; font-size: 11px; }
.date-chip b { font-size: 13px; }
.date-chip.active { background: var(--theme-color, #1677ff); border-color: var(--theme-color, #1677ff); color: #fff; }
.slots-card { padding-bottom: 8px; }
.sec-head { display: flex; align-items: baseline; justify-content: space-between; margin-bottom: 10px; }
.sec-title { font-size: 14px; font-weight: 600; color: #0f172a; }
.sec-sub { font-size: 12px; color: #94a3b8; }
.slot-list { min-height: 40px; display: flex; flex-direction: column; gap: 8px; }
.slot {
  display: flex; align-items: center; justify-content: space-between; gap: 10px;
  padding: 11px 12px; border: 1px solid #eef2f7; border-radius: 12px; background: #fbfdff;
}
.s-time { font-size: 15px; font-weight: 600; color: #0f172a; }
.s-meta { font-size: 12px; color: #8b95a5; margin-top: 3px; }
.s-meta .dot { margin: 0 4px; }
.s-right { display: flex; align-items: center; gap: 10px; flex: 0 0 auto; }
.s-cap { font-size: 12px; color: #64748b; white-space: nowrap; }
.order { border: 1px solid #eef2f7; border-radius: 12px; padding: 12px; margin-bottom: 10px; background: #fbfdff; }
.order.is-canceled { background: #fafafa; }
.o-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.o-store { font-size: 14px; font-weight: 600; color: #0f172a; }
.o-line { display: flex; align-items: center; justify-content: space-between; gap: 8px; margin-top: 6px; font-size: 12px; color: #64748b; }
.o-code { color: #94a3b8; }
.o-remark { margin-top: 6px; font-size: 12px; color: #64748b; }
.o-cancel { margin-top: 6px; font-size: 12px; color: #94a3b8; }
.o-actions { display: flex; justify-content: flex-end; margin-top: 4px; }
.chip { font-size: 11px; padding: 2px 8px; border-radius: 999px; white-space: nowrap; }
.chip-booked { background: #eff6ff; color: #2563eb; }
.chip-confirmed { background: #ecfdf5; color: #16a34a; }
.chip-done { background: #f1f5f9; color: #64748b; }
.chip-canceled { background: #f4f4f5; color: #9ca3af; border: 1px dashed #d4d4d8; }
.book-box { display: flex; flex-direction: column; gap: 10px; }
.b-row { display: flex; justify-content: space-between; font-size: 13px; color: #475569; }
.b-row b { color: #0f172a; }
@media (min-width: 760px) {
  .booking-page { padding: 18px 20px 32px; }
  .slot-list { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
