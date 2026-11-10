/** 查询参数拼装：跳过 undefined / null / 空字符串 */
export function toQuery(params: Record<string, any>) {
  const sp = new URLSearchParams()
  Object.keys(params || {}).forEach((k) => {
    const v = params[k]
    if (v !== undefined && v !== null && v !== '') sp.append(k, String(v))
  })
  return sp.toString()
}
