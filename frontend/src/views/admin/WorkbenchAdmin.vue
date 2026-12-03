<template>
  <div class="wb-admin">
    <div class="pane-left pane">
      <div class="pane-head">
        <span class="p-title">分类</span>
        <el-button size="small" type="primary" plain @click="openCategoryDialog()">新增分类</el-button>
      </div>
      <div class="cat-list">
        <div class="cat-item" :class="{ active: filterCat === 0 }" @click="selectCat(0)">
          <span class="c-icon">🗂</span>
          <span class="c-name">全部入口</span>
          <span class="c-count">{{ data.apps.length }}</span>
        </div>
        <div
          v-for="(c, i) in data.categories"
          :key="c.id"
          class="cat-item"
          :class="{ active: filterCat === c.id, dragging: dragCat === c.id, off: c.status !== 1 }"
          draggable="true"
          @dragstart="onCatDragStart($event, c)"
          @dragover="onCatDragOver($event, c)"
          @dragend="saveCatSort"
          @click="selectCat(c.id)"
        >
          <span class="c-icon">
            <img v-if="isImg(c.icon)" :src="c.icon" alt="" />
            <template v-else>{{ c.icon || '📁' }}</template>
          </span>
          <span class="c-name">{{ c.name }}</span>
          <span class="c-count">{{ countOf(c.id) }}</span>
          <span class="c-ops">
            <el-button link size="small" @click.stop="openCategoryDialog(c)">编辑</el-button>
            <el-button link size="small" type="danger" @click.stop="removeCategory(c, i)">删除</el-button>
          </span>
        </div>
      </div>
      <p class="pane-tip">拖动分类可调整顺序；停用的分类在员工端不展示。</p>
    </div>

    <div class="pane-right pane">
      <div class="pane-head">
        <span class="p-title">
          入口
          <em v-if="filterCat" class="p-sub">{{ categoryName(filterCat) }}</em>
        </span>
        <div class="head-ops">
          <el-input v-model="keyword" placeholder="搜索名称 / 地址" clearable style="width: 190px" @keyup.enter="load" @clear="load" />
          <el-button @click="load">查询</el-button>
          <el-button @click="router.push('/admin/appearance')">工作台装修</el-button>
          <el-button type="primary" @click="openAppDialog()">新增入口</el-button>
        </div>
      </div>

      <div v-loading="loading" class="app-list">
        <div v-if="!visibleApps.length" class="empty-box">还没有入口，点「新增入口」添加</div>
        <div
          v-for="a in visibleApps"
          :key="a.id"
          class="app-row"
          :class="{ dragging: dragApp === a.id, off: a.status !== 1 }"
          draggable="true"
          @dragstart="onAppDragStart($event, a)"
          @dragover="onAppDragOver($event, a)"
          @dragend="saveAppSort"
        >
          <span class="handle">⋮⋮</span>
          <span class="a-icon" :style="{ background: a.color || '#1677ff' }">
            <img v-if="isImg(a.icon)" :src="a.icon" alt="" />
            <template v-else>{{ a.icon || (a.name || '?')[0] }}</template>
          </span>
          <div class="a-main">
            <div class="a-name">
              {{ a.name }}
              <el-tag v-if="a.openType === 'self'" size="small" effect="plain" type="info">本窗口</el-tag>
              <el-tag v-else size="small" effect="plain" type="info">新窗口</el-tag>
              <el-tag v-if="a.status !== 1" size="small" type="danger" effect="plain">已停用</el-tag>
            </div>
            <div class="a-url">{{ a.url }}</div>
            <div class="a-meta">
              <span class="m">{{ a.categoryName || '未分类' }}</span>
              <span class="m">可见范围：{{ scopeText(a) }}</span>
              <span class="m">授权参数：{{ a.authFields || 'userid,name,mobile,ts,sign' }}</span>
              <span class="m">点击 {{ a.clickCount || 0 }}</span>
              <span v-if="a.remark" class="m">{{ a.remark }}</span>
            </div>
          </div>
          <div class="a-ops">
            <el-switch
              :model-value="a.status === 1"
              size="small"
              @change="(v: any) => toggleStatus(a, !!v)"
            />
            <el-button link size="small" @click="openAppDialog(a)">编辑</el-button>
            <el-button link size="small" @click="preview(a)">预览地址</el-button>
            <el-button link size="small" type="danger" @click="removeApp(a)">删除</el-button>
          </div>
        </div>
      </div>
      <p class="pane-tip">拖动行可调整入口顺序（仅调整当前筛选下的顺序，按分类保存）。</p>
    </div>

    <!-- 分类弹窗 -->
    <el-dialog v-model="catDialog" :title="catForm.id ? '编辑分类' : '新增分类'" width="440px" align-center>
      <el-form label-width="88px" label-position="right">
        <el-form-item label="分类名称" required>
          <el-input v-model="catForm.name" placeholder="如：常用工具" maxlength="20" show-word-limit />
        </el-form-item>
        <el-form-item label="图标">
          <el-input v-model="catForm.icon" placeholder="emoji（如 🧰）或图片地址" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="catForm.sort" :min="0" :max="999" />
          <span class="form-tip">数字越小越靠前</span>
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="catForm.enabled" active-text="启用" inactive-text="停用" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="catForm.remark" placeholder="可选" maxlength="60" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="catDialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveCategory">保存</el-button>
      </template>
    </el-dialog>

    <!-- 入口弹窗 -->
    <el-dialog v-model="appDialog" :title="appForm.id ? '编辑入口' : '新增入口'" width="560px" align-center>
      <el-form label-width="96px" label-position="right">
        <el-form-item label="所属分类" required>
          <el-select v-model="appForm.categoryId" placeholder="请选择分类" style="width: 100%">
            <el-option v-for="c in data.categories" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="入口名称" required>
          <el-input v-model="appForm.name" placeholder="如：待办表单" maxlength="20" show-word-limit />
        </el-form-item>
        <el-form-item label="图标">
          <div class="icon-row">
            <span class="a-icon" :style="{ background: appForm.color || '#1677ff' }">
              <img v-if="isImg(appForm.icon)" :src="appForm.icon" alt="" />
              <template v-else>{{ appForm.icon || (appForm.name || '?')[0] }}</template>
            </span>
            <el-input v-model="appForm.icon" placeholder="emoji（如 📝）或上传图片" style="flex: 1" />
            <el-upload :show-file-list="false" :auto-upload="false" accept="image/*" :on-change="onIconPick">
              <el-button>上传图片</el-button>
            </el-upload>
            <el-color-picker v-model="appForm.color" :predefine="colors" />
          </div>
        </el-form-item>
        <el-form-item label="入口地址" required>
          <el-input v-model="appForm.url" placeholder="https://example.com/app  或  /#/forms" />
          <div class="form-tip">
            站内地址以 / 开头（如 /#/forms）；外部地址以 http(s):// 开头。可用占位符
            <code>{userid}</code> <code>{name}</code> <code>{mobile}</code> <code>{dept}</code>，打开时会替换。
          </div>
        </el-form-item>
        <el-form-item label="授权参数">
          <el-checkbox-group v-model="authFields">
            <el-checkbox v-for="f in authOptions" :key="f.value" :value="f.value" :label="f.value">
              {{ f.label }}
            </el-checkbox>
          </el-checkbox-group>
          <div class="form-tip">
            打开外部地址时自动追加到 URL 后面（工号取「工号」，为空时用用户名；sign 为 HMAC 签名，便于对方系统校验）。
          </div>
        </el-form-item>
        <el-form-item label="打开方式">
          <el-radio-group v-model="appForm.openType">
            <el-radio value="blank">新窗口</el-radio>
            <el-radio value="self">当前窗口</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="绑定模块">
          <el-select v-model="appForm.moduleKey" clearable placeholder="不绑定（始终显示）" style="width: 100%">
            <el-option v-for="m in moduleOptions" :key="m.key" :value="m.key" :label="`${m.icon || '📦'} ${m.name}（${m.key}）`" />
          </el-select>
          <div class="form-tip">绑定插件模块后，模块被停用或当前人无该模块权限时，这个入口会自动隐藏。</div>
        </el-form-item>
        <el-form-item label="可见范围">
          <el-radio-group v-model="appForm.scopeType">
            <el-radio value="all">全部成员</el-radio>
            <el-radio value="dept">指定部门</el-radio>
            <el-radio value="employee">指定人员</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="appForm.scopeType === 'dept'" label="可见部门">
          <el-tree-select
            v-model="appForm.scopeDeptIds"
            :data="deptTree"
            multiple
            show-checkbox
            check-strictly
            default-expand-all
            node-key="id"
            :props="{ label: 'name', children: 'children' }"
            collapse-tags
            collapse-tags-tooltip
            placeholder="勾选部门（自动包含其下级部门）"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item v-if="appForm.scopeType === 'employee'" label="可见人员">
          <el-select
            v-model="appForm.scopeEmployeeIds"
            multiple
            filterable
            remote
            :remote-method="searchEmployees"
            :loading="empLoading"
            collapse-tags
            collapse-tags-tooltip
            placeholder="输入姓名 / 工号搜索成员"
            style="width: 100%"
            @visible-change="(v: boolean) => v && !employees.length && searchEmployees('')"
          >
            <el-option
              v-for="e in employees"
              :key="e.id"
              :label="`${e.name}（${e.employeeNo || e.username}）`"
              :value="e.id"
            />
            <div v-if="!empLoading && !employees.length" class="emp-empty">未搜索到成员</div>
          </el-select>
        </el-form-item>
        <el-form-item v-if="appForm.scopeType !== 'all'" label=" ">
          <div class="form-tip">
            仅勾选的部门 / 人员能看到这个入口；管理员与超级管理员始终可见。
          </div>
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="appForm.sort" :min="0" :max="999" />
          <span class="form-tip">同分类内数字越小越靠前</span>
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="appForm.enabled" active-text="启用" inactive-text="停用" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="appForm.remark" placeholder="可选，员工端不展示" maxlength="60" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="appDialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveApp">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi, workbenchApi, formApi } from '@/api'
import { useAppStore } from '@/stores/app'
import type { WorkbenchApp, PluginModule } from '@/types'

interface Category {
  id: number
  name: string
  icon: string
  sort: number
  status: number
  remark: string
}

const colors = ['#1677ff', '#16a34a', '#f59e0b', '#7c3aed', '#0ea5e9', '#ef4444', '#0f766e', '#475569']
const authOptions = [
  { value: 'userid', label: 'userid（工号）' },
  { value: 'name', label: 'name（姓名）' },
  { value: 'mobile', label: 'mobile（手机号）' },
  { value: 'dept', label: 'dept（部门名）' },
  { value: 'deptid', label: 'deptid（部门ID）' },
  { value: 'ts', label: 'ts（时间戳）' },
  { value: 'sign', label: 'sign（签名）' }
]

const loading = ref(false)
const saving = ref(false)
const keyword = ref('')
const filterCat = ref(0)
const appStore = useAppStore()
const router = useRouter()
/** 可绑定的插件模块（入口绑定模块后，模块停用/无权时自动隐藏） */
const moduleOptions = computed<PluginModule[]>(() => appStore.modules)
const data = reactive<{ categories: Category[]; apps: WorkbenchApp[] }>({ categories: [], apps: [] })

const visibleApps = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return data.apps.filter((a) => {
    if (filterCat.value && a.categoryId !== filterCat.value) return false
    if (!kw) return true
    return [a.name, a.url, a.categoryName, a.remark].some((v) => (v || '').toLowerCase().includes(kw))
  })
})

const isImg = (v: string) => /^(https?:)?\//.test(v || '')
const countOf = (id: number) => data.apps.filter((a) => a.categoryId === id).length
const categoryName = (id: number) => data.categories.find((c) => c.id === id)?.name || ''

async function load() {
  loading.value = true
  try {
    const res = await adminApi.workbenchList({ keyword: keyword.value.trim() || undefined })
    data.categories = res.categories || []
    data.apps = res.apps || []
  } catch (e: any) {
    ElMessage.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

function selectCat(id: number) {
  filterCat.value = id
}

/* ---------------- 分类 ---------------- */
const catDialog = ref(false)
const catForm = reactive({ id: 0, name: '', icon: '', sort: 0, enabled: true, remark: '' })

function openCategoryDialog(c?: Category) {
  catForm.id = c?.id || 0
  catForm.name = c?.name || ''
  catForm.icon = c?.icon || ''
  catForm.sort = c?.sort ?? data.categories.length + 1
  catForm.enabled = c ? c.status === 1 : true
  catForm.remark = c?.remark || ''
  catDialog.value = true
}

async function saveCategory() {
  if (!catForm.name.trim()) return ElMessage.warning('请填写分类名称')
  saving.value = true
  try {
    const payload = {
      name: catForm.name.trim(),
      icon: catForm.icon.trim(),
      sort: catForm.sort,
      status: catForm.enabled ? 1 : 0,
      remark: catForm.remark.trim()
    }
    if (catForm.id) await adminApi.updateWorkbenchCategory(catForm.id, payload)
    else await adminApi.createWorkbenchCategory(payload)
    ElMessage.success('已保存')
    catDialog.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function removeCategory(c: Category, _i: number) {
  try {
    await ElMessageBox.confirm(`确定删除分类「${c.name}」吗？该分类下有入口时无法删除。`, '提示', { type: 'warning' })
  } catch {
    return
  }
  try {
    await adminApi.deleteWorkbenchCategory(c.id)
    ElMessage.success('分类已删除')
    if (filterCat.value === c.id) filterCat.value = 0
    await load()
  } catch (e: any) {
    ElMessage.error(e?.message || '删除失败')
  }
}

/* ---------------- 入口 ---------------- */
const appDialog = ref(false)
const authFields = ref<string[]>([])
const deptTree = ref<any[]>([])
const employees = ref<any[]>([])
const empLoading = ref(false)
const appForm = reactive({
  id: 0,
  categoryId: 0,
  name: '',
  icon: '',
  color: '#1677ff',
  url: '',
  openType: 'blank',
  moduleKey: '',
  scopeType: 'all',
  scopeDeptIds: [] as number[],
  scopeEmployeeIds: [] as number[],
  sort: 0,
  enabled: true,
  remark: ''
})

const scopeText = (a: WorkbenchApp) => {
  if (a.scopeType === 'dept') {
    const n = splitIds(a.scopeDeptIds).length
    return n ? `指定部门 ${n} 个` : '指定部门（未选择）'
  }
  if (a.scopeType === 'employee') {
    const n = splitIds(a.scopeEmployeeIds).length
    return n ? `指定人员 ${n} 人` : '指定人员（未选择）'
  }
  return '全部成员'
}
const splitIds = (csv?: string) =>
  (csv || '')
    .split(',')
    .map((v) => Number(v.trim()))
    .filter((v) => !!v)

async function loadScopeOptions() {
  if (!deptTree.value.length) {
    try {
      const res = await adminApi.orgTree()
      deptTree.value = res.list || []
    } catch {
      /* 忽略：不影响其他字段编辑 */
    }
  }
  // 编辑已有入口时，按其已选 ids 回显人员姓名
  if (appForm.scopeEmployeeIds.length) {
    await searchEmployees('')
  } else if (!employees.value.length) {
    await searchEmployees('')
  }
}

/** 远程搜索成员（按姓名 / 工号 / 手机号）；已选项通过 ids 回显，避免找不到名字 */
async function searchEmployees(keyword: string) {
  empLoading.value = true
  try {
    const res = await adminApi.employeeList({
      page: 1,
      pageSize: 30,
      keyword: (keyword || '').trim(),
      ids: appForm.scopeEmployeeIds.join(',') || undefined
    })
    employees.value = res.list || []
  } catch {
    employees.value = []
  } finally {
    empLoading.value = false
  }
}

function openAppDialog(a?: WorkbenchApp) {
  appForm.id = a?.id || 0
  appForm.categoryId = a?.categoryId || filterCat.value || data.categories[0]?.id || 0
  appForm.name = a?.name || ''
  appForm.icon = a?.icon || ''
  appForm.color = a?.color || '#1677ff'
  appForm.url = a?.url || ''
  appForm.openType = a?.openType || 'blank'
  appForm.moduleKey = a?.moduleKey || ''
  appForm.scopeType = a?.scopeType || 'all'
  appForm.scopeDeptIds = splitIds(a?.scopeDeptIds)
  appForm.scopeEmployeeIds = splitIds(a?.scopeEmployeeIds)
  appForm.sort = a?.sort ?? visibleApps.value.length + 1
  appForm.enabled = a ? a.status === 1 : true
  appForm.remark = a?.remark || ''
  authFields.value = (a?.authFields || 'userid,name,mobile,ts,sign').split(',').filter(Boolean)
  appDialog.value = true
  // 赋值后再加载选项：编辑时按已选 ids 回显人员姓名
  loadScopeOptions()
}

async function onIconPick(file: any) {
  const raw = file?.raw as File | undefined
  if (!raw) return
  if (raw.size > 2 * 1024 * 1024) return ElMessage.warning('图标请小于 2MB')
  try {
    const res = await formApi.upload(raw)
    const url = res?.url || res?.path || ''
    if (url) {
      appForm.icon = url
      ElMessage.success('图标已上传')
    }
  } catch (e: any) {
    ElMessage.error(e?.message || '上传失败')
  }
}

async function saveApp() {
  if (!appForm.categoryId) return ElMessage.warning('请选择分类')
  if (!appForm.name.trim()) return ElMessage.warning('请填写入口名称')
  if (!appForm.url.trim()) return ElMessage.warning('请填写入口地址')
  if (appForm.scopeType === 'dept' && !appForm.scopeDeptIds.length) {
    return ElMessage.warning('可见范围选择「指定部门」时，请至少勾选一个部门')
  }
  if (appForm.scopeType === 'employee' && !appForm.scopeEmployeeIds.length) {
    return ElMessage.warning('可见范围选择「指定人员」时，请至少选择一名成员')
  }
  saving.value = true
  try {
    const payload = {
      categoryId: appForm.categoryId,
      name: appForm.name.trim(),
      icon: appForm.icon.trim(),
      color: appForm.color || '#1677ff',
      url: appForm.url.trim(),
      openType: appForm.openType,
      moduleKey: appForm.moduleKey || '',
      authFields: authFields.value.join(','),
      scopeType: appForm.scopeType,
      scopeDeptIds: appForm.scopeType === 'dept' ? appForm.scopeDeptIds.join(',') : '',
      scopeEmployeeIds: appForm.scopeType === 'employee' ? appForm.scopeEmployeeIds.join(',') : '',
      sort: appForm.sort,
      status: appForm.enabled ? 1 : 0,
      remark: appForm.remark.trim()
    }
    if (appForm.id) await adminApi.updateWorkbenchApp(appForm.id, payload)
    else await adminApi.createWorkbenchApp(payload)
    ElMessage.success('已保存')
    appDialog.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function toggleStatus(a: WorkbenchApp, enabled: boolean) {
  try {
    await adminApi.updateWorkbenchApp(a.id, {
      categoryId: a.categoryId,
      name: a.name,
      icon: a.icon,
      color: a.color,
      url: a.url,
      openType: a.openType,
      moduleKey: a.moduleKey || '',
      authFields: a.authFields,
      scopeType: a.scopeType,
      scopeDeptIds: a.scopeDeptIds,
      scopeEmployeeIds: a.scopeEmployeeIds,
      sort: a.sort,
      status: enabled ? 1 : 0,
      remark: a.remark
    })
    a.status = enabled ? 1 : 0
    ElMessage.success(enabled ? '已启用' : '已停用')
  } catch (e: any) {
    ElMessage.error(e?.message || '操作失败')
  }
}

async function removeApp(a: WorkbenchApp) {
  try {
    await ElMessageBox.confirm(`确定删除入口「${a.name}」吗？`, '提示', { type: 'warning' })
  } catch {
    return
  }
  try {
    await adminApi.deleteWorkbenchApp(a.id)
    ElMessage.success('入口已删除')
    await load()
  } catch (e: any) {
    ElMessage.error(e?.message || '删除失败')
  }
}

/** 预览：真实打开一次（含授权参数），便于确认地址是否正确 */
async function preview(a: WorkbenchApp) {
  try {
    const res = await workbenchApi.open(a.id)
    window.open(res.url, '_blank', 'noopener')
  } catch (e: any) {
    ElMessage.error(e?.message || '预览失败')
  }
}

/* ---------------- 拖动排序 ---------------- */
const dragCat = ref<number | null>(null)
const dragApp = ref<number | null>(null)

function onCatDragStart(e: DragEvent, c: Category) {
  dragCat.value = c.id
  e.dataTransfer?.setData('text/plain', String(c.id))
}

function onCatDragOver(e: DragEvent, c: Category) {
  e.preventDefault()
  if (!dragCat.value || dragCat.value === c.id) return
  const from = data.categories.findIndex((x) => x.id === dragCat.value)
  const to = data.categories.findIndex((x) => x.id === c.id)
  if (from < 0 || to < 0) return
  const [moved] = data.categories.splice(from, 1)
  data.categories.splice(to, 0, moved)
}

async function saveCatSort() {
  if (!dragCat.value) return
  dragCat.value = null
  try {
    await adminApi.sortWorkbenchCategories(data.categories.map((c, i) => ({ id: c.id, sort: i + 1 })))
    ElMessage.success('分类顺序已保存')
  } catch (e: any) {
    ElMessage.error(e?.message || '排序保存失败')
  }
}

function onAppDragStart(e: DragEvent, a: WorkbenchApp) {
  dragApp.value = a.id
  e.dataTransfer?.setData('text/plain', String(a.id))
}

function onAppDragOver(e: DragEvent, a: WorkbenchApp) {
  e.preventDefault()
  if (!dragApp.value || dragApp.value === a.id) return
  const list = visibleApps.value
  const from = list.findIndex((x) => x.id === dragApp.value)
  const to = list.findIndex((x) => x.id === a.id)
  if (from < 0 || to < 0) return
  const moved = list[from]
  // 同步到 data.apps 的顺序：按可见列表重排该分类
  const movedGlobal = data.apps.findIndex((x) => x.id === moved.id)
  const targetGlobal = data.apps.findIndex((x) => x.id === a.id)
  if (movedGlobal < 0 || targetGlobal < 0) return
  data.apps.splice(from === -1 ? 0 : movedGlobal, 1)
  data.apps.splice(targetGlobal, 0, moved)
}

async function saveAppSort() {
  if (!dragApp.value) return
  dragApp.value = null
  // 按分类重排 sort
  const byCat = new Map<number, WorkbenchApp[]>()
  data.apps.forEach((a) => {
    const list = byCat.get(a.categoryId) || []
    list.push(a)
    byCat.set(a.categoryId, list)
  })
  const items: any[] = []
  byCat.forEach((list, catId) => {
    list.forEach((a, i) => {
      a.sort = i + 1
      items.push({ id: a.id, sort: i + 1, categoryId: catId })
    })
  })
  try {
    await adminApi.sortWorkbenchApps(items)
    ElMessage.success('入口顺序已保存')
  } catch (e: any) {
    ElMessage.error(e?.message || '排序保存失败')
  }
}

onMounted(() => {
  appStore.loadModules()
  load()
})
</script>

<style scoped>
.emp-empty {
  padding: 12px 12px;
  text-align: center;
  font-size: 12px;
  color: var(--text-light);
}

.wb-admin {
  display: grid;
  grid-template-columns: 268px minmax(0, 1fr);
  gap: 14px;
  align-items: start;
}

@media (max-width: 1000px) {
  .wb-admin {
    grid-template-columns: 1fr;
  }
}

.pane {
  background: #fff;
  border-radius: 12px;
  padding: 14px 14px 10px;
  box-shadow: 0 2px 10px rgba(20, 60, 130, 0.04);
}

.pane-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
}

.p-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
}

.p-sub {
  font-style: normal;
  font-size: 12px;
  font-weight: 400;
  color: var(--text-light);
  margin-left: 6px;
}

.head-ops {
  display: flex;
  align-items: center;
  gap: 8px;
}

.cat-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.cat-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 9px;
  cursor: pointer;
  font-size: 13px;
  color: var(--text-main);
  transition: background 0.15s;
}

.cat-item:hover {
  background: #f5f7fb;
}

.cat-item.active {
  background: rgba(22, 119, 255, 0.09);
  color: var(--theme-color);
  font-weight: 600;
}

.cat-item.dragging {
  opacity: 0.5;
}

.cat-item.off .c-name {
  color: #9ca3af;
  text-decoration: line-through;
}

.c-icon {
  width: 20px;
  text-align: center;
  font-size: 15px;
}

.c-icon img {
  width: 16px;
  height: 16px;
  border-radius: 4px;
  object-fit: cover;
}

.c-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.c-count {
  font-size: 11px;
  color: var(--text-light);
}

.c-ops {
  display: none;
  gap: 2px;
}

.cat-item:hover .c-ops,
.cat-item.active .c-ops {
  display: inline-flex;
}

.pane-tip {
  margin: 10px 0 4px;
  font-size: 11.5px;
  color: var(--text-light);
}

.app-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-height: 80px;
}

.app-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid #eef1f6;
  border-radius: 10px;
  background: #fff;
  transition: box-shadow 0.15s, border-color 0.15s;
}

.app-row:hover {
  border-color: #dbe6ff;
  box-shadow: 0 3px 12px rgba(20, 60, 130, 0.06);
}

.app-row.dragging {
  opacity: 0.5;
}

.app-row.off {
  background: #fafafa;
}

.handle {
  cursor: grab;
  color: #cbd5e1;
  font-size: 13px;
  line-height: 1;
  user-select: none;
}

.a-icon {
  width: 38px;
  height: 38px;
  border-radius: 10px;
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 17px;
  overflow: hidden;
}

.a-icon img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.a-main {
  flex: 1;
  min-width: 0;
}

.a-name {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--text-main);
}

.a-url {
  font-size: 11.5px;
  color: #64748b;
  word-break: break-all;
  margin-top: 2px;
}

.a-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 4px;
}

.a-meta .m {
  font-size: 11px;
  color: var(--text-light);
}

.a-ops {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: none;
}

.icon-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}

.form-tip {
  width: 100%;
  font-size: 11.5px;
  color: var(--text-light);
  line-height: 1.6;
  margin-top: 4px;
}

.form-tip code {
  background: #f1f5f9;
  border-radius: 4px;
  padding: 1px 4px;
  font-size: 11px;
}

.empty-box {
  padding: 26px 0;
  text-align: center;
  color: var(--text-light);
  font-size: 12.5px;
}
</style>
