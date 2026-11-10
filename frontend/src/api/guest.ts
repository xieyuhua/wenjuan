import axios from 'axios'
import { ElMessage } from 'element-plus'
import type { BookingOrderView, BookingShift, BookingStore } from '@/types'

/**
 * 外部预约（免登录）专用请求实例。
 * 不走 http.ts：那里会自动带 token，401 还会跳登录页；外部客户本来就没有账号。
 */
const guest = axios.create({
  baseURL: (import.meta as any).env.VITE_API_BASE || '/api',
  timeout: 20000
})

guest.interceptors.response.use(
  (res) => {
    const body = res.data
    if (body && typeof body === 'object' && 'code' in body) {
      if (body.code === 0) return body.data
      ElMessage.error(body.message || '请求失败')
      return Promise.reject(new Error(body.message || '请求失败'))
    }
    return body
  },
  (error) => {
    const msg = error?.response?.data?.message || error.message || '网络异常'
    ElMessage.error(msg)
    return Promise.reject(error)
  }
)

export interface GuestBookingConfig {
  enabled: boolean
  stores: BookingStore[]
  dates: string[]
}

export const guestBookingApi = {
  config: () => guest.get<any, GuestBookingConfig>('/public/booking/config'),
  shifts: (params: { storeId: number; date: string }) =>
    guest.get<any, { list: BookingShift[] }>('/public/booking/shifts', { params }),
  create: (payload: { shiftId: number; name: string; mobile: string; remark?: string }) =>
    guest.post<any, { order: BookingOrderView }>('/public/booking/orders', payload),
  mine: (mobile: string) => guest.post<any, { list: BookingOrderView[] }>('/public/booking/orders/mine', { mobile }),
  cancel: (id: number, mobile: string, reason?: string) =>
    guest.post<any, { order: BookingOrderView }>(`/public/booking/orders/${id}/cancel`, { mobile, reason })
}

export default guest
