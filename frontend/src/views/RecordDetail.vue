<template>
  <div class="page detail-page">
    <NavBar title="记录详情" back />

    <div v-loading="loading" class="page-pad content">
      <template v-if="record">
        <div v-if="canceled" class="cancel-banner">
          <span>
            <span class="b-title">该记录已作废</span>
            作废人 {{ record.cancelByName || '-' }} · {{ formatTime(record.cancelAt) }}
            <template v-if="record.cancelReason"> · 原因：{{ record.cancelReason }}</template>
          </span>
        </div>

        <div class="head card" :class="{ 'is-canceled': canceled }">
          <div class="h-top">
            <h3>{{ record.formTitle }}</h3>
            <span class="chip" :class="headChip.cls">{{ headChip.text }}</span>
          </div>
          <div class="h-meta">
            <span>{{ formatTime(record.createdAt) }}</span>
            <span>·</span>
            <span>{{ record.storeName || '未选门店' }}</span>
          </div>
          <div v-if="record.verifyCode" class="code-box">
            <span class="label">核销码</span>
            <b>{{ record.verifyCode }}</b>
          </div>
        </div>

        <div v-if="record.verifyStatus !== 'none' && !canceled" class="verify card">
          <div class="v-title">核销信息</div>
          <div class="v-row">
            <span>核销人</span><b>{{ record.verifyByName || '-' }}</b>
          </div>
          <div class="v-row">
            <span>核销时间</span><b>{{ formatTime(record.verifyAt) }}</b>
          </div>
          <div class="v-row">
            <span>核销备注</span><b>{{ record.verifyRemark || '-' }}</b>
          </div>
        </div>

        <div class="section-title">填写内容</div>
        <div class="card values">
          <div v-for="item in rows" :key="item.key" class="v-item">
            <div class="k">{{ item.label }}</div>
            <div class="val">
              <template v-if="item.type === 'image'">
                <div v-if="item.images.length" class="imgs">
                  <el-image
                    v-for="(u, i) in item.images"
                    :key="u + i"
                    :src="u"
                    :preview-src-list="item.images"
                    :initial-index="i"
                    fit="cover"
                    class="img"
                    preview-teleported
                  />
                </div>
                <span v-else>-</span>
              </template>
              <template v-else>{{ item.value }}</template>
            </div>
          </div>
        </div>

        <div class="section-title">组织信息</div>
        <div class="card values">
          <div class="v-item">
            <div class="k">提交人</div>
            <div class="val">{{ record.employeeName }}（{{ record.employeeNo || '-' }}）</div>
          </div>
          <div class="v-item">
            <div class="k">部门层级</div>
            <div class="val">{{ record.deptNames || '-' }}</div>
          </div>
          <div class="v-item">
            <div class="k">提交来源</div>
            <div class="val">{{ record.source === 'wecom' ? '企业微信' : '网页' }}</div>
          </div>
        </div>

        <div v-if="(canVerify || canCancel) && !canceled" class="actions">
          <el-button v-if="canVerify" type="primary" round @click="doVerify">核销通过</el-button>
          <el-button v-if="canCancel" plain type="danger" @click="cancel">作废该记录</el-button>
        </div>
      </template>

      <div v-else-if="!loading" class="empty-box">
        <div class="icon">🚫</div>
        <div>记录不存在或无权查看</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import NavBar from '@/components/NavBar.vue'
import { formApi } from '@/api'
import type { FormField, Submission } from '@/types'
import { displayValue, formatTime, VERIFY_STATUS_MAP, isCanceled } from '@/utils/form'

const route = useRoute()
const record = ref<Submission | null>(null)
const fields = ref<FormField[]>([])
const loading = ref(false)

const verifyChip = computed(
  () => VERIFY_STATUS_MAP[record.value?.verifyStatus || 'none'] || { text: '-', cls: 'chip-closed' }
)

const canceled = computed(() => isCanceled(record.value))

/** 头部标签：已作废优先 */
const headChip = computed(() =>
  canceled.value ? { text: '已作废', cls: 'chip-canceled' } : verifyChip.value
)

const rows = computed(() => {
  const r = record.value
  if (!r) return []
  const data = r.data || {}
  if (fields.value.length) {
    return fields.value.map((f) => {
      const raw = data[f.key]
      return {
        key: f.key,
        label: f.label,
        type: f.type,
        value: displayValue(f, raw),
        images: Array.isArray(raw) ? (raw as string[]) : []
      }
    })
  }
  return Object.keys(data).map((k) => ({
    key: k,
    label: k,
    type: '',
    value: displayValue(undefined, data[k]),
    images: []
  }))
})

const canCancel = computed(
  () => record.value && ['submitted'].includes(record.value.status)
)

const canVerify = computed(() => !!record.value?.canVerify)

async function doVerify() {
  if (!record.value) return
  const { value } = await ElMessageBox.prompt('核销备注（选填）', '确认核销', {
    confirmButtonText: '确认核销',
    cancelButtonText: '取消',
    inputPlaceholder: '例如：物料已收，包装完好'
  }).catch(() => ({ value: null } as any))
  if (value === null) return
  await formApi.verifySelf(record.value.id, value || '')
  ElMessage.success('核销成功')
  load()
}

async function load() {
  loading.value = true
  try {
    const res = await formApi.submissionDetail(route.params.id as string)
    record.value = res
    try {
      const form = await formApi.detail(res.formId)
      fields.value = form.fields || []
    } catch {
      /* 表单可能已停用，退回原始键值展示 */
    }
  } catch {
    record.value = null
  } finally {
    loading.value = false
  }
}

async function cancel() {
  if (!record.value) return
  const { value } = await ElMessageBox.prompt('请填写作废原因（选填）', '作废记录', {
    confirmButtonText: '确认作废',
    cancelButtonText: '取消',
    inputPlaceholder: '例如：重复提交、信息有误'
  }).catch(() => ({ value: null } as any))
  if (value === null) return
  await formApi.cancel(record.value.id, value || '用户作废')
  ElMessage.success('已作废')
  load()
}

onMounted(load)
</script>

<style scoped>
.page-pad {
  padding-top: 12px;
}

.head {
  padding: 14px;
}

.h-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.h-top h3 {
  margin: 0;
  font-size: 16px;
}

.h-meta {
  margin-top: 6px;
  display: flex;
  gap: 6px;
  font-size: 12px;
  color: var(--text-light);
}

.code-box {
  margin-top: 12px;
  display: flex;
  align-items: center;
  gap: 8px;
  background: #f3f7ff;
  border-radius: 10px;
  padding: 9px 12px;
}

.code-box .label {
  font-size: 11px;
  color: var(--text-sub);
}

.code-box b {
  font-size: 15px;
  letter-spacing: 1px;
  color: var(--theme-color);
}

.verify {
  margin-top: 12px;
  padding: 14px;
}

.v-title {
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 10px;
}

.v-row {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  padding: 6px 0;
  border-bottom: 1px dashed var(--border-color);
}

.v-row:last-child {
  border-bottom: none;
}

.v-row span {
  color: var(--text-light);
}

.v-row b {
  font-weight: 500;
}

.values {
  padding: 4px 14px;
}

.v-item {
  display: flex;
  gap: 12px;
  padding: 11px 0;
  border-bottom: 1px solid var(--border-color);
}

.v-item:last-child {
  border-bottom: none;
}

.v-item .k {
  width: 84px;
  flex-shrink: 0;
  font-size: 13px;
  color: var(--text-sub);
}

.v-item .val {
  flex: 1;
  font-size: 13px;
  line-height: 1.6;
  word-break: break-all;
}

.imgs {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.imgs .img {
  width: 72px;
  height: 72px;
  border-radius: 8px;
}

.actions {
  display: flex;
  justify-content: center;
  padding: 22px 0 8px;
}
</style>
