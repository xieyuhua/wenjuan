import http, { download } from '../http'
import { toQuery } from '../query'

/** 后台 · 门店维护 + 门店/组织/人员统一 Excel 导入导出（含关联核查） */
export const adminStoreApi = {
  storeList: (params: any) => http.get<any, any>('/admin/stores', { params }),
  /** 门店下拉远程搜索（编码 / 名称 / 城市），仅返回启用门店 */
  storeSearch: (keyword: string, limit = 30) =>
    http.get<any, any>('/stores/search', { params: { keyword, limit } }),
  storeRegions: () => http.get<any, any>('/admin/stores/regions'),
  storeMembers: (id: number | string) => http.get<any, any>(`/admin/stores/${id}/members`),
  createStore: (payload: any) => http.post<any, any>('/admin/stores', payload),
  updateStore: (id: number | string, payload: any) => http.put<any, any>(`/admin/stores/${id}`, payload),
  deleteStore: (id: number | string) => http.delete<any, any>(`/admin/stores/${id}`),

  importTemplate: () => download('/admin/import/template', '组织门店导入模板.xlsx'),
  importExport: () => download('/admin/import/export', '组织门店数据.xlsx'),
  importCheck: () => http.get<any, any>('/admin/import/check'),
  importOrg: (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    return http.post<any, any>('/admin/import/org', fd, { timeout: 120000 })
  }
}
