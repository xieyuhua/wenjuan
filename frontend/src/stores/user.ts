import { defineStore } from 'pinia'
import { authApi } from '@/api'
import { clearToken, getToken, setToken } from '@/api/http'
import type { Profile } from '@/types'

export const useUserStore = defineStore('user', {
  state: () => ({
    token: getToken(),
    profile: null as Profile | null
  }),
  getters: {
    isLogin: (s) => !!s.token,
    isAdmin: (s) => !!s.profile?.isAdmin,
    isSuperAdmin: (s) => !!s.profile?.isSuperAdmin,
    displayName: (s) => s.profile?.name || '未登录'
  },
  actions: {
    applyLogin(res: any) {
      this.token = res.token
      this.profile = res.profile
      setToken(res.token)
    },
    async loginByPassword(username: string, password: string) {
      const res = await authApi.login(username, password)
      this.applyLogin(res)
      return res
    },
    async loginByMock(userId: string) {
      const res = await authApi.mockLogin(userId)
      this.applyLogin(res)
      return res
    },
    async fetchProfile() {
      if (!this.token) return null
      try {
        this.profile = await authApi.me()
      } catch {
        this.logout()
      }
      return this.profile
    },
    logout() {
      clearToken()
      this.token = ''
      this.profile = null
    }
  }
})
