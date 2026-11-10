/** 门店预约与排班 */
export interface BookingStore {
  id: number
  code: string
  name: string
  city: string
}

export interface BookingShift {
  id: number
  storeId: number
  storeCode: string
  storeName: string
  shiftDate: string
  startTime: string
  endTime: string
  capacity: number
  booked: number
  status: number
  remark: string
  createdAt?: string
  updatedAt?: string
}

export interface BookingOrder {
  id: number
  code: string
  /** employee 员工预约 / guest 外部预约（免登录手机号） */
  source?: 'employee' | 'guest' | string
  shiftId: number
  storeId: number
  storeCode: string
  storeName: string
  shiftDate: string
  startTime: string
  endTime: string
  employeeId: number
  employeeName: string
  employeeNo: string
  mobile: string
  status: 'booked' | 'confirmed' | 'done' | 'canceled' | string
  remark: string
  operatorName: string
  cancelAt?: string | null
  cancelReason: string
  createdAt?: string
  updatedAt?: string
}

export interface BookingOrderView extends BookingOrder {
  canCheckin?: boolean
  checkinReason?: string
  canCancel?: boolean
  statusLabel?: string
}

export interface BookingStats {
  today: number
  pending: number
  week: number
  canceled: number
  total: number
}
