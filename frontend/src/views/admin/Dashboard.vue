<template>
  <div class="dashboard" v-loading="loading">
    <div class="stat-grid">
      <div v-for="s in statCards" :key="s.label" class="stat-card">
        <div class="icon" :style="{ background: s.bg, color: s.color }">
          <el-icon :size="20"><component :is="s.icon" /></el-icon>
        </div>
        <div class="info">
          <div class="value">{{ s.value }}</div>
          <div class="label">{{ s.label }}</div>
        </div>
      </div>
    </div>

    <div class="row">
      <el-card shadow="never" class="panel">
        <template #header>
          <div class="panel-head">
            <span>近 7 日提交趋势</span>
            <el-tag size="small" type="info" effect="plain">共 {{ stats.submissionCount }} 条</el-tag>
          </div>
        </template>
        <div class="trend">
          <div v-for="t in stats.trend" :key="t.date" class="bar-col">
            <div class="bar-wrap">
              <div class="bar" :style="{ height: barHeight(t.count) }" :title="`${t.date}: ${t.count}`">
                <span v-if="t.count" class="bar-num">{{ t.count }}</span>
              </div>
            </div>
            <div class="bar-date">{{ t.date.slice(5) }}</div>
          </div>
        </div>
      </el-card>

      <el-card shadow="never" class="panel">
        <template #header>
          <div class="panel-head"><span>部门提交分布</span></div>
        </template>
        <div v-if="stats.byDept?.length" class="dept-list">
          <div v-for="d in stats.byDept" :key="d.name" class="dept-row">
            <span class="d-name ellipsis">{{ d.name }}</span>
            <div class="d-bar">
              <div class="d-inner" :style="{ width: deptWidth(d.count) }"></div>
            </div>
            <span class="d-count">{{ d.count }}</span>
          </div>
        </div>
        <div v-else class="empty-box">暂无数据</div>
      </el-card>
    </div>

    <el-card shadow="never" class="panel full">
      <template #header>
        <div class="panel-head">
          <span>表单提交概览</span>
          <el-button link type="primary" @click="router.push('/admin/forms')">表单管理</el-button>
        </div>
      </template>
      <el-table :data="stats.byForm" size="default" stripe>
        <el-table-column prop="title" label="表单名称" min-width="200" />
        <el-table-column label="类型" width="130">
          <template #default="{ row }">
            <el-tag size="small" :type="row.type === 'verify' ? 'warning' : 'primary'" effect="light">
              {{ row.type === 'verify' ? '登记核销表' : '信息收集表' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="count" label="提交数" width="100" align="center" />
        <el-table-column label="待核销" width="100" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.pending" size="small" type="warning">{{ row.pending }}</el-tag>
            <span v-else class="text-light">-</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" align="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="viewRecords(row)">查看记录</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Document, Tickets, Calendar, Bell, User, Shop } from '@element-plus/icons-vue'
import { adminApi } from '@/api'

const router = useRouter()
const loading = ref(false)
const stats = ref<any>({
  formCount: 0,
  submissionCount: 0,
  todayCount: 0,
  pendingCount: 0,
  employeeCount: 0,
  storeCount: 0,
  trend: [],
  byForm: [],
  byDept: []
})

const statCards = computed(() => [
  { label: '表单总数', value: stats.value.formCount, icon: Document, bg: '#e8f1ff', color: '#1677ff' },
  { label: '提交总数', value: stats.value.submissionCount, icon: Tickets, bg: '#e9f9ef', color: '#0f9d58' },
  { label: '今日提交', value: stats.value.todayCount, icon: Calendar, bg: '#fff4e6', color: '#d97706' },
  { label: '待核销', value: stats.value.pendingCount, icon: Bell, bg: '#feeceb', color: '#e5484d' },
  { label: '在职员工', value: stats.value.employeeCount, icon: User, bg: '#f3e8ff', color: '#7c3aed' },
  { label: '门店数量', value: stats.value.storeCount, icon: Shop, bg: '#e6f7ff', color: '#0891b2' }
])

const maxCount = computed(() => Math.max(1, ...(stats.value.trend || []).map((t: any) => t.count)))

function barHeight(count: number) {
  const h = Math.round((count / maxCount.value) * 100)
  return `${Math.max(count > 0 ? 8 : 2, h)}%`
}

const deptTotal = computed(() => Math.max(1, ...(stats.value.byDept || []).map((d: any) => d.count)))

function deptWidth(count: number) {
  return `${Math.round((count / deptTotal.value) * 100)}%`
}

function viewRecords(row: any) {
  router.push({ path: '/admin/submissions', query: { formId: row.formId } })
}

async function load() {
  loading.value = true
  try {
    stats.value = await adminApi.stats()
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.stat-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));
  gap: 14px;
}

.stat-card {
  background: #fff;
  border-radius: 10px;
  padding: 16px;
  display: flex;
  align-items: center;
  gap: 12px;
}

.stat-card .icon {
  width: 42px;
  height: 42px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.stat-card .value {
  font-size: 22px;
  font-weight: 700;
  line-height: 1.15;
}

.stat-card .label {
  font-size: 12px;
  color: var(--text-light);
}

.row {
  display: grid;
  grid-template-columns: 1.4fr 1fr;
  gap: 14px;
  margin-top: 14px;
}

@media (max-width: 900px) {
  .row {
    grid-template-columns: 1fr;
  }
}

.panel {
  border-radius: 10px;
}

.panel.full {
  margin-top: 14px;
}

.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-weight: 600;
}

.trend {
  display: flex;
  align-items: flex-end;
  gap: 10px;
  height: 190px;
  padding-top: 10px;
}

.bar-col {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  height: 100%;
}

.bar-wrap {
  flex: 1;
  width: 100%;
  display: flex;
  align-items: flex-end;
  justify-content: center;
}

.bar {
  width: 60%;
  max-width: 38px;
  background: linear-gradient(180deg, #6aa9ff, #1677ff);
  border-radius: 6px 6px 3px 3px;
  position: relative;
  transition: height 0.4s ease;
}

.bar-num {
  position: absolute;
  top: -18px;
  left: 50%;
  transform: translateX(-50%);
  font-size: 11px;
  color: var(--text-sub);
}

.bar-date {
  font-size: 11px;
  color: var(--text-light);
  margin-top: 8px;
}

.dept-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 4px 0;
}

.dept-row {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12px;
}

.d-name {
  width: 96px;
  color: var(--text-sub);
}

.d-bar {
  flex: 1;
  height: 8px;
  background: #f1f4f9;
  border-radius: 4px;
  overflow: hidden;
}

.d-inner {
  height: 100%;
  background: linear-gradient(90deg, #6aa9ff, #1677ff);
  border-radius: 4px;
}

.d-count {
  width: 32px;
  text-align: right;
  color: var(--text-sub);
}
</style>
