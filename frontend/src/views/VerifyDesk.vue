<template>
  <div class="page desk">
    <NavBar title="核销台" back>
      <template #right>
        <el-icon :size="18" @click="refresh"><Refresh /></el-icon>
      </template>
    </NavBar>

    <div class="page-pad">
      <!-- 查询条件 -->
      <div class="card search-card">
        <div class="search-head">
          <span class="sh-title">核销查询</span>
          <span class="sh-mode">{{ modeText }}</span>
        </div>

        <el-select
          v-model="formId"
          class="mb10"
          placeholder="全部核销表单"
          clearable
          :teleported="false"
          @change="load(true)"
        >
          <el-option
            v-for="f in forms"
            :key="f.id"
            :value="f.id"
            :label="f.pending > 0 ? `${f.title}（待核销 ${f.pending}）` : f.title"
          />
        </el-select>

        <div class="search-row">
          <el-input
            v-model="keyword"
            placeholder="核销码 / 姓名 / 手机号 / 门店"
            clearable
            @keyup.enter="load(true)"
            @clear="load(true)"
          />
          <el-button type="primary" :icon="Search" @click="load(true)">查询</el-button>
        </div>

        <div class="status-tabs">
          <span
            v-for="t in statusTabs"
            :key="t.value"
            class="status-tab"
            :class="{ active: verifyStatus === t.value }"
            @click="switchStatus(t.value)"
          >
            {{ t.label }}
          </span>
        </div>
      </div>

      <!-- 结果 -->
      <div v-loading="loading" class="list">
        <div v-for="r in list" :key="r.id" class="r-item card" :class="{ 'is-canceled': isCanceled(r) }" @click="open(r)">
          <div class="r-head">
            <span class="r-title">{{ r.formTitle }}</span>
            <span class="chip" :class="rowChip(r).cls">{{ rowChip(r).text }}</span>
          </div>

          <div class="r-people">
            <span class="name">{{ r.employeeName }}</span>
            <span class="dept">{{ r.deptNames || r.deptL3 || '-' }}</span>
          </div>

          <div class="r-line">
            <el-icon><Shop /></el-icon>
            <span>{{ r.storeName || '未选择门店' }}</span>
          </div>
          <div class="r-line">
            <el-icon><Clock /></el-icon>
            <span>{{ formatTime(r.createdAt) }}</span>
          </div>

          <div class="r-foot">
            <span v-if="r.verifyCode" class="code">{{ r.verifyCode }}</span>
            <span v-else class="code">—</span>
            <el-button
              v-if="r.canVerify"
              type="primary"
              size="small"
              round
              @click.stop="doVerify(r)"
            >
              核销
            </el-button>
            <span v-else class="deny">{{ r.verifyDeniedReason || '不可核销' }}</span>
          </div>
        </div>

        <div v-if="!loading && list.length === 0" class="empty-box">
          <div class="icon">✅</div>
          <div>{{ emptyText }}</div>
        </div>

        <div v-if="list.length < total" class="load-more">
          <el-button link :loading="loading" @click="load(false)">加载更多</el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Shop, Clock, Refresh } from '@element-plus/icons-vue'
import NavBar from '@/components/NavBar.vue'
import { formApi } from '@/api'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import type { Submission, VerifyFormOption } from '@/types'
import { formatTime, VERIFY_MODE_MAP, VERIFY_STATUS_MAP, SUBMISSION_STATUS_MAP, isCanceled } from '@/utils/form'

const router = useRouter()
const app = useAppStore()
const user = useUserStore()

const forms = ref<VerifyFormOption[]>([])
const formId = ref<number | ''>('')
const keyword = ref('')
const verifyStatus = ref('pending')
const list = ref<Submission[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(false)

const statusTabs = [
  { label: '待核销', value: 'pending' },
  { label: '已核销', value: 'passed' },
  { label: '全部', value: 'all' }
]

const modeText = computed(() => {
  const base = VERIFY_MODE_MAP[app.verifyMode] || '仅后台核销'
  const role = user.profile?.role || 'user'
  const canOthers = user.isAdmin || app.verifyRoles.includes(role)
  // 只有「本部门及下级 / 该表单全部」两档才受角色名单限制
  if (!canOthers && (app.verifyMode === 'dept' || app.verifyMode === 'all')) {
    return `${base}（你的角色仅能核销本人记录）`
  }
  return base
})
const emptyText = computed(() => {
  if (verifyStatus.value === 'pending') {
    return keyword.value || formId.value ? '没有匹配的待核销记录' : '当前没有待核销记录'
  }
  return '没有匹配的记录'
})

function verifyChip(r: Submission) {
  return VERIFY_STATUS_MAP[r.verifyStatus] || { text: r.status, cls: 'chip-closed' }
}

/** 列表标签：已作废优先显示作废标识 */
function rowChip(r: Submission) {
  if (isCanceled(r)) return SUBMISSION_STATUS_MAP.canceled
  return verifyChip(r)
}

async function loadForms() {
  try {
    forms.value = (await formApi.verifyForms()) || []
  } catch {
    forms.value = []
  }
}

async function load(reset = true) {
  if (reset) {
    page.value = 1
    list.value = []
  }
  loading.value = true
  try {
    const res = await formApi.verifyDesk({
      page: page.value,
      pageSize,
      formId: formId.value || undefined,
      keyword: keyword.value || undefined,
      verifyStatus: verifyStatus.value
    })
    const rows: Submission[] = res.list || []
    list.value = reset ? rows : [...list.value, ...rows]
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

function switchStatus(v: string) {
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

async function doVerify(r: Submission) {
  try {
    const { value } = await ElMessageBox.prompt('核销备注（选填）', `确认核销「${r.formTitle}」`, {
      confirmButtonText: '确认核销',
      cancelButtonText: '取消',
      inputPlaceholder: '例如：包装完好，已收物料',
      inputType: 'textarea'
    })
    await formApi.verifySelf(r.id, value || '')
    ElMessage.success('核销成功')
    await Promise.all([load(true), loadForms()])
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    /* 接口错误已由拦截器提示 */
  }
}

async function refresh() {
  await Promise.all([loadForms(), load(true)])
}

onMounted(() => {
  loadForms()
  load(true)
})
</script>

<style scoped>
.page-pad {
  padding-top: 12px;
}

.search-card {
  padding: 14px;
}

.search-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.sh-title {
  font-size: 14px;
  font-weight: 600;
}

.sh-mode {
  font-size: 11px;
  color: var(--theme-color);
  background: rgba(22, 119, 255, 0.08);
  padding: 3px 8px;
  border-radius: 10px;
}

.mb10 {
  margin-bottom: 10px;
}

.search-row {
  display: flex;
  gap: 8px;
}

.status-tabs {
  display: flex;
  gap: 8px;
  margin-top: 12px;
}

.status-tab {
  padding: 5px 14px;
  border-radius: 14px;
  background: #f5f7fb;
  color: var(--text-sub);
  font-size: 12px;
  border: 1px solid transparent;
}

.status-tab.active {
  background: rgba(22, 119, 255, 0.1);
  color: var(--theme-color);
  border-color: rgba(22, 119, 255, 0.25);
  font-weight: 600;
}

.list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 12px;
  min-height: 120px;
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

.r-people {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin-top: 7px;
}

.r-people .name {
  font-size: 14px;
  color: var(--text-main);
  font-weight: 600;
}

.r-people .dept {
  font-size: 11px;
  color: var(--text-light);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.r-line {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--text-sub);
  margin-top: 5px;
}

.r-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 10px;
  padding-top: 9px;
  border-top: 1px dashed var(--border-color);
  font-size: 12px;
}

.code {
  color: var(--text-light);
  letter-spacing: 0.6px;
  font-family: ui-monospace, Menlo, Consolas, monospace;
}

.deny {
  font-size: 11px;
  color: var(--text-light);
}

.load-more {
  text-align: center;
  padding: 12px 0;
}
</style>
