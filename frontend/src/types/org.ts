export interface DeptNode {
  id: number
  parentId: number
  name: string
  code: string
  enterpriseCode: string
  path: string
  level: number
  leaderId: number
  leaderName: string
  sort: number
  status: number
  wecomDeptId: number
  remark: string
  memberCount: number
  children?: DeptNode[]
}

export interface EmployeeItem {
  id: number
  username: string
  name: string
  employeeNo: string
  mobile: string
  email: string
  avatar: string
  wecomUserId: string | null
  enterpriseCode: string
  deptId: number
  deptName: string
  deptPath: string
  position: string
  positionCode: string
  positionName: string
  storeId: number
  storeCode: string
  storeName: string
  role: string
  status: number
  lastLoginAt: string | null
}

/** 导入结果：单个 Sheet 的统计 */
export interface ImportSheetResult {
  sheet: string
  total: number
  created: number
  updated: number
  unchanged: number
  failed: number
}

/** 导入问题行 */
export interface ImportRowError {
  sheet: string
  row: number
  field: string
  value: string
  msg: string
}

/** 导入汇总结果 */
export interface ImportResult {
  sheets: ImportSheetResult[]
  errors: ImportRowError[]
  deptCreated: number
  deptUpdated: number
  storeCreated: number
  storeUpdated: number
  memberCreated: number
  memberUpdated: number
  linkedStores: number
  linkedMembers: number
  managerFilled: number
  durationMs: number
}
