<template>
  <el-card shadow="never">
    <div class="toolbar">
      <el-input v-model="query.keyword" placeholder="操作人 / 动作 / 路径" clearable style="width: 240px" @keyup.enter="load(1)" @clear="load(1)">
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>
      <el-select v-model="query.module" placeholder="全部模块" clearable style="width: 150px" @change="load(1)">
        <el-option v-for="m in modules" :key="m" :label="m" :value="m" />
      </el-select>
      <el-button type="primary" plain @click="load(1)">查询</el-button>
    </div>

    <el-table v-col-resize="'admin-logs'" v-loading="loading" :data="list" stripe>
      <el-table-column label="操作时间" width="180">
        <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
      </el-table-column>
      <el-table-column prop="employeeName" label="操作人" width="120" />
      <el-table-column prop="module" label="模块" width="110" />
      <el-table-column prop="action" label="动作" width="90" />
      <el-table-column prop="target" label="接口路径" min-width="220" show-overflow-tooltip />
      <el-table-column prop="ip" label="IP" width="140" />
      <template #empty><div class="empty-box">暂无操作日志</div></template>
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
import { Search } from '@element-plus/icons-vue'
import { adminApi } from '@/api'
import { formatTime } from '@/utils/form'

const list = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const modules = ['组织架构', '门店管理', '表单管理', '提交记录', '系统设置', '文件上传', '系统']
const query = reactive<any>({ page: 1, pageSize: 10, keyword: '', module: '' })

async function load(page?: number) {
  if (page) query.page = page
  loading.value = true
  try {
    const res = await adminApi.logs(query)
    list.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

onMounted(() => load())
</script>

<style scoped>
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
</style>
