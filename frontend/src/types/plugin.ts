/** 插件模块（表单中心 / 后续新插件） */
export interface PluginMenu {
  path: string
  title: string
  icon?: string
  sort?: number
}

export interface PluginModule {
  id?: number
  key: string
  name: string
  icon: string
  description: string
  version: string
  sort: number
  status: number
  scopeType: 'all' | 'dept' | 'employee' | string
  scopeDeptIds: string
  scopeEmployeeIds: string
  menus?: PluginMenu[]
  builtin: boolean
  createdAt?: string
  updatedAt?: string
}
