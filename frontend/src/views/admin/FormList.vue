<template>
  <el-card shadow="never">
    <div class="toolbar">
      <el-input
        v-model="query.keyword"
        placeholder="搜索表单名称"
        clearable
        style="width: 220px"
        @keyup.enter="load(1)"
        @clear="load(1)"
      >
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>
      <el-select v-model="query.type" placeholder="全部类型" clearable style="width: 140px" @change="load(1)">
        <el-option label="信息收集表" value="collect" />
        <el-option label="登记核销表" value="verify" />
      </el-select>
      <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 130px" @change="load(1)">
        <el-option label="启用" :value="1" />
        <el-option label="停用" :value="0" />
      </el-select>
      <el-button type="primary" plain @click="load(1)">查询</el-button>
      <div class="spacer"></div>
      <el-button type="primary" :icon="Plus" @click="router.push('/admin/forms/new')">新建表单</el-button>
    </div>

    <el-table v-col-resize="'form-list'" v-loading="loading" :data="list" stripe row-key="id">
      <el-table-column label="表单" min-width="260">
        <template #default="{ row }">
          <div class="form-cell">
            <div class="icon" :style="{ background: row.iconBg || '#e8f1ff' }">
              <img v-if="row.iconUrl" :src="row.iconUrl" alt="icon" />
              <span v-else>{{ (row.title || '表')[0] }}</span>
            </div>
            <div class="meta">
              <div class="t">{{ row.title }} <el-tag v-if="row.badge" size="small" effect="plain">{{ row.badge }}</el-tag></div>
              <div class="s">{{ row.subtitle || row.code }}</div>
            </div>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="类型" width="130">
        <template #default="{ row }">
          <el-tag size="small" :type="row.type === 'verify' ? 'warning' : 'primary'" effect="light">
            {{ row.type === 'verify' ? '登记核销表' : '信息收集表' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-switch
            :model-value="row.status === 1"
            inline-prompt
            active-text="启用"
            inactive-text="停用"
            @change="(v: boolean) => toggle(row, v)"
          />
        </template>
      </el-table-column>
      <el-table-column label="提交 / 待核销" width="140" align="center">
        <template #default="{ row }">
          <span>{{ row.submissionCount || 0 }}</span>
          <span class="text-light"> / </span>
          <span :class="{ warn: row.pendingCount > 0 }">{{ row.pendingCount || 0 }}</span>
        </template>
      </el-table-column>
      <el-table-column label="更新时间" width="170">
        <template #default="{ row }">{{ formatTime(row.updatedAt) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="250" align="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="router.push(`/admin/forms/${row.id}/edit`)">编辑</el-button>
          <el-button link type="primary" @click="viewRecords(row)">记录</el-button>
          <el-button link @click="copyLink(row)">链接</el-button>
          <el-button link type="danger" @click="remove(row)">删除</el-button>
        </template>
      </el-table-column>
      <template #empty>
        <div class="empty-box">还没有表单，点击右上角「新建表单」开始</div>
      </template>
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
  </el-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Search } from '@element-plus/icons-vue'
import { adminApi } from '@/api'
import { formatTime } from '@/utils/form'

const router = useRouter()
const list = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const query = reactive<any>({ page: 1, pageSize: 10, keyword: '', type: '', status: undefined })

async function load(page?: number) {
  if (page) query.page = page
  loading.value = true
  try {
    const res = await adminApi.formList(query)
    list.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

async function toggle(row: any, enabled: boolean) {
  await adminApi.setFormStatus(row.id, enabled ? 1 : 0)
  row.status = enabled ? 1 : 0
  ElMessage.success(enabled ? '表单已开启' : '表单已关闭')
}

function viewRecords(row: any) {
  router.push({ path: '/admin/submissions', query: { formId: row.id } })
}

async function copyLink(row: any) {
  const url = `${location.origin}/#/forms/${row.id}`
  try {
    await navigator.clipboard.writeText(url)
    ElMessage.success('表单链接已复制')
  } catch {
    ElMessageBox.alert(url, '表单链接')
  }
}

async function remove(row: any) {
  const hasData = (row.submissionCount || 0) > 0
  const tip = hasData
    ? `该表单已有 ${row.submissionCount} 条提交记录，删除将同时删除这些记录且不可恢复，确定继续？`
    : '删除后不可恢复，确定删除该表单？'
  try {
    await ElMessageBox.confirm(tip, '删除表单', { type: 'warning', confirmButtonText: '确定删除' })
  } catch {
    return
  }
  await adminApi.deleteForm(row.id, hasData)
  ElMessage.success('已删除')
  load()
}

onMounted(() => load())
</script>

<style scoped>
.form-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.form-cell .icon {
  width: 38px;
  height: 38px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  font-weight: 700;
  color: var(--theme-color);
  flex-shrink: 0;
}

.form-cell .icon img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.form-cell .t {
  font-weight: 600;
  font-size: 13px;
  display: flex;
  align-items: center;
  gap: 6px;
}

.form-cell .s {
  font-size: 11px;
  color: var(--text-light);
  margin-top: 2px;
}

.warn {
  color: #d97706;
  font-weight: 600;
}

.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
</style>
