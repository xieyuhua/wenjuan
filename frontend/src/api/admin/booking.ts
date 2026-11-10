import http, { download } from '../http'
import { toQuery } from '../query'

/** 门店预约（插件 booking）：员工端下单/我的预约 + 管理端排班与预约管理 */
export const bookingApi = {
  bookingStores: () => http.get<any, any>('/booking/stores'),
  bookingShifts: (params: Record<string, any>) => http.get<any, any>(`/booking/shifts?${toQuery(params)}`),
  bookingMine: (params: Record<string, any> = {}) =>
    http.get<any, any>(`/booking/orders/mine?${toQuery(params)}`),
  bookingConfig: () => http.get<any, any>('/booking/config'),
  bookingScope: (params: Record<string, any> = {}) =>
    http.get<any, any>(`/booking/orders/scope?${toQuery(params)}`),
  bookingCheckin: (id: number | string) => http.post<any, any>(`/booking/orders/${id}/checkin`, {}),
  bookingCreate: (payload: { shiftId: number | string; remark?: string }) =>
    http.post<any, any>('/booking/orders', payload),
  bookingCancelMine: (id: number | string, reason?: string) =>
    http.post<any, any>(`/booking/orders/${id}/cancel`, { reason }),

  adminBookingShifts: (params: Record<string, any>) =>
    http.get<any, any>(`/admin/booking/shifts?${toQuery(params)}`),
  createBookingShift: (payload: any) => http.post<any, any>('/admin/booking/shifts', payload),
  bulkBookingShifts: (payload: any) => http.post<any, any>('/admin/booking/shifts/bulk', payload),
  updateBookingShift: (id: number | string, payload: any) =>
    http.put<any, any>(`/admin/booking/shifts/${id}`, payload),
  deleteBookingShift: (id: number | string) => http.delete<any, any>(`/admin/booking/shifts/${id}`),
  /** 排班表格：模板 / 导入 / 导出 */
  bookingShiftTemplate: () => download('/admin/booking/shifts/template', '排班导入模板.xlsx'),
  bookingShiftExport: (params: Record<string, any> = {}) =>
    download(`/admin/booking/shifts/export?${toQuery(params)}`, '门店排班.xlsx'),
  bookingShiftImport: (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    return http.post<any, any>('/admin/booking/shifts/import', fd, { timeout: 120000 })
  },
  adminBookingOrders: (params: Record<string, any>) =>
    http.get<any, any>(`/admin/booking/orders?${toQuery(params)}`),
  confirmBookingOrder: (id: number | string) => http.post<any, any>(`/admin/booking/orders/${id}/confirm`, {}),
  doneBookingOrder: (id: number | string) => http.post<any, any>(`/admin/booking/orders/${id}/done`, {}),
  cancelBookingOrder: (id: number | string, reason?: string) =>
    http.post<any, any>(`/admin/booking/orders/${id}/cancel`, { reason }),
  bookingStats: () => http.get<any, any>('/admin/booking/stats')
}
