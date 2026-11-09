<template>
  <el-card shadow="never">
    <div class="toolbar">
      <el-input v-model="query.keyword" placeholder="门店名称 / 编码 / 城市" clearable style="width: 220px" @keyup.enter="load(1)" @clear="load(1)">
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>
      <el-select v-model="query.areaCode" placeholder="全部区域编码" clearable filterable allow-create style="width: 150px" @change="load(1)">
        <el-option v-for="a in areaOptions" :key="a.code" :label="`${a.code} ${a.name}`" :value="a.code" />
      </el-select>
      <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 120px" @change="load(1)">
        <el-option label="启用" :value="1" />
        <el-option label="停用" :value="0" />
      </el-select>
      <el-button type="primary" plain @click="load(1)">查询</el-button>
      <div class="spacer"></div>
      <el-button :icon="Upload" @click="importOpen = true">批量导入</el-button>
      <el-button :icon="Download" @click="exportAll">导出核查</el-button>
      <el-button type="primary" :icon="Plus" @click="openCreate">新增门店</el-button>
    </div>

    <el-table v-col-resize="'store-list'" v-loading="loading" :data="list" stripe border>
      <el-table-column prop="enterpriseCode" label="企业编码" width="100" />
      <el-table-column prop="code" label="门店编码" width="110" />
      <el-table-column label="门店名称" min-width="180">
        <template #default="{ row }">
          <div class="c-main">{{ row.name }}</div>
          <div class="c-sub">{{ row.shortName || row.address }}</div>
        </template>
      </el-table-column>
      <el-table-column label="区域编码" width="110">
        <template #default="{ row }">
          <span v-if="row.areaCode" class="code-chip">{{ row.areaCode }}</span>
          <span v-else class="c-warn">未关联</span>
        </template>
      </el-table-column>
      <el-table-column prop="deptName" label="归属区域" width="130">
        <template #default="{ row }">{{ row.deptName || '-' }}</template>
      </el-table-column>
      <el-table-column prop="region" label="区域" width="90" />
      <el-table-column label="城市" width="90">
        <template #default="{ row }">{{ row.city || '-' }}</template>
      </el-table-column>
      <el-table-column label="店长" width="120">
        <template #default="{ row }">
          <div v-if="row.manager">{{ row.manager }}</div>
          <div v-else class="c-warn">未设置</div>
          <div v-if="row.managerMobile" class="c-sub">{{ row.managerMobile }}</div>
        </template>
      </el-table-column>
      <el-table-column prop="phone" label="电话" width="130" />
      <el-table-column label="状态" width="90" align="center">
        <template #default="{ row }">
          <el-tag size="small" :type="row.status === 1 ? 'success' : 'info'">
            {{ row.status === 1 ? '启用' : '停用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="190" align="right" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openMembers(row)">人员</el-button>
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button link type="danger" @click="remove(row)">删除</el-button>
        </template>
      </el-table-column>
      <template #empty><div class="empty-box">暂无门店，点击「新增门店」或「批量导入」添加</div></template>
    </el-table>

    <div class="pager">
      <el-pagination
        v-model:current-page="query.page"
        v-model:page-size="query.pageSize"
        :total="total"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next"
        @current-change="load()"
        @size-change="load(1)"
      />
    </div>

    <el-dialog v-model="dialog" :title="form.id ? '编辑门店' : '新增门店'" width="620px" align-center>
      <el-form label-position="top">
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="企业编码"><el-input v-model="form.enterpriseCode" placeholder="如 DEMO（企业特定标识）" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="门店编码" required><el-input v-model="form.code" placeholder="如 SH001" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="门店名称" required><el-input v-model="form.name" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="区域编码"><el-input v-model="form.areaCode" placeholder="组织架构里的区域编码，如 SH1" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="简称"><el-input v-model="form.shortName" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="区域"><el-input v-model="form.region" placeholder="如 华东" /></el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="省"><el-input v-model="form.province" /></el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="市"><el-input v-model="form.city" /></el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="区"><el-input v-model="form.district" /></el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="详细地址"><el-input v-model="form.address" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="店长"><el-input v-model="form.manager" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="店长手机"><el-input v-model="form.managerMobile" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="联系电话"><el-input v-model="form.phone" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="归属部门">
              <el-tree-select
                v-model="form.deptId"
                :data="deptTree"
                :props="{ label: 'name', children: 'children' }"
                node-key="id"
                check-strictly
                clearable
                placeholder="不选则按区域编码自动关联"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态">
              <el-radio-group v-model="form.status">
                <el-radio-button :value="1">启用</el-radio-button>
                <el-radio-button :value="0">停用</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="备注"><el-input v-model="form.remark" type="textarea" :rows="2" /></el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="memberDrawer" :title="`门店人员 · ${memberStore?.name || ''}`" size="620px">
      <div class="drawer-meta">
        <span class="code-chip">{{ memberStore?.code }}</span>
        <span v-if="memberStore?.areaCode">区域编码 {{ memberStore.areaCode }}</span>
        <span v-if="memberStore?.deptName">归属 {{ memberStore.deptName }}</span>
        <span v-if="memberStore?.manager">店长 {{ memberStore.manager }}</span>
      </div>
      <el-table :data="memberList" size="small" border>
        <el-table-column prop="name" label="姓名" width="90" />
        <el-table-column prop="employeeNo" label="工号" width="100" />
        <el-table-column prop="mobile" label="手机号" width="120" />
        <el-table-column label="岗位" width="110">
          <template #default="{ row }">
            <el-tag v-if="row.positionCode === 'STORE_MANAGER'" size="small" type="warning">店长</el-tag>
            <el-tag v-else-if="row.positionCode === 'AREA_MANAGER'" size="small" type="success">区域经理</el-tag>
            <span v-else>{{ row.position || '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="deptName" label="所属区域" min-width="120" />
      </el-table>
      <div v-if="!memberList.length" class="empty-box">该门店还没有关联人员，可在「组织架构 → 员工」里设置门店编码</div>
    </el-drawer>

    <ImportOrgDialog v-model="importOpen" @imported="afterImport" />
  </el-card>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Download, Plus, Search, Upload } from '@element-plus/icons-vue'
import { adminApi } from '@/api'
import ImportOrgDialog from '@/components/ImportOrgDialog.vue'

const list = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const saving = ref(false)
const dialog = ref(false)
const importOpen = ref(false)
const deptTree = ref<any[]>([])

const memberDrawer = ref(false)
const memberStore = ref<any>(null)
const memberList = ref<any[]>([])

const query = reactive<any>({ page: 1, pageSize: 10, keyword: '', areaCode: '', status: undefined })

const areaOptions = computed(() => {
  const out: { code: string; name: string }[] = []
  const walk = (nodes: any[]) => {
    nodes.forEach((n) => {
      if (n.code) out.push({ code: n.code, name: n.name })
      if (n.children?.length) walk(n.children)
    })
  }
  walk(deptTree.value)
  return out
})

const emptyForm = () => ({
  id: 0,
  enterpriseCode: 'DEMO',
  code: '',
  name: '',
  shortName: '',
  areaCode: '',
  region: '',
  province: '',
  city: '',
  district: '',
  address: '',
  manager: '',
  managerMobile: '',
  phone: '',
  deptId: undefined,
  status: 1,
  sort: 0,
  remark: ''
})
const form = reactive<any>(emptyForm())

async function load(page?: number) {
  if (page) query.page = page
  loading.value = true
  try {
    const res = await adminApi.storeList(query)
    list.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

async function loadMeta() {
  const t = await adminApi.orgTree()
  deptTree.value = t.list || []
}

function openCreate() {
  Object.assign(form, emptyForm())
  dialog.value = true
}

function openEdit(row: any) {
  Object.assign(form, emptyForm(), row)
  dialog.value = true
}

async function save() {
  if (!form.code || !form.name) {
    ElMessage.warning('请填写门店编码与名称')
    return
  }
  saving.value = true
  try {
    const payload = { ...form }
    if (form.id) await adminApi.updateStore(form.id, payload)
    else await adminApi.createStore(payload)
    ElMessage.success('保存成功')
    dialog.value = false
    load()
  } finally {
    saving.value = false
  }
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm(`确定删除门店「${row.name}」？`, '删除门店', { type: 'warning' })
  } catch {
    return
  }
  await adminApi.deleteStore(row.id)
  ElMessage.success('已删除')
  load()
}

async function openMembers(row: any) {
  memberStore.value = row
  memberDrawer.value = true
  const res = await adminApi.storeMembers(row.id)
  memberList.value = res.list || []
}

function exportAll() {
  adminApi.importExport()
}

function afterImport() {
  load()
  loadMeta()
}

onMounted(() => {
  load()
  loadMeta()
})
</script>

<style scoped>
.c-main {
  font-size: 13px;
  font-weight: 500;
}

.c-sub {
  font-size: 11px;
  color: var(--text-light);
  margin-top: 2px;
}

.c-warn {
  font-size: 12px;
  color: #d97706;
}

.code-chip {
  display: inline-block;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
  background: #eef2ff;
  color: #4338ca;
  border-radius: 4px;
  padding: 0 6px;
}

.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}

.drawer-meta {
  display: flex;
  gap: 12px;
  align-items: center;
  font-size: 12px;
  color: var(--text-light);
  margin-bottom: 12px;
}
</style>
