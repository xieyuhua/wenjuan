import { defineStore } from 'pinia'
import { authApi, pluginApi } from '@/api'
import type { Appearance, PluginModule, Switches, VerifyMode } from '@/types'

const defaultAppearance: Appearance = {
  siteName: '企业内部表单中心',
  logoUrl: '',
  themeColor: '#1677ff',
  bannerUrl: '',
  notice: '',
  footerText: '© 企业内部表单中心',
  cardColumns: 2,
  cardRadius: 16,
  bgColor: '#f4f6fb',
  showNotice: true,
  showSearch: true,
  homeTitle: '待办表单',
  homeSubtitle: '请选择需要填写的表单'
}

const defaultSwitches: Switches = {
  wecomLogin: true,
  passwordLogin: true,
  formCenter: true,
  selfView: true,
  export: true,
  verify: true,
  register: false,
  orgSync: true
}

export const useAppStore = defineStore('app', {
  state: () => ({
    loaded: false,
    siteName: '企业内部表单中心',
    companyName: '',
    env: 'dev',
    mockLogin: false,
    wecomEnabled: false,
    mockLoginUsers: [] as any[],
    appearance: { ...defaultAppearance },
    switches: { ...defaultSwitches },
    /** 全局核销档位：admin 仅后台 / self 本人 / peer 本人+同部门 / dept 本部门及下级 / all 全部可见范围 */
    verifyMode: 'admin' as VerifyMode,
    /** 可核销他人记录的角色名单（决定谁能全量核销） */
    verifyRoles: ['super_admin', 'admin', 'manager'] as string[],
    /** 门店预约：移动端可查看范围（self 仅本人 / store 同门店） */
    bookingView: 'self' as 'self' | 'store',
    /** 门店预约：确认到店档位（self 本人 / store 同门店员工 / admin 仅后台） */
    bookingConfirm: 'self' as 'self' | 'store' | 'admin',
    /** 当前登录人可用的插件模块（表单中心 / 后续新插件） */
    modules: [] as PluginModule[],
    modulesLoaded: false
  }),
  actions: {
    async loadConfig(force = false) {
      if (this.loaded && !force) return
      try {
        const cfg = await authApi.publicConfig()
        this.siteName = cfg.siteName || cfg.appearance?.siteName || '企业内部表单中心'
        this.companyName = cfg.companyName || ''
        this.env = cfg.env || 'dev'
        this.mockLogin = !!cfg.mockLogin
        this.wecomEnabled = !!cfg.wecomEnabled
        this.mockLoginUsers = cfg.mockLoginUsers || []
        this.appearance = { ...defaultAppearance, ...(cfg.appearance || {}) }
        this.switches = { ...defaultSwitches, ...(cfg.switches || {}) }
        this.verifyMode = (cfg.verifyMode || 'admin') as VerifyMode
        if (Array.isArray(cfg.verifyRoles)) this.verifyRoles = cfg.verifyRoles
        this.bookingView = cfg.bookingView === 'store' ? 'store' : 'self'
        this.bookingConfirm = cfg.bookingConfirm === 'store' || cfg.bookingConfirm === 'admin' ? cfg.bookingConfirm : 'self'
        this.applyTheme()
        this.loaded = true
        if (document.title !== this.appearance.siteName) document.title = this.appearance.siteName
      } catch {
        this.loaded = true
      }
    },
    applyTheme() {
      const a = this.appearance
      const root = document.documentElement
      root.style.setProperty('--theme-color', a.themeColor || '#1677ff')
      root.style.setProperty('--bg-color', a.bgColor || '#f4f6fb')
      root.style.setProperty('--card-radius', `${a.cardRadius || 16}px`)
      root.style.setProperty('--el-color-primary', a.themeColor || '#1677ff')
      root.style.setProperty('--el-color-primary-light-3', a.themeColor || '#1677ff')
    },
    setAppearance(a: Partial<Appearance>) {
      this.appearance = { ...this.appearance, ...a }
      this.siteName = this.appearance.siteName
      this.applyTheme()
    },
    /** 拉取当前登录人可用的插件模块；未登录时清空 */
    async loadModules(force = false) {
      if (this.modulesLoaded && !force) return
      try {
        const res = await pluginApi.modules()
        this.modules = res.list || []
      } catch {
        this.modules = []
      } finally {
        this.modulesLoaded = true
      }
    },
    resetModules() {
      this.modules = []
      this.modulesLoaded = false
    }
  },
  getters: {
    /** 是否拥有某个插件模块的使用权（模块信息未加载时放行，避免闪屏误拦） */
    hasModule: (state) => (key?: string) => {
      if (!key || !state.modulesLoaded) return true
      return state.modules.some((m) => m.key === key)
    }
  }
})
