export interface Profile {
  id: number
  username: string
  name: string
  avatar: string
  mobile: string
  employeeNo: string
  position: string
  role: string
  roleName: string
  deptId: number
  deptName: string
  deptPath: string
  deptFullName: string
  deptNames: string[]
  isAdmin: boolean
  isSuperAdmin: boolean
}

export interface LoginResult {
  token: string
  expiresAt: string
  profile: Profile
}

export interface FieldOption {
  label: string
  value: string
}

export interface FieldRules {
  minLen?: number
  maxLen?: number
  min?: number
  max?: number
  regex?: string
  message?: string
  maxCount?: number
}

export interface FormField {
  key: string
  label: string
  type: string
  required: boolean
  placeholder?: string
  defaultValue?: any
  options?: FieldOption[]
  rules?: FieldRules
  tip?: string
  width?: 'full' | 'half'
  showInList?: boolean
  multiple?: boolean
  sort?: number
}

export interface FormItem {
  id: number
  code: string
  title: string
  subtitle: string
  type: 'collect' | 'verify' | string
  description: string
  iconUrl: string
  iconBg: string
  coverUrl: string
  themeColor: string
  badge: string
  cardStyle: string
  fields: FormField[] | null
  status: number
  needVerify: boolean
  verifyMode: string
  allowMultiple: boolean
  maxSubmitPerUser: number
  allowSelfView: boolean
  allowExport: boolean
  requireStore: boolean
  adminOnly: boolean
  scopeDeptIds: number[] | null
  startAt: string | null
  endAt: string | null
  sort: number
  createdAt: string
  updatedAt: string
  submissionCount?: number
  mySubCount?: number
  pendingCount?: number
  // 卡片态
  fieldCount?: number
  canSubmit?: boolean
  submitted?: boolean
  submitHint?: string
  stateText?: string
}

export interface Submission {
  id: number
  formId: number
  formTitle: string
  formType: string
  employeeId: number
  employeeName: string
  employeeNo: string
  mobile: string
  deptId: number
  deptPath: string
  deptNames: string
  deptLevel: number
  deptL1: string
  deptL2: string
  deptL3: string
  deptL4: string
  deptL5: string
  storeId: number
  storeName: string
  data: Record<string, any>
  status: string
  verifyStatus: string
  verifyCode: string
  verifyByName: string
  verifyAt: string | null
  verifyRemark: string
  submitIp: string
  source: string
  remark: string
  /** 作废留痕 */
  cancelAt?: string | null
  cancelById?: number
  cancelByName?: string
  cancelReason?: string
  createdAt: string
  /** 当前登录人能否核销（接口实时计算） */
  canVerify?: boolean
  verifyDeniedReason?: string
  effectiveVerifyMode?: string
}

export interface StoreItem {
  id: number
  code: string
  name: string
  shortName: string
  region: string
  province: string
  city: string
  district: string
  address: string
  manager: string
  managerMobile: string
  phone: string
  enterpriseCode: string
  areaCode: string
  deptId: number
  deptName: string
  status: number
  sort: number
  remark: string
}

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

export interface Appearance {
  siteName: string
  logoUrl: string
  themeColor: string
  bannerUrl: string
  notice: string
  footerText: string
  cardColumns: number
  cardRadius: number
  bgColor: string
  showNotice: boolean
  showSearch: boolean
  homeTitle: string
  homeSubtitle: string
}

/** 核销档位：admin 仅后台 / self 本人 / peer 本人+同部门 / dept 本部门及下级 / all 全部可见范围 */
export type VerifyMode = 'admin' | 'self' | 'peer' | 'dept' | 'all'

/** 核销台可选表单 */
export interface VerifyFormOption {
  id: number
  title: string
  verifyMode: VerifyMode | string
  pending: number
}

export interface Switches {
  wecomLogin: boolean
  passwordLogin: boolean
  formCenter: boolean
  selfView: boolean
  export: boolean
  verify: boolean
  register: boolean
  orgSync: boolean
}

export interface PageResult<T> {
  list: T[]
  total: number
  page: number
  pageSize: number
}
