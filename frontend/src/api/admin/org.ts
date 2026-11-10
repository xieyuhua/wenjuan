import http from '../http'

/** 后台 · 组织架构：部门树、成员、企业微信通讯录同步（异步任务） */
export const adminOrgApi = {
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
  syncOrg: (disableMissing = false) => http.post<any, any>('/admin/org/sync', { disableMissing }),
  syncProgress: () => http.get<any, any>('/admin/org/sync/progress')
}
