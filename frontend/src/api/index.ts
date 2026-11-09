import http, { download } from './http'

/** 登录 / 个人 */
export const authApi = {
  publicConfig: () => http.get<any, any>('/public/config'),
  login: (username: string, password: string) => http.post<any, any>('/auth/login', { username, password }),
  wecomUrl: (redirect: string) => http.get<any, any>('/auth/wecom/url', { params: { redirect } }),
  mockLogin: (userId: string, name?: string) => http.post<any, any>('/auth/wecom/mock-login', { userId, name }),
  me: () => http.get<any, any>('/auth/me'),
  logout: () => http.post<any, any>('/auth/logout'),
  changePassword: (oldPassword: string, newPassword: string) =>
    http.put<any, any>('/auth/password', { oldPassword, newPassword })
}

/** 员工端 */
export const formApi = {
  cards: () => http.get<any, any>('/forms'),
  detail: (id: number | string) => http.get<any, any>(`/forms/${id}`),
  submit: (payload: any) => http.post<any, any>('/submissions', payload),
  mySubmissions: (params: any) => http.get<any, any>('/my/submissions', { params }),
  mySummary: () => http.get<any, any>('/my/submissions/summary'),
  submissionDetail: (id: number | string) => http.get<any, any>(`/submissions/${id}`),
  cancel: (id: number | string, reason: string) => http.post<any, any>(`/submissions/${id}/cancel`, { reason }),
  storeSearch: (keyword: string, limit = 20) =>
    http.get<any, any>('/stores/search', { params: { keyword, limit } }),
  upload: (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    return http.post<any, any>('/upload', fd, { headers: { 'Content-Type': 'multipart/form-data' } })
  },
  exportMine: (params: any) => download('/my/export?' + toQuery(params), '我的提交记录.xlsx'),

  /** 核销：本人 / 同部门同事（是否允许由后台「核销权限」开关决定） */
  verifySelf: (id: number | string, remark = '') =>
    http.post<any, any>(`/submissions/${id}/verify`, { remark }),
  /** 核销台：可选表单 */
  verifyForms: () => http.get<any, any>('/verify/forms'),
  /** 核销台：按表单/关键字查询记录 */
  verifyDesk: (params: any) => http.get<any, any>('/verify/records', { params })
}

/** 后台 */
export const adminApi = {
  stats: () => http.get<any, any>('/admin/stats'),

  fieldTypes: () => http.get<any, any>('/admin/form-field-types'),
  formList: (params: any) => http.get<any, any>('/admin/forms', { params }),
  formDetail: (id: number | string) => http.get<any, any>(`/admin/forms/${id}`),
  createForm: (payload: any) => http.post<any, any>('/admin/forms', payload),
  updateForm: (id: number | string, payload: any) => http.put<any, any>(`/admin/forms/${id}`, payload),
  setFormStatus: (id: number | string, status: number) =>
    http.put<any, any>(`/admin/forms/${id}/status`, { status }),
  deleteForm: (id: number | string, force = false) =>
    http.delete<any, any>(`/admin/forms/${id}`, { params: { force: force ? 1 : 0 } }),

  submissionList: (params: any) => http.get<any, any>('/admin/submissions', { params }),
  submissionDetail: (id: number | string) => http.get<any, any>(`/admin/submissions/${id}`),
  verify: (id: number | string, remark = '') =>
    http.post<any, any>(`/admin/submissions/${id}/verify`, { remark }),
  reject: (id: number | string, remark = '') =>
    http.post<any, any>(`/admin/submissions/${id}/reject`, { remark }),
  cancelSubmission: (id: number | string, reason = '') =>
    http.post<any, any>(`/admin/submissions/${id}/cancel`, { reason }),
  deleteSubmission: (id: number | string) => http.delete<any, any>(`/admin/submissions/${id}`),
  exportSubmissions: (params: any) => download('/admin/export/submissions?' + toQuery(params), '提交记录.xlsx'),

  storeList: (params: any) => http.get<any, any>('/admin/stores', { params }),
  storeRegions: () => http.get<any, any>('/admin/stores/regions'),
  storeMembers: (id: number | string) => http.get<any, any>(`/admin/stores/${id}/members`),
  createStore: (payload: any) => http.post<any, any>('/admin/stores', payload),
  updateStore: (id: number | string, payload: any) => http.put<any, any>(`/admin/stores/${id}`, payload),
  deleteStore: (id: number | string) => http.delete<any, any>(`/admin/stores/${id}`),

  /** 组织架构 / 门店 / 门店人员：统一导入导出（含关联核查） */
  importTemplate: () => download('/admin/import/template', '组织门店导入模板.xlsx'),
  importExport: () => download('/admin/import/export', '组织门店数据.xlsx'),
  importCheck: () => http.get<any, any>('/admin/import/check'),
  importOrg: (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    return http.post<any, any>('/admin/import/org', fd, { timeout: 120000 })
  },

  orgTree: () => http.get<any, any>('/admin/org/tree'),
  deptOptions: () => http.get<any, any>('/admin/org/depts/options'),
  createDept: (payload: any) => http.post<any, any>('/admin/org/depts', payload),
  updateDept: (id: number | string, payload: any) => http.put<any, any>(`/admin/org/depts/${id}`, payload),
  deleteDept: (id: number | string) => http.delete<any, any>(`/admin/org/depts/${id}`),
  employeeList: (params: any) => http.get<any, any>('/admin/org/employees', { params }),
  createEmployee: (payload: any) => http.post<any, any>('/admin/org/employees', payload),
  updateEmployee: (id: number | string, payload: any) =>
    http.put<any, any>(`/admin/org/employees/${id}`, payload),
  deleteEmployee: (id: number | string) => http.delete<any, any>(`/admin/org/employees/${id}`),
  resetPassword: (id: number | string, password = '') =>
    http.post<any, any>(`/admin/org/employees/${id}/reset-password`, { password }),
  syncOrg: () => http.post<any, any>('/admin/org/sync'),

  settings: () => http.get<any, any>('/admin/settings'),
  updateSettings: (group: string, items: any[]) => http.put<any, any>('/admin/settings', { group, items }),
  updateSwitch: (key: string, value: boolean) =>
    http.put<any, any>('/admin/settings/switch', { key, value }),
  updateAppearance: (payload: any) => http.put<any, any>('/admin/settings/appearance', payload),
  logs: (params: any) => http.get<any, any>('/admin/logs', { params })
}

function toQuery(params: Record<string, any>) {
  const sp = new URLSearchParams()
  Object.keys(params || {}).forEach((k) => {
    const v = params[k]
    if (v !== undefined && v !== null && v !== '') sp.append(k, String(v))
  })
  return sp.toString()
}
