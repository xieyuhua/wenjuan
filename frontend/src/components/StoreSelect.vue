<template>
  <el-select
    :model-value="modelValue"
    filterable
    remote
    clearable
    :remote-method="search"
    :loading="loading"
    placeholder="输入门店名称 / 编码 / 城市搜索"
    class="store-select"
    @update:model-value="onSelect"
    @visible-change="onVisible"
  >
    <el-option v-for="s in options" :key="s.id" :label="`${s.name}（${s.code}）`" :value="String(s.id)">
      <div class="opt">
        <span class="name">{{ s.name }}</span>
        <span class="meta">{{ s.region }} · {{ s.city || '-' }} · {{ s.code }}</span>
      </div>
    </el-option>
    <template #empty>
      <div class="empty-tip">没有匹配的门店，试试其他关键词</div>
    </template>
  </el-select>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { formApi } from '@/api'
import type { StoreItem } from '@/types'

const props = defineProps<{ modelValue: string | number | null | undefined }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: string | number): void }>()

const options = ref<StoreItem[]>([])
const loading = ref(false)

async function search(keyword: string) {
  loading.value = true
  try {
    const res = await formApi.storeSearch(keyword || '', 30)
    options.value = res.list || []
  } finally {
    loading.value = false
  }
}

function onSelect(v: any) {
  emit('update:modelValue', v == null ? '' : v)
}

function onVisible(visible: boolean) {
  if (visible && options.value.length === 0) search('')
}

onMounted(() => search(''))
</script>

<style scoped>
.store-select {
  width: 100%;
}

.opt {
  display: flex;
  flex-direction: column;
  line-height: 1.35;
}

.opt .name {
  font-size: 14px;
}

.opt .meta {
  font-size: 11px;
  color: var(--text-light);
}

.empty-tip {
  padding: 12px;
  text-align: center;
  color: var(--text-light);
  font-size: 12px;
}
</style>
