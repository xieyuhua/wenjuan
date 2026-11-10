<template>
  <div class="mobile-layout">
    <router-view v-slot="{ Component }">
      <component :is="Component" />
    </router-view>

    <nav v-if="showTab" class="tabbar">
      <router-link v-for="t in tabs" :key="t.name" :to="t.path" class="tab" :class="{ active: isActive(t.path) }">
        <el-icon :size="21"><component :is="t.icon" /></el-icon>
        <span>{{ t.label }}</span>
        <i v-if="t.name === 'records' && pendingCount > 0" class="dot"></i>
      </router-link>
    </nav>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { House, Tickets, User, CircleCheck, Grid } from '@element-plus/icons-vue'
import { formApi } from '@/api'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const app = useAppStore()
const user = useUserStore()
const pendingCount = ref(0)

// 核销台入口：核销功能开启，且（允许本人/同事核销 或 当前账号是后台账号）
const showVerifyTab = computed(
  () => app.switches.verify && (app.verifyMode !== 'admin' || user.isAdmin)
)

// 表单中心是插件模块：模块停用或当前人无权限时，相关 tab 一并隐藏
const hasForm = computed(() => app.hasModule('form'))

const tabs = computed(() => {
  const base = [{ name: 'workbench', label: '工作台', path: '/', icon: Grid }]
  if (hasForm.value) {
    base.push({ name: 'home', label: '表单', path: '/forms', icon: House })
    base.push({ name: 'records', label: '记录', path: '/records', icon: Tickets })
  }
  if (hasForm.value && showVerifyTab.value) {
    base.push({ name: 'verify', label: '核销', path: '/verify', icon: CircleCheck })
  }
  base.push({ name: 'profile', label: '我的', path: '/profile', icon: User })
  return base
})

const showTab = computed(() => !!route.meta.tab)
const isActive = (path: string) =>
  path === '/' ? route.path === '/' || route.path === '' : route.path === path || route.path.startsWith(path + '/')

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
