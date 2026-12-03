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
  /** 员工端「表单提交记录」查看 / 导出权限：all 全部成员 / employee 仅指定工号 / dept 指定部门(含下级) / off 关闭 */
  recordExportMode: 'all' | 'employee' | 'dept' | 'off' | string
  /** 指定工号（recordExportMode=employee/dept 时生效） */
  recordExportEmpNos: string[] | null
  /** 指定部门 ID（含下级，recordExportMode=dept 时生效） */
  recordExportDeptIds: number[] | null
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

/** 核销档位：admin 仅后台 / self 本人 / peer 本人+同部门 / dept 本部门及下级 / all 全部可见范围 */
export type VerifyMode = 'admin' | 'self' | 'peer' | 'dept' | 'all'

/** 员工端可查看 / 导出记录的表单 */
export interface ExportableFormOption {
  id: number
  title: string
  type: 'collect' | 'verify' | string
  submissionCount: number
}

/** 核销台可选表单 */
export interface VerifyFormOption {
  id: number
  title: string
  verifyMode: VerifyMode | string
  pending: number
}
