import http from '../http'

/** 后台 · 工作台维护（分类 + 入口 + 拖动排序） */
export const adminWorkbenchApi = {
  workbenchList: (params?: any) => http.get<any, any>('/admin/workbench', { params }),
  createWorkbenchCategory: (payload: any) => http.post<any, any>('/admin/workbench/categories', payload),
  updateWorkbenchCategory: (id: number | string, payload: any) =>
    http.put<any, any>(`/admin/workbench/categories/${id}`, payload),
  deleteWorkbenchCategory: (id: number | string) => http.delete<any, any>(`/admin/workbench/categories/${id}`),
  sortWorkbenchCategories: (items: any[]) => http.put<any, any>('/admin/workbench/sort/categories', items),
  createWorkbenchApp: (payload: any) => http.post<any, any>('/admin/workbench/apps', payload),
  updateWorkbenchApp: (id: number | string, payload: any) =>
    http.put<any, any>(`/admin/workbench/apps/${id}`, payload),
  deleteWorkbenchApp: (id: number | string) => http.delete<any, any>(`/admin/workbench/apps/${id}`),
  sortWorkbenchApps: (items: any[]) => http.put<any, any>('/admin/workbench/sort/apps', items)
}
