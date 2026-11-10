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

  /** 核销：本人 / 同部门同事（是否允许由后台「核销权限」开关决定） */
  verifySelf: (id: number | string, remark = '') =>
    http.post<any, any>(`/submissions/${id}/verify`, { remark }),
  /** 核销台：可选表单 */
  verifyForms: () => http.get<any, any>('/verify/forms'),
  /** 核销台：按表单/关键字查询记录 */
  verifyDesk: (params: any) => http.get<any, any>('/verify/records', { params })
}
