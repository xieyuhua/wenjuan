<template>
  <el-dialog
    :model-value="modelValue"
    title="批量导入组织架构 / 门店 / 门店人员"
    width="880px"
    align-center
    @update:model-value="close"
  >
    <div class="tip">
      一个 Excel 三个数据 Sheet：<b>组织架构</b>、<b>门店</b>、<b>门店人员</b>。用「企业编码 + 区域编码 / 门店编码」
      关联组织与门店，门店人员在「岗位固定编码」里用
      <span class="code">STORE_MANAGER</span>（店长）、<span class="code">AREA_MANAGER</span>（区域经理）标识。
      重复导入按编码覆盖，模板示例行会自动跳过。
    </div>

    <div class="steps">
      <el-button :icon="Download" @click="downloadTpl">下载导入模板</el-button>
      <el-button :icon="Download" @click="downloadExport">导出当前数据（可回导 + 核查）</el-button>
      <el-button :icon="Search" :loading="checking" @click="doCheck">关联核查</el-button>
    </div>

    <el-upload
      class="uploader"
      drag
      :auto-upload="false"
      :show-file-list="false"
      accept=".xlsx"
      :on-change="onPick"
    >
      <el-icon class="up-icon"><UploadFilled /></el-icon>
      <div class="up-text">
        {{ file ? file.name : '把 Excel 拖到这里，或点击选择文件' }}
      </div>
      <div class="up-sub">支持 .xlsx，最大 10MB</div>
    </el-upload>

    <div class="actions">
      <el-button type="primary" :disabled="!file" :loading="importing" @click="doImport">
        开始导入
      </el-button>
      <span v-if="file" class="file-meta">{{ (file.size / 1024).toFixed(1) }} KB</span>
    </div>

    <template v-if="result">
      <div class="section-title">导入结果</div>
      <div class="stat-row">
        <div class="stat"><span class="n">{{ result.deptCreated }}</span><span class="l">新增区域</span></div>
        <div class="stat"><span class="n">{{ result.storeCreated }}</span><span class="l">新增门店</span></div>
        <div class="stat"><span class="n">{{ result.memberCreated }}</span><span class="l">新增人员</span></div>
        <div class="stat"><span class="n">{{ result.storeUpdated + result.memberUpdated + result.deptUpdated }}</span><span class="l">更新</span></div>
        <div class="stat"><span class="n">{{ result.linkedStores }}</span><span class="l">门店关联区域</span></div>
        <div class="stat"><span class="n">{{ result.linkedMembers }}</span><span class="l">人员关联门店</span></div>
        <div class="stat"><span class="n">{{ result.managerFilled }}</span><span class="l">回填店长</span></div>
      </div>

      <el-table :data="result.sheets" size="small" border class="r-table">
        <el-table-column prop="sheet" label="工作表" min-width="110" />
        <el-table-column prop="total" label="数据行" width="90" align="center" />
        <el-table-column prop="created" label="新增" width="80" align="center" />
        <el-table-column prop="updated" label="更新" width="80" align="center" />
        <el-table-column prop="unchanged" label="未变化" width="90" align="center" />
        <el-table-column label="失败" width="80" align="center">
          <template #default="{ row }">
            <span :class="{ bad: row.failed > 0 }">{{ row.failed }}</span>
          </template>
        </el-table-column>
      </el-table>

      <template v-if="result.errors && result.errors.length">
        <div class="section-title err-title">
          问题行 {{ result.errors.length }} 条（已跳过，其余数据正常导入）
        </div>
        <el-table :data="result.errors.slice(0, 30)" size="small" border max-height="240" class="r-table">
          <el-table-column prop="sheet" label="工作表" width="100" />
          <el-table-column prop="row" label="行号" width="70" align="center" />
          <el-table-column prop="field" label="字段" width="110" />
          <el-table-column prop="value" label="值" width="120" show-overflow-tooltip />
          <el-table-column prop="msg" label="问题" min-width="260" />
        </el-table>
      </template>
    </template>

    <template v-if="issues.length">
      <div class="section-title">关联核查：{{ issues.length }} 条问题</div>
      <el-table :data="issues" size="small" border max-height="240" class="r-table">
        <el-table-column prop="sheet" label="来源" width="100" />
        <el-table-column prop="field" label="字段" width="110" />
        <el-table-column prop="value" label="编码" width="120" show-overflow-tooltip />
        <el-table-column prop="msg" label="问题" min-width="280" />
      </el-table>
    </template>
    <div v-else-if="checked" class="ok-box">关联核查通过：门店已关联组织架构，人员已关联门店。</div>

    <template #footer>
      <el-button @click="close(false)">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage, type UploadFile } from 'element-plus'
import { Download, Search, UploadFilled } from '@element-plus/icons-vue'
import { adminApi } from '@/api'
import type { ImportResult } from '@/types'

defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void; (e: 'imported'): void }>()

const file = ref<File | null>(null)
const importing = ref(false)
const checking = ref(false)
const checked = ref(false)
const result = ref<ImportResult | null>(null)
const issues = ref<any[]>([])

function close(v: boolean) {
  if (v) return
  emit('update:modelValue', false)
}

function onPick(f: UploadFile) {
  if (f.raw) {
    file.value = f.raw
    result.value = null
  }
}

async function downloadTpl() {
  await adminApi.importTemplate()
}

async function downloadExport() {
  await adminApi.importExport()
}

async function doImport() {
  if (!file.value) return
  importing.value = true
  try {
    const res: any = await adminApi.importOrg(file.value)
    result.value = res as ImportResult
    issues.value = []
    checked.value = false
    const failed = (res?.errors || []).length
    if (failed > 0) ElMessage.warning(`导入完成，${failed} 行有问题已跳过`)
    else ElMessage.success('导入完成')
    emit('imported')
  } finally {
    importing.value = false
  }
}

async function doCheck() {
  checking.value = true
  try {
    const res: any = await adminApi.importCheck()
    issues.value = res.issues || []
    checked.value = true
    if (!issues.value.length) ElMessage.success('关联核查通过')
  } finally {
    checking.value = false
  }
}
</script>

<style scoped>
.tip {
  font-size: 12px;
  line-height: 1.7;
  color: var(--text-light, #64748b);
  background: #f8fafc;
  border: 1px solid var(--border-color, #e5e7eb);
  border-radius: 8px;
  padding: 10px 12px;
  margin-bottom: 12px;
}

.code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  background: #eef2ff;
  color: #4338ca;
  border-radius: 4px;
  padding: 0 4px;
}

.steps {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}

.uploader :deep(.el-upload) {
  width: 100%;
}

.uploader :deep(.el-upload-dragger) {
  padding: 18px 12px;
}

.up-icon {
  font-size: 26px;
  color: var(--el-color-primary);
}

.up-text {
  font-size: 13px;
  margin-top: 6px;
  color: var(--text-main, #1f2937);
}

.up-sub {
  font-size: 11px;
  color: var(--text-light, #94a3b8);
  margin-top: 2px;
}

.actions {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 12px 0 4px;
}

.file-meta {
  font-size: 12px;
  color: var(--text-light, #94a3b8);
}

.section-title {
  font-size: 13px;
  font-weight: 600;
  margin: 14px 0 8px;
}

.err-title {
  color: #dc2626;
}

.stat-row {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 10px;
}

.stat {
  flex: 1 1 96px;
  min-width: 90px;
  border: 1px solid var(--border-color, #e5e7eb);
  border-radius: 8px;
  padding: 8px 10px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.stat .n {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-color-primary);
}

.stat .l {
  font-size: 11px;
  color: var(--text-light, #94a3b8);
}

.bad {
  color: #dc2626;
  font-weight: 600;
}

.r-table {
  width: 100%;
}

.ok-box {
  margin-top: 12px;
  font-size: 12px;
  color: #15803d;
  background: #f0fdf4;
  border: 1px solid #bbf7d0;
  border-radius: 8px;
  padding: 8px 12px;
}
</style>
