<template>
  <div class="page fill-page">
    <NavBar :title="form?.title || '填写表单'" back />

    <div v-loading="loading" class="page-pad content">
      <template v-if="form">
        <div class="head card" :style="{ borderTopColor: form.themeColor || 'var(--theme-color)' }">
          <div
            class="head-icon"
            :style="{ background: form.iconBg || '#e8f1ff' }"
          >
            <img v-if="form.iconUrl" :src="form.iconUrl" alt="icon" />
            <span v-else>{{ (form.title || '表')[0] }}</span>
          </div>
          <div class="head-info">
            <h3>{{ form.title }}</h3>
            <p>{{ form.subtitle }}</p>
            <div class="meta">
              <span class="chip" :class="form.type === 'verify' ? 'chip-pending' : 'chip-info'">
                {{ form.type === 'verify' ? '登记核销表' : '信息收集表' }}
              </span>
              <span v-if="form.needVerify" class="chip chip-pending">需核销</span>
              <span v-if="form.allowMultiple" class="chip chip-closed">可多次提交</span>
              <span v-else class="chip chip-closed">限提交 1 次</span>
            </div>
          </div>
        </div>

        <div v-if="form.coverUrl" class="cover card">
          <img :src="form.coverUrl" alt="cover" />
        </div>

        <div v-if="form.description" class="desc">
          <el-icon><InfoFilled /></el-icon>
          <span>{{ form.description }}</span>
        </div>

        <div v-if="!form.canSubmit" class="closed-tip">
          <el-icon><WarningFilled /></el-icon>
          {{ form.submitHint || '当前不可提交' }}
        </div>

        <div v-if="deadline" class="deadline">
          <el-icon><Clock /></el-icon>
          截止时间：{{ deadline }}
        </div>

        <div class="card form-body">
          <FieldsRenderer :fields="fields" v-model="model" />
        </div>

        <div class="bottom-space"></div>
      </template>

      <div v-else-if="!loading" class="empty-box">
        <div class="icon">🚫</div>
        <div>表单不存在或你没有访问权限</div>
      </div>
    </div>

    <div v-if="form" class="bottom-bar">
      <el-button
        type="primary"
        size="large"
        class="submit-btn"
        :loading="submitting"
        :disabled="!form.canSubmit"
        @click="submit"
      >
        {{ form.canSubmit ? '提 交' : form.submitHint || '不可提交' }}
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { InfoFilled, WarningFilled, Clock } from '@element-plus/icons-vue'
import NavBar from '@/components/NavBar.vue'
import FieldsRenderer from '@/components/FieldsRenderer.vue'
import { formApi } from '@/api'
import type { FormItem } from '@/types'
import { initModel, validateModel, formatTime } from '@/utils/form'

const route = useRoute()
const router = useRouter()

const form = ref<FormItem | null>(null)
const fields = computed(() => (form.value?.fields as any) || [])
const model = reactive<Record<string, any>>({})
const loading = ref(false)
const submitting = ref(false)

const deadline = computed(() => (form.value?.endAt ? formatTime(form.value.endAt) : ''))

function isWeCom() {
  return /wxwork/i.test(navigator.userAgent)
}

async function load() {
  loading.value = true
  try {
    const res = await formApi.detail(route.params.id as string)
    form.value = res
    Object.assign(model, initModel(res.fields || []))
  } catch {
    form.value = null
  } finally {
    loading.value = false
  }
}

async function submit() {
  if (!form.value) return
  const err = validateModel(fields.value, model)
  if (err) {
    ElMessage.warning(err)
    return
  }
  const payload: Record<string, any> = {}
  Object.keys(model).forEach((k) => {
    const v = model[k]
    if (v !== undefined) payload[k] = v
  })
  submitting.value = true
  try {
    const sub = await formApi.submit({
      formId: form.value.id,
      data: payload,
      source: isWeCom() ? 'wecom' : 'web'
    })
    const extra =
      form.value.type === 'verify'
        ? `\n核销码：${sub.verifyCode || '-'}\n请等待管理员核销。`
        : ''
    await ElMessageBox.alert(`提交成功！${extra}`, '提交成功', {
      confirmButtonText: '查看我的记录',
      type: 'success'
    })
    router.replace(`/records/${sub.id}`)
  } catch {
    /* 已提示 */
  } finally {
    submitting.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.fill-page {
  padding-bottom: calc(126px + var(--safe-bottom));
}

.content {
  padding-top: 12px;
}

.head {
  display: flex;
  gap: 12px;
  padding: 15px 14px;
  border-top: 3px solid var(--theme-color);
}

.head-icon {
  width: 48px;
  height: 48px;
  border-radius: 13px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  font-size: 20px;
  font-weight: 700;
  color: var(--theme-color);
}

.head-icon img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.head-info h3 {
  margin: 0 0 4px;
  font-size: 16px;
  line-height: 1.3;
}

.head-info p {
  margin: 0 0 8px;
  font-size: 12px;
  color: var(--text-sub);
  line-height: 1.5;
}

.meta {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.cover {
  margin-top: 12px;
  overflow: hidden;
}

.cover img {
  width: 100%;
  display: block;
}

.desc {
  display: flex;
  gap: 6px;
  margin-top: 12px;
  padding: 10px 12px;
  background: #f3f7ff;
  border-radius: 10px;
  color: #33507a;
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
}

.closed-tip,
.deadline {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 10px;
  font-size: 12px;
  color: #d97706;
  background: #fff7e8;
  border-radius: 9px;
  padding: 8px 10px;
}

.deadline {
  color: var(--text-sub);
  background: #f6f8fb;
}

.form-body {
  margin-top: 12px;
  padding: 4px 14px;
}

.bottom-space {
  height: 8px;
}

.submit-btn {
  width: 100%;
  height: 46px;
  border-radius: 12px;
  font-size: 15px;
  letter-spacing: 2px;
}
</style>
