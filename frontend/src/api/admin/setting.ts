import http from '../http'

/** 后台 · 系统设置 / 装修 / 操作日志 */
export const adminSettingApi = {
  settings: () => http.get<any, any>('/admin/settings'),
  updateSettings: (group: string, items: any[]) => http.put<any, any>('/admin/settings', { group, items }),
  updateSwitch: (key: string, value: boolean) =>
    http.put<any, any>('/admin/settings/switch', { key, value }),
  updateAppearance: (payload: any) => http.put<any, any>('/admin/settings/appearance', payload),
  logs: (params: any) => http.get<any, any>('/admin/logs', { params })
}
