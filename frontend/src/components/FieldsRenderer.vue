<template>
  <div class="fields" :class="{ readonly }">
    <div
      v-for="f in sortedFields"
      :key="f.key"
      class="m-form-item"
      :class="{ 'is-half': f.width === 'half' }"
    >
      <div class="m-label">
        <span v-if="f.required" class="required">*</span>{{ f.label }}
      </div>

      <!-- 单行文本类 -->
      <el-input
        v-if="['text', 'employee', 'phone', 'email', 'idcard'].includes(f.type)"
        v-model="model[f.key]"
        :placeholder="f.placeholder || `请输入${f.label}`"
        :maxlength="f.rules?.maxLen || 200"
        clearable
        :disabled="readonly"
      />

      <!-- 多行文本 -->
      <el-input
        v-else-if="f.type === 'textarea'"
        v-model="model[f.key]"
        type="textarea"
        :rows="3"
        :maxlength="f.rules?.maxLen || 500"
        show-word-limit
        :placeholder="f.placeholder || `请输入${f.label}`"
        :disabled="readonly"
      />

      <!-- 数字 -->
      <el-input-number
        v-else-if="f.type === 'number'"
        v-model="model[f.key]"
        :min="f.rules?.min ?? undefined"
        :max="f.rules?.max ?? undefined"
        controls-position="right"
        style="width: 100%"
        :disabled="readonly"
      />

      <!-- 单选 -->
      <el-radio-group v-else-if="f.type === 'radio'" v-model="model[f.key]" :disabled="readonly" class="wrap-group">
        <el-radio v-for="o in f.options" :key="o.value" :value="o.value" border>{{ o.label }}</el-radio>
      </el-radio-group>

      <!-- 多选 -->
      <el-checkbox-group v-else-if="f.type === 'checkbox'" v-model="model[f.key]" :disabled="readonly" class="wrap-group">
        <el-checkbox v-for="o in f.options" :key="o.value" :value="o.value" border>{{ o.label }}</el-checkbox>
      </el-checkbox-group>

      <!-- 下拉 -->
      <el-select
        v-else-if="f.type === 'select'"
        v-model="model[f.key]"
        :placeholder="f.placeholder || `请选择${f.label}`"
        clearable
        style="width: 100%"
        :disabled="readonly"
      >
        <el-option v-for="o in f.options" :key="o.value" :label="o.label" :value="o.value" />
      </el-select>

      <!-- 下拉多选 -->
      <el-select
        v-else-if="f.type === 'multi_select'"
        v-model="model[f.key]"
        multiple
        collapse-tags
        collapse-tags-tooltip
        :placeholder="f.placeholder || `请选择${f.label}`"
        style="width: 100%"
        :disabled="readonly"
      >
        <el-option v-for="o in f.options" :key="o.value" :label="o.label" :value="o.value" />
      </el-select>

      <!-- 日期 / 时间 -->
      <el-date-picker
        v-else-if="f.type === 'date'"
        v-model="model[f.key]"
        type="date"
        value-format="YYYY-MM-DD"
        :placeholder="f.placeholder || '请选择日期'"
        style="width: 100%"
        :disabled="readonly"
      />
      <el-date-picker
        v-else-if="f.type === 'datetime'"
        v-model="model[f.key]"
        type="datetime"
        value-format="YYYY-MM-DD HH:mm:ss"
        :placeholder="f.placeholder || '请选择日期时间'"
        style="width: 100%"
        :disabled="readonly"
      />
      <el-time-picker
        v-else-if="f.type === 'time'"
        v-model="model[f.key]"
        value-format="HH:mm"
        :placeholder="f.placeholder || '请选择时间'"
        style="width: 100%"
        :disabled="readonly"
      />

      <!-- 门店 -->
      <StoreSelect v-else-if="f.type === 'store'" v-model="model[f.key]" />

      <!-- 图片 -->
      <ImageUploader
        v-else-if="f.type === 'image'"
        v-model="model[f.key]"
        :max="f.rules?.maxCount || 9"
      />

      <!-- 开关 -->
      <el-switch v-else-if="f.type === 'switch'" v-model="model[f.key]" :disabled="readonly" />

      <!-- 评分 -->
      <el-rate v-else-if="f.type === 'rate'" v-model="model[f.key]" :max="f.rules?.max || 5" show-score :disabled="readonly" />

      <!-- 兜底 -->
      <el-input v-else v-model="model[f.key]" :placeholder="f.placeholder" :disabled="readonly" />

      <div v-if="f.tip" class="m-tip">{{ f.tip }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import StoreSelect from './StoreSelect.vue'
import ImageUploader from './ImageUploader.vue'
import type { FormField } from '@/types'

const props = defineProps<{
  fields: FormField[]
  modelValue: Record<string, any>
  readonly?: boolean
}>()

const model = computed(() => props.modelValue)
const sortedFields = computed(() =>
  [...(props.fields || [])].sort((a, b) => (a.sort || 0) - (b.sort || 0))
)
</script>

<style scoped>
.fields :deep(.el-radio),
.fields :deep(.el-checkbox) {
  margin-right: 8px;
  margin-bottom: 8px;
  border-radius: 16px;
}

.wrap-group {
  display: flex;
  flex-wrap: wrap;
  row-gap: 8px;
}

.is-half {
  display: inline-block;
  width: calc(50% - 6px);
  vertical-align: top;
}

.is-half:nth-child(even) {
  margin-left: 6px;
  margin-right: 0;
}

@media (max-width: 360px) {
  .is-half {
    width: 100%;
  }
  .is-half:nth-child(even) {
    margin-left: 0;
  }
}

.readonly :deep(.el-input__wrapper),
.readonly :deep(.el-textarea__inner) {
  box-shadow: none;
  background: transparent;
  padding-left: 0;
}
</style>
