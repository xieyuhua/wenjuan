<template>
  <div class="plugin-page">
    <div class="tip-bar">
      <el-icon class="tip-icon"><InfoFilled /></el-icon>
      <div class="tip-text">
        业务模块按「插件」拆分：表单中心是第一个插件，后续新需求只要新增一个模块（页面地址 + 接口前缀），
        已有模块的交互和代码不受影响。可见范围可按<strong>组织架构 / 部门 / 工号</strong>配置，管理员与超级管理员始终可用。
      </div>
    </div>

    <div v-loading="loading" class="mod-grid">
      <div v-for="m in list" :key="m.id" class="mod-card" :class="{ off: m.status !== 1 }">
        <div class="mod-head">
          <div class="mod-icon">{{ m.icon || '📦' }}</div>
          <div class="mod-title">
            <div class="n">
              {{ m.name }}
              <span class="key-chip">{{ m.key }}</span>
              <el-tag v-if="m.builtin" size="small" type="info" effect="plain">内置</el-tag>
              <el-tag v-if="m.status !== 1" size="small" type="danger" effect="plain">已停用</el-tag>
            </div>
            <div class="v">v{{ m.version || '1.0.0' }} · 可见范围：{{ scopeText(m) }}</div>
          </div>
          <el-switch :model-value="m.status === 1" @change="(v: any) => toggleStatus(m, v)" />
        </div>
        <div class="mod-desc">{{ m.description || '—' }}</div>
        <div class="mod-stat">
          <span>管理端菜单 <b>{{ (m.menus || []).length }}</b> 个</span>
          <span>工作台入口 <b>{{ boundCount(m.key) }}</b> 个</span>
          <span v-if="m.scopeType === 'dept'">覆盖部门 <b>{{ splitIds(m.scopeDeptIds).length }}</b> 个</span>
          <span v-else-if="m.scopeType === 'employee'">授权成员 <b>{{ splitIds(m.scopeEmployeeIds).length }}</b> 人</span>
          <span v-else>全员开放</span>
        </div>
        <div v-if="(m.menus || []).length" class="mod-menus">
          <span class="mm-label">菜单</span>
          <span v-for="x in m.menus" :key="x.path" class="mm-item">{{ x.title }}</span>
        </div>
        <div class="mod-foot">
          <span class="mod-meta">排序 {{ m.sort }}</span>
          <div class="mod-ops">
            <el-button link type="primary" @click="openEdit(m)">可见范围 / 编辑</el-button>
          </div>
        </div>
      </div>
      <el-empty v-if="!loading && !list.length" description="暂无模块" />
    </div>

    <div class="future">
      <div class="f-title"><el-icon><Plus /></el-icon> 新增一个插件要做什么</div>
      <ol class="f-list">
        <li>后端新增一组接口，统一挂在固定前缀下（如 <code>/api/xxx</code> 与 <code>/api/admin/xxx</code>）。</li>
        <li>在 <code>internal/handler/plugin_gate.go</code> 的前缀映射里登记该前缀 → 模块标识，即刻受模块开关与可见范围约束。</li>
        <li>种子/迁移里插入一条模块记录（<code>key</code> 唯一，如 <code>report</code>），后台即可配置可见范围。</li>
        <li>
          在下方「模块设置」的<strong>管理端菜单</strong>里填菜单名称 + 路由地址 + 图标 + 排序，
          左侧导航就会出现「模块名 → 菜单」的二级菜单，无需改代码。
        </li>
        <li>工作台新增入口时把「绑定模块」选成该模块，模块停用或无权时入口自动隐藏。</li>
      </ol>
    </div>

    <el-dialog v-model="editVisible" title="模块设置" width="min(780px, 92vw)">
      <el-form :model="form" label-width="96px" class="mod-form">
        <el-form-item label="模块标识">
          <el-input v-model="form.key" disabled />
        </el-form-item>
        <el-form-item label="模块名称">
          <el-input v-model="form.name" maxlength="32" placeholder="如：表单中心" />
        </el-form-item>
        <el-form-item label="图标">
          <el-input v-model="form.icon" placeholder="emoji 或图片地址，如 📝" />
        </el-form-item>
        <el-form-item label="版本">
          <el-input v-model="form.version" placeholder="1.0.0" style="width: 140px" />
          <span class="inline-tip">排序</span>
          <el-input-number v-model="form.sort" :min="0" :max="999" controls-position="right" style="width: 110px" />
        </el-form-item>
        <el-form-item label="模块说明">
          <el-input v-model="form.description" type="textarea" :rows="2" maxlength="120" show-word-limit />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" active-text="启用" inactive-text="停用" />
        </el-form-item>
        <el-form-item label="可见范围">
          <el-radio-group v-model="form.scopeType">
            <el-radio value="all">全部成员</el-radio>
            <el-radio value="dept">指定部门</el-radio>
            <el-radio value="employee">指定人员</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="form.scopeType === 'dept'" label="可见部门">
          <el-tree-select
            v-model="form.scopeDeptIds"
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
        <el-form-item v-if="form.scopeType === 'employee'" label="可见人员">
          <el-select
            v-model="form.scopeEmployeeIds"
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
              :value="e.id"
              :label="`${e.name}（${e.employeeNo || e.username}）`"
            />
            <div v-if="!empLoading && !employees.length" class="emp-empty">未搜索到成员</div>
          </el-select>
        </el-form-item>
        <div class="scope-tip">仅勾选的部门 / 人员能使用这个模块；管理员与超级管理员始终可用。</div>
        <el-form-item label="管理端菜单">
          <div class="menu-editor">
            <div class="me-head">
              <span>菜单名称</span><span>路由地址</span><span>图标</span><span>排序</span><span></span>
            </div>
            <div v-for="(x, i) in form.menus" :key="i" class="me-row">
              <el-input v-model="x.title" maxlength="16" placeholder="概览" />
              <el-select v-model="x.path" filterable allow-create default-first-option placeholder="/admin/forms">
                <el-option v-for="p in routeOptions" :key="p" :value="p" :label="p" />
              </el-select>
              <el-select v-model="x.icon" placeholder="图标">
                <el-option v-for="ic in iconOptions" :key="ic.value" :value="ic.value" :label="ic.label">
                  <span class="opt-icon"><el-icon><component :is="ic.comp" /></el-icon></span>
                  <span>{{ ic.label }}</span>
                </el-option>
              </el-select>
              <el-input-number v-model="x.sort" :min="0" :max="999" controls-position="right" />
              <el-button link type="danger" @click="form.menus.splice(i, 1)">删除</el-button>
            </div>
            <div class="me-actions">
              <el-button link type="primary" @click="addMenu">+ 添加菜单</el-button>
              <span class="me-tip">
                这些菜单以「{{ form.name || '模块名' }} → 菜单」的二级菜单出现在左侧导航，按排序从小到大；
                模块停用或当前人无权限时整组隐藏。
              </span>
            </div>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { InfoFilled, Plus, DataBoard, Document, Tickets, Shop, OfficeBuilding, Brush, Box, Setting, Memo, Calendar } from '@element-plus/icons-vue'
import { adminApi } from '@/api'
import { useAppStore } from '@/stores/app'
import type { PluginModule } from '@/types'

const app = useAppStore()
const loading = ref(false)
const saving = ref(false)
const list = ref<PluginModule[]>([])
const wbApps = ref<any[]>([])
const deptTree = ref<any[]>([])
const employees = ref<any[]>([])
const empLoading = ref(false)
const editVisible = ref(false)
const form = ref<any>({})

const SCOPE_TEXT: Record<string, string> = { all: '全部成员', dept: '指定部门', employee: '指定人员' }

/** 可选的左侧菜单图标（与 AdminLayout 的图标映射保持一致） */
const iconOptions = [
  { value: 'DataBoard', label: '概览', comp: DataBoard },
  { value: 'Document', label: '文档', comp: Document },
  { value: 'Tickets', label: '记录', comp: Tickets },
  { value: 'Shop', label: '门店', comp: Shop },
  { value: 'OfficeBuilding', label: '组织', comp: OfficeBuilding },
  { value: 'Brush', label: '装修', comp: Brush },
  { value: 'Box', label: '插件', comp: Box },
  { value: 'Setting', label: '设置', comp: Setting },
  { value: 'Memo', label: '日志', comp: Memo },
  { value: 'Calendar', label: '日历', comp: Calendar }
]

/** 已存在的前端后台路由（可直接选，也可手填） */
const routeOptions = [
  '/admin/dashboard',
  '/admin/forms',
  '/admin/submissions',
  '/admin/stores',
  '/admin/org',
  '/admin/appearance',
  '/admin/workbench',
  '/admin/booking/shifts',
  '/admin/booking/orders',
  '/admin/plugins',
  '/admin/settings',
  '/admin/logs'
]

function addMenu() {
  const menus = form.value.menus || (form.value.menus = [])
  menus.push({ title: '', path: '', icon: 'Document', sort: menus.length + 1 })
}

function scopeText(m: PluginModule) {
  if (m.scopeType === 'dept') return `指定部门 ${splitIds(m.scopeDeptIds).length} 个`
  if (m.scopeType === 'employee') return `指定人员 ${splitIds(m.scopeEmployeeIds).length} 人`
  return '全部成员'
}

function splitIds(csv?: string) {
  return (csv || '')
    .split(',')
    .map((x) => Number(x))
    .filter((x) => !!x)
}

/** 工作台里绑定到该模块的入口数量 */
function boundCount(key: string) {
  return wbApps.value.filter((a) => a.moduleKey === key).length
}

async function load() {
  loading.value = true
  try {
    const res = await adminApi.plugins()
    list.value = res.list || []
  } catch (e: any) {
    ElMessage.error(e?.message || '模块加载失败')
  } finally {
    loading.value = false
  }
  try {
    const wb = await adminApi.workbenchList()
    wbApps.value = wb.apps || []
  } catch {
    wbApps.value = []
  }
}

async function loadScopeOptions() {
  if (!deptTree.value.length) {
    try {
      const res = await adminApi.orgTree()
      deptTree.value = res.list || []
    } catch {
      /* ignore */
    }
  }
  await searchEmployees('')
}

/** 远程搜索成员（按姓名 / 工号 / 手机号）；已选项通过 ids 回显，避免找不到名字 */
async function searchEmployees(keyword: string) {
  empLoading.value = true
  try {
    const res = await adminApi.employeeList({
      page: 1,
      pageSize: 30,
      keyword: (keyword || '').trim(),
      ids: (form.value.scopeEmployeeIds || []).join(',') || undefined
    })
    employees.value = res.list || []
  } catch {
    employees.value = []
  } finally {
    empLoading.value = false
  }
}

function openEdit(m: PluginModule) {
  form.value = {
    id: m.id,
    key: m.key,
    name: m.name,
    icon: m.icon,
    version: m.version,
    sort: m.sort,
    status: m.status,
    description: m.description,
    scopeType: m.scopeType || 'all',
    scopeDeptIds: splitIds(m.scopeDeptIds),
    scopeEmployeeIds: splitIds(m.scopeEmployeeIds),
    menus: (m.menus || []).map((x) => ({ ...x }))
  }
  editVisible.value = true
  // 赋值后再加载：按已选 ids 回显人员姓名
  loadScopeOptions()
}

function payload(m: any) {
  return {
    name: m.name,
    icon: m.icon,
    version: m.version,
    sort: m.sort,
    status: m.status,
    description: m.description,
    scopeType: m.scopeType,
    scopeDeptIds: (m.scopeDeptIds || []).join(','),
    scopeEmployeeIds: (m.scopeEmployeeIds || []).join(','),
    menus: (m.menus || [])
      .filter((x: any) => (x.title || '').trim() && (x.path || '').trim())
      .map((x: any, i: number) => ({
        title: String(x.title).trim(),
        path: String(x.path).trim(),
        icon: x.icon || '',
        sort: Number(x.sort) || i + 1
      }))
  }
}

async function save() {
  const f = form.value
  if (f.scopeType === 'dept' && !(f.scopeDeptIds || []).length) {
    ElMessage.warning('可见范围选择「指定部门」时，请至少勾选一个部门')
    return
  }
  if (f.scopeType === 'employee' && !(f.scopeEmployeeIds || []).length) {
    ElMessage.warning('可见范围选择「指定人员」时，请至少选择一名成员')
    return
  }
  const bad = (f.menus || []).find((x: any) => (x.path || '').trim() && !String(x.path).trim().startsWith('/'))
  if (bad) {
    ElMessage.warning('菜单路由地址必须以 / 开头，如 /admin/forms')
    return
  }
  saving.value = true
  try {
    await adminApi.updatePlugin(f.id, payload(f))
    ElMessage.success('模块已更新')
    editVisible.value = false
    await load()
    await app.loadModules(true)
  } catch (e: any) {
    ElMessage.error(e?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function toggleStatus(m: PluginModule, v: any) {
  const next = v ? 1 : 0
  const body = payload({ ...m, status: next })
  try {
    await adminApi.updatePlugin(m.id!, body)
    m.status = next
    ElMessage.success(next ? '模块已启用' : '模块已停用')
    await app.loadModules(true)
  } catch (e: any) {
    ElMessage.error(e?.message || '操作失败')
  }
}

onMounted(load)
</script>

<style scoped>
.emp-empty {
  padding: 12px 12px;
  text-align: center;
  font-size: 12px;
  color: var(--text-light);
}

.plugin-page {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.tip-bar {
  display: flex;
  gap: 10px;
  align-items: flex-start;
  padding: 12px 14px;
  border-radius: 12px;
  background: #eff6ff;
  border: 1px solid #dbeafe;
  color: #1e40af;
  font-size: 13px;
  line-height: 1.7;
}

.tip-icon {
  margin-top: 3px;
  flex: 0 0 auto;
}

.tip-text strong {
  font-weight: 600;
}

.mod-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(340px, 1fr));
  gap: 14px;
  min-height: 120px;
}

.mod-card {
  background: #fff;
  border-radius: 12px;
  padding: 14px 16px 10px;
  box-shadow: 0 2px 10px rgba(20, 60, 130, 0.05);
  border: 1px solid #eef2f7;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.mod-card.off {
  background: #fafafa;
}

.mod-head {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.mod-icon {
  width: 42px;
  height: 42px;
  flex: 0 0 42px;
  border-radius: 11px;
  background: #eff6ff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 21px;
}

.mod-title {
  flex: 1 1 auto;
  min-width: 0;
}

.mod-title .n {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
  flex-wrap: wrap;
}

.key-chip {
  font-size: 11px;
  font-weight: 500;
  color: #64748b;
  background: #f1f5f9;
  border-radius: 5px;
  padding: 1px 6px;
  font-family: ui-monospace, Menlo, Consolas, monospace;
}

.mod-title .v {
  margin-top: 3px;
  font-size: 12px;
  color: var(--text-light);
}

.mod-desc {
  font-size: 12.5px;
  color: #64748b;
  line-height: 1.6;
  min-height: 20px;
}

.mod-stat {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 16px;
  font-size: 12px;
  color: var(--text-light);
}

.mod-stat b {
  color: #334155;
  font-weight: 600;
}

.mod-foot {  display: flex;
  align-items: center;
  justify-content: space-between;
  border-top: 1px dashed #eef2f7;
  padding-top: 8px;
}

.mod-meta {
  font-size: 12px;
  color: var(--text-light);
}

.future {
  background: #fff;
  border-radius: 12px;
  padding: 14px 16px;
  box-shadow: 0 2px 10px rgba(20, 60, 130, 0.04);
}

.f-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--text-main);
  margin-bottom: 8px;
}

.f-list {
  margin: 0;
  padding-left: 20px;
  font-size: 12.5px;
  color: #64748b;
  line-height: 1.9;
}

.f-list code {
  background: #f1f5f9;
  border-radius: 4px;
  padding: 1px 5px;
  font-size: 12px;
}

.mod-form .inline-tip {
  margin: 0 8px 0 14px;
  font-size: 12.5px;
  color: var(--text-light);
}

.scope-tip {
  margin: -4px 0 0 96px;
  font-size: 12px;
  color: var(--text-light);
}

.mod-menus {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  font-size: 12px;
}

.mm-label {
  color: var(--text-light);
}

.mm-item {
  background: #eef4ff;
  color: var(--theme-color);
  border-radius: 6px;
  padding: 1px 8px;
  font-size: 12px;
}

.menu-editor {
  width: 100%;
}

.me-head,
.me-row {
  display: grid;
  grid-template-columns: 100px minmax(140px, 1fr) 110px 88px 36px;
  gap: 8px;
  align-items: center;
}

.me-row :deep(.el-input-number) {
  width: 100%;
}

.me-row :deep(.el-button) {
  padding: 0;
  justify-content: flex-start;
}

.me-head {
  font-size: 12px;
  color: var(--text-light);
  padding: 0 2px 4px;
}

.me-head span {
  white-space: nowrap;
}

.opt-icon {
  margin-right: 6px;
  vertical-align: -2px;
  color: #64748b;
}

.me-row {
  margin-bottom: 8px;
}

.me-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 10px;
}

.me-tip {
  font-size: 12px;
  color: var(--text-light);
  line-height: 1.6;
}
</style>
