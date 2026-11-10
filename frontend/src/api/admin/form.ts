import http, { download } from '../http'
import { toQuery } from '../query'

/** 后台 · 插件模块管理 */
export const adminPluginApi = {
  plugins: () => http.get<any, any>('/admin/plugins'),
  updatePlugin: (id: number | string, payload: any) => http.put<any, any>(`/admin/plugins/${id}`, payload)
}

/** 后台 · 表单中心（概览、表单定义、提交记录、核销与导出） */
export const adminFormApi = {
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
  exportSubmissions: (params: any) => download('/admin/export/submissions?' + toQuery(params), '提交记录.xlsx')
}
