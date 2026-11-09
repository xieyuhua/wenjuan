import axios, { type AxiosInstance, type AxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'

export const TOKEN_KEY = 'fc_token'

export function getToken(): string {
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function setToken(token: string) {
  localStorage.setItem(TOKEN_KEY, token)
}

export function clearToken() {
  localStorage.removeItem(TOKEN_KEY)
}

const http: AxiosInstance = axios.create({
  baseURL: (import.meta as any).env.VITE_API_BASE || '/api',
  timeout: 30000
})

http.interceptors.request.use((config) => {
  const token = getToken()
  if (token) {
    config.headers = config.headers || {}
    ;(config.headers as any).Authorization = `Bearer ${token}`
  }
  return config
})

function redirectToLogin() {
  clearToken()
  const current = window.location.hash.replace(/^#/, '') || '/'
  if (!current.startsWith('/login')) {
    window.location.hash = `/login?redirect=${encodeURIComponent(current)}`
  }
}

http.interceptors.response.use(
  (res) => {
    // 文件流直接返回
    if (res.config.responseType === 'blob') return res
    const body = res.data
    if (body && typeof body === 'object' && 'code' in body) {
      if (body.code === 0) return body.data
      ElMessage.error(body.message || '请求失败')
      return Promise.reject(new Error(body.message || '请求失败'))
    }
    return body
  },
  (error) => {
    const status = error?.response?.status
    const msg = error?.response?.data?.message || error.message || '网络异常'
    if (status === 401) {
      ElMessage.error('登录已失效，请重新登录')
      redirectToLogin()
    } else if (status === 403) {
      ElMessage.error(msg)
    } else {
      ElMessage.error(msg)
    }
    return Promise.reject(error)
  }
)

/** 下载文件（自动带 token） */
export async function download(url: string, filename?: string) {
  const res = await http.get(url, { responseType: 'blob' } as AxiosRequestConfig)
  const blob = new Blob([res.data])
  const link = document.createElement('a')
  const objectUrl = URL.createObjectURL(blob)
  link.href = objectUrl
  link.download = filename || 'export.xlsx'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(objectUrl)
}

export default http
