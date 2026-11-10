/** 工作台：入口 */
export interface WorkbenchApp {
  id: number
  categoryId: number
  categoryName: string
  /** 绑定的插件模块标识（如 form）；模块停用或当前人无权限时入口自动隐藏 */
  moduleKey?: string
  name: string
  icon: string
  color: string
  url: string
  openType: 'blank' | 'self' | string
  authFields: string
  scopeType: 'all' | 'dept' | 'employee' | string
  scopeDeptIds: string
  scopeEmployeeIds: string
  sort: number
  status: number
  clickCount: number
  remark: string
}

/** 工作台：分类 + 其下入口 */
export interface WorkbenchGroup {
  id: number
  name: string
  icon: string
  sort: number
  apps: WorkbenchApp[]
}

/** 工作台：打开入口的响应（地址已追加授权参数） */
export interface WorkbenchOpenResult {
  id: number
  name: string
  url: string
  openType: string
  authPart: string
}
