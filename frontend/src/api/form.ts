import http, { download } from './http'
import { toQuery } from './query'

/** 表单中心（员工端）：待办表单、提交、我的记录、核销台 */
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

  /** 表单提交记录：可查看 / 导出的表单（由表单的导出权限决定） */
  exportableForms: () => http.get<any, any>('/my/exportable-forms'),
  /** 表单提交记录列表 */
  formRecords: (params: any) => http.get<any, any>('/my/form-records', { params }),
  /** 导出表单提交记录：formId 为空 = 全部可导出表单（每个表单一个 Sheet） */
  exportFormRecords: (params: any = {}) =>
    download('/my/form-export?' + toQuery(params), params.formId ? '表单记录.xlsx' : '全部表单记录.xlsx'),

  /** 核销：本人 / 同部门同事（是否允许由后台「核销权限」开关决定） */
  verifySelf: (id: number | string, remark = '') =>
    http.post<any, any>(`/submissions/${id}/verify`, { remark }),
  /** 核销台：可选表单 */
  verifyForms: () => http.get<any, any>('/verify/forms'),
  /** 核销台：按表单/关键字查询记录 */
  verifyDesk: (params: any) => http.get<any, any>('/verify/records', { params })
}
