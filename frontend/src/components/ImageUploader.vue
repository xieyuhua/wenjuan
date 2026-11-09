<template>
  <div class="uploader">
    <div v-for="(url, i) in list" :key="url + i" class="thumb">
      <el-image :src="url" fit="cover" :preview-src-list="list" :initial-index="i" preview-teleported class="img" />
      <span class="del" @click="remove(i)">×</span>
    </div>
    <label v-if="list.length < max" class="add">
      <input type="file" accept="image/*" hidden @change="onFile" />
      <el-icon :size="20" v-if="!uploading"><Plus /></el-icon>
      <el-icon v-else class="is-loading"><Loading /></el-icon>
      <span class="add-text">{{ list.length }}/{{ max }}</span>
    </label>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { formApi } from '@/api'

const props = defineProps<{
  modelValue: string[] | undefined
  max?: number
}>()
const emit = defineEmits<{ (e: 'update:modelValue', v: string[]): void }>()

const uploading = ref(false)
const max = computed(() => props.max || 9)
const list = computed(() => (Array.isArray(props.modelValue) ? props.modelValue : []))

async function onFile(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (file.size > 10 * 1024 * 1024) {
    ElMessage.error('图片不能超过 10MB')
    return
  }
  uploading.value = true
  try {
    const att = await formApi.upload(file)
    emit('update:modelValue', [...list.value, att.url])
  } catch {
    /* 已提示 */
  } finally {
    uploading.value = false
  }
}

function remove(i: number) {
  const next = [...list.value]
  next.splice(i, 1)
  emit('update:modelValue', next)
}
</script>

<style scoped>
.uploader {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.thumb,
.add {
  width: 78px;
  height: 78px;
  border-radius: 10px;
  overflow: hidden;
  position: relative;
  background: #f6f8fb;
  border: 1px dashed #d8e0ec;
}

.img {
  width: 100%;
  height: 100%;
}

.del {
  position: absolute;
  top: 2px;
  right: 2px;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: rgba(0, 0, 0, 0.5);
  color: #fff;
  font-size: 12px;
  line-height: 17px;
  text-align: center;
  cursor: pointer;
}

.add {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 2px;
  color: var(--text-light);
  cursor: pointer;
}

.add-text {
  font-size: 10px;
}
</style>
