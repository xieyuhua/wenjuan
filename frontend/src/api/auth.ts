import http from './http'

/** 登录 / 个人 */
export const authApi = {
  publicConfig: () => http.get<any, any>('/public/config'),
  login: (username: string, password: string) => http.post<any, any>('/auth/login', { username, password }),
  wecomUrl: (redirect: string) => http.get<any, any>('/auth/wecom/url', { params: { redirect } }),
  mockLogin: (userId: string, name?: string) => http.post<any, any>('/auth/wecom/mock-login', { userId, name }),
  me: () => http.get<any, any>('/auth/me'),
  logout: () => http.post<any, any>('/auth/logout'),
  changePassword: (oldPassword: string, newPassword: string) =>
    http.put<any, any>('/auth/password', { oldPassword, newPassword })
}
