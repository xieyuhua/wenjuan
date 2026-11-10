<template>
  <div class="gb-page">
    <header class="gb-head">
      <div class="gb-logo">约</div>
      <div class="gb-head-txt">
        <h1>{{ siteName }}</h1>
        <p>门店预约 · 免登录，填手机号即可</p>
      </div>
    </header>

    <div class="gb-tabs">
      <button :class="['gb-tab', tab === 'book' && 'active']" @click="tab = 'book'">我要预约</button>
      <button :class="['gb-tab', tab === 'mine' && 'active']" @click="tab = 'mine'; precacheMine()">我的预约</button>
    </div>

    <div v-if="!enabled" class="gb-card">
      <el-empty description="当前未开放外部预约，请联系门店工作人员" :image-size="80" />
    </div>

    <template v-else-if="tab === 'book'">
      <section class="gb-card">
        <div class="gb-label">
          1. 选择门店<span v-if="currentStore?.city" class="lbl-sub">{{ currentStore.city }}</span>
        </div>
        <el-select
          v-model="storeId"
          placeholder="搜索门店名称"
          filterable
          class="store-select"
          :no-match-text="'没有匹配的门店'"
          @change="onStoreChange"
        >
          <el-option v-for="s in stores" :key="s.id" :label="s.name" :value="s.id">
            <span>{{ s.name }}</span>
            <span class="opt-tail">{{ s.code }}{{ s.city ? ' · ' + s.city : '' }}</span>
          </el-option>
        </el-select>
      </section>

      <section class="gb-card">
        <div class="gb-label">2. 选择日期</div>
        <div ref="datesEl" class="g-dates">
          <button
            v-for="d in dates"
            :key="d"
            :class="['g-date', date === d && 'active']"
            @click="pickDate(d)"
          >
            <em>{{ dayWeek(d) }}</em>
            <b>{{ dayNum(d) }}</b>
          </button>
        </div>
      </section>

      <section class="gb-card">
        <div class="gb-label">3. 选择时段<span v-if="date" class="lbl-sub">{{ dateText }}</span></div>
        <div v-if="shiftsLoading" class="gb-empty">加载中…</div>
        <div v-else-if="!shifts.length" class="gb-empty">当天暂无可预约时段，换个日期或门店看看</div>
        <div v-else class="slots">
          <button
            v-for="sh in shifts"
            :key="sh.id"
            :class="['slot', form.shiftId === sh.id && 'active']"
            @click="form.shiftId = sh.id"
          >
            <b>{{ sh.startTime }}-{{ sh.endTime }}</b>
            <em>{{ sh.capacity <= 0 ? '不限人数' : '剩 ' + Math.max(sh.capacity - sh.booked, 0) + ' 位' }}</em>
          </button>
        </div>
      </section>

      <section class="gb-card">
        <div class="gb-label">4. 填写信息</div>
        <el-form label-position="top" @submit.prevent>
          <el-form-item label="姓名">
            <el-input v-model="form.name" maxlength="20" placeholder="到店人姓名" />
          </el-form-item>
          <el-form-item label="手机号">
            <el-input v-model="form.mobile" maxlength="11" placeholder="用于到店核对与查询预约" />
          </el-form-item>
          <el-form-item label="备注（可选）">
            <el-input v-model="form.remark" maxlength="100" placeholder="例如：需要办理的业务" />
          </el-form-item>
        </el-form>
        <el-button type="primary" size="large" class="gb-submit" :loading="submitting" @click="submit">
          {{ form.shiftId ? '确认预约' : '请先选择时段' }}
        </el-button>
        <p class="gb-note">提交即表示同意门店为本次预约保存你的姓名与手机号，仅用于到店核对。</p>
      </section>
    </template>

    <template v-else>
      <section class="gb-card">
        <div class="gb-label">用预约时的手机号查看</div>
        <div class="gb-query">
          <el-input
            v-model="mineMobile"
            maxlength="11"
            placeholder="请输入预约时填写的手机号"
            @keyup.enter="queryMine"
          />
          <el-button type="primary" :loading="querying" @click="queryMine">查询</el-button>
        </div>
      </section>

      <section v-if="queried" class="gb-card">
        <div v-if="!mineList.length" class="gb-empty">这个手机号还没有预约记录</div>
        <div v-for="o in mineList" :key="o.id" :class="['gb-order', 'st-' + o.status]">
          <div class="o-top">
            <span class="o-code">{{ o.code }}</span>
            <span class="o-status">{{ o.statusLabel || statusText(o.status) }}</span>
          </div>
          <div class="o-main">{{ o.storeName }} · {{ o.shiftDate }} {{ o.startTime }}-{{ o.endTime }}</div>
          <div class="o-sub">预约人：{{ o.employeeName }}　{{ o.mobile }}</div>
          <div class="o-actions">
            <el-button v-if="o.canCancel" link type="danger" @click="cancelOrder(o)">取消预约</el-button>
            <span v-else class="o-hint">
              {{ o.status === 'done' ? '已完成到店' : '到店请出示预约号，由门店工作人员确认' }}
            </span>
          </div>
        </div>
      </section>
    </template>

    <div class="gb-foot">{{ siteName }} · 预约成功后请按时到店</div>

    <el-dialog v-model="doneVisible" title="预约成功" width="360px" align-center>
      <div class="done-box">
        <div class="done-code">{{ doneOrder?.code }}</div>
        <p class="done-main">{{ doneOrder?.storeName }}</p>
        <p class="done-main">{{ doneOrder?.shiftDate }} {{ doneOrder?.startTime }}-{{ doneOrder?.endTime }}</p>
        <p class="done-tip">请截图保存预约号，到店向工作人员出示；也可用手机号在「我的预约」里查看。</p>
      </div>
      <template #footer>
        <el-button @click="doneVisible = false">知道了</el-button>
        <el-button type="primary" @click="goMine">查看我的预约</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { guestBookingApi } from '@/api'
import { useAppStore } from '@/stores/app'
import type { BookingOrderView, BookingShift, BookingStore } from '@/types'

const app = useAppStore()
const siteName = computed(() => app.siteName || '门店预约')

const MOBILE_KEY = 'fc_guest_mobile'
const tab = ref<'book' | 'mine'>('book')
const enabled = ref(true)
const stores = ref<BookingStore[]>([])
const dates = ref<string[]>([])
const shifts = ref<BookingShift[]>([])
const shiftsLoading = ref(false)
const storeId = ref<number | undefined>(undefined)
const date = ref('')
const submitting = ref(false)
const doneVisible = ref(false)
const doneOrder = ref<BookingOrderView | null>(null)

const form = reactive({ shiftId: 0, name: '', mobile: '', remark: '' })

const mineMobile = ref('')
const queried = ref(false)
const querying = ref(false)
const mineList = ref<BookingOrderView[]>([])

const WEEK = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

const currentStore = computed(() => stores.value.find((s) => s.id === storeId.value) || null)

const datesEl = ref<HTMLElement | null>(null)

function dayWeek(d: string) {
  const dt = new Date(d + 'T00:00:00')
  return WEEK[dt.getDay()] || ''
}

function dayNum(d: string) {
  return d.slice(5).replace('-', '/')
}

const dateText = computed(() => (date.value ? `${dayNum(date.value)} ${dayWeek(date.value)}` : ''))

function statusText(s: string) {
  return { booked: '已预约', confirmed: '已确认', done: '已完成', canceled: '已取消' }[s] || s
}

async function loadConfig() {
  try {
    const cfg = await guestBookingApi.config()
    enabled.value = !!cfg.enabled
    stores.value = cfg.stores || []
    dates.value = cfg.dates || []
    if (!storeId.value && stores.value.length) storeId.value = stores.value[0].id
    if (!date.value && dates.value.length) date.value = dates.value[0]
    const saved = localStorage.getItem(MOBILE_KEY)
    if (saved) {
      mineMobile.value = saved
      form.mobile = form.mobile || saved
    }
    await loadShifts()
  } catch {
    /* 错误提示由拦截器统一处理 */
  }
}

async function loadShifts() {
  if (!storeId.value || !date.value) return
  shiftsLoading.value = true
  try {
    const res = await guestBookingApi.shifts({ storeId: storeId.value, date: date.value })
    shifts.value = res.list || []
    form.shiftId = 0
  } catch {
    shifts.value = []
  } finally {
    shiftsLoading.value = false
  }
}

async function onStoreChange() {
  await loadShifts()
}

async function pickDate(d: string) {
  if (date.value === d) return
  date.value = d
  await loadShifts()
  scrollActiveDate()
}

function scrollActiveDate() {
  const box = datesEl.value
  if (!box) return
  const el = box.querySelector<HTMLElement>('.g-date.active')
  if (el) el.scrollIntoView({ block: 'nearest', inline: 'center' })
}

async function submit() {
  if (!form.shiftId) {
    ElMessage.warning('请先选择预约时段')
    return
  }
  submitting.value = true
  try {
    const res = await guestBookingApi.create({
      shiftId: form.shiftId,
      name: form.name.trim(),
      mobile: form.mobile.trim(),
      remark: form.remark.trim()
    })
    doneOrder.value = res.order
    doneVisible.value = true
    localStorage.setItem(MOBILE_KEY, form.mobile.trim())
    mineMobile.value = form.mobile.trim()
    form.remark = ''
    await loadShifts()
  } catch {
    /* ignore */
  } finally {
    submitting.value = false
  }
}

function precacheMine() {
  if (!mineMobile.value) {
    mineMobile.value = localStorage.getItem(MOBILE_KEY) || form.mobile || ''
  }
  if (mineMobile.value && !queried.value) queryMine()
}

async function queryMine() {
  const mobile = mineMobile.value.trim()
  if (!/^1[3-9]\d{9}$/.test(mobile)) {
    ElMessage.warning('请填写正确的 11 位手机号')
    return
  }
  querying.value = true
  try {
    const res = await guestBookingApi.mine(mobile)
    mineList.value = res.list || []
    queried.value = true
    localStorage.setItem(MOBILE_KEY, mobile)
  } catch {
    mineList.value = []
    queried.value = true
  } finally {
    querying.value = false
  }
}

async function cancelOrder(o: BookingOrderView) {
  try {
    const { value } = await ElMessageBox.prompt('取消后名额会释放，可重新预约', '取消预约', {
      confirmButtonText: '确认取消',
      cancelButtonText: '返回',
      inputPlaceholder: '取消原因（可不填）',
      inputValue: ''
    })
    await guestBookingApi.cancel(o.id, mineMobile.value.trim(), (value || '').trim())
    ElMessage.success('预约已取消')
    await queryMine()
  } catch {
    /* ignore */
  }
}

function goMine() {
  doneVisible.value = false
  tab.value = 'mine'
  precacheMine()
}

onMounted(async () => {
  await app.loadConfig()
  await loadConfig()
})
</script>

<style scoped>
.gb-page {
  min-height: 100dvh;
  background: #f4f6fb;
  padding: 0 0 26px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  overflow-x: hidden;
}
.gb-head {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 20px 18px 22px;
  background: linear-gradient(135deg, var(--theme-color, #1677ff) 0%, #5c9dff 100%);
  color: #fff;
}
.gb-logo {
  width: 42px; height: 42px; border-radius: 12px;
  background: rgba(255, 255, 255, 0.2);
  display: flex; align-items: center; justify-content: center;
  font-size: 18px; font-weight: 700;
}
.gb-head-txt h1 { margin: 0; font-size: 17px; font-weight: 600; }
.gb-head-txt p { margin: 3px 0 0; font-size: 12px; opacity: 0.86; }
.gb-tabs {
  display: flex; gap: 8px; margin: -14px 14px 0; padding: 5px;
  background: #fff; border-radius: 12px; box-shadow: 0 4px 14px rgba(15, 23, 42, 0.06);
  position: relative; z-index: 1;
}
.gb-tab {
  flex: 1; border: 0; background: transparent; padding: 9px 0; border-radius: 9px;
  font-size: 13.5px; color: #64748b; cursor: pointer; transition: all 0.18s;
}
.gb-tab.active { background: var(--theme-color, #1677ff); color: #fff; font-weight: 600; }
.gb-card {
  margin: 0 14px; background: #fff; border-radius: 14px; padding: 14px;
  box-shadow: 0 2px 10px rgba(15, 23, 42, 0.04);
}
.gb-label {
  display: flex; align-items: baseline; gap: 6px;
  font-size: 13px; font-weight: 600; color: #0f172a; margin-bottom: 10px;
}
.lbl-sub { margin-left: auto; font-weight: 400; font-size: 11.5px; color: #94a3b8; }
.store-select { width: 100%; }
.store-select :deep(.el-select__wrapper) { min-height: 40px; border-radius: 10px; }
.opt-tail { float: right; margin-left: 10px; color: #94a3b8; font-size: 12px; }
.g-dates {
  display: flex; gap: 8px; overflow-x: auto; padding: 2px 2px 4px;
  scrollbar-width: none; -webkit-overflow-scrolling: touch;
  scroll-snap-type: x proximity;
}
.g-dates::-webkit-scrollbar { display: none; }
.g-date {
  flex: 0 0 auto; width: 58px; padding: 7px 0; border-radius: 10px;
  border: 1px solid #e2e8f0; background: #f8fafc; color: #475569; cursor: pointer;
  display: flex; flex-direction: column; align-items: center; gap: 2px;
  transition: all 0.15s; scroll-snap-align: center;
}
.g-date em { font-style: normal; font-size: 11px; }
.g-date b { font-size: 13px; }
.g-date.active {
  background: var(--theme-color, #1677ff); border-color: var(--theme-color, #1677ff); color: #fff;
}
.slots { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 9px; }
.slot {
  border: 1px solid #e2e8f0; background: #fff; border-radius: 12px; padding: 10px;
  display: flex; flex-direction: column; gap: 3px; cursor: pointer; text-align: left;
}
.slot b { font-size: 14px; color: #0f172a; }
.slot em { font-style: normal; font-size: 11.5px; color: #94a3b8; }
.slot.active { border-color: var(--theme-color, #1677ff); background: #eff6ff; }
.slot.active b { color: var(--theme-color, #1677ff); }
.gb-submit { width: 100%; margin-top: 4px; }
.gb-note { margin: 8px 0 0; font-size: 11.5px; color: #94a3b8; line-height: 1.6; }
.gb-empty { color: #94a3b8; font-size: 13px; padding: 10px 0; text-align: center; }
.gb-query { display: flex; gap: 8px; }
.gb-order {
  border: 1px solid #eef2f7; border-radius: 12px; padding: 11px 12px;
  display: flex; flex-direction: column; gap: 5px;
}
.gb-order + .gb-order { margin-top: 10px; }
.gb-order.st-done { background: #f8fdf9; border-color: #dcfce7; }
.gb-order.st-canceled { background: #fafafa; border-color: #eee; }
.o-top { display: flex; align-items: center; justify-content: space-between; }
.o-code { font-size: 13px; font-weight: 600; color: #0f172a; letter-spacing: 0.3px; }
.o-status {
  font-size: 11.5px; padding: 2px 9px; border-radius: 999px; background: #eff6ff; color: #2563eb;
}
.st-done .o-status { background: #ecfdf5; color: #16a34a; }
.st-canceled .o-status { background: #f4f4f5; color: #9ca3af; }
.o-main { font-size: 13px; color: #334155; }
.o-sub { font-size: 11.5px; color: #94a3b8; }
.o-actions { display: flex; justify-content: flex-end; }
.o-hint { font-size: 11.5px; color: #94a3b8; }
.gb-foot { text-align: center; font-size: 11.5px; color: #b6c0cf; padding-top: 6px; }
.done-box { text-align: center; }
.done-code {
  font-size: 20px; font-weight: 700; letter-spacing: 1px;
  color: var(--theme-color, #1677ff); margin: 4px 0 10px;
}
.done-main { margin: 3px 0; font-size: 13.5px; color: #334155; }
.done-tip { margin: 12px 0 0; font-size: 12px; color: #94a3b8; line-height: 1.6; }
@media (min-width: 640px) {
  .gb-page { max-width: 520px; margin: 0 auto; }
  .slots { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
</style>
