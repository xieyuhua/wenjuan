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
        <template v-for="g in menus" :key="g.key">
          <el-sub-menu v-if="g.label" :index="g.key">
            <template #title>
              <span v-if="g.emoji" class="g-emoji">{{ g.emoji }}</span>
              <el-icon v-else><component :is="g.icon" /></el-icon>
              <span>{{ g.label }}</span>
            </template>
            <el-menu-item v-for="m in g.items" :key="m.path" :index="m.path">
              <el-icon><component :is="m.icon" /></el-icon>
              <span>{{ m.label }}</span>
            </el-menu-item>
          </el-sub-menu>
          <el-menu-item v-for="m in g.items" v-else :key="m.path" :index="m.path">
            <el-icon><component :is="m.icon" /></el-icon>
            <span>{{ m.label }}</span>
          </el-menu-item>
        </template>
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
        <template v-for="g in menus" :key="g.key">
          <el-sub-menu v-if="g.label" :index="g.key">
            <template #title>
              <span v-if="g.emoji" class="g-emoji">{{ g.emoji }}</span>
              <el-icon v-else><component :is="g.icon" /></el-icon>
              <span>{{ g.label }}</span>
            </template>
            <el-menu-item v-for="m in g.items" :key="m.path" :index="m.path">
              <el-icon><component :is="m.icon" /></el-icon>
              <span>{{ m.label }}</span>
            </el-menu-item>
          </el-sub-menu>
          <el-menu-item v-for="m in g.items" v-else :key="m.path" :index="m.path">
            <el-icon><component :is="m.icon" /></el-icon>
            <span>{{ m.label }}</span>
          </el-menu-item>
        </template>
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
  DataBoard, Document, Tickets, Shop, OfficeBuilding, Brush, Setting, Memo, Back, Expand, ArrowDown, Grid, Box, Calendar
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
onMounted(() => {
  window.addEventListener('resize', onResize)
  app.loadModules()
})
onUnmounted(() => window.removeEventListener('resize', onResize))

type MenuItem = { path: string; label: string; icon: any }
type MenuGroup = { key: string; label: string; emoji?: string; icon: any; items: MenuItem[] }

// 菜单图标：模块菜单里存的是图标名，这里映射成组件（未识别用 Document）
const ICONS: Record<string, any> = {
  DataBoard, Document, Tickets, Shop, OfficeBuilding, Brush, Setting, Memo, Grid, Box, Calendar
}
const iconOf = (name?: string) => (name && ICONS[name]) || Document

// 菜单分三块：平台级（工作台 / 装修）→ 各插件模块（二级菜单来自模块配置）→ 系统级
// 平台级与系统级都不属于任何插件，模块停用 / 无权时它们照常显示
const menus = computed<MenuGroup[]>(() => {
  const groups: MenuGroup[] = [
    {
      key: 'base',
      label: '',
      icon: Grid,
      items: [
        { path: '/admin/workbench', label: '工作台维护', icon: Grid },
        { path: '/admin/appearance', label: '工作台装修', icon: Brush }
      ]
    }
  ]
  app.modules.forEach((m: any) => {
    const items = (m.menus || []) as { path: string; title: string; icon?: string }[]
    if (!items.length) return
    groups.push({
      key: 'plugin-' + m.key,
      label: m.name,
      emoji: m.icon && !/^(https?:)?\//.test(m.icon) ? m.icon : undefined,
      icon: Box,
      items: items.map((x) => ({ path: x.path, label: x.title, icon: iconOf(x.icon) }))
    })
  })
  groups.push({
    key: 'system',
    label: '',
    icon: Setting,
    items: [
      { path: '/admin/stores', label: '门店管理', icon: Shop },
      { path: '/admin/org', label: '组织架构', icon: OfficeBuilding },
      { path: '/admin/plugins', label: '插件模块', icon: Box },
      { path: '/admin/settings', label: '系统设置', icon: Setting },
      { path: '/admin/logs', label: '操作日志', icon: Memo }
    ]
  })
  return groups
})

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

.g-emoji {
  width: 18px;
  margin-right: 8px;
  font-size: 15px;
  line-height: 1;
  text-align: center;
  flex: none;
}

.menu :deep(.el-sub-menu__title) {
  height: 44px;
  margin: 4px 10px;
  border-radius: 8px;
  font-weight: 600;
  color: #334155;
}

.menu :deep(.el-sub-menu .el-menu-item) {
  height: 40px;
  margin: 2px 10px 2px 18px;
  padding-left: 34px !important;
  min-width: 0;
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
