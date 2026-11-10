// UI 全链路自动化：后台建表单 → 员工端填写并提交 → 校验记录 → 清理
// 用法: node scripts/ui-flow.mjs [baseUrl]
const BASE = process.argv[2] || 'http://127.0.0.1:8070'
const API = process.env.API_BASE || `${BASE}/api`
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

async function api(path, { method = 'GET', token, body } = {}) {
  const res = await fetch(`${API}${path}`, {
    method,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {})
    },
    body: body ? JSON.stringify(body) : undefined
  })
  const json = await res.json()
  if (json.code !== 0) throw new Error(`${path} -> ${json.message}`)
  return json.data
}

async function connect() {
  const list = await (await fetch('http://127.0.0.1:9222/json/list')).json()
  const page = list.find((t) => t.type === 'page')
  const ws = new WebSocket(page.webSocketDebuggerUrl)
  await new Promise((res, rej) => {
    ws.onopen = res
    ws.onerror = rej
  })
  let id = 0
  const pending = new Map()
  const logs = []
  ws.onmessage = (ev) => {
    const m = JSON.parse(ev.data)
    if (m.id && pending.has(m.id)) {
      const { resolve, reject } = pending.get(m.id)
      pending.delete(m.id)
      m.error ? reject(new Error(JSON.stringify(m.error))) : resolve(m.result)
    }
    if (m.method === 'Runtime.consoleAPICalled' && m.params.type === 'error') {
      logs.push(m.params.args.map((a) => a.value || a.description || '').join(' '))
    }
    if (m.method === 'Runtime.exceptionThrown') logs.push(m.params.exceptionDetails?.text)
  }
  const send = (method, params = {}) =>
    new Promise((resolve, reject) => {
      const mid = ++id
      pending.set(mid, { resolve, reject })
      ws.send(JSON.stringify({ id: mid, method, params }))
    })
  return { send, logs, close: () => ws.close() }
}

async function main() {
  const admin = await api('/auth/login', { method: 'POST', body: { username: 'admin', password: '123456' } })
  const emp = await api('/auth/login', { method: 'POST', body: { username: 'zhangsan', password: '123456' } })

  // 1) 后台创建测试表单（纯文本字段，便于自动化输入）
  const form = await api('/admin/forms', {
    method: 'POST',
    token: admin.token,
    body: {
      title: 'UI 自动化测试表单',
      subtitle: '自动化用例专用',
      type: 'collect',
      description: '该表单由自动化脚本创建，测试完成后自动删除。',
      requireStore: false,
      badge: '测试',
      fields: [
        { key: 'name', label: '姓名', type: 'text', required: true, width: 'half', showInList: true },
        { key: 'note', label: '备注', type: 'textarea', required: false, width: 'full' }
      ]
    }
  })
  console.log('created form id =', form.id)

  const { send, logs, close } = await connect()
  await send('Page.enable')
  await send('Runtime.enable')
  await send('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 2, mobile: true })

  const evalJs = async (expression) => {
    const r = await send('Runtime.evaluate', { expression, returnByValue: true, awaitPromise: true })
    return r.result?.value
  }
  const clickSelector = async (selector) => {
    const ok = await evalJs(`(() => { const el = document.querySelector(${JSON.stringify(selector)});
      if (!el) return false; el.scrollIntoView({block:'center'}); el.click(); return true })()`)
    if (!ok) throw new Error('元素不存在: ' + selector)
  }
  const typeInto = async (selector, text) => {
    const box = await evalJs(`(() => { const el = document.querySelector(${JSON.stringify(selector)});
      if (!el) return null; el.scrollIntoView({block:'center'}); const r = el.getBoundingClientRect();
      return { x: Math.round(r.x + r.width/2), y: Math.round(r.y + r.height/2) } })()`)
    if (!box) throw new Error('输入框不存在: ' + selector)
    await send('Input.dispatchMouseEvent', { type: 'mousePressed', x: box.x, y: box.y, button: 'left', clickCount: 1 })
    await send('Input.dispatchMouseEvent', { type: 'mouseReleased', x: box.x, y: box.y, button: 'left', clickCount: 1 })
    await sleep(120)
    await send('Input.insertText', { text })
    await sleep(150)
  }

  // 2) 员工端打开表单并填写
  await send('Page.navigate', { url: `${BASE}/?ui=${Date.now()}#/login` })
  await sleep(1000)
  await evalJs(`localStorage.setItem('fc_token', ${JSON.stringify(emp.token)})`)
  await send('Page.navigate', { url: `${BASE}/?ui2=${Date.now()}#/forms/${form.id}` })
  await sleep(2400)

  const titleShown = await evalJs(`document.body.innerText.includes('UI 自动化测试表单')`)
  if (!titleShown) throw new Error('表单页未正确渲染')
  console.log('✓ 表单页渲染成功')

  await typeInto('input[placeholder*="姓名"]', 'UI测试员')
  await typeInto('textarea[placeholder*="备注"]', '由 UI 自动化脚本填写')
  const modelOk = await evalJs(`document.querySelector('input[placeholder*="姓名"]').value`)
  console.log('✓ 输入框回填：' + modelOk)

  await clickSelector('.submit-btn')
  await sleep(1600)

  const dialogText = await evalJs(`document.querySelector('.el-message-box')?.innerText || ''`)
  console.log('提交弹窗：', dialogText.replace(/\s+/g, ' ').trim().slice(0, 60))

  // 3) 关闭弹窗并跳转到记录详情
  await evalJs(`(() => { const b = document.querySelector('.el-message-box__btns .el-button--primary');
    if (!b) return false; b.click(); return true })()`)
  await sleep(1800)

  const url = await evalJs('location.hash')
  console.log('✓ 提交后跳转：', url)

  // 4) 校验数据落库（含组织层级快照）
  const mine = await api('/my/submissions?page=1&pageSize=5', { token: emp.token })
  const hit = (mine.list || []).find((x) => x.formId === form.id)
  if (!hit) throw new Error('未查询到 UI 提交的记录')
  console.log('✓ 记录落库 id =', hit.id, '| 姓名 =', hit.data?.name, '| 部门 =', hit.deptNames, '| 门店字段 =', hit.storeName || '-')

  const detailText = await evalJs('document.body.innerText')
  console.log('✓ 详情页含组织层级：', detailText.includes('上海一部'))
  console.log('✓ 详情页含填写内容：', detailText.includes('UI测试员'))

  if (logs.length) console.log('控制台错误:', [...new Set(logs)].slice(0, 5))
  else console.log('✓ 无控制台错误')

  close()

  // 5) 清理测试表单
  await api(`/admin/forms/${form.id}?force=1`, { method: 'DELETE', token: admin.token })
  console.log('✓ 测试表单已清理')
}

main().catch((e) => {
  console.error('FAILED:', e.message)
  process.exit(1)
})
