<template>
  <div class="navbar" :style="{ background: bg }">
    <div class="left" @click="onBack">
      <el-icon v-if="back" :size="20"><ArrowLeft /></el-icon>
    </div>
    <div class="title">{{ title }}</div>
    <div class="right">
      <slot name="right" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

const props = defineProps<{ title?: string; back?: boolean; transparent?: boolean }>()
const router = useRouter()
const bg = props.transparent ? 'transparent' : '#fff'

function onBack() {
  if (!props.back) return
  if (window.history.length > 1) router.back()
  else router.replace('/')
}
</script>

<style scoped>
.navbar {
  position: sticky;
  top: 0;
  z-index: 20;
  height: 48px;
  display: flex;
  align-items: center;
  padding: 0 10px;
  border-bottom: 1px solid var(--border-color);
  backdrop-filter: blur(10px);
}

.left,
.right {
  width: 44px;
  display: flex;
  align-items: center;
}

.right {
  justify-content: flex-end;
}

.title {
  flex: 1;
  text-align: center;
  font-size: 16px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
