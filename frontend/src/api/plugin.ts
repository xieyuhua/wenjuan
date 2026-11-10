import http from './http'

/** 插件模块（当前登录人可用） */
export const pluginApi = {
  modules: () => http.get<any, any>('/plugins')
}
