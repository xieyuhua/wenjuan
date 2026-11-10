/**
 * 接口层入口：按业务域拆文件，页面统一从 '@/api' 引入。
 * - auth.ts      登录 / 个人
 * - form.ts      表单中心（员工端）
 * - workbench.ts 工作台（员工端首页）
 * - plugin.ts    插件模块（当前登录人可用）
 * - guest.ts     外部预约（免登录，独立请求实例，不带 token）
 * - admin/*.ts   后台各业务域，合并为 adminApi
 */
export { authApi } from './auth'
export { formApi } from './form'
export { workbenchApi } from './workbench'
export { pluginApi } from './plugin'
export { guestBookingApi } from './guest'
export type { GuestBookingConfig } from './guest'
export { adminApi } from './admin'
export { toQuery } from './query'
export { default as http, download } from './http'
