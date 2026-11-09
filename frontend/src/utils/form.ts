import type { FormField } from '@/types'
import dayjs from 'dayjs'

/** 字段类型 → 中文名 */
export const FIELD_TYPE_LABELS: Record<string, string> = {
  text: '单行文本',
  textarea: '多行文本',
  number: '数字',
  select: '下拉选择',
  multi_select: '下拉多选',
  radio: '单选',
  checkbox: '多选',
  date: '日期',
  datetime: '日期时间',
  time: '时间',
  store: '门店选择',
  employee: '人员',
  phone: '手机号',
  email: '邮箱',
  idcard: '身份证',
  image: '图片上传',
  switch: '开关',
  rate: '评分'
}

/** 字段类型 → 是否是选项类 */
export function isOptionType(type: string) {
  return ['select', 'multi_select', 'radio', 'checkbox'].includes(type)
}

/** 初始化提交数据模型 */
export function initModel(fields: FormField[] = [], preset: Record<string, any> = {}) {
  const model: Record<string, any> = { ...preset }
  fields.forEach((f) => {
    if (model[f.key] !== undefined && model[f.key] !== null) return
    switch (f.type) {
      case 'multi_select':
      case 'checkbox':
      case 'image':
        model[f.key] = []
        break
      case 'switch':
        model[f.key] = f.defaultValue === true
        break
      case 'number':
      case 'rate':
        model[f.key] = f.defaultValue !== undefined ? Number(f.defaultValue) : undefined
        break
      default:
        model[f.key] = f.defaultValue !== undefined ? f.defaultValue : ''
    }
  })
  return model
}

/** 前端预校验（后端仍会二次校验） */
export function validateModel(fields: FormField[] = [], model: Record<string, any>): string | null {
  for (const f of fields) {
    const v = model[f.key]
    const empty =
      v === undefined ||
      v === null ||
      v === '' ||
      (Array.isArray(v) && v.length === 0)
    if (f.required && empty) return `请填写「${f.label}」`
    if (empty) continue
    const rules = f.rules || {}
    if (f.type === 'number' || f.type === 'rate') {
      const n = Number(v)
      if (Number.isNaN(n)) return `「${f.label}」必须是数字`
      if (rules.min !== undefined && rules.min !== null && n < rules.min) return `「${f.label}」不能小于 ${rules.min}`
      if (rules.max !== undefined && rules.max !== null && n > rules.max) return `「${f.label}」不能大于 ${rules.max}`
    }
    if (f.type === 'text' || f.type === 'textarea' || f.type === 'employee') {
      const s = String(v)
      if (rules.minLen && s.length < rules.minLen) return `「${f.label}」至少 ${rules.minLen} 个字符`
      if (rules.maxLen && s.length > rules.maxLen) return `「${f.label}」最多 ${rules.maxLen} 个字符`
    }
    if (f.type === 'phone' && !/^1[3-9]\d{9}$/.test(String(v))) return `「${f.label}」手机号格式不正确`
    if (f.type === 'email' && !/^[\w.+-]+@[\w-]+\.[\w.-]+$/.test(String(v))) return `「${f.label}」邮箱格式不正确`
    if (f.type === 'image' && rules.maxCount && Array.isArray(v) && v.length > rules.maxCount)
      return `「${f.label}」最多上传 ${rules.maxCount} 张`
  }
  return null
}

/** 记录详情展示值 */
export function displayValue(f: FormField | undefined, value: any): string {
  if (value === undefined || value === null || value === '') return '-'
  if (f?.type === 'switch') return value ? '是' : '否'
  if (Array.isArray(value)) return value.length ? value.join('、') : '-'
  if (typeof value === 'boolean') return value ? '是' : '否'
  if (typeof value === 'number') return String(value)
  if (f?.type === 'rate') return `${value} 星`
  return String(value)
}

/** 提交数据里的原始值 → 表单展示值 */
export function dataValue(f: FormField, data: Record<string, any>) {
  return displayValue(f, data?.[f.key])
}

export function formatTime(v?: string | null, withTime = true) {
  if (!v) return '-'
  const d = dayjs(v)
  return d.isValid() ? d.format(withTime ? 'YYYY-MM-DD HH:mm:ss' : 'YYYY-MM-DD') : v
}

export const VERIFY_STATUS_MAP: Record<string, { text: string; cls: string }> = {
  none: { text: '无需核销', cls: 'chip-closed' },
  pending: { text: '待核销', cls: 'chip-pending' },
  passed: { text: '已核销', cls: 'chip-done' },
  rejected: { text: '已驳回', cls: 'chip-danger' }
}

/** 核销档位文案（宽松度：admin < self < peer < dept < all） */
export const VERIFY_MODE_MAP: Record<string, string> = {
  admin: '仅后台核销',
  self: '本人可核销',
  peer: '本人 / 同事可核销',
  dept: '本人 / 本部门及下级可核销',
  all: '该表单全部可核销'
}

/** 角色文案 */
export const ROLE_MAP: Record<string, string> = {
  super_admin: '超级管理员',
  admin: '管理员',
  manager: '部门管理员',
  user: '普通员工'
}

export const SUBMISSION_STATUS_MAP: Record<string, { text: string; cls: string }> = {
  submitted: { text: '已提交', cls: 'chip-info' },
  verified: { text: '已核销', cls: 'chip-done' },
  rejected: { text: '已驳回', cls: 'chip-danger' },
  canceled: { text: '已作废', cls: 'chip-canceled' }
}

/** 记录是否已作废 */
export function isCanceled(s?: { status?: string } | null) {
  return !!s && s.status === 'canceled'
}

/** 作废留痕摘要：作废人 · 时间 · 原因 */
export function cancelSummary(s?: { cancelByName?: string; cancelAt?: string | null; cancelReason?: string } | null) {
  if (!s) return ''
  const parts = [s.cancelByName || '系统', formatTime(s.cancelAt), s.cancelReason].filter(Boolean)
  return parts.join(' · ')
}

export function hexMix(hex: string, weight = 0.2) {
  const m = /^#?([a-f\d]{2})([a-f\d]{2})([a-f\d]{2})$/i.exec(hex || '')
  if (!m) return hex || '#1677ff'
  const c = [parseInt(m[1], 16), parseInt(m[2], 16), parseInt(m[3], 16)]
  const out = c.map((v) => Math.round(v + (255 - v) * weight))
  return `#${out.map((v) => v.toString(16).padStart(2, '0')).join('')}`
}
