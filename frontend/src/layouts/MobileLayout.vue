<template>
  <div class="mobile-layout">
    <router-view v-slot="{ Component }">
      <component :is="Component" />
    </router-view>

    <nav v-if="showTab" class="tabbar">
      <router-link
        v-for="t in tabs"
        :key="t.name"
        :to="t.path"
        class="tab"
        :class="{ active: isActive(t.path) }"
      >
        <el-icon :size="21"><component :is="t.icon" /></el-icon>
        <span>{{ t.label }}</span>
        <i v-if="t.name === 'workbench' && pendingCount > 0" class="dot"></i>
      </router-link>
    </nav>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { User, Grid } from '@element-plus/icons-vue'
import { formApi } from '@/api'
import { useAppStore } from '@/stores/app'

const route = useRoute()
const app = useAppStore()
const pendingCount = ref(0)

// 表单 / 记录 / 核销 不再占底部 Tab，统一由工作台入口进入（见工作台 tiles）
// 底部只保留 工作台 / 我的，各功能页带返回按钮回到工作台
const tabs = [
  { name: 'workbench', label: '工作台', path: '/', icon: Grid },
  { name: 'profile', label: '我的', path: '/profile', icon: User }
]

// 这些页面从工作台进入，底部高亮仍落在「工作台」
const SUB_PATHS = ['/forms', '/records', '/verify', '/booking']

const showTab = computed(() => !!route.meta.tab)
const isActive = (path: string) => {
  if (path !== '/') return route.path === path || route.path.startsWith(path + '/')
  const p = route.path || '/'
  if (p === '/' || p === '') return true
  return SUB_PATHS.some((s) => p === s || p.startsWith(s + '/'))
}

async function loadSummary() {
  if (!app.switches.selfView) return
  try {
    const sum = await formApi.mySummary()
    pendingCount.value = sum?.pending || 0
  } catch {
    /* ignore */
  }
}

onMounted(loadSummary)
watch(() => route.path, loadSummary)
</script>

<style scoped>
.mobile-layout {
  min-height: 100vh;
  padding-bottom: calc(56px + var(--safe-bottom));
}

.tabbar {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 40;
  height: calc(56px + var(--safe-bottom));
  padding-bottom: var(--safe-bottom);
  display: flex;
  background: rgba(255, 255, 255, 0.97);
  backdrop-filter: blur(12px);
  border-top: 1px solid var(--border-color);
}

.tab {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  font-size: 11px;
  color: var(--text-light);
  position: relative;
}

.tab.active {
  color: var(--theme-color);
  font-weight: 600;
}

.dot {
  position: absolute;
  top: 8px;
  right: 28%;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #e5484d;
}
</style>
