/**
 * v-col-resize —— 让 el-table 的列宽可以用鼠标拖动调整
 *
 * 用法：
 *   <el-table v-col-resize="'store-list'" ...>
 *
 * 说明：
 *  - 表头每个列边界出现一条可拖动手柄（右侧 -3px），拖动时同步表头与表体的 col 宽度；
 *  - 拖动结果按「页面路由 + key」存到 localStorage，刷新后保持；
 *  - 双击手柄恢复该列的初始宽度。
 */
import type { Directive, DirectiveBinding } from 'vue'

const STORE_PREFIX = 'fc_colw:'

const MIN_WIDTH = 60

type State = {
  key: string
  widths: number[]
  layer: HTMLDivElement | null
  handles: HTMLDivElement[]
  observer: MutationObserver | null
  apply: () => void
}

const states = new WeakMap<HTMLElement, State>()

function headerWrapper(el: HTMLElement): HTMLElement | null {
  return el.querySelector('.el-table__header-wrapper') as HTMLElement | null
}

function headerCells(el: HTMLElement): HTMLElement[] {
  const wrap = headerWrapper(el)
  if (!wrap) return []
  const tr = wrap.querySelector('thead tr')
  if (!tr) return []
  return Array.from(tr.children) as HTMLElement[]
}

function tableKey(key: string) {
  return STORE_PREFIX + window.location.hash.replace(/^#/, '').split('?')[0] + ':' + key
}

function readStored(key: string): number[] | null {
  try {
    const raw = localStorage.getItem(tableKey(key))
    if (!raw) return null
    const arr = JSON.parse(raw)
    return Array.isArray(arr) ? arr.map((n: any) => Number(n) || 0) : null
  } catch {
    return null
  }
}

function writeStored(key: string, widths: number[]) {
  try {
    localStorage.setItem(tableKey(key), JSON.stringify(widths))
  } catch {
    /* 忽略存储失败 */
  }
}

function applyWidths(el: HTMLElement, widths: number[]) {
  el.querySelectorAll('colgroup').forEach((cg) => {
    const cols = Array.from(cg.children) as HTMLElement[]
    cols.forEach((c, i) => {
      if (widths[i] > 0) c.style.width = widths[i] + 'px'
    })
  })
  el.querySelectorAll('.el-table__header-wrapper table, .el-table__body-wrapper table').forEach((t) => {
    ;(t as HTMLElement).style.tableLayout = 'fixed'
  })
  headerCells(el).forEach((th, i) => {
    if (widths[i] > 0) th.style.width = widths[i] + 'px'
  })
}

function currentWidths(el: HTMLElement): number[] {
  return headerCells(el).map((th) => Math.round(th.getBoundingClientRect().width))
}

function buildLayer(el: HTMLElement, state: State) {
  const wrap = headerWrapper(el)
  if (!wrap) return
  state.layer?.remove()
  const layer = document.createElement('div')
  layer.className = 'col-resize-layer'
  wrap.appendChild(layer)
  state.layer = layer
  state.handles = []

  const cells = headerCells(el)
  cells.forEach((th, i) => {
    if (i === cells.length - 1) return
    const handle = document.createElement('div')
    handle.className = 'col-resize-handle'
    handle.title = '拖动调整列宽，双击恢复'
    handle.addEventListener('mousedown', (ev) => startDrag(ev, el, state, i))
    handle.addEventListener('dblclick', (ev) => {
      ev.stopPropagation()
      state.widths[i] = 0
      applyWidths(el, state.widths)
      state.apply()
      writeStored(state.key, state.widths)
    })
    layer.appendChild(handle)
    state.handles.push(handle)
  })
  positionHandles(el, state)
}

function positionHandles(el: HTMLElement, state: State) {
  if (!state.layer) return
  const cells = headerCells(el)
  const layerRect = state.layer.getBoundingClientRect()
  cells.forEach((th, i) => {
    const handle = state.handles[i]
    if (!handle) return
    const rect = th.getBoundingClientRect()
    handle.style.left = `${rect.right - layerRect.left - 3}px`
    handle.style.height = `${rect.height}px`
  })
}

function startDrag(ev: MouseEvent, el: HTMLElement, state: State, index: number) {
  ev.preventDefault()
  ev.stopPropagation()
  const cells = headerCells(el)
  const th = cells[index]
  if (!th) return
  const startX = ev.clientX
  const startWidth = th.getBoundingClientRect().width
  document.body.classList.add('col-resizing')

  const onMove = (e: MouseEvent) => {
    const next = Math.max(MIN_WIDTH, Math.round(startWidth + (e.clientX - startX)))
    state.widths[index] = next
    applyWidths(el, state.widths)
    positionHandles(el, state)
  }
  const onUp = () => {
    document.removeEventListener('mousemove', onMove)
    document.removeEventListener('mouseup', onUp)
    document.body.classList.remove('col-resizing')
    writeStored(state.key, state.widths)
  }
  document.addEventListener('mousemove', onMove)
  document.addEventListener('mouseup', onUp)
}

const colResize: Directive<HTMLElement, string | undefined> = {
  mounted(el: HTMLElement, binding: DirectiveBinding<string | undefined>) {
    const key = binding.value || 'default'
    const state: State = {
      key,
      widths: [],
      layer: null,
      handles: [],
      observer: null,
      apply: () => {
        if (!state.layer) return
        positionHandles(el, state)
      }
    }
    states.set(el, state)

    const init = () => {
      const cells = headerCells(el)
      if (!cells.length) return
      const stored = readStored(key)
      state.widths = stored && stored.length === cells.length ? stored : currentWidths(el)
      applyWidths(el, state.widths)
      buildLayer(el, state)
    }

    // 等待表格首次渲染完成
    setTimeout(init, 60)
    setTimeout(init, 400)

    const wrap = headerWrapper(el)
    if (wrap) {
      state.observer = new MutationObserver(() => {
        if (!state.layer) return
        const cells = headerCells(el)
        if (cells.length !== state.handles.length + 1) {
          state.widths = currentWidths(el)
          applyWidths(el, state.widths)
          buildLayer(el, state)
        } else {
          state.apply()
        }
      })
      state.observer.observe(wrap, { childList: true, subtree: true })
    }
    window.addEventListener('resize', state.apply)
  },
  unmounted(el: HTMLElement) {
    const state = states.get(el)
    if (!state) return
    state.observer?.disconnect()
    window.removeEventListener('resize', state.apply)
    state.layer?.remove()
    states.delete(el)
  }
}

export default colResize
