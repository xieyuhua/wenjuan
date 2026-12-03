<template>
  <div class="org-page" :style="{ '--tree-w': treeWidth + 'px' }">
    <el-card shadow="never" class="tree-card">
      <template #header>
        <div class="card-head">
          <b>组织架构</b>
          <div class="spacer"></div>
          <el-tooltip content="批量导入（组织 / 门店 / 门店人员）">
            <el-button size="small" :icon="Upload" circle @click="importOpen = true" />
          </el-tooltip>
          <el-tooltip content="导出核查（含关联校验）">
            <el-button size="small" :icon="Download" circle @click="exportAll" />
          </el-tooltip>
          <el-tooltip content="新增一级区域">
            <el-button size="small" :icon="Plus" circle @click="openDeptCreate(0)" />
          </el-tooltip>
        </div>
      </template>
      <el-tree
        ref="treeRef"
        :data="tree"
        :props="{ label: 'name', children: 'children' }"
        node-key="id"
        default-expand-all
        highlight-current
        :expand-on-click-node="false"
        @node-click="onNodeClick"
      >
        <template #default="{ data }">
          <div class="tree-node">
            <span class="node-label" :title="data.name + (data.code ? '（' + data.code + '）' : '')">
              {{ data.name }}
              <span class="count" v-if="data.memberCount">{{ data.memberCount }}人</span>
              <span class="node-code" v-if="data.code">{{ data.code }}</span>
            </span>
            <span class="node-ops">
              <el-icon @click.stop="openDeptCreate(data.id)"><Plus /></el-icon>
              <el-icon @click.stop="openDeptEdit(data)"><Edit /></el-icon>
              <el-icon @click.stop="removeDept(data)"><Delete /></el-icon>
            </span>
          </div>
        </template>
      </el-tree>
      <div v-if="!tree.length" class="empty-box">暂无部门数据</div>
    </el-card>

    <div class="splitter" title="拖动调整机构树宽度，双击复位" @mousedown="startResize" @dblclick="resetTreeWidth"></div>

    <el-card shadow="never" class="emp-card">
      <template #header>
        <div class="card-head">
          <b>员工列表</b>
          <span class="text-light" v-if="currentDeptName">· {{ currentDeptName }}</span>
          <div class="spacer"></div>
          <el-input v-model="query.keyword" placeholder="姓名 / 账号 / 手机" clearable size="small" style="width: 170px" @keyup.enter="loadEmployees(1)" @clear="loadEmployees(1)" />
          <el-select v-model="query.role" placeholder="全部角色" clearable size="small" style="width: 110px" @change="loadEmployees(1)">
            <el-option label="超级管理员" value="super_admin" />
            <el-option label="管理员" value="admin" />
            <el-option label="部门管理员" value="manager" />
            <el-option label="普通员工" value="user" />
          </el-select>
          <el-button size="small" @click="loadEmployees(1)">查询</el-button>
          <el-button size="small" :loading="syncRunning" @click="openSync">同步企微</el-button>
          <el-button size="small" type="primary" :icon="Plus" @click="openEmpCreate">新增员工</el-button>
        </div>
      </template>

      <el-table v-col-resize="'org-employees'" v-loading="loading" :data="employees" stripe border>
        <el-table-column label="姓名" width="100">
          <template #default="{ row }">
            <div class="c-main">{{ row.name }}</div>
            <div class="c-sub">{{ row.username }}</div>
          </template>
        </el-table-column>
        <el-table-column prop="employeeNo" label="工号" width="88" />
        <el-table-column label="部门" min-width="110">
          <template #default="{ row }">{{ row.deptName || '-' }}</template>
        </el-table-column>
        <el-table-column label="门店" width="120">
          <template #default="{ row }">
            <div v-if="row.storeCode" class="c-main">{{ row.storeName }}</div>
            <div v-if="row.storeCode" class="c-sub">{{ row.storeCode }}</div>
            <span v-else class="text-light">-</span>
          </template>
        </el-table-column>
        <el-table-column label="岗位" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.positionCode === 'STORE_MANAGER'" size="small" type="warning">店长</el-tag>
            <el-tag v-else-if="row.positionCode === 'AREA_MANAGER'" size="small" type="success">区域经理</el-tag>
            <span v-else>{{ row.position || '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="角色" width="116">
          <template #default="{ row }">
            <el-tag size="small" :type="roleType(row.role)" effect="light">{{ roleText(row.role) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="72" align="center">
          <template #default="{ row }">
            <span :style="{ color: row.status === 1 ? '#16a34a' : '#94a3b8' }">{{ row.status === 1 ? '在职' : '停用' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="168" align="right" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEmpEdit(row)">编辑</el-button>
            <el-button link @click="resetPwd(row)">重置密码</el-button>
            <el-button link type="danger" @click="removeEmp(row)">停用</el-button>
          </template>
        </el-table-column>
        <template #empty><div class="empty-box">该部门下暂无员工</div></template>
      </el-table>

      <div class="pager">
        <el-pagination
          v-model:current-page="query.page"
          v-model:page-size="query.pageSize"
          :total="total"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next"
          @current-change="loadEmployees()"
          @size-change="loadEmployees(1)"
        />
      </div>
    </el-card>

    <el-dialog v-model="deptDialog" :title="deptForm.id ? '编辑部门' : '新增部门'" width="460px" align-center>
      <el-form label-position="top">
        <el-form-item label="上级部门">
          <el-tree-select
            v-model="deptForm.parentId"
            :data="tree"
            :props="{ label: 'name', children: 'children' }"
            node-key="id"
            check-strictly
            placeholder="不选则为一级部门"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="部门名称" required><el-input v-model="deptForm.name" /></el-form-item>
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="区域编码"><el-input v-model="deptForm.code" placeholder="门店按此编码关联，如 SH1" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="企业编码"><el-input v-model="deptForm.enterpriseCode" placeholder="如 DEMO" /></el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="排序"><el-input-number v-model="deptForm.sort" :min="0" style="width: 100%" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态">
              <el-radio-group v-model="deptForm.status">
                <el-radio-button :value="1">启用</el-radio-button>
                <el-radio-button :value="0">停用</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="备注"><el-input v-model="deptForm.remark" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="deptDialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveDept">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="empDialog" :title="empForm.id ? '编辑员工' : '新增员工'" width="600px" align-center>
      <el-form label-position="top">
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="姓名" required><el-input v-model="empForm.name" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="登录账号" required>
              <el-input v-model="empForm.username" :disabled="!!empForm.id" placeholder="手机号或工号" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="工号"><el-input v-model="empForm.employeeNo" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="手机号"><el-input v-model="empForm.mobile" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="邮箱"><el-input v-model="empForm.email" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item :label="empForm.id ? '重置密码（留空不改）' : '初始密码（默认 123456）'">
              <el-input v-model="empForm.password" placeholder="至少 6 位" show-password />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="所属部门">
              <el-tree-select
                v-model="empForm.deptId"
                :data="tree"
                :props="{ label: 'name', children: 'children' }"
                node-key="id"
                check-strictly
                clearable
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="职位"><el-input v-model="empForm.position" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="门店编码">
              <el-select
                v-model="empForm.storeCode"
                filterable
                remote
                :remote-method="searchStores"
                :loading="storeLoading"
                clearable
                allow-create
                placeholder="输入门店编码 / 名称搜索"
                style="width: 100%"
                @visible-change="(v: boolean) => v && !storeOptions.length && searchStores('')"
              >
                <el-option v-for="s in storeOptions" :key="s.code" :label="`${s.code} ${s.name}`" :value="s.code" />
                <div v-if="!storeLoading && !storeOptions.length" class="emp-empty">未搜索到门店</div>
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="岗位固定编码">
              <el-select v-model="empForm.positionCode" clearable placeholder="店长 / 区域经理" style="width: 100%">
                <el-option label="STORE_MANAGER 店长" value="STORE_MANAGER" />
                <el-option label="AREA_MANAGER 区域经理" value="AREA_MANAGER" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="企业编码"><el-input v-model="empForm.enterpriseCode" placeholder="如 DEMO" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="角色">
              <el-select v-model="empForm.role" style="width: 100%">
                <el-option label="普通员工" value="user" />
                <el-option label="部门管理员" value="manager" />
                <el-option label="管理员" value="admin" />
                <el-option v-if="user.isSuperAdmin" label="超级管理员" value="super_admin" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态">
              <el-radio-group v-model="empForm.status">
                <el-radio-button :value="1">在职</el-radio-button>
                <el-radio-button :value="0">停用</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="empDialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveEmp">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="syncDialog" title="同步企业微信通讯录" width="540px" align-center :close-on-click-modal="false">
      <div class="sync-box">
        <div class="sync-tip">
          <p>
            <b>同步方式：</b>部门按企业微信部门 ID 匹配，命中则更新名称与上级、未命中则新建；成员按「企业微信 UserID（即工号）」→ 用户名 → 手机号匹配，
            命中则更新姓名 / 手机 / 头像 / 职位 / 所属部门并绑定企微身份，未命中则新建账号（初始密码 123456）。
          </p>
          <p class="text-light">不会删除任何部门或成员，历史提交记录里的组织快照也不受影响。</p>
        </div>
        <el-checkbox v-model="syncDisableMissing" :disabled="syncRunning" class="sync-check">
          同时停用企业微信中已移除的成员（只停用，不删除）
        </el-checkbox>

        <div v-if="syncJob.status !== 'idle'" class="sync-progress">
          <el-progress
            :percentage="syncJob.percent || 0"
            :status="progressStatus"
            :stroke-width="12"
            striped
            :striped-flow="syncRunning"
          />
          <div class="sync-line">
            <span class="phase">{{ syncHistory ? '上次同步：' : '' }}{{ syncJob.phase || '准备中' }}</span>
            <span v-if="syncJob.total" class="text-light">{{ syncJob.current }}/{{ syncJob.total }}</span>
            <span v-if="syncJob.durationMs" class="text-light">{{ (syncJob.durationMs / 1000).toFixed(1) }}s</span>
          </div>
          <div class="sync-msg" :class="{ 'is-error': syncJob.status === 'failed' }">{{ syncJob.message }}</div>
          <div v-if="syncJob.result" class="sync-result">
            <span>部门 新增 <b>{{ syncJob.result.deptCreated }}</b> / 更新 <b>{{ syncJob.result.deptUpdated }}</b></span>
            <span>成员 新增 <b>{{ syncJob.result.userCreated }}</b> / 更新 <b>{{ syncJob.result.userUpdated }}</b></span>
            <span v-if="syncJob.result.userDisabled">停用 <b>{{ syncJob.result.userDisabled }}</b></span>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button @click="syncDialog = false">{{ syncRunning ? '后台继续同步' : '关闭' }}</el-button>
        <el-button type="primary" :loading="syncRunning" :disabled="syncRunning" @click="startSync">开始同步</el-button>
      </template>
    </el-dialog>

    <ImportOrgDialog v-model="importOpen" @imported="afterImport" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox, ElNotification } from 'element-plus'
import { Plus, Edit, Delete, Upload, Download } from '@element-plus/icons-vue'
import { adminApi } from '@/api'
import ImportOrgDialog from '@/components/ImportOrgDialog.vue'
import { useUserStore } from '@/stores/user'

const user = useUserStore()

const tree = ref<any[]>([])
const employees = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const saving = ref(false)
const importOpen = ref(false)
const storeOptions = ref<any[]>([])
const storeLoading = ref(false)
const currentDeptId = ref<number | undefined>()
const currentDeptName = ref('')
const deptDialog = ref(false)
const empDialog = ref(false)
const treeRef = ref()

/* ---------- 机构树面板宽度：可拖拽调整，双击复位，记住上次宽度 ---------- */
const TREE_DEFAULT = 300
const TREE_MIN = 200
const TREE_MAX = 620
const TREE_KEY = 'fc_org_tree_w'

function clampTreeWidth(w: number) {
  if (!Number.isFinite(w)) return TREE_DEFAULT
  return Math.min(TREE_MAX, Math.max(TREE_MIN, Math.round(w)))
}

const treeWidth = ref(clampTreeWidth(Number(localStorage.getItem(TREE_KEY) || TREE_DEFAULT)))

function startResize(e: MouseEvent) {
  e.preventDefault()
  const startX = e.clientX
  const startW = treeWidth.value
  document.body.classList.add('col-resizing')
  document.body.style.cursor = 'col-resize'
  document.body.style.userSelect = 'none'

  const onMove = (ev: MouseEvent) => {
    treeWidth.value = clampTreeWidth(startW + (ev.clientX - startX))
  }
  const onUp = () => {
    document.body.classList.remove('col-resizing')
    document.body.style.cursor = ''
    document.body.style.userSelect = ''
    localStorage.setItem(TREE_KEY, String(treeWidth.value))
    document.removeEventListener('mousemove', onMove)
    document.removeEventListener('mouseup', onUp)
  }
  document.addEventListener('mousemove', onMove)
  document.addEventListener('mouseup', onUp)
}

function resetTreeWidth() {
  treeWidth.value = TREE_DEFAULT
  localStorage.removeItem(TREE_KEY)
  ElMessage.info('机构树宽度已恢复默认')
}

const query = reactive<any>({ page: 1, pageSize: 10, keyword: '', role: '' })

const deptForm = reactive<any>({ id: 0, parentId: 0, name: '', code: '', enterpriseCode: 'DEMO', sort: 0, status: 1, remark: '' })
const empForm = reactive<any>({
  id: 0,
  username: '',
  name: '',
  employeeNo: '',
  mobile: '',
  email: '',
  password: '',
  deptId: undefined,
  position: '',
  enterpriseCode: 'DEMO',
  storeCode: '',
  positionCode: '',
  role: 'user',
  status: 1
})

function roleText(r: string) {
  return { super_admin: '超管', admin: '管理员', manager: '部门管理员', user: '员工' }[r] || r
}

function roleType(r: string) {
  return r === 'super_admin' ? 'danger' : r === 'admin' ? 'warning' : r === 'manager' ? 'primary' : 'info'
}

async function loadTree() {
  const res = await adminApi.orgTree()
  tree.value = res.list || []
}

function onNodeClick(data: any) {
  currentDeptId.value = data.id
  currentDeptName.value = data.name
  loadEmployees(1)
}

async function loadEmployees(page?: number) {
  if (page) query.page = page
  loading.value = true
  try {
    const res = await adminApi.employeeList({ ...query, deptId: currentDeptId.value })
    employees.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

function openDeptCreate(parentId: number) {
  Object.assign(deptForm, { id: 0, parentId, name: '', code: '', enterpriseCode: 'DEMO', sort: 0, status: 1, remark: '' })
  deptDialog.value = true
}

function openDeptEdit(d: any) {
  Object.assign(deptForm, {
    id: d.id,
    parentId: d.parentId,
    name: d.name,
    code: d.code,
    enterpriseCode: d.enterpriseCode || 'DEMO',
    sort: d.sort,
    status: d.status,
    remark: d.remark
  })
  deptDialog.value = true
}

async function saveDept() {
  if (!deptForm.name) {
    ElMessage.warning('请填写部门名称')
    return
  }
  saving.value = true
  try {
    const payload = { ...deptForm, parentId: deptForm.parentId || 0 }
    if (deptForm.id) await adminApi.updateDept(deptForm.id, payload)
    else await adminApi.createDept(payload)
    ElMessage.success('保存成功')
    deptDialog.value = false
    loadTree()
  } finally {
    saving.value = false
  }
}

async function removeDept(d: any) {
  try {
    await ElMessageBox.confirm(`确定删除部门「${d.name}」？`, '删除部门', { type: 'warning' })
  } catch {
    return
  }
  await adminApi.deleteDept(d.id)
  ElMessage.success('已删除')
  loadTree()
  loadEmployees(1)
}

function openEmpCreate() {
  Object.assign(empForm, {
    id: 0,
    username: '',
    name: '',
    employeeNo: '',
    mobile: '',
    email: '',
    password: '',
    deptId: currentDeptId.value,
    position: '',
    enterpriseCode: 'DEMO',
    storeCode: '',
    positionCode: '',
    role: 'user',
    status: 1
  })
  empDialog.value = true
}

function openEmpEdit(row: any) {
  if (!canManage(row)) {
    ElMessage.warning('无权修改该账号')
    return
  }
  Object.assign(empForm, {
    id: row.id,
    username: row.username,
    name: row.name,
    employeeNo: row.employeeNo,
    mobile: row.mobile,
    email: row.email,
    password: '',
    deptId: row.deptId,
    position: row.position,
    enterpriseCode: row.enterpriseCode || 'DEMO',
    storeCode: row.storeCode || '',
    positionCode: row.positionCode || '',
    role: row.role,
    status: row.status
  })
  empDialog.value = true
}

async function saveEmp() {
  if (!empForm.name || !empForm.username) {
    ElMessage.warning('请填写姓名与登录账号')
    return
  }
  saving.value = true
  try {
    const payload = { ...empForm, deptId: empForm.deptId || 0 }
    if (empForm.id) await adminApi.updateEmployee(empForm.id, payload)
    else await adminApi.createEmployee(payload)
    ElMessage.success('保存成功')
    empDialog.value = false
    loadTree()
    loadEmployees()
  } finally {
    saving.value = false
  }
}

/** 与后端 CanManageEmployee 对齐：超管可管所有人；管理员可管非超管；部门管理员只能管普通员工 */
function canManage(row: any) {
  const myRole = user.profile?.role || ''
  if (myRole === 'super_admin') return true
  if (row.role === 'super_admin') return false
  if (myRole === 'admin') return true
  if (myRole === 'manager') return row.role === 'user'
  return false
}

async function resetPwd(row: any) {
  if (!canManage(row)) {
    ElMessage.warning('无权重置该账号的密码')
    return
  }
  const { value } = await ElMessageBox.prompt(`为「${row.name}」设置新密码（留空则重置为 123456）`, '重置密码', {
    confirmButtonText: '确定',
    cancelButtonText: '取消'
  }).catch(() => ({ value: null } as any))
  if (value === null) return
  const res = await adminApi.resetPassword(row.id, value || '')
  ElNotification.success({ title: '密码已重置', message: `新密码：${res.password}`, duration: 6000 })
}

async function removeEmp(row: any) {
  if (!canManage(row)) {
    ElMessage.warning('无权停用该账号')
    return
  }
  try {
    await ElMessageBox.confirm(`确定停用员工「${row.name}」？`, '停用员工', { type: 'warning' })
  } catch {
    return
  }
  await adminApi.deleteEmployee(row.id)
  ElMessage.success('已停用')
  loadEmployees()
}

/* ---------- 企业微信通讯录同步（异步任务 + 进度条） ---------- */
const syncDialog = ref(false)
const syncRunning = ref(false)
const syncDisableMissing = ref(false)
const syncJob = ref<any>({ status: 'idle', percent: 0, phase: '', message: '', current: 0, total: 0 })
const syncHistory = ref(false)
let syncTimer: number | undefined

const progressStatus = computed(() => {
  if (syncJob.value.status === 'failed') return 'exception'
  if (syncJob.value.status === 'success') return 'success'
  return ''
})

function openSync() {
  syncDialog.value = true
  resumeSync()
}

async function startSync() {
  if (syncRunning.value) return
  syncRunning.value = true
  syncHistory.value = false
  try {
    const job = await adminApi.syncOrg(syncDisableMissing.value)
    if (job) syncJob.value = job
    pollSync()
  } catch (e) {
    syncRunning.value = false
  }
}

/* 打开弹窗时，若后台已有同步任务在跑，自动接上进度条 */
async function resumeSync() {
  try {
    const job = await adminApi.syncProgress()
    if (job && job.status && job.status !== 'idle') syncJob.value = job
    if (job && job.status === 'running') {
      syncHistory.value = false
      syncRunning.value = true
      pollSync()
    } else {
      syncHistory.value = true
    }
  } catch {
    /* 忽略 */
  }
}

function pollSync() {
  window.clearTimeout(syncTimer)
  syncTimer = window.setTimeout(async () => {
    try {
      const job = await adminApi.syncProgress()
      if (job) syncJob.value = job
      if (job && job.status === 'running') {
        pollSync()
        return
      }
      syncRunning.value = false
      if (job && job.status === 'success') {
        ElNotification.success({ title: '同步完成', message: job.message || '通讯录已同步', duration: 6000 })
        loadTree()
        loadEmployees(1)
        loadStoreOptions()
      } else if (job && job.status === 'failed') {
        ElNotification.error({ title: '同步失败', message: job.error || job.message || '请稍后重试', duration: 8000 })
      }
    } catch {
      syncRunning.value = false
    }
  }, 800)
}

onUnmounted(() => window.clearTimeout(syncTimer))

/** 远程搜索门店（编码 / 名称 / 城市），并把当前已选编码并入结果以回显 */
async function searchStores(keyword: string) {
  storeLoading.value = true
  try {
    const res = await adminApi.storeSearch((keyword || '').trim(), 30)
    let list = res.list || []
    const cur = (empForm.storeCode || '').trim()
    if (cur && !list.some((s: any) => s.code === cur)) {
      try {
        const one = await adminApi.storeList({ page: 1, pageSize: 1, keyword: cur })
        if (one.list && one.list[0]) list = [one.list[0], ...list]
      } catch {
        /* 忽略：回显失败不影响搜索 */
      }
    }
    storeOptions.value = list
  } catch {
    storeOptions.value = []
  } finally {
    storeLoading.value = false
  }
}

async function loadStoreOptions() {
  await searchStores('')
}

function exportAll() {
  adminApi.importExport()
}

function afterImport() {
  loadTree()
  loadEmployees()
  loadStoreOptions()
}

onMounted(async () => {
  await loadTree()
  loadEmployees(1)
  loadStoreOptions()
})
</script>

<style scoped>
.emp-empty {
  padding: 12px;
  text-align: center;
  font-size: 12px;
  color: var(--text-light);
}

.org-page {
  display: grid;
  grid-template-columns: var(--tree-w, 300px) 6px minmax(0, 1fr);
  gap: 14px;
  align-items: start;
}

/* 机构树与员工列表之间的拖拽分隔条 */
.splitter {
  position: relative;
  align-self: stretch;
  min-height: 120px;
  margin: 0 -4px;
  cursor: col-resize;
  border-radius: 3px;
  transition: background 0.15s;
}

.splitter::before {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  left: 50%;
  width: 2px;
  transform: translateX(-50%);
  background: transparent;
  border-radius: 2px;
  transition: background 0.15s;
}

.splitter:hover::before {
  background: var(--theme-color);
}

@media (max-width: 1000px) {
  .org-page {
    grid-template-columns: 1fr;
  }

  .splitter {
    display: none;
  }
}

.card-head {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.card-head .spacer {
  flex: 1;
}

.tree-node {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  width: 100%;
  padding-right: 4px;
}

.tree-node .node-ops {
  margin-top: 3px;
}

.node-label {
  flex: 1;
  min-width: 0;
  font-size: 13px;
  line-height: 1.35;
  /* 名称过长时最多折两行显示，仍放不下再省略；悬停 title 可看全名 */
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  white-space: normal;
  word-break: break-all;
}

/* 折行后节点行高自适应 */
.org-page :deep(.el-tree-node__content) {
  height: auto;
  min-height: 32px;
  padding: 3px 0;
  align-items: flex-start;
}

.org-page :deep(.el-tree-node__content > .el-tree-node__expand-icon) {
  margin-top: 5px;
}

.count {
  font-size: 10px;
  color: var(--text-light);
  margin-left: 4px;
  white-space: nowrap;
}

.node-code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 10px;
  color: #4338ca;
  background: #eef2ff;
  border-radius: 4px;
  padding: 0 4px;
  margin-left: 4px;
  white-space: nowrap;
}

.node-ops {
  display: flex;
  gap: 6px;
  opacity: 0;
  transition: opacity 0.15s;
  color: var(--text-light);
}

.tree-node:hover .node-ops {
  opacity: 1;
}

.c-main {
  font-size: 13px;
  font-weight: 500;
}

.c-sub {
  font-size: 11px;
  color: var(--text-light);
  margin-top: 2px;
}

.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}

/* ---------- 同步企微：进度条 ---------- */
.sync-box {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.sync-tip {
  background: #f7f9fc;
  border: 1px solid var(--border-color);
  border-radius: 10px;
  padding: 12px 14px;
  font-size: 12.5px;
  line-height: 1.7;
  color: var(--text-main);
}

.sync-tip p {
  margin: 0;
}

.sync-tip p + p {
  margin-top: 6px;
}

.sync-tip b {
  color: var(--text-strong, #111827);
}

.sync-check {
  font-size: 12.5px;
}

.sync-progress {
  border: 1px solid var(--border-color);
  border-radius: 10px;
  padding: 14px;
  background: #fff;
}

.sync-line {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 10px;
  font-size: 12.5px;
}

.sync-line .phase {
  font-weight: 600;
  color: var(--theme-color);
}

.sync-msg {
  margin-top: 6px;
  font-size: 12px;
  color: var(--text-light);
  word-break: break-all;
}

.sync-msg.is-error {
  color: #dc2626;
}

.sync-result {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px dashed var(--border-color);
  font-size: 12.5px;
  color: var(--text-main);
}

.sync-result b {
  color: var(--theme-color);
}
</style>
