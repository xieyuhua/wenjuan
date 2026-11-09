<template>
  <el-container class="admin-layout">
    <el-aside v-if="!isMobile" width="216px" class="aside">
      <div class="brand" @click="router.push('/admin/dashboard')">
        <img v-if="app.appearance.logoUrl" :src="app.appearance.logoUrl" class="logo" alt="logo" />
        <div v-else class="logo-fallback">{{ (app.appearance.siteName || '表')[0] }}</div>
        <div class="brand-text">
          <div class="name">{{ app.appearance.siteName }}</div>
          <div class="sub">管理后台</div>
        </div>
      </div>
      <el-menu :default-active="activeMenu" router class="menu" :collapse="false">
        <el-menu-item v-for="m in menus" :key="m.path" :index="m.path">
          <el-icon><component :is="m.icon" /></el-icon>
          <span>{{ m.label }}</span>
        </el-menu-item>
      </el-menu>
      <div class="aside-footer">
        <el-button link @click="router.push('/')">
          <el-icon><Back /></el-icon>
          返回员工端
        </el-button>
      </div>
    </el-aside>

    <el-drawer v-model="drawer" direction="ltr" size="230px" :with-header="false" class="drawer-menu">
      <div class="brand">
        <div class="logo-fallback">{{ (app.appearance.siteName || '表')[0] }}</div>
        <div class="brand-text">
          <div class="name">{{ app.appearance.siteName }}</div>
          <div class="sub">管理后台</div>
        </div>
      </div>
      <el-menu :default-active="activeMenu" router @select="drawer = false">
        <el-menu-item v-for="m in menus" :key="m.path" :index="m.path">
          <el-icon><component :is="m.icon" /></el-icon>
          <span>{{ m.label }}</span>
        </el-menu-item>
      </el-menu>
    </el-drawer>

    <el-container>
      <el-header class="header">
        <div class="header-left">
          <el-icon v-if="isMobile" class="hamburger" :size="20" @click="drawer = true"><Expand /></el-icon>
          <div class="page-title">{{ route.meta.title || '管理后台' }}</div>
        </div>
        <div class="header-right">
          <el-tag v-if="user.profile?.roleName" size="small" type="info" effect="plain">
            {{ user.profile?.roleName }}
          </el-tag>
          <el-dropdown @command="onCommand">
            <span class="user-box">
              <el-avatar :size="28" :src="user.profile?.avatar || ''">{{ (user.profile?.name || 'U')[0] }}</el-avatar>
              <span class="uname">{{ user.profile?.name }}</span>
              <el-icon><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="home">员工端</el-dropdown-item>
                <el-dropdown-item command="profile">个人中心</el-dropdown-item>
                <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <el-main class="main">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import {
  DataBoard, Document, Tickets, Shop, OfficeBuilding, Brush, Setting, Memo, Back, Expand, ArrowDown
} from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { useAppStore } from '@/stores/app'

const route = useRoute()
const router = useRouter()
const user = useUserStore()
const app = useAppStore()

const drawer = ref(false)
const isMobile = ref(window.innerWidth < 900)
const onResize = () => (isMobile.value = window.innerWidth < 900)
onMounted(() => window.addEventListener('resize', onResize))
onUnmounted(() => window.removeEventListener('resize', onResize))

const menus = [
  { path: '/admin/dashboard', label: '概览', icon: DataBoard },
  { path: '/admin/forms', label: '表单管理', icon: Document },
  { path: '/admin/submissions', label: '提交记录', icon: Tickets },
  { path: '/admin/stores', label: '门店管理', icon: Shop },
  { path: '/admin/org', label: '组织架构', icon: OfficeBuilding },
  { path: '/admin/appearance', label: '装修设置', icon: Brush },
  { path: '/admin/settings', label: '系统设置', icon: Setting },
  { path: '/admin/logs', label: '操作日志', icon: Memo }
]

const activeMenu = computed(() => {
  if (route.path.startsWith('/admin/forms')) return '/admin/forms'
  return route.path
})

async function onCommand(cmd: string) {
  if (cmd === 'home') router.push('/')
  if (cmd === 'profile') router.push('/profile')
  if (cmd === 'logout') {
    await ElMessageBox.confirm('确定退出登录吗？', '提示', { type: 'warning' })
    user.logout()
    router.replace('/login')
  }
}
</script>

<style scoped>
.admin-layout {
  min-height: 100vh;
  background: #f5f7fa;
}

.aside {
  background: #fff;
  border-right: 1px solid #eef1f6;
  display: flex;
  flex-direction: column;
  position: sticky;
  top: 0;
  height: 100vh;
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 18px 16px;
  cursor: pointer;
}

.logo {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  object-fit: cover;
}

.logo-fallback {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  background: linear-gradient(135deg, var(--theme-color), #6aa9ff);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
}

.brand-text .name {
  font-weight: 700;
  font-size: 14px;
  line-height: 1.2;
}

.brand-text .sub {
  font-size: 11px;
  color: var(--text-light);
}

.menu {
  border-right: none;
  flex: 1;
}

.menu :deep(.el-menu-item.is-active) {
  background: rgba(22, 119, 255, 0.08);
  border-radius: 8px;
  margin: 4px 10px;
  color: var(--theme-color);
  font-weight: 600;
}

.menu :deep(.el-menu-item) {
  height: 44px;
  margin: 4px 10px;
  border-radius: 8px;
}

.aside-footer {
  padding: 12px 16px;
  border-top: 1px solid #eef1f6;
}

.header {
  background: #fff;
  border-bottom: 1px solid #eef1f6;
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 56px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.hamburger {
  cursor: pointer;
}

.page-title {
  font-weight: 600;
  font-size: 16px;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.user-box {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  outline: none;
}

.uname {
  font-size: 13px;
}

.main {
  padding: 16px;
}
</style>
