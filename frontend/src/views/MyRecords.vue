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
        <div v-for="r in list" :key="r.id" class="r-item card" @click="open(r)">
          <div class="r-head">
            <span class="r-title">{{ r.formTitle }}</span>
            <span class="chip" :class="verifyChip(r).cls">{{ verifyChip(r).text }}</span>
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
            <span v-if="r.verifyCode" class="code">核销码 {{ r.verifyCode }}</span>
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
import type { Submission } from '@/types'
import { formatTime, VERIFY_STATUS_MAP } from '@/utils/form'

const router = useRouter()
const app = useAppStore()

const list = ref<Submission[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(false)
const verifyStatus = ref('')
const summary = reactive({ total: 0, pending: 0, verified: 0, rejected: 0 })

const tabs = [
  { label: '全部', value: '' },
  { label: '待核销', value: 'pending' },
  { label: '已核销', value: 'passed' },
  { label: '已驳回', value: 'rejected' }
]

function verifyChip(r: Submission) {
  return VERIFY_STATUS_MAP[r.verifyStatus] || { text: r.status, cls: 'chip-closed' }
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
    const res = await formApi.mySubmissions({
      page: page.value,
      pageSize,
      verifyStatus: verifyStatus.value
    })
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
    await formApi.exportMine({ verifyStatus: verifyStatus.value })
    ElMessage.success('导出成功')
  } catch {
    /* 已提示 */
  }
}

onMounted(() => {
  load(true)
  loadSummary()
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
