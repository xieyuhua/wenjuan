import http from './http'

/** 工作台（员工端首页） */
export const workbenchApi = {
  boards: () => http.get<any, any>('/workbench'),
  /** 打开入口：后端返回已追加授权参数（userid/ts/sign 等）的地址 */
  open: (id: number | string) => http.post<any, any>(`/workbench/apps/${id}/open`)
}
