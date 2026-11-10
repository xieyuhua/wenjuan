// 通过 Chrome DevTools Protocol 截取关键页面，用于视觉回归检查
// 用法: node scripts/shots.mjs [baseUrl]
const BASE = process.argv[2] || 'http://127.0.0.1:5173'
const API = process.env.API_BASE || `${BASE}/api`
const OUT = 'shots'
import { mkdir, writeFile } from 'node:fs/promises'

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

async function apiLogin(username, password) {
  const res = await fetch(`${API}/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password })
  })
  const body = await res.json()
  if (body.code !== 0) throw new Error('login failed: ' + body.message)
  return body.data
}

async function connect() {
  const list = await (await fetch('http://127.0.0.1:9222/json/list')).json()
  const page = list.find((t) => t.type === 'page')
  if (!page) throw new Error('no page target')
  const ws = new WebSocket(page.webSocketDebuggerUrl)
  await new Promise((resolve, reject) => {
    ws.onopen = resolve
    ws.onerror = reject
  })
  let id = 0
  const pending = new Map()
  const errors = []
  ws.onmessage = (ev) => {
    const msg = JSON.parse(ev.data)
    if (msg.id && pending.has(msg.id)) {
      const { resolve, reject } = pending.get(msg.id)
      pending.delete(msg.id)
      msg.error ? reject(new Error(JSON.stringify(msg.error))) : resolve(msg.result)
      return
    }
    if (msg.method === 'Runtime.exceptionThrown') {
      errors.push(msg.params.exceptionDetails?.text || 'exception')
    }
    if (msg.method === 'Runtime.consoleAPICalled' && msg.params.type === 'error') {
      errors.push(msg.params.args.map((a) => a.value || a.description || '').join(' '))
    }
  }
  const send = (method, params = {}) =>
    new Promise((resolve, reject) => {
      const mid = ++id
      pending.set(mid, { resolve, reject })
      ws.send(JSON.stringify({ id: mid, method, params }))
    })
  return { send, errors, close: () => ws.close() }
}

async function main() {
  await mkdir(OUT, { recursive: true })
  const admin = await apiLogin('admin', '123456')
  const emp = await apiLogin('zhangsan', '123456')
  const { send, errors, close } = await connect()

  await send('Page.enable')
  await send('Runtime.enable')

  let seq = 0
  async function shot(name, hash, { token, width = 390, height = 844, mobile = true, wait = 2600, clickText = '' } = {}) {
    await send('Emulation.setDeviceMetricsOverride', {
      width,
      height,
      deviceScaleFactor: mobile ? 2 : 1,
      mobile
    })
    // 使用带查询参数的地址强制整页加载，避免仅 hash 变化不刷新
    await send('Page.navigate', { url: `${BASE}/?b=${++seq}#/login` })
    await sleep(1200)
    if (token) {
      await send('Runtime.evaluate', {
        expression: `localStorage.setItem('fc_token', ${JSON.stringify(token)})`
      })
    } else {
      await send('Runtime.evaluate', { expression: `localStorage.removeItem('fc_token')` })
    }
    await send('Page.navigate', { url: `${BASE}/?b=${++seq}#${hash}` })
    await sleep(wait)
    if (clickText) {
      const hit = await send('Runtime.evaluate', {
        expression: `(() => { const b = [...document.querySelectorAll('button')].find((x) => (x.textContent || '').includes(${JSON.stringify(clickText)})); if (b) { b.click(); return true } return false })()`
      })
      if (!hit.result?.value) console.log('  warn: button not found ->', clickText)
      await sleep(1200)
    }
    const { data } = await send('Page.captureScreenshot', { format: 'png' })
    await writeFile(`${OUT}/${name}.png`, Buffer.from(data, 'base64'))
    console.log('saved', name)
  }

  await shot('01-login', '/login')
  await shot('02-home', '/', { token: emp.token })
  // 取第一个表单 id
  const cards = await (await fetch(`${API}/forms`, { headers: { Authorization: `Bearer ${emp.token}` } })).json()
  const formId = cards.data.list[0]?.id
  if (formId) await shot('03-form-fill', `/forms/${formId}`, { token: emp.token })
  await shot('04-records', '/records', { token: emp.token })
  await shot('05-profile', '/profile', { token: emp.token })
  await shot('06-admin-dashboard', '/admin/dashboard', { token: admin.token, width: 1440, height: 900, mobile: false })
  await shot('07-admin-forms', '/admin/forms', { token: admin.token, width: 1440, height: 900, mobile: false })
  await shot('08-admin-submissions', '/admin/submissions', { token: admin.token, width: 1440, height: 900, mobile: false })
  await shot('09-admin-form-edit', `/admin/forms/${formId}/edit`, {
    token: admin.token,
    width: 1440,
    height: 1000,
    mobile: false
  })
  await shot('10-admin-appearance', '/admin/appearance', { token: admin.token, width: 1440, height: 900, mobile: false })
  // 表单中心装修（属于表单中心插件，菜单在 📝 表单中心 下）
  await shot('26-admin-appearance-form', '/admin/appearance/form', { token: admin.token, width: 1440, height: 1000, mobile: false })
  await shot('11-admin-org', '/admin/org', { token: admin.token, width: 1440, height: 900, mobile: false })
  await shot('12-home-tablet', '/', { token: admin.token, width: 768, height: 900, mobile: true })

  // 核销台：临时切到「本人 / 同事可核销」，让员工端能看到核销按钮，截完恢复
  async function setVerifyMode(mode) {
    await fetch(`${API}/admin/settings`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${admin.token}` },
      body: JSON.stringify({ group: 'switch', items: [{ key: 'switch.verify_mode', value: mode }] })
    })
  }
  await setVerifyMode('peer')
  await shot('13-verify-desk', '/verify', { token: emp.token })
  await shot('14-admin-settings', '/admin/settings', { token: admin.token, width: 1440, height: 1000, mobile: false })
  await shot('17-admin-settings-wide', '/admin/settings', { token: admin.token, width: 1920, height: 1080, mobile: false })
  await setVerifyMode('admin')

  // 门店管理 / 批量导入对话框
  await shot('15-admin-stores', '/admin/stores', { token: admin.token, width: 1440, height: 900, mobile: false })
  await shot('16-import-dialog', '/admin/stores', {
    token: admin.token,
    width: 1440,
    height: 900,
    mobile: false,
    clickText: '批量导入'
  })

  // 登录页（PC 宽屏适配）
  await shot('18-login-wide', '/login', { width: 1440, height: 900, mobile: false })

  // 工作台维护（含可见范围）与待办表单列表
  await shot('19-admin-workbench', '/admin/workbench', { token: admin.token, width: 1440, height: 1000, mobile: false })
  await shot('20-forms-list', '/forms', { token: emp.token })
  await shot('21-admin-plugins', '/admin/plugins', { token: admin.token, width: 1440, height: 1000, mobile: false })

  // 门店预约（第二个插件）：排班管理 / 预约记录 / 员工端预约
  await shot('22-admin-booking-shifts', '/admin/booking/shifts', { token: admin.token, width: 1440, height: 1000, mobile: false })
  await shot('23-admin-booking-orders', '/admin/booking/orders', { token: admin.token, width: 1440, height: 1000, mobile: false })
  await shot('24-booking', '/booking', { token: emp.token })
  // 外部预约（免登录）：客户自己打开这个地址，填姓名 + 手机号即可预约 / 查自己的预约
  await shot('25-guest-booking', '/booking/guest')

  if (errors.length) {
    console.log('--- console errors ---')
    console.log([...new Set(errors)].slice(0, 20).join('\n'))
  } else {
    console.log('no console errors')
  }
  close()
}

main().catch((e) => {
  console.error(e)
  process.exit(1)
})
